// Package evidence implements capsule hash-chain primitives.
package evidence

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
)

const ZeroSHA = "0000000000000000000000000000000000000000000000000000000000000000"

func ReadJSON(path string) (map[string]any, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		return nil, fmt.Errorf("invalid JSON: %w", err)
	}
	return doc, nil
}

func WriteJSON(path string, doc map[string]any) error {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(doc); err != nil {
		return err
	}
	return os.WriteFile(path, buf.Bytes(), 0o644)
}

func clone(doc map[string]any) (map[string]any, error) {
	raw, err := json.Marshal(doc)
	if err != nil {
		return nil, err
	}
	var out map[string]any
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, err
	}
	return out, nil
}

func Sha256Hex(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func canonical(value any) ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(value); err != nil {
		return nil, err
	}
	return bytes.TrimSuffix(buf.Bytes(), []byte("\n")), nil
}

func HashPayload(doc map[string]any) ([]byte, error) {
	copied, err := clone(doc)
	if err != nil {
		return nil, err
	}
	if chain, ok := copied["chain"].(map[string]any); ok {
		delete(chain, "self_sha256")
	}
	if steps, ok := copied["steps"].([]any); ok {
		for _, raw := range steps {
			step, ok := raw.(map[string]any)
			if !ok {
				continue
			}
			if request, ok := step["request"].(map[string]any); ok {
				delete(request, "path_rendered")
			}
		}
	}
	return canonical(copied)
}

func SelfHash(doc map[string]any) (string, error) {
	payload, err := HashPayload(doc)
	if err != nil {
		return "", err
	}
	return Sha256Hex(payload), nil
}

// Seal sets chain.prev_sha256 when provided (otherwise preserves it or uses
// zero for a genesis document), strips the old self hash, recomputes it and
// writes the new self hash into doc.
func Seal(doc map[string]any, prev string) (string, error) {
	chain, ok := doc["chain"].(map[string]any)
	if !ok {
		chain = map[string]any{}
		doc["chain"] = chain
	}
	if prev != "" {
		chain["prev_sha256"] = prev
	} else if existing, ok := chain["prev_sha256"].(string); !ok || existing == "" {
		chain["prev_sha256"] = ZeroSHA
	}
	delete(chain, "self_sha256")
	self, err := SelfHash(doc)
	if err != nil {
		return "", err
	}
	chain["self_sha256"] = self
	return self, nil
}

type Verification struct {
	OK       bool   `json:"ok"`
	Expected string `json:"expected"`
	Actual   string `json:"actual"`
}

func VerifySelf(doc map[string]any) (Verification, error) {
	actual, err := SelfHash(doc)
	if err != nil {
		return Verification{}, err
	}
	chain, ok := doc["chain"].(map[string]any)
	if !ok {
		return Verification{Actual: actual}, errors.New("capsule missing chain object")
	}
	expected, ok := chain["self_sha256"].(string)
	if !ok || expected == "" {
		return Verification{Actual: actual}, errors.New("capsule missing chain.self_sha256")
	}
	return Verification{OK: expected == actual, Expected: expected, Actual: actual}, nil
}

func VerifyChain(docs []map[string]any) (bool, []string, error) {
	if len(docs) == 0 {
		return false, nil, errors.New("no capsule documents supplied")
	}
	problems := make([]string, 0)
	previousSelf := ""
	for index, doc := range docs {
		check, err := VerifySelf(doc)
		if err != nil {
			problems = append(problems, fmt.Sprintf("capsule %d: %v", index, err))
			continue
		}
		if !check.OK {
			problems = append(problems, fmt.Sprintf("capsule %d self hash mismatch: expected=%s actual=%s", index, check.Expected, check.Actual))
		}
		chain, _ := doc["chain"].(map[string]any)
		prev, _ := chain["prev_sha256"].(string)
		if index == 0 {
			if prev != ZeroSHA {
				problems = append(problems, fmt.Sprintf("capsule 0 genesis prev_sha256=%q is not zero", prev))
			}
		} else if prev != previousSelf {
			problems = append(problems, fmt.Sprintf("capsule %d prev_sha256=%q does not match previous self %q", index, prev, previousSelf))
		}
		previousSelf = check.Actual
	}
	return len(problems) == 0, problems, nil
}
