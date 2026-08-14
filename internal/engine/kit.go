package engine

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"

	"github.com/claudianus/folio/internal/platform"
)

func WriteKit(dest string) (string, error) {
	if dest == "" {
		dest = filepath.Join("dist", "kit")
	}
	if err := os.MkdirAll(dest, 0o755); err != nil {
		return "", err
	}
	for _, d := range []string{"folio-data", "windows", "mac-arm64", "mac-amd64"} {
		if err := os.MkdirAll(filepath.Join(dest, d), 0o755); err != nil {
			return "", err
		}
	}
	_ = os.WriteFile(filepath.Join(dest, "portable"), []byte("1"), 0o644)
	cmd := "@echo off\r\ncd /d \"%~dp0windows\"\r\nset FOLIO_PORTABLE=1\r\nFolio.exe setup --quiet --portable\r\nstart \"Folio\" Folio.exe helper run\r\n"
	if err := os.WriteFile(filepath.Join(dest, "Folio.cmd"), []byte(cmd), 0o644); err != nil {
		return "", err
	}
	sh := "#!/bin/sh\ncd \"$(dirname \"$0\")\"\nexport FOLIO_PORTABLE=1\nARCH=$(uname -m)\nDIR=mac-arm64\n[ \"$ARCH\" = x86_64 ] && DIR=mac-amd64\nchmod +x \"$DIR/Folio\" 2>/dev/null\n\"$DIR/Folio\" setup --quiet --portable\n\"$DIR/Folio\" helper run\n"
	if err := os.WriteFile(filepath.Join(dest, "Folio.command"), []byte(sh), 0o755); err != nil {
		return "", err
	}
	readme := "Folio portable kit\r\n\r\nWindows: double-click Folio.cmd\r\nMac: double-click Folio.command (or run it in Terminal)\r\n\r\nSettings stay in folio-data on this drive. No extra install is required.\r\n"
	_ = os.WriteFile(filepath.Join(dest, "README.txt"), []byte(readme), 0o644)

	exe, err := os.Executable()
	if err != nil {
		return dest, err
	}
	sub := "windows"
	name := "Folio.exe"
	if runtime.GOOS == "darwin" {
		name = "Folio"
		if runtime.GOARCH == "arm64" {
			sub = "mac-arm64"
		} else {
			sub = "mac-amd64"
		}
	}
	if err := copyFile(exe, filepath.Join(dest, sub, name)); err != nil {
		return dest, fmt.Errorf("copy self: %w", err)
	}
	_ = platform.EnsurePortableHome()
	return dest, nil
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer out.Close()
	_, err = io.Copy(out, in)
	return err
}
