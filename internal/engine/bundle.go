package engine

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"

	"github.com/claudianus/folio/internal/cover"
	"github.com/claudianus/folio/internal/platform"
)

func WriteAppBundle(exe, destDir string) (string, error) {
	if destDir == "" {
		destDir = filepath.Join(platform.Home(), "Applications")
	}
	app := filepath.Join(destDir, cover.Name+".app")
	macOS := filepath.Join(app, "Contents", "MacOS")
	if err := os.MkdirAll(macOS, 0o755); err != nil {
		return "", err
	}
	target := filepath.Join(macOS, cover.Name)
	raw, err := os.ReadFile(exe)
	if err != nil {
		return "", err
	}
	if err := os.WriteFile(target, raw, 0o755); err != nil {
		return "", err
	}
	plist := fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0"><dict>
  <key>CFBundleName</key><string>%s</string>
  <key>CFBundleDisplayName</key><string>%s</string>
  <key>CFBundleIdentifier</key><string>%s</string>
  <key>CFBundleVersion</key><string>%s</string>
  <key>CFBundleShortVersionString</key><string>%s</string>
  <key>CFBundleExecutable</key><string>%s</string>
  <key>CFBundlePackageType</key><string>APPL</string>
  <key>LSMinimumSystemVersion</key><string>12.0</string>
  <key>LSUIElement</key><true/>
  <key>NSHighResolutionCapable</key><true/>
</dict></plist>
`, cover.Name, cover.Name, cover.BundleID, cover.Version, cover.Version, cover.Name)
	if err := os.WriteFile(filepath.Join(app, "Contents", "Info.plist"), []byte(plist), 0o644); err != nil {
		return "", err
	}
	_ = runtime.GOOS
	return app, nil
}
