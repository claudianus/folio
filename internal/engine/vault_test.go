package engine

import (
	"os"
	"path/filepath"
	"testing"
)

func TestAbsorbAndKeyKill(t *testing.T) {
	home := t.TempDir()
	t.Setenv("FOLIO_HOME", home)
	src := filepath.Join(home, "note.txt")
	if err := os.WriteFile(src, []byte("secret-text"), 0o600); err != nil {
		t.Fatal(err)
	}
	dest, err := Absorb(src, false)
	if err != nil {
		t.Fatal(err)
	}
	if fileExists(src) {
		t.Fatal("plaintext should be gone")
	}
	plain, err := OpenBlob(dest)
	if err != nil {
		t.Fatal(err)
	}
	if string(plain) != "secret-text" {
		t.Fatalf("got %q", plain)
	}
	_ = KillVault(false)
	if _, err := OpenBlob(dest); err == nil {
		t.Fatal("expected open to fail after key rotate")
	}
}
