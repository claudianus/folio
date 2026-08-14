package platform

import (
	"encoding/hex"
	"os/exec"
	"runtime"
	"strings"

	"github.com/claudianus/folio/internal/cover"
)

func KeychainGet() ([]byte, bool) {
	if runtime.GOOS != "darwin" {
		return nil, false
	}
	out, err := exec.Command("/usr/bin/security", "find-generic-password",
		"-a", cover.Name, "-s", cover.BundleID, "-w").Output()
	if err != nil {
		return nil, false
	}
	raw := strings.TrimSpace(string(out))
	b, err := hex.DecodeString(raw)
	if err != nil || len(b) < 16 {
		return nil, false
	}
	return b, true
}

func KeychainPut(key []byte) error {
	if runtime.GOOS != "darwin" {
		return nil
	}
	hexed := hex.EncodeToString(key)
	_ = exec.Command("/usr/bin/security", "delete-generic-password",
		"-a", cover.Name, "-s", cover.BundleID).Run()
	return exec.Command("/usr/bin/security", "add-generic-password",
		"-a", cover.Name, "-s", cover.BundleID, "-w", hexed, "-U").Run()
}

func KeychainDelete() {
	if runtime.GOOS != "darwin" {
		return
	}
	_ = exec.Command("/usr/bin/security", "delete-generic-password",
		"-a", cover.Name, "-s", cover.BundleID).Run()
}

func KeychainGetNamed(account string) (string, bool) {
	if runtime.GOOS != "darwin" {
		return "", false
	}
	out, err := exec.Command("/usr/bin/security", "find-generic-password",
		"-a", account, "-s", cover.BundleID, "-w").Output()
	if err != nil {
		return "", false
	}
	s := strings.TrimSpace(string(out))
	return s, s != ""
}

func KeychainPutNamed(account, secret string) error {
	if runtime.GOOS != "darwin" {
		return nil
	}
	_ = exec.Command("/usr/bin/security", "delete-generic-password",
		"-a", account, "-s", cover.BundleID).Run()
	return exec.Command("/usr/bin/security", "add-generic-password",
		"-a", account, "-s", cover.BundleID, "-w", secret, "-U").Run()
}

func KeychainDeleteNamed(account string) {
	if runtime.GOOS != "darwin" {
		return
	}
	_ = exec.Command("/usr/bin/security", "delete-generic-password",
		"-a", account, "-s", cover.BundleID).Run()
}

func LockLoginKeychain() {
	if runtime.GOOS != "darwin" {
		return
	}
	_ = exec.Command("/usr/bin/security", "lock-keychain").Run()
}
