package engine

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/claudianus/folio/internal/core"
	"github.com/claudianus/folio/internal/platform"
	"github.com/claudianus/folio/internal/remote"
)

func PairSecretPath() string {
	return filepath.Join(platform.AppHome(), "keys", "pair")
}

func LoadPairSecret() (string, error) {
	if s, ok := platform.KeychainGetNamed("folio-pair"); ok && len(s) >= 32 {
		return s, nil
	}
	raw, err := os.ReadFile(PairSecretPath())
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(raw)), nil
}

func EnsurePairSecret() (string, error) {
	if s, err := LoadPairSecret(); err == nil && len(s) >= 32 {
		return s, nil
	}
	s, err := remote.NewSecret()
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(filepath.Dir(PairSecretPath()), 0o700); err != nil {
		return "", err
	}
	_ = platform.KeychainPutNamed("folio-pair", s)
	if _, ok := platform.KeychainGetNamed("folio-pair"); ok {
		_ = os.Remove(PairSecretPath())
	} else if err := os.WriteFile(PairSecretPath(), []byte(s), 0o600); err != nil {
		return "", err
	}
	if raw, err := os.ReadFile(platform.KeyPath()); err == nil && LoadPolicy().WrapWithPair {
		_ = WrapKey(raw, s)
		_ = os.Remove(platform.KeyPath())
	}
	return s, nil
}

func InboxDirs() []string {
	seen := map[string]struct{}{}
	var dirs []string
	add := func(p string) {
		if p == "" || p == "." {
			return
		}
		if _, ok := seen[p]; ok {
			return
		}
		seen[p] = struct{}{}
		dirs = append(dirs, p)
	}
	add(filepath.Join(platform.AppHome(), "inbox"))
	p := LoadPolicy()
	for _, w := range p.EpochWatchPaths {
		root := filepath.Dir(core.ExpandHome(w, platform.Home()))
		add(filepath.Join(root, "inbox"))
	}
	add(core.ExpandHome("~/Library/Mobile Documents/com~apple~CloudDocs/Folio/inbox", platform.Home()))
	return dirs
}

func WriteCompanionPage() (string, error) {
	dest := filepath.Join(platform.AppHome(), "companion.html")
	if err := os.WriteFile(dest, remote.Page, 0o644); err != nil {
		return "", err
	}
	cloud := core.ExpandHome("~/Library/Mobile Documents/com~apple~CloudDocs/Folio/companion.html", platform.Home())
	_ = os.MkdirAll(filepath.Dir(cloud), 0o700)
	_ = os.WriteFile(cloud, remote.Page, 0o644)
	return dest, nil
}
