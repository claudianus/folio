package engine

import (
	"os"
	"path/filepath"
	"time"

	"github.com/claudianus/folio/internal/core"
	"github.com/claudianus/folio/internal/packs"
	"github.com/claudianus/folio/internal/platform"
	"github.com/claudianus/folio/internal/remote"
)

func noncePath() string {
	return filepath.Join(platform.AppHome(), "runtime", "nonces")
}

func seenNonce(n string) bool {
	raw, err := os.ReadFile(noncePath())
	if err != nil {
		return false
	}
	return stringsContainsLine(string(raw), n)
}

func rememberNonce(n string) {
	_ = os.MkdirAll(filepath.Dir(noncePath()), 0o700)
	f, err := os.OpenFile(noncePath(), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return
	}
	_, _ = f.WriteString(n + "\n")
	_ = f.Close()
}

func stringsContainsLine(s, n string) bool {
	start := 0
	for i := 0; i < len(s); i++ {
		if s[i] == '\n' {
			if s[start:i] == n {
				return true
			}
			start = i + 1
		}
	}
	return start < len(s) && s[start:] == n
}

func ApplyRemote(host platform.Host, c remote.Command, dry bool) (*Report, error) {
	switch c.Op {
	case "away":
		p := LoadPolicy()
		_ = os.MkdirAll(filepath.Dir(platform.PeerPath(p.PeerStatusFile)), 0o700)
		_ = os.WriteFile(platform.PeerPath(p.PeerStatusFile), []byte("far"), 0o600)
		return nil, nil
	case "here":
		p := LoadPolicy()
		_ = os.MkdirAll(filepath.Dir(platform.PeerPath(p.PeerStatusFile)), 0o700)
		_ = os.WriteFile(platform.PeerPath(p.PeerStatusFile), []byte("near"), 0o600)
	}
	manual := core.ManualNone
	switch c.Op {
	case "lock":
		manual = core.ManualHotSeize
	case "rotate":
		manual = core.ManualLeak
	case "here":
		manual = core.ManualPresence
	default:
		return nil, nil
	}
	cat := packs.Load(host)
	st := LoadState()
	rep := Tick(host, LoadPolicy(), cat, &st, manual, dry)
	return rep, nil
}

func DrainInbox(host platform.Host, dry bool) int {
	secret, err := LoadPairSecret()
	if err != nil || secret == "" {
		return 0
	}
	n := 0
	now := time.Now()
	for _, dir := range InboxDirs() {
		for _, path := range remote.List(dir) {
			c, err := remote.Read(path)
			if err != nil {
				continue
			}
			if err := remote.Verify(secret, c, now, remote.MaxAge); err != nil {
				continue
			}
			if seenNonce(c.Nonce) {
				remote.Consume(path)
				continue
			}
			if _, err := ApplyRemote(host, c, dry); err != nil {
				continue
			}
			rememberNonce(c.Nonce)
			remote.Consume(path)
			Journal("inbox", c.Op)
			n++
		}
	}
	return n
}
