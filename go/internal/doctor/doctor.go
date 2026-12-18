// Package doctor implements the read-only G6 corpus/readiness check.
package doctor

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

type Result struct {
	Name   string `json:"name"`
	Status string `json:"status"`
	Detail string `json:"detail"`
	Fix    string `json:"fix"`
}

type Counts struct {
	OK   int `json:"ok"`
	Fail int `json:"fail"`
	Skip int `json:"skip"`
}

type Report struct {
	Results []Result `json:"results"`
	Green   bool     `json:"green"`
	Counts  Counts   `json:"counts"`
	Verdict string   `json:"verdict"`
	Exit    int      `json:"exit"`
}

var requiredCorpus = []string{
	"approval-flow-v1.json",
	"capsule-chain-v1.json",
	"report-v1.json",
	"exec-isolation-v1.json",
	"fixtures/capsule-a.payload.json",
	"fixtures/capsule-b.payload.json",
	"fixtures/report-input-v1.json",
	"fixtures/report-manifest-input-v1.json",
}

// Run executes the read-only checks and never panics on missing/invalid input.
func Run(corpus string) Report {
	results := []Result{
		{Name: "go_runtime", Status: "ok", Detail: fmt.Sprintf("%s %s/%s", runtime.Version(), runtime.GOOS, runtime.GOARCH), Fix: ""},
		corpusCheck(corpus),
		isolationCheck(corpus),
	}
	counts := Counts{}
	for _, result := range results {
		switch result.Status {
		case "ok":
			counts.OK++
		case "skip":
			counts.Skip++
		default:
			counts.Fail++
		}
	}
	report := Report{Results: results, Counts: counts, Green: counts.Fail == 0}
	if report.Green {
		report.Verdict = "all checks passed"
		report.Exit = 0
	} else {
		report.Verdict = fmt.Sprintf("doctor found %d failed check(s)", counts.Fail)
		report.Exit = 1
	}
	return report
}

func corpusCheck(corpus string) Result {
	var missing []string
	for _, name := range requiredCorpus {
		path := filepath.Join(corpus, filepath.FromSlash(name))
		raw, err := os.ReadFile(path)
		if err != nil {
			missing = append(missing, name+": "+err.Error())
			continue
		}
		var parsed any
		if err := json.Unmarshal(raw, &parsed); err != nil {
			missing = append(missing, name+": invalid JSON: "+err.Error())
		}
	}
	if len(missing) > 0 {
		return Result{
			Name: "corpus", Status: "fail",
			Detail: strings.Join(missing, "; "),
			Fix:    "run from the repository root or pass --corpus <contracts/corpus>",
		}
	}
	return Result{
		Name: "corpus", Status: "ok",
		Detail: fmt.Sprintf("%d required corpus files valid", len(requiredCorpus)), Fix: "",
	}
}

func isolationCheck(corpus string) Result {
	raw, err := os.ReadFile(filepath.Join(corpus, "exec-isolation-v1.json"))
	if err != nil {
		return Result{Name: "isolation_honesty", Status: "fail", Detail: err.Error(), Fix: "provide exec-isolation-v1.json"}
	}
	var doc struct {
		Default      string `json:"default_isolation"`
		Container    string `json:"container_tier"`
		NonContainer string `json:"non_container_tier"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		return Result{Name: "isolation_honesty", Status: "fail", Detail: "invalid exec-isolation JSON: " + err.Error(), Fix: "fix exec-isolation-v1.json"}
	}
	if doc.Default != "" || doc.Container != "container" || doc.NonContainer == "container" {
		return Result{
			Name: "isolation_honesty", Status: "fail",
			Detail: fmt.Sprintf("default=%q container=%q non_container=%q", doc.Default, doc.Container, doc.NonContainer),
			Fix:    "default must be empty; only the container tier may report container",
		}
	}
	return Result{
		Name: "isolation_honesty", Status: "ok",
		Detail: fmt.Sprintf("default=%q container=%q non_container=%q", doc.Default, doc.Container, doc.NonContainer),
		Fix:    "",
	}
}
