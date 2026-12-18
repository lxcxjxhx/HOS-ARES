package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/lxcxjxhx/hos-ares/go/internal/evidence"
)

type capsuleResponse struct {
	OK       bool                  `json:"ok"`
	Error    string                `json:"error,omitempty"`
	Files    []string              `json:"files,omitempty"`
	SelfHash string                `json:"self_sha256,omitempty"`
	Checks   []evidence.Verification `json:"checks,omitempty"`
	Problems []string              `json:"problems,omitempty"`
}

func emitCapsuleResponse(response capsuleResponse, asJSON bool) int {
	if asJSON {
		enc := json.NewEncoder(os.Stdout)
		enc.SetEscapeHTML(false)
		enc.SetIndent("", "  ")
		_ = enc.Encode(response)
	} else if response.OK {
		if response.SelfHash != "" {
			fmt.Printf("ok self_sha256=%s\n", response.SelfHash)
		} else {
			fmt.Println("ok")
		}
	} else {
		fmt.Fprintln(os.Stderr, "error:", response.Error)
		for _, problem := range response.Problems {
			fmt.Fprintln(os.Stderr, "problem:", problem)
		}
	}
	if response.OK {
		return 0
	}
	return 1
}

func runCapsule(args []string) int {
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "usage: hos-ares capsule seal|verify|verify-chain [flags]")
		return 2
	}
	switch args[0] {
	case "seal":
		return runCapsuleSeal(args[1:])
	case "verify":
		return runCapsuleVerify(args[1:])
	case "verify-chain":
		return runCapsuleVerifyChain(args[1:])
	default:
		fmt.Fprintf(os.Stderr, "unknown capsule command: %s\n", args[0])
		return 2
	}
}

func runCapsuleSeal(args []string) int {
	fs := flag.NewFlagSet("capsule seal", flag.ContinueOnError)
	file := fs.String("file", "", "input capsule payload JSON")
	prev := fs.String("prev", "", "previous self hash; omitted uses existing chain.prev or zero")
	out := fs.String("out", "", "output sealed capsule JSON path")
	asJSON := fs.Bool("json", false, "emit JSON")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if *file == "" || *out == "" {
		fmt.Fprintln(os.Stderr, "--file and --out are required")
		return 2
	}
	doc, err := evidence.ReadJSON(*file)
	if err != nil {
		return emitCapsuleResponse(capsuleResponse{Error: err.Error()}, *asJSON)
	}
	self, err := evidence.Seal(doc, *prev)
	if err != nil {
		return emitCapsuleResponse(capsuleResponse{Error: err.Error()}, *asJSON)
	}
	if err := evidence.WriteJSON(*out, doc); err != nil {
		return emitCapsuleResponse(capsuleResponse{Error: err.Error()}, *asJSON)
	}
	return emitCapsuleResponse(capsuleResponse{OK: true, Files: []string{*out}, SelfHash: self}, *asJSON)
}

func runCapsuleVerify(args []string) int {
	fs := flag.NewFlagSet("capsule verify", flag.ContinueOnError)
	file := fs.String("file", "", "sealed capsule JSON")
	asJSON := fs.Bool("json", false, "emit JSON")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if *file == "" {
		fmt.Fprintln(os.Stderr, "--file is required")
		return 2
	}
	doc, err := evidence.ReadJSON(*file)
	if err != nil {
		return emitCapsuleResponse(capsuleResponse{Error: err.Error()}, *asJSON)
	}
	check, err := evidence.VerifySelf(doc)
	if err != nil {
		return emitCapsuleResponse(capsuleResponse{Error: err.Error()}, *asJSON)
	}
	response := capsuleResponse{OK: check.OK, Checks: []evidence.Verification{check}}
	if !check.OK {
		response.Error = "self hash mismatch"
		response.Problems = []string{fmt.Sprintf("expected=%s actual=%s", check.Expected, check.Actual)}
	}
	return emitCapsuleResponse(response, *asJSON)
}

func runCapsuleVerifyChain(args []string) int {
	fs := flag.NewFlagSet("capsule verify-chain", flag.ContinueOnError)
	filesArg := fs.String("files", "", "comma-separated sealed capsule files")
	asJSON := fs.Bool("json", false, "emit JSON")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	var files []string
	for _, item := range strings.Split(*filesArg, ",") {
		if item = strings.TrimSpace(item); item != "" {
			files = append(files, item)
		}
	}
	if len(files) == 0 {
		fmt.Fprintln(os.Stderr, "--files is required")
		return 2
	}
	docs := make([]map[string]any, 0, len(files))
	checks := make([]evidence.Verification, 0, len(files))
	for _, file := range files {
		doc, err := evidence.ReadJSON(file)
		if err != nil {
			return emitCapsuleResponse(capsuleResponse{Error: err.Error()}, *asJSON)
		}
		check, err := evidence.VerifySelf(doc)
		if err != nil {
			return emitCapsuleResponse(capsuleResponse{Error: fmt.Sprintf("%s: %v", file, err)}, *asJSON)
		}
		docs = append(docs, doc)
		checks = append(checks, check)
	}
	ok, problems, err := evidence.VerifyChain(docs)
	if err != nil {
		return emitCapsuleResponse(capsuleResponse{Error: err.Error()}, *asJSON)
	}
	response := capsuleResponse{OK: ok, Files: files, Checks: checks, Problems: problems}
	if !ok {
		response.Error = "capsule chain verification failed"
	}
	return emitCapsuleResponse(response, *asJSON)
}
