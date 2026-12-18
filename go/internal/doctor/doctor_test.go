package doctor

import (
	"path/filepath"
	"testing"
)

func TestRunWithRepositoryCorpus(t *testing.T) {
	corpus := filepath.Join("..", "..", "..", "contracts", "corpus")
	report := Run(corpus)
	if !report.Green || report.Exit != 0 {
		t.Fatalf("expected green report, got %+v", report)
	}
	if len(report.Results) != 3 {
		t.Fatalf("expected 3 results, got %d", len(report.Results))
	}
	if report.Counts.OK != 3 || report.Counts.Fail != 0 {
		t.Fatalf("unexpected counts %+v", report.Counts)
	}
}

func TestRunWithMissingCorpusFailsClosed(t *testing.T) {
	report := Run(filepath.Join("testdata", "does-not-exist"))
	if report.Green || report.Exit != 1 {
		t.Fatalf("expected failed report, got %+v", report)
	}
	if report.Counts.Fail == 0 {
		t.Fatalf("expected failed checks, got %+v", report.Counts)
	}
}
