package platform

import (
	"os"
	"path/filepath"
	"strings"
)

func Portable() bool {
	if os.Getenv("FOLIO_PORTABLE") == "0" {
		return false
	}
	if os.Getenv("FOLIO_PORTABLE") == "1" {
		return true
	}
	root := kitRoot()
	if root == "" {
		return false
	}
	if dirExists(filepath.Join(root, "folio-data")) {
		return true
	}
	if fileExists(filepath.Join(root, "portable")) || fileExists(filepath.Join(exeDir(), "portable")) {
		return true
	}
	return false
}

func exeDir() string {
	exe, err := os.Executable()
	if err != nil {
		wd, _ := os.Getwd()
		return wd
	}
	return filepath.Dir(exe)
}

func kitRoot() string {
	dir := exeDir()
	switch strings.ToLower(filepath.Base(dir)) {
	case "windows", "mac-arm64", "mac-amd64", "macos", "linux", "darwin-arm64", "darwin-amd64":
		return filepath.Dir(dir)
	default:
		return dir
	}
}

func PortableHome() string {
	return filepath.Join(kitRoot(), "folio-data")
}

func EnsurePortableHome() string {
	p := PortableHome()
	_ = os.MkdirAll(p, 0o700)
	return p
}

func dirExists(p string) bool {
	st, err := os.Stat(p)
	return err == nil && st.IsDir()
}

func fileExists(p string) bool {
	st, err := os.Stat(p)
	return err == nil && !st.IsDir()
}
