package engine

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"

	"github.com/claudianus/folio/internal/bar"
	"github.com/claudianus/folio/internal/cover"
	"github.com/claudianus/folio/internal/platform"
)

func BarDir() string { return filepath.Join(platform.AppHome(), "bar") }

func BarBinary() string { return filepath.Join(BarDir(), cover.Name+"Bar") }

func InstallBar(folioBin string) (string, error) {
	if err := os.MkdirAll(BarDir(), 0o755); err != nil {
		return "", err
	}
	src := filepath.Join(BarDir(), "main.swift")
	if err := os.WriteFile(src, bar.SwiftSource, 0o644); err != nil {
		return "", err
	}
	if runtime.GOOS != "darwin" {
		return src, fmt.Errorf("swift build is for macOS; source written to %s", src)
	}
	out := BarBinary()
	cmd := exec.Command("/usr/bin/swiftc", "-O", "-o", out, src, "-framework", "Cocoa")
	cmd.Env = append(os.Environ(), "FOLIO_BIN="+folioBin)
	if b, err := cmd.CombinedOutput(); err != nil {
		return "", fmt.Errorf("swiftc: %s: %w", string(b), err)
	}
	plist := fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0"><dict>
  <key>Label</key><string>%s.bar</string>
  <key>ProgramArguments</key><array><string>%s</string></array>
  <key>EnvironmentVariables</key><dict><key>FOLIO_BIN</key><string>%s</string></dict>
  <key>RunAtLoad</key><true/>
  <key>KeepAlive</key><true/>
</dict></plist>
`, cover.BundleID, out, folioBin)
	pl := filepath.Join(platform.Home(), "Library", "LaunchAgents", cover.BundleID+".bar.plist")
	_ = os.MkdirAll(filepath.Dir(pl), 0o755)
	if err := os.WriteFile(pl, []byte(plist), 0o644); err != nil {
		return out, err
	}
	return out, nil
}
