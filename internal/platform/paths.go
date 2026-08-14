package platform

import (
	"os"
	"path/filepath"
	"runtime"

	"github.com/claudianus/folio/internal/core"
	"github.com/claudianus/folio/internal/cover"
)

func Home() string {
	if h, err := os.UserHomeDir(); err == nil && h != "" {
		return h
	}
	return "."
}

func AppHome() string {
	if env := os.Getenv(cover.HomeEnv()); env != "" {
		return env
	}
	if Portable() {
		return EnsurePortableHome()
	}
	home := Home()
	switch runtime.GOOS {
	case "darwin":
		return filepath.Join(home, "Library", "Application Support", cover.ProductDirName())
	case "windows":
		if app := os.Getenv("APPDATA"); app != "" {
			return filepath.Join(app, cover.ProductDirName())
		}
		return filepath.Join(home, "AppData", "Roaming", cover.ProductDirName())
	default:
		return filepath.Join(home, "."+cover.Name)
	}
}

func PolicyPath() string { return filepath.Join(AppHome(), "settings.yaml") }
func StatePath() string  { return filepath.Join(AppHome(), "state.yaml") }
func KeyPath() string    { return filepath.Join(AppHome(), "keys", "material") }

func PeerPath(configured string) string {
	if configured == "" {
		return filepath.Join(AppHome(), "sync.flag")
	}
	return core.ExpandHome(configured, Home())
}

func DefaultPackRoot() string {
	if env := os.Getenv(cover.PacksEnv()); env != "" {
		if st, err := os.Stat(env); err == nil && st.IsDir() {
			return env
		}
	}
	if exe, err := os.Executable(); err == nil {
		beside := filepath.Join(filepath.Dir(exe), "packs")
		if st, err := os.Stat(beside); err == nil && st.IsDir() {
			return beside
		}
	}
	wd, _ := os.Getwd()
	for dir := wd; dir != "" && dir != filepath.Dir(dir); dir = filepath.Dir(dir) {
		candidate := filepath.Join(dir, "packs")
		if st, err := os.Stat(candidate); err == nil && st.IsDir() {
			return candidate
		}
	}
	return filepath.Join("packs")
}

func PlatformPackRoot(osID string) string {
	return filepath.Join(DefaultPackRoot(), osID)
}
