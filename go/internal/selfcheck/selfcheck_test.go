package selfcheck

import (
	"path/filepath"
	"testing"
)

func TestSelfcheckWithRepositoryCorpus(t *testing.T) {
	corpus := filepath.Join("..", "..", "..", "contracts", "corpus")
	report := Run(corpus)
	if !report.OK {
		t.Fatalf("expected selfcheck pass, got %+v", report)
	}
	if len(report.Checks) != 4 {
		t.Fatalf("expected 4 checks, got %d", len(report.Checks))
	}
}

func TestSelfcheckFailsWithMissingCorpus(t *testing.T) {
	report := Run(filepath.Join("testdata", "missing"))
	if report.OK {
		t.Fatalf("expected selfcheck failure, got %+v", report)
	}
}
