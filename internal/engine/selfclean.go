package engine

import (
	"os"
	"path/filepath"

	"github.com/claudianus/folio/internal/core"
	"github.com/claudianus/folio/internal/platform"
)

func SelfClean(depth core.PlanDepth) {
	if depth < core.DepthDeadman {
		return
	}
	home := platform.AppHome()
	for _, p := range []string{
		filepath.Join(home, "runtime", "activity.log"),
		filepath.Join(home, "runtime", "cleared"),
		filepath.Join(home, "runtime", "locked"),
		filepath.Join(home, "runtime", "quit.log"),
		filepath.Join(home, "last-lock.txt"),
		filepath.Join(home, "companion.html"),
		PairSecretPath(),
	} {
		_ = Erase(p, false)
	}
	inbox := filepath.Join(home, "inbox")
	if ents, err := os.ReadDir(inbox); err == nil {
		for _, e := range ents {
			_ = Erase(filepath.Join(inbox, e.Name()), false)
		}
	}
	st := LoadState()
	st.LastDecision = "rotated"
	_ = SaveState(st)
}
