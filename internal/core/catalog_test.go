package core

import (
	"path/filepath"
	"runtime"
	"testing"
)

func TestLoadsMacosPacks(t *testing.T) {
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("caller")
	}
	root := filepath.Join(filepath.Dir(file), "..", "..", "packs", "macos")
	c, err := LoadCatalog(root, "macos")
	if err != nil {
		t.Fatal(err)
	}
	need := []string{"chrome", "kakaotalk", "bitwarden", "vscode", "secrets", "messages", "whatsapp", "arc", "notion"}
	for _, id := range need {
		if c.Find(id) == nil {
			t.Fatalf("missing %s (root=%s packs=%d)", id, root, len(c.Packs))
		}
	}
	chrome := c.Find("chrome")
	if len(chrome.VerbsFor(DepthHotSeize)) == 0 {
		t.Fatal("chrome lock verbs")
	}
}
