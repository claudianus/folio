package platform

import (
	"path/filepath"
	"testing"
)

func TestAllowsHomeAndApp(t *testing.T) {
	home := filepath.Join(t.TempDir(), "home")
	app := filepath.Join(home, "Library", "Application Support", "Folio")
	if !Allowed(filepath.Join(home, "Library", "Safari"), home, app) {
		t.Fatal("home should be allowed")
	}
	if !Allowed(filepath.Join(app, "keys", "material"), home, app) {
		t.Fatal("app home should be allowed")
	}
}

func TestDeniesSystem(t *testing.T) {
	home := filepath.Join(t.TempDir(), "home")
	app := filepath.Join(home, ".a")
	if Allowed("/System/Library/Kernels", home, app) {
		t.Fatal("system")
	}
	if Allowed("/usr/bin/ssh", home, app) {
		t.Fatal("usr")
	}
	if Allowed("/var/log/system.log", home, app) {
		t.Fatal("var")
	}
	if Allowed(`C:\Windows\System32\config\SAM`, home, app) {
		t.Fatal("windows")
	}
}
