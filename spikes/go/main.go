package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
)

type Step struct {
	Name       string         `json:"name"`
	Op         string         `json:"op"`
	Now        int64          `json:"now"`
	Approved   bool           `json:"approved"`
	By         string         `json:"by"`
	LeaseOwner string         `json:"lease_owner"`
	Reason     string         `json:"reason"`
	Expect     string         `json:"expect"`
	Impact     map[string]any `json:"impact"`
}

type ApprovalCorpus struct {
	Schema       string           `json:"schema"`
	Case         string           `json:"case"`
	GateSpec     []map[string]any `json:"gate_spec"`
	ActionClass  string           `json:"action_class"`
	Steps        []Step           `json:"steps"`
	ExpectedRows []Row            `json:"expected_rows"`
}

type Record struct {
	ID          string
	ActionClass string
	Impact      map[string]any
	State       string
	RequestedAt int64
	DecidedAt   *int64
	DecidedBy   *string
	Reason      string
}

type Row struct {
	ActionClass string         `json:"action_class"`
	Impact      map[string]any `json:"impact"`
	State       string         `json:"state"`
	DecidedBy   string         `json:"decided_by"`
	Reason      string         `json:"reason"`
}

type Gate struct {
	allowed map[string]bool
	records []*Record
	next    int
}

func newGate(spec []map[string]any) *Gate {
	allowed := map[string]bool{}
	for _, item := range spec {
		if name, ok := item["action_class"].(string); ok {
			allowed[name] = true
		}
	}
	return &Gate{allowed: allowed}
}

func (g *Gate) require(action string, now int64, impact map[string]any) error {
	if !g.allowed[action] {
		return errors.New("NoApprovalGate")
	}
	for i := len(g.records) - 1; i >= 0; i-- {
		r := g.records[i]
		if r.ActionClass == action && r.State == "APPROVED" {
			return nil
		}
	}
	g.next++
	g.records = append(g.records, &Record{
		ID: fmt.Sprintf("id-%d", g.next), ActionClass: action, Impact: impact,
		State: "PENDING", RequestedAt: now,
	})
	return errors.New("ApprovalRequired")
}

func (g *Gate) decide(action string, now int64, approved bool, by, owner, reason string) (string, error) {
	var pending *Record
	for i := len(g.records) - 1; i >= 0; i-- {
		r := g.records[i]
		if r.ActionClass == action && r.State == "PENDING" {
			pending = r
			break
		}
	}
	if pending == nil {
		return "", errors.New("no_pending_approval")
	}
	nowCopy := now
	byCopy := by
	pending.DecidedAt = &nowCopy
	pending.DecidedBy = &byCopy
	if by == owner {
		if reason == "" {
			reason = "self_approval"
		}
		pending.State = "REJECTED"
		pending.Reason = reason
		return pending.State, errors.New("PermissionError")
	}
	if approved {
		pending.State = "APPROVED"
	} else {
		pending.State = "REJECTED"
	}
	pending.Reason = reason
	return pending.State, nil
}

func (g *Gate) rows() []Row {
	out := make([]Row, 0, len(g.records))
	for _, r := range g.records {
		by := ""
		if r.DecidedBy != nil {
			by = *r.DecidedBy
		}
		out = append(out, Row{ActionClass: r.ActionClass, Impact: r.Impact, State: r.State, DecidedBy: by, Reason: r.Reason})
	}
	return out
}

func readJSON(path string, target any) error {
	raw, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	return json.Unmarshal(raw, target)
}

func canonical(v any) ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		return nil, err
	}
	return bytes.TrimSuffix(buf.Bytes(), []byte("\n")), nil
}

func sha256Hex(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func checkApproval(corpus string) (map[string]string, []Row, error) {
	var doc ApprovalCorpus
	if err := readJSON(filepath.Join(corpus, "approval-flow-v1.json"), &doc); err != nil {
		return nil, nil, err
	}
	gate := newGate(doc.GateSpec)
	defaultGate := newGate(nil)
	observed := map[string]string{}
	for _, step := range doc.Steps {
		var got string
		switch step.Op {
		case "require_default":
			if err := defaultGate.require(doc.ActionClass, step.Now, step.Impact); err != nil {
				got = err.Error()
			} else {
				got = "ALLOWED"
			}
		case "require":
			if err := gate.require(doc.ActionClass, step.Now, step.Impact); err != nil {
				got = err.Error()
			} else {
				got = "ALLOWED"
			}
		case "decide":
			state, err := gate.decide(doc.ActionClass, step.Now, step.Approved, step.By, step.LeaseOwner, step.Reason)
			if err != nil {
				got = err.Error()
			} else {
				got = state
			}
		default:
			return nil, nil, fmt.Errorf("unknown step op %q", step.Op)
		}
		observed[step.Name] = got
		if got != step.Expect {
			return nil, nil, fmt.Errorf("step %s: got %q want %q", step.Name, got, step.Expect)
		}
	}
	return observed, gate.rows(), nil
}

func checkCapsuleChain(corpus string) ([]map[string]string, bool, error) {
	var doc struct {
		ProbeBodies []string `json:"probe_bodies"`
		Genesis     string   `json:"genesis_prev_sha256"`
		Expected    []struct {
			Self string `json:"self_sha256"`
			Prev string `json:"prev_sha256"`
		} `json:"expected_chain"`
		VerifyOK       bool `json:"verify_ok"`
		TamperDetected bool `json:"tamper_detected"`
	}
	if err := readJSON(filepath.Join(corpus, "capsule-chain-v1.json"), &doc); err != nil {
		return nil, false, err
	}
	prev := doc.Genesis
	chain := make([]map[string]string, 0, len(doc.ProbeBodies))
	var firstPayload map[string]any
	for i, body := range doc.ProbeBodies {
		var payload map[string]any
		path := filepath.Join(corpus, "fixtures", fmt.Sprintf("capsule-%s.payload.json", body))
		if err := readJSON(path, &payload); err != nil {
			return nil, false, err
		}
		chainMap, ok := payload["chain"].(map[string]any)
		if !ok {
			return nil, false, errors.New("capsule payload missing chain")
		}
		chainMap["prev_sha256"] = prev
		if i == 0 {
			firstPayload = payload
		}
		raw, err := canonical(payload)
		if err != nil {
			return nil, false, err
		}
		self := sha256Hex(raw)
		if i >= len(doc.Expected) || self != doc.Expected[i].Self || prev != doc.Expected[i].Prev {
			return nil, false, fmt.Errorf("capsule chain mismatch at %d: self=%s prev=%s", i, self, prev)
		}
		chain = append(chain, map[string]string{"self_sha256": self, "prev_sha256": prev})
		prev = self
	}
	if firstPayload == nil || len(chain) == 0 || !doc.VerifyOK {
		return nil, false, errors.New("capsule chain verify flag mismatch")
	}
	tampered := map[string]any{}
	for k, v := range firstPayload {
		tampered[k] = v
	}
	if chainMap, ok := tampered["chain"].(map[string]any); ok {
		chainMap["prev_sha256"] = doc.Genesis
	}
	tampered["confidence"] = 0.96
	raw, err := canonical(tampered)
	if err != nil {
		return nil, false, err
	}
	tamperDetected := sha256Hex(raw) != doc.Expected[0].Self
	if tamperDetected != doc.TamperDetected {
		return nil, false, errors.New("tamper detection flag mismatch")
	}
	return chain, tamperDetected, nil
}

func checkExecIsolation(corpus string) (map[string]string, error) {
	var doc struct {
		Default      string `json:"default_isolation"`
		Container    string `json:"container_tier"`
		NonContainer string `json:"non_container_tier"`
	}
	if err := readJSON(filepath.Join(corpus, "exec-isolation-v1.json"), &doc); err != nil {
		return nil, err
	}
	if doc.Default != "" || doc.Container != "container" || doc.NonContainer == "container" {
		return nil, errors.New("exec isolation corpus invariant mismatch")
	}
	return map[string]string{"default": doc.Default, "container": doc.Container, "non_container": doc.NonContainer}, nil
}

func checkReport(corpus string) (map[string]any, error) {
	var input map[string]any
	if err := readJSON(filepath.Join(corpus, "fixtures", "report-input-v1.json"), &input); err != nil {
		return nil, err
	}
	findings, ok := input["findings"].([]any)
	if !ok {
		return nil, errors.New("report input missing findings")
	}
	byOutcome := map[string]int{}
	bySeverity := map[string]int{}
	byStrength := map[string]int{}
	for _, raw := range findings {
		item, ok := raw.(map[string]any)
		if !ok {
			return nil, errors.New("report finding is not an object")
		}
		if value, ok := item["outcome"].(string); ok {
			byOutcome[value]++
		}
		if value, ok := item["severity"].(string); ok {
			bySeverity[value]++
		}
		if route, ok := item["route"].(map[string]any); ok {
			if value, ok := route["strength"].(string); ok {
				byStrength[value]++
			}
		}
	}
	input["schema"] = "hos-ares.report/v1"
	input["counts"] = map[string]any{
		"total": len(findings), "by_outcome": byOutcome,
		"by_severity": bySeverity, "by_strength": byStrength,
	}
	return input, nil
}

func main() {
	corpus := flag.String("corpus", "../../contracts/corpus", "path to contracts/corpus")
	flag.Parse()
	steps, rows, err := checkApproval(*corpus)
	if err != nil {
		fmt.Fprintln(os.Stderr, "approval:", err)
		os.Exit(1)
	}
	chain, tamper, err := checkCapsuleChain(*corpus)
	if err != nil {
		fmt.Fprintln(os.Stderr, "capsule:", err)
		os.Exit(1)
	}
	execResult, err := checkExecIsolation(*corpus)
	if err != nil {
		fmt.Fprintln(os.Stderr, "exec:", err)
		os.Exit(1)
	}
	report, err := checkReport(*corpus)
	if err != nil {
		fmt.Fprintln(os.Stderr, "report:", err)
		os.Exit(1)
	}
	result := map[string]any{
		"language": "go", "approval_steps": steps, "approval_rows": rows,
		"chain": chain, "tamper_detected": tamper, "exec_isolation": execResult,
		"report": report,
	}
	raw, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println(string(raw))
}
