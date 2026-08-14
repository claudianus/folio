package engine

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"

	"github.com/claudianus/folio/internal/cover"
	"github.com/claudianus/folio/internal/packs"
	"github.com/claudianus/folio/internal/platform"
)

type DocLine struct {
	Name string
	Ok   bool
	Info string
}

func Doctor() []DocLine {
	host := platform.New()
	p := LoadPolicy()
	st := LoadState()
	f := host.Collect(p.USBAllowlist, p.PeerStatusFile)
	cat := packs.Load(host)
	_, polErr := os.Stat(platform.PolicyPath())
	_, keyErr := os.Stat(platform.KeyPath())
	agent := filepath.Join(platform.Home(), "Library", "LaunchAgents", cover.BundleID+".plist")
	_, agentErr := os.Stat(agent)

	lines := []DocLine{
		{"host", true, platform.CurrentOSID() + "/" + host.OSID()},
		{"disk-enc", f.DiskEnc, fmt.Sprintf("%v", f.DiskEnc)},
		{"settings", polErr == nil, platform.PolicyPath()},
		{"key", keyErr == nil, platform.KeyPath()},
		{"packs", len(cat.Packs) > 0, fmt.Sprintf("%d loaded", len(cat.Packs))},
		{"targets", len(p.Targets.Packs) > 0, fmt.Sprintf("%d", len(p.Targets.Packs))},
		{"pair", f.PeerNearby != nil && *f.PeerNearby, fmtBool(f.PeerNearby)},
		{"generation", true, fmt.Sprintf("%d watch=%d", st.Epoch, HighestEpoch(p, st.Epoch))},
		{"retired", !st.SensitiveDead, fmt.Sprintf("dead=%v", st.SensitiveDead)},
		{"helper-plist", agentErr == nil || runtime.GOOS != "darwin", agent},
	}
	if f.IdleFor != nil {
		lines = append(lines, DocLine{"input-idle", true, f.IdleFor.String()})
	} else {
		lines = append(lines, DocLine{"input-idle", host.OSID() != "macos", "unknown"})
	}
	lines = append(lines, DocLine{"screen", !f.ScreenLocked, fmt.Sprintf("locked=%v", f.ScreenLocked)})
	_, pairErr := os.Stat(PairSecretPath())
	lines = append(lines, DocLine{"access-key", pairErr == nil, PairSecretPath()})
	lines = append(lines, DocLine{"wrap", HasWrap() || !p.WrapWithPair, fmt.Sprintf("on=%v", HasWrap())})
	_, pinErr := os.Stat(filepath.Join(platform.AppHome(), "keys", "pin.real"))
	lines = append(lines, DocLine{"codes", pinErr == nil, "daily/guest"})
	if err := CheckDiskEnc(); err != nil {
		lines = append(lines, DocLine{"disk-gate", false, err.Error()})
	} else {
		lines = append(lines, DocLine{"disk-gate", true, "ok"})
	}
	return lines
}

func fmtBool(v *bool) string {
	if v == nil {
		return "unknown"
	}
	if *v {
		return "near"
	}
	return "away"
}
