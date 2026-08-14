package engine

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/claudianus/folio/internal/core"
)

func TestReceiptLeftoverAndReprove(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("FOLIO_HOME", dir)
	gone := filepath.Join(dir, "a.log")
	stay := filepath.Join(dir, "b.log")
	_ = os.WriteFile(gone, []byte("x"), 0o600)
	_ = os.WriteFile(stay, []byte("y"), 0o600)
	_ = Erase(gone, false)
	rep := Report{Erases: []EraseResult{
		Erase(gone, false),
		{Path: stay, Existed: true, Removed: false, Detail: "held"},
	}}
	rec := BuildReceipt(core.Plan{Depth: core.DepthPanic, Reason: "t"}, rep, true)
	if rec.Leftover != 1 {
		t.Fatalf("%+v", rec)
	}
	p := filepath.Join(dir, "receipt.yaml")
	if err := rec.Save(p); err != nil {
		t.Fatal(err)
	}
	_, left, err := Reprove(p)
	if err != nil {
		t.Fatal(err)
	}
	if len(left) != 0 {
		// gone was already absent; stay was not marked removed so Reprove skips it
		t.Fatalf("left=%v", left)
	}
}
