package engine

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/claudianus/folio/internal/platform"
	"github.com/claudianus/folio/internal/remote"
)

func TestDrainValidCommand(t *testing.T) {
	home := t.TempDir()
	t.Setenv("FOLIO_HOME", home)
	sec, err := EnsurePairSecret()
	if err != nil {
		t.Fatal(err)
	}
	c := remote.Issue(sec, "away")
	dir := filepath.Join(home, "inbox")
	if _, err := remote.Write(dir, c); err != nil {
		t.Fatal(err)
	}
	n := DrainInbox(platform.New(), true)
	if n != 1 {
		t.Fatalf("drained %d", n)
	}
	raw, _ := os.ReadFile(platform.PeerPath(""))
	if string(raw) != "far" {
		t.Fatalf("peer %q", raw)
	}
	if DrainInbox(platform.New(), true) != 0 {
		t.Fatal("replay")
	}
}

func TestDrainRejectsBadMAC(t *testing.T) {
	home := t.TempDir()
	t.Setenv("FOLIO_HOME", home)
	if _, err := EnsurePairSecret(); err != nil {
		t.Fatal(err)
	}
	c := remote.Issue("wrong-secret-wrong-secret-wrong-secret-xx", "lock")
	if _, err := remote.Write(filepath.Join(home, "inbox"), c); err != nil {
		t.Fatal(err)
	}
	if DrainInbox(platform.New(), true) != 0 {
		t.Fatal("accepted bad mac")
	}
}
