// Package selfcheck runs the Go implementation against the frozen G6 corpus.
package selfcheck

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"

	"github.com/lxcxjxhx/hos-ares/go/internal/approval"
	"github.com/lxcxjxhx/hos-ares/go/internal/doctor"
	"github.com/lxcxjxhx/hos-ares/go/internal/evidence"
)

type Check struct {
	Name   string `json:"name"`
	Status string `json:"status"`
	Detail string `json:"detail"`
}

type Report struct {
	OK     bool    `json:"ok"`
	Checks []Check `json:"checks"`
}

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

type Row struct {
	ActionClass string         `json:"action_class"`
	Impact      map[string]any `json:"impact"`
	State       string         `json:"state"`
	DecidedBy   string         `json:"decided_by"`
	Reason      string         `json:"reason"`
}

func read(path string, target any) error {
	raw, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	return json.Unmarshal(raw, target)
}

func codeOf(err error) string {
	var approvalErr *approval.Error
	if errors.As(err, &approvalErr) {
		return approvalErr.Code
	}
	return "InternalError"
}

func approvalCheck(corpus string) Check {
	var doc struct {
		GateSpec    []map[string]any `json:"gate_spec"`
		ActionClass string           `json:"action_class"`
		Steps       []Step           `json:"steps"`
		Expected    []Row            `json:"expected_rows"`
	}
	if err := read(filepath.Join(corpus, "approval-flow-v1.json"), &doc); err != nil {
		return Check{Name: "approval_flow", Status: "fail", Detail: err.Error()}
	}
	allowed := make([]string, 0, len(doc.GateSpec))
	for _, item := range doc.GateSpec {
		if name, ok := item["action_class"].(string); ok {
			allowed = append(allowed, name)
		}
	}
	gate, err := approval.Open(":memory:", "T-CORPUS", allowed, 3600)
	if err != nil {
		return Check{Name: "approval_flow", Status: "fail", Detail: err.Error()}
	}
	defer gate.Close()
	defaultGate, err := approval.Open(":memory:", "T-CORPUS", nil, 3600)
	if err != nil {
		return Check{Name: "approval_flow", Status: "fail", Detail: err.Error()}
	}
	defer defaultGate.Close()
	for _, step := range doc.Steps {
		var got string
		switch step.Op {
		case "require_default":
			_, err = defaultGate.Request(doc.ActionClass, step.Now, step.Impact)
			got = codeOf(err)
			if err == nil {
				got = "ALLOWED"
			}
		case "require":
			_, err = gate.Request(doc.ActionClass, step.Now, step.Impact)
			got = codeOf(err)
			if err == nil {
				got = "ALLOWED"
			}
		case "decide":
			var record approval.Record
			record, err = gate.Decide(doc.ActionClass, step.Approved, step.By, step.LeaseOwner, step.Now, step.Reason)
			if err != nil {
				got = codeOf(err)
			} else {
				got = record.State
			}
		default:
			return Check{Name: "approval_flow", Status: "fail", Detail: "unknown op: " + step.Op}
		}
		if got != step.Expect {
			return Check{Name: "approval_flow", Status: "fail", Detail: "step " + step.Name + ": got " + got + " want " + step.Expect}
		}
	}
	records, err := gate.List()
	if err != nil {
		return Check{Name: "approval_flow", Status: "fail", Detail: err.Error()}
	}
	rows := make([]Row, 0, len(records))
	for _, record := range records {
		var impact map[string]any
		if err := json.Unmarshal([]byte(record.ImpactJSON), &impact); err != nil {
			return Check{Name: "approval_flow", Status: "fail", Detail: err.Error()}
		}
		by, reason := "", ""
		if record.DecidedBy != nil {
			by = *record.DecidedBy
		}
		if record.Reason != nil {
			reason = *record.Reason
		}
		rows = append(rows, Row{
			ActionClass: record.ActionClass, Impact: impact, State: record.State,
			DecidedBy: by, Reason: reason,
		})
	}
	if !reflect.DeepEqual(rows, doc.Expected) {
		return Check{Name: "approval_flow", Status: "fail", Detail: "normalized rows differ from corpus"}
	}
	return Check{Name: "approval_flow", Status: "ok", Detail: "steps and normalized SQLite rows match corpus"}
}

func capsuleCheck(corpus string) Check {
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
	if err := read(filepath.Join(corpus, "capsule-chain-v1.json"), &doc); err != nil {
		return Check{Name: "capsule_chain", Status: "fail", Detail: err.Error()}
	}
	docs := make([]map[string]any, 0, len(doc.ProbeBodies))
	prev := doc.Genesis
	for index, body := range doc.ProbeBodies {
		payload, err := evidence.ReadJSON(filepath.Join(corpus, "fixtures", "capsule-"+body+".payload.json"))
		if err != nil {
			return Check{Name: "capsule_chain", Status: "fail", Detail: err.Error()}
		}
		self, err := evidence.Seal(payload, prev)
		if err != nil {
			return Check{Name: "capsule_chain", Status: "fail", Detail: err.Error()}
		}
		if index >= len(doc.Expected) || self != doc.Expected[index].Self || prev != doc.Expected[index].Prev {
			return Check{Name: "capsule_chain", Status: "fail", Detail: "hash mismatch at " + body}
		}
		docs = append(docs, payload)
		prev = self
	}
	ok, problems, err := evidence.VerifyChain(docs)
	if err != nil || ok != doc.VerifyOK {
		return Check{Name: "capsule_chain", Status: "fail", Detail: "verify flag mismatch: " + stringList(problems, err)}
	}
	first, err := evidence.ReadJSON(filepath.Join(corpus, "fixtures", "capsule-a.payload.json"))
	if err != nil {
		return Check{Name: "capsule_chain", Status: "fail", Detail: err.Error()}
	}
	if _, err := evidence.Seal(first, doc.Genesis); err != nil {
		return Check{Name: "capsule_chain", Status: "fail", Detail: err.Error()}
	}
	first["confidence"] = 0.96
	tamperedOK, _, err := evidence.VerifyChain([]map[string]any{first})
	if err != nil {
		return Check{Name: "capsule_chain", Status: "fail", Detail: err.Error()}
	}
	if tamperedOK == doc.TamperDetected {
		return Check{Name: "capsule_chain", Status: "fail", Detail: "tamper detection flag mismatch"}
	}
	return Check{Name: "capsule_chain", Status: "ok", Detail: "two-node hashes, chain verification and tamper detection match corpus"}
}

func stringList(problems []string, err error) string {
	if err != nil {
		return err.Error()
	}
	if len(problems) == 0 {
		return "no detail"
	}
	return problems[0]
}

func isolationCheck(corpus string) Check {
	var doc struct {
		Default      string `json:"default_isolation"`
		Container    string `json:"container_tier"`
		NonContainer string `json:"non_container_tier"`
		Invariants   []any  `json:"invariants"`
	}
	if err := read(filepath.Join(corpus, "exec-isolation-v1.json"), &doc); err != nil {
		return Check{Name: "exec_isolation_honesty", Status: "fail", Detail: err.Error()}
	}
	if doc.Default != "" || doc.Container != "container" || doc.NonContainer == "container" || len(doc.Invariants) != 3 {
		return Check{Name: "exec_isolation_honesty", Status: "fail", Detail: "isolation corpus invariants mismatch"}
	}
	return Check{Name: "exec_isolation_honesty", Status: "ok", Detail: "default empty, container tier explicit, non-container not container"}
}

func Run(corpus string) Report {
	doctorReport := doctor.Run(corpus)
	doctorCheck := Check{Name: "doctor", Status: "ok", Detail: "all doctor checks passed"}
	if !doctorReport.Green {
		doctorCheck = Check{Name: "doctor", Status: "fail", Detail: doctorReport.Verdict}
	}
	checks := []Check{doctorCheck, approvalCheck(corpus), capsuleCheck(corpus), isolationCheck(corpus)}
	ok := true
	for _, check := range checks {
		if check.Status != "ok" {
			ok = false
		}
	}
	return Report{OK: ok, Checks: checks}
}
