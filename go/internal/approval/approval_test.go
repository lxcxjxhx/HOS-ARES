package approval

import (
	"errors"
	"path/filepath"
	"testing"
)

func openTestStore(t *testing.T, allowed []string, ttl int64) *Store {
	t.Helper()
	store, err := Open(filepath.Join(t.TempDir(), "approvals.db"), "T-001", allowed, ttl)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() })
	return store
}

func errorCode(err error) string {
	var approvalErr *Error
	if errors.As(err, &approvalErr) {
		return approvalErr.Code
	}
	return ""
}

func TestApprovalLifecycle(t *testing.T) {
	store := openTestStore(t, []string{"scope_expand"}, 3600)
	if _, err := store.Request("scope_expand", 100, map[string]any{"target": "ASSET-A"}); errorCode(err) != "ApprovalRequired" {
		t.Fatalf("expected ApprovalRequired, got %v", err)
	}
	if _, err := store.Decide("scope_expand", true, "agent", "agent", 101, ""); errorCode(err) != "PermissionError" {
		t.Fatalf("expected self approval denial, got %v", err)
	}
	rows, err := store.List()
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 || rows[0].State != StateRejected || rows[0].Reason == nil || *rows[0].Reason != "self_approval" {
		t.Fatalf("unexpected rejected row: %+v", rows)
	}
	if _, err := store.Request("scope_expand", 102, map[string]any{"target": "ASSET-A"}); errorCode(err) != "ApprovalRequired" {
		t.Fatalf("expected second pending request, got %v", err)
	}
	if _, err := store.Decide("scope_expand", true, "reviewer", "agent", 103, ""); err != nil {
		t.Fatalf("expected reviewer approval, got %v", err)
	}
	rows, err = store.List()
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 2 || rows[1].State != StateApproved || rows[1].DecidedBy == nil || *rows[1].DecidedBy != "reviewer" {
		t.Fatalf("unexpected approved row: %+v", rows)
	}
}

func TestNoGateAndExpiry(t *testing.T) {
	noGate := openTestStore(t, nil, 3600)
	if _, err := noGate.Request("scope_expand", 100, map[string]any{}); errorCode(err) != "NoApprovalGate" {
		t.Fatalf("expected NoApprovalGate, got %v", err)
	}
	store := openTestStore(t, []string{"scope_expand"}, 60)
	if _, err := store.Request("scope_expand", 100, map[string]any{}); errorCode(err) != "ApprovalRequired" {
		t.Fatalf("expected ApprovalRequired, got %v", err)
	}
	if _, err := store.Decide("scope_expand", true, "human", "agent", 200, ""); errorCode(err) != "ApprovalTTLExpired" {
		t.Fatalf("expected ApprovalTTLExpired, got %v", err)
	}
	rows, err := store.List()
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 || rows[0].State != StateExpired {
		t.Fatalf("unexpected expired row: %+v", rows)
	}
}
