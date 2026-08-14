package packs

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDiscoverChromiumAndGeneric(t *testing.T) {
	home := t.TempDir()
	chrome := filepath.Join(home, "Library", "Application Support", "MysteryBrowser")
	_ = os.MkdirAll(filepath.Join(chrome, "Default"), 0o755)
	_ = os.WriteFile(filepath.Join(chrome, "Default", "Cookies"), []byte("x"), 0o600)
	chat := filepath.Join(home, "Library", "Application Support", "ObscureChat")
	_ = os.MkdirAll(chat, 0o755)
	_ = os.WriteFile(filepath.Join(chat, "messages.sqlite"), []byte("y"), 0o600)
	_ = os.MkdirAll(filepath.Join(home, "Library", "Caches", "com.obscure.foo"), 0o755)

	found := Discover(home)
	if len(found) < 2 {
		t.Fatalf("got %d", len(found))
	}
	var sawChrome, sawChat, sawCache bool
	for _, p := range found {
		if strings.Contains(p.ID, "mysterybrowser") && p.Category == "browser" {
			sawChrome = true
		}
		if strings.Contains(p.ID, "obscurechat") {
			sawChat = true
		}
		if strings.Contains(p.ID, "comobscurefoo") || strings.Contains(p.ID, "obscure") && strings.Contains(p.ID, "cache") {
			sawCache = true
		}
	}
	if !sawChrome || !sawChat {
		var ids []string
		for _, p := range found {
			ids = append(ids, p.ID)
		}
		t.Fatalf("chrome=%v chat=%v packs=%v", sawChrome, sawChat, ids)
	}
	_ = sawCache
}

func TestBuiltInTrackingPresent(t *testing.T) {
	p := builtInTracking()
	if len(p) < 8 {
		t.Fatalf("got %d", len(p))
	}
}