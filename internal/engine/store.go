package engine

import (
	"crypto/rand"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/claudianus/folio/internal/core"
	"github.com/claudianus/folio/internal/platform"
	"gopkg.in/yaml.v3"
)

func LoadPolicy() core.Policy {
	raw, err := os.ReadFile(platform.PolicyPath())
	if err != nil {
		return core.DefaultPolicy()
	}
	var p core.Policy
	if err := yaml.Unmarshal(raw, &p); err != nil {
		return core.DefaultPolicy()
	}
	if p.Schema == 0 {
		p = core.DefaultPolicy()
	}
	return p
}

func SavePolicy(p core.Policy) error {
	if err := os.MkdirAll(filepath.Dir(platform.PolicyPath()), 0o700); err != nil {
		return err
	}
	raw, err := yaml.Marshal(p)
	if err != nil {
		return err
	}
	return os.WriteFile(platform.PolicyPath(), raw, 0o600)
}

func LoadState() core.AgentState {
	raw, err := os.ReadFile(platform.StatePath())
	if err != nil {
		return core.NewState()
	}
	var s core.AgentState
	if err := yaml.Unmarshal(raw, &s); err != nil {
		return core.NewState()
	}
	if s.LastPresenceUTC.IsZero() {
		s.LastPresenceUTC = time.Now().UTC()
	}
	return s
}

func SaveState(s core.AgentState) error {
	s.UpdatedUTC = time.Now().UTC()
	if err := os.MkdirAll(filepath.Dir(platform.StatePath()), 0o700); err != nil {
		return err
	}
	raw, err := yaml.Marshal(s)
	if err != nil {
		return err
	}
	return os.WriteFile(platform.StatePath(), raw, 0o600)
}

func HighestEpoch(policy core.Policy, local int) int {
	max := local
	for _, raw := range policy.EpochWatchPaths {
		path := core.ExpandHome(raw, platform.Home())
		b, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		n, err := strconv.Atoi(strings.TrimSpace(string(b)))
		if err == nil && n > max {
			max = n
		}
	}
	return max
}

func WriteEpoch(n int, paths []string) {
	for _, raw := range paths {
		path := core.ExpandHome(raw, platform.Home())
		_ = os.MkdirAll(filepath.Dir(path), 0o700)
		_ = os.WriteFile(path, []byte(strconv.Itoa(n)), 0o600)
	}
}

func EnsureVault() error {
	p := platform.KeyPath()
	if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
		return err
	}
	if _, err := os.Stat(p); err == nil {
		if _, ok := platform.KeychainGet(); !ok {
			if b, err := os.ReadFile(p); err == nil {
				_ = platform.KeychainPut(b)
			}
		}
		return nil
	}
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return err
	}
	if err := os.WriteFile(p, b, 0o600); err != nil {
		return err
	}
	_ = platform.KeychainPut(b)
	if psec, err := LoadPairSecret(); err == nil && LoadPolicy().WrapWithPair {
		if err := WrapKey(b, psec); err == nil {
			_ = os.Remove(p)
		}
	}
	return nil
}

func EvictNote() {
	dir := filepath.Join(platform.AppHome(), "runtime")
	_ = os.MkdirAll(dir, 0o700)
	_ = os.WriteFile(filepath.Join(dir, "cleared"), []byte(time.Now().UTC().Format(time.RFC3339)), 0o600)
}

func LockVault() {
	dir := filepath.Join(platform.AppHome(), "runtime")
	_ = os.MkdirAll(dir, 0o700)
	_ = os.WriteFile(filepath.Join(dir, "locked"), []byte("1"), 0o600)
}

func KillVault(dry bool) EraseResult {
	_ = os.MkdirAll(filepath.Dir(platform.KeyPath()), 0o700)
	if !dry {
		platform.KeychainDelete()
		platform.KeychainDeleteNamed("folio-pair")
		_ = Erase(wrapPath(), false)
		_ = Erase(PairSecretPath(), false)
	}
	return Erase(platform.KeyPath(), dry)
}
