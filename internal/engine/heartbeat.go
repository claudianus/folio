package engine

import (
	"os"
	"path/filepath"
	"time"

	"github.com/claudianus/folio/internal/platform"
)

func hbPath() string {
	return filepath.Join(platform.AppHome(), "runtime", "hb")
}

func TouchHeartbeat() {
	dir := filepath.Dir(hbPath())
	_ = os.MkdirAll(dir, 0o700)
	_ = os.WriteFile(hbPath(), []byte(time.Now().UTC().Format(time.RFC3339Nano)), 0o600)
}

func HeartbeatAge() time.Duration {
	st, err := os.Stat(hbPath())
	if err != nil {
		return time.Hour
	}
	return time.Since(st.ModTime())
}

var seenBeat bool

func HeartbeatStale(limit time.Duration) bool {
	if limit <= 0 {
		limit = 8 * time.Second
	}
	_, err := os.Stat(hbPath())
	if err != nil {
		return seenBeat
	}
	seenBeat = true
	return HeartbeatAge() > limit
}
