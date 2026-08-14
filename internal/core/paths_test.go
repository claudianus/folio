package core

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSidecarsAdded(t *testing.T) {
	out := WithSidecars([]string{"History"})
	joined := strings.Join(out, ",")
	if !strings.Contains(joined, "History-wal") || !strings.Contains(joined, "History-shm") {
		t.Fatal(out)
	}
}

func TestExpandPackPathsRespectsDecoy(t *testing.T) {
	home := t.TempDir()
	root := filepath.Join(home, "Library", "Application Support", "Google", "Chrome")
	_ = os.MkdirAll(filepath.Join(root, "Default"), 0o755)
	_ = os.MkdirAll(filepath.Join(root, "Profile 1"), 0o755)
	_ = os.MkdirAll(filepath.Join(root, "System Profile"), 0o755)
	pack := AppPack{
		Identity: PackIdentity{ProfileRoots: []string{"~/Library/Application Support/Google/Chrome"}},
		Profiles: []PackProfile{{Name: "Default", Role: "decoy"}, {Name: "*", Role: "sensitive"}},
	}
	sens := ExpandPackPaths(pack, []string{"{profile}/Cookies"}, RoleSensitive, home, nil)
	if len(sens) < 1 || !strings.Contains(sens[0], "Profile 1") {
		t.Fatalf("sensitive=%v", sens)
	}
	decoy := ExpandPackPaths(pack, []string{"{profile}/Preferences"}, RoleDecoy, home, nil)
	if len(decoy) < 1 || !strings.Contains(decoy[0], "Default") {
		t.Fatalf("decoy=%v", decoy)
	}
}
