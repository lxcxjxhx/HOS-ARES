package evidence

import (
	"path/filepath"
	"testing"
)

func loadFixture(t *testing.T, name string) map[string]any {
	t.Helper()
	path := filepath.Join("..", "..", "..", "contracts", "corpus", "fixtures", name)
	doc, err := ReadJSON(path)
	if err != nil {
		t.Fatal(err)
	}
	return doc
}

func TestCapsuleChainMatchesReference(t *testing.T) {
	first := loadFixture(t, "capsule-a.payload.json")
	firstSelf, err := Seal(first, ZeroSHA)
	if err != nil {
		t.Fatal(err)
	}
	if firstSelf != "53e4e9ad0cb040da1d9e5508738223a22326ea89dace7ab50194b6e3da4f880f" {
		t.Fatalf("unexpected first hash: %s", firstSelf)
	}
	second := loadFixture(t, "capsule-b.payload.json")
	secondSelf, err := Seal(second, firstSelf)
	if err != nil {
		t.Fatal(err)
	}
	if secondSelf != "70cce429aadd29eef055ea6afc496fa2e894bc02011d88c35dae5d3856aea259" {
		t.Fatalf("unexpected second hash: %s", secondSelf)
	}
	ok, problems, err := VerifyChain([]map[string]any{first, second})
	if err != nil || !ok {
		t.Fatalf("expected valid chain, ok=%v problems=%v err=%v", ok, problems, err)
	}
	first["confidence"] = 0.96
	ok, problems, err = VerifyChain([]map[string]any{first, second})
	if err != nil || ok || len(problems) == 0 {
		t.Fatalf("expected tamper detection, ok=%v problems=%v err=%v", ok, problems, err)
	}
}

func TestPayloadStripsPathRendered(t *testing.T) {
	doc := map[string]any{
		"chain": map[string]any{"prev_sha256": ZeroSHA, "self_sha256": "ignored"},
		"steps": []any{map[string]any{
			"request": map[string]any{"path": "/items/1", "path_rendered": "/items/1"},
		}},
	}
	first, err := HashPayload(doc)
	if err != nil {
		t.Fatal(err)
	}
	doc["steps"].([]any)[0].(map[string]any)["request"].(map[string]any)["path_rendered"] = "/different"
	second, err := HashPayload(doc)
	if err != nil {
		t.Fatal(err)
	}
	if string(first) != string(second) {
		t.Fatalf("path_rendered must not affect payload hash")
	}
}
