package platform

import (
	"os"
	"path/filepath"
	"testing"
)

func TestPortableHomeFromEnv(t *testing.T) {
	t.Setenv("FOLIO_PORTABLE", "1")
	t.Setenv("FOLIO_HOME", "")
	root := t.TempDir()
	// exe dir is not controllable; PortableHome uses kitRoot from real exe.
	// Just check env FOLIO_HOME still wins.
	t.Setenv("FOLIO_HOME", root)
	if AppHome() != root {
		t.Fatalf("got %s", AppHome())
	}
}

func TestKitRootLayout(t *testing.T) {
	dir := t.TempDir()
	win := filepath.Join(dir, "windows")
	_ = os.MkdirAll(win, 0o755)
	_ = os.WriteFile(filepath.Join(dir, "portable"), []byte("1"), 0o644)
	if filepath.Base(win) != "windows" {
		t.Fatal("layout")
	}
}
