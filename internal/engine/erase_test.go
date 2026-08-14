package engine

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/claudianus/folio/internal/core"
	"github.com/claudianus/folio/internal/platform"
)

func TestEraseRemovesFile(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "note.txt")
	if err := os.WriteFile(file, []byte("secret"), 0o600); err != nil {
		t.Fatal(err)
	}
	r := Erase(file, false)
	if !r.Removed || fileExists(file) {
		t.Fatalf("%+v", r)
	}
}

func TestDryRunDoesNotDelete(t *testing.T) {
	home := t.TempDir()
	t.Setenv("FOLIO_HOME", home)
	chrome := filepath.Join(home, "chrome", "Profile 1")
	_ = os.MkdirAll(chrome, 0o755)
	cookie := filepath.Join(chrome, "Cookies")
	_ = os.WriteFile(cookie, []byte("x"), 0o600)
	p := core.DefaultPolicy()
	p.Targets.Packs = []string{"chrome"}
	pack := core.AppPack{
		ID:       "chrome",
		Category: "browser",
		Identity: core.PackIdentity{ProfileRoots: []string{filepath.Join(home, "chrome")}},
		Paths:    map[string][]string{"session": {"{profile}/Cookies"}},
		Actions:  map[string][]string{"lock": {"session_kill"}},
	}
	plan := core.BuildPlan(p, []core.AppPack{pack}, core.DepthHotSeize, "t")
	rep := Execute(platform.New(), p, plan, []core.AppPack{pack}, true)
	if !fileExists(cookie) {
		t.Fatal("dry-run deleted")
	}
	found := false
	for _, e := range rep.Erases {
		if e.DryRun {
			found = true
		}
	}
	if !found && len(rep.Erases) == 0 {
		// lock/evict have no erase; session may target cookie
		t.Log(rep.Lines)
	}
}

func fileExists(p string) bool {
	_, err := os.Stat(p)
	return err == nil
}
