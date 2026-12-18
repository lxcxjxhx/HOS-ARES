// Package approval implements the SQLite-backed approval state machine.
package approval

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

const (
	StatePending  = "PENDING"
	StateApproved = "APPROVED"
	StateRejected = "REJECTED"
	StateExpired  = "EXPIRED"
)

type Error struct {
	Code    string
	Message string
}

func (e *Error) Error() string { return e.Code + ": " + e.Message }

func newError(code, message string) error { return &Error{Code: code, Message: message} }

type Record struct {
	ID          string  `json:"id"`
	TaskID      string  `json:"task_id"`
	ActionClass string  `json:"action_class"`
	ImpactJSON  string  `json:"impact_json"`
	State       string  `json:"state"`
	RequestedAt int64   `json:"requested_at"`
	DecidedAt   *int64  `json:"decided_at"`
	DecidedBy   *string `json:"decided_by"`
	Reason      *string `json:"reason"`
}

type Store struct {
	db      *sql.DB
	taskID  string
	allowed map[string]bool
	ttl     int64
}

func Open(path, taskID string, allowed []string, ttl int64) (*Store, error) {
	if path == "" {
		return nil, errors.New("db path is required")
	}
	if path != ":memory:" {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return nil, fmt.Errorf("create db directory: %w", err)
		}
	}
	db, err := sql.Open("sqlite3", path)
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}
	if path == ":memory:" {
		db.SetMaxOpenConns(1)
	}
	if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS approvals (
		id TEXT PRIMARY KEY,
		task_id TEXT NOT NULL,
		action_class TEXT NOT NULL,
		impact_json TEXT NOT NULL,
		state TEXT NOT NULL DEFAULT 'PENDING',
		requested_at INTEGER NOT NULL,
		decided_at INTEGER,
		decided_by TEXT,
		reason TEXT
	);
	CREATE INDEX IF NOT EXISTS ix_approvals_task ON approvals(task_id, state);`); err != nil {
		db.Close()
		return nil, fmt.Errorf("create approvals schema: %w", err)
	}
	allowedSet := make(map[string]bool, len(allowed))
	for _, item := range allowed {
		if item = strings.TrimSpace(item); item != "" {
			allowedSet[item] = true
		}
	}
	if ttl <= 0 {
		ttl = 3600
	}
	return &Store{db: db, taskID: taskID, allowed: allowedSet, ttl: ttl}, nil
}

func (s *Store) Close() error { return s.db.Close() }

func (s *Store) approvalExists(action string) (bool, error) {
	var one int
	err := s.db.QueryRow(
		"SELECT 1 FROM approvals WHERE task_id=? AND action_class=? AND state=? LIMIT 1",
		s.taskID, action, StateApproved,
	).Scan(&one)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}

func newID() (string, error) {
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf), nil
}

func nullableInt(value *int64) any {
	if value == nil {
		return nil
	}
	return *value
}

func nullableString(value *string) any {
	if value == nil {
		return nil
	}
	return *value
}

func (s *Store) Request(action string, now int64, impact map[string]any) (Record, error) {
	if !s.allowed[action] {
		return Record{}, newError("NoApprovalGate", "action class has no approval gate")
	}
	approved, err := s.approvalExists(action)
	if err != nil {
		return Record{}, err
	}
	if approved {
		return Record{}, nil
	}
	id, err := newID()
	if err != nil {
		return Record{}, err
	}
	impactJSON, err := json.Marshal(impact)
	if err != nil {
		return Record{}, fmt.Errorf("encode impact: %w", err)
	}
	record := Record{
		ID: id, TaskID: s.taskID, ActionClass: action, ImpactJSON: string(impactJSON),
		State: StatePending, RequestedAt: now,
	}
	_, err = s.db.Exec(
		"INSERT INTO approvals (id, task_id, action_class, impact_json, state, requested_at, decided_at, decided_by, reason) VALUES (?,?,?,?,?,?,?,?,?)",
		record.ID, record.TaskID, record.ActionClass, record.ImpactJSON, record.State,
		record.RequestedAt, nil, nil, nil,
	)
	if err != nil {
		return Record{}, fmt.Errorf("insert approval: %w", err)
	}
	return record, newError("ApprovalRequired", "human approval is required")
}

func (s *Store) Decide(action string, approved bool, by, leaseOwner string, now int64, reason string) (Record, error) {
	record, err := s.lastPending(action)
	if err != nil {
		return Record{}, err
	}
	if by == leaseOwner {
		if reason == "" {
			reason = "self_approval"
		}
		_, err = s.db.Exec(
			"UPDATE approvals SET state=?, decided_at=?, decided_by=?, reason=? WHERE id=?",
			StateRejected, now, by, reason, record.ID,
		)
		if err != nil {
			return Record{}, err
		}
		record.State, record.DecidedAt, record.DecidedBy, record.Reason = StateRejected, &now, &by, &reason
		return record, newError("PermissionError", "approval cannot be self-approved")
	}
	if now-record.RequestedAt > s.ttl {
		_, err = s.db.Exec(
			"UPDATE approvals SET state=?, decided_at=? WHERE id=?",
			StateExpired, now, record.ID,
		)
		if err != nil {
			return Record{}, err
		}
		record.State, record.DecidedAt = StateExpired, &now
		return record, newError("ApprovalTTLExpired", "approval request expired")
	}
	state := StateRejected
	if approved {
		state = StateApproved
	}
	_, err = s.db.Exec(
		"UPDATE approvals SET state=?, decided_at=?, decided_by=?, reason=? WHERE id=?",
		state, now, by, reason, record.ID,
	)
	if err != nil {
		return Record{}, err
	}
	record.State, record.DecidedAt, record.DecidedBy, record.Reason = state, &now, &by, &reason
	return record, nil
}

func (s *Store) lastPending(action string) (Record, error) {
	row := s.db.QueryRow(
		"SELECT id, task_id, action_class, impact_json, state, requested_at, decided_at, decided_by, reason FROM approvals WHERE task_id=? AND action_class=? AND state=? ORDER BY rowid DESC LIMIT 1",
		s.taskID, action, StatePending,
	)
	record, err := scanRecord(row)
	if errors.Is(err, sql.ErrNoRows) {
		return Record{}, newError("NotFound", "no pending approval for action class")
	}
	return record, err
}

func (s *Store) List() ([]Record, error) {
	rows, err := s.db.Query(
		"SELECT id, task_id, action_class, impact_json, state, requested_at, decided_at, decided_by, reason FROM approvals WHERE task_id=? ORDER BY rowid",
		s.taskID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Record
	for rows.Next() {
		record, err := scanRecord(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, record)
	}
	return out, rows.Err()
}

type scanner interface {
	Scan(dest ...any) error
}

func scanRecord(row scanner) (Record, error) {
	var record Record
	var decidedAt sql.NullInt64
	var decidedBy, reason sql.NullString
	err := row.Scan(
		&record.ID, &record.TaskID, &record.ActionClass, &record.ImpactJSON,
		&record.State, &record.RequestedAt, &decidedAt, &decidedBy, &reason,
	)
	if err != nil {
		return Record{}, err
	}
	if decidedAt.Valid {
		record.DecidedAt = &decidedAt.Int64
	}
	if decidedBy.Valid {
		record.DecidedBy = &decidedBy.String
	}
	if reason.Valid {
		record.Reason = &reason.String
	}
	return record, nil
}

// NowSeconds is the default timestamp for CLI commands.
func NowSeconds() int64 { return time.Now().Unix() }
