package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/lxcxjxhx/hos-ares/go/internal/approval"
)

type approvalResponse struct {
	OK      bool              `json:"ok"`
	Error   string            `json:"error,omitempty"`
	Record  *approval.Record  `json:"record,omitempty"`
	Records []approval.Record `json:"records,omitempty"`
}

func errorCode(err error) string {
	var approvalErr *approval.Error
	if errors.As(err, &approvalErr) {
		return approvalErr.Code
	}
	return "InternalError"
}

func emitResponse(response approvalResponse, asJSON bool) int {
	if asJSON {
		enc := json.NewEncoder(os.Stdout)
		enc.SetEscapeHTML(false)
		enc.SetIndent("", "  ")
		_ = enc.Encode(response)
	} else if response.OK {
		if response.Record != nil {
			fmt.Printf("ok id=%s state=%s\n", response.Record.ID, response.Record.State)
		} else {
			fmt.Println("ok")
		}
	} else {
		fmt.Fprintln(os.Stderr, "error:", response.Error)
		if response.Record != nil {
			fmt.Fprintf(os.Stderr, "record: id=%s state=%s\n", response.Record.ID, response.Record.State)
		}
	}
	if response.OK {
		return 0
	}
	return 1
}

func splitAllowed(value string) []string {
	var out []string
	for _, item := range strings.Split(value, ",") {
		if item = strings.TrimSpace(item); item != "" {
			out = append(out, item)
		}
	}
	return out
}

func runApproval(args []string) int {
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "usage: hos-ares approval request|decide|list [flags]")
		return 2
	}
	switch args[0] {
	case "request":
		return runApprovalRequest(args[1:])
	case "decide":
		return runApprovalDecide(args[1:])
	case "list":
		return runApprovalList(args[1:])
	default:
		fmt.Fprintf(os.Stderr, "unknown approval command: %s\n", args[0])
		return 2
	}
}

func runApprovalRequest(args []string) int {
	fs := flag.NewFlagSet("approval request", flag.ContinueOnError)
	dbPath := fs.String("db", "out/approvals.db", "SQLite approvals database")
	taskID := fs.String("task-id", "T-001", "task id")
	actionClass := fs.String("action-class", "", "action class")
	allowed := fs.String("allow", "", "comma-separated action classes with an approval gate")
	impact := fs.String("impact", "{}", "JSON object describing the impact")
	now := fs.Int64("now", approval.NowSeconds(), "unix seconds")
	asJSON := fs.Bool("json", false, "emit JSON")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if *actionClass == "" {
		fmt.Fprintln(os.Stderr, "action-class is required")
		return 2
	}
	var impactMap map[string]any
	if err := json.Unmarshal([]byte(*impact), &impactMap); err != nil {
		fmt.Fprintln(os.Stderr, "invalid impact JSON:", err)
		return 2
	}
	store, err := approval.Open(*dbPath, *taskID, splitAllowed(*allowed), 3600)
	if err != nil {
		return emitResponse(approvalResponse{Error: "InternalError"}, *asJSON)
	}
	defer store.Close()
	record, err := store.Request(*actionClass, *now, impactMap)
	if err != nil {
		response := approvalResponse{Error: errorCode(err)}
		if record.ID != "" {
			response.Record = &record
		}
		return emitResponse(response, *asJSON)
	}
	return emitResponse(approvalResponse{OK: true}, *asJSON)
}

func runApprovalDecide(args []string) int {
	fs := flag.NewFlagSet("approval decide", flag.ContinueOnError)
	dbPath := fs.String("db", "out/approvals.db", "SQLite approvals database")
	taskID := fs.String("task-id", "T-001", "task id")
	actionClass := fs.String("action-class", "", "action class")
	by := fs.String("by", "", "decision actor")
	leaseOwner := fs.String("lease-owner", "", "lease owner that requested the action")
	approved := fs.Bool("approved", true, "approve the pending request")
	reason := fs.String("reason", "", "decision reason")
	ttl := fs.Int64("ttl", 3600, "approval TTL in seconds")
	now := fs.Int64("now", approval.NowSeconds(), "unix seconds")
	asJSON := fs.Bool("json", false, "emit JSON")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if *actionClass == "" || *by == "" || *leaseOwner == "" {
		fmt.Fprintln(os.Stderr, "action-class, by and lease-owner are required")
		return 2
	}
	store, err := approval.Open(*dbPath, *taskID, nil, *ttl)
	if err != nil {
		return emitResponse(approvalResponse{Error: "InternalError"}, *asJSON)
	}
	defer store.Close()
	record, err := store.Decide(*actionClass, *approved, *by, *leaseOwner, *now, *reason)
	if err != nil {
		response := approvalResponse{Error: errorCode(err)}
		if record.ID != "" {
			response.Record = &record
		}
		return emitResponse(response, *asJSON)
	}
	return emitResponse(approvalResponse{OK: true, Record: &record}, *asJSON)
}

func runApprovalList(args []string) int {
	fs := flag.NewFlagSet("approval list", flag.ContinueOnError)
	dbPath := fs.String("db", "out/approvals.db", "SQLite approvals database")
	taskID := fs.String("task-id", "T-001", "task id")
	asJSON := fs.Bool("json", false, "emit JSON")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	store, err := approval.Open(*dbPath, *taskID, nil, 3600)
	if err != nil {
		return emitResponse(approvalResponse{Error: "InternalError"}, *asJSON)
	}
	defer store.Close()
	records, err := store.List()
	if err != nil {
		return emitResponse(approvalResponse{Error: "InternalError"}, *asJSON)
	}
	if *asJSON {
		return emitResponse(approvalResponse{OK: true, Records: records}, true)
	}
	for _, record := range records {
		fmt.Printf("%s %s %s\n", record.ID, record.ActionClass, record.State)
	}
	return 0
}
