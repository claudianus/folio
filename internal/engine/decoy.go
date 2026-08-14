package engine

import (
	"os"
	"path/filepath"
	"time"

	"github.com/claudianus/folio/internal/core"
	"github.com/claudianus/folio/internal/packs"
	"github.com/claudianus/folio/internal/platform"
)

// TouchDecoy updates mtimes on preserved daily profiles so they look in use.
func TouchDecoy() int {
	p := LoadPolicy()
	if !p.Decoy.PreserveDefaultBrowserProfile {
		return 0
	}
	cat := packs.Load(platform.New())
	home := platform.Home()
	n := 0
	now := time.Now()
	for _, pack := range cat.Resolve(p.Targets.Packs) {
		if pack.Category != "browser" {
			continue
		}
		paths := core.ExpandPackPaths(pack, pack.PathsFor("preserve"), core.RoleDecoy, home, nil)
		for _, path := range paths {
			if !platform.Allowed(path, home, platform.AppHome()) {
				continue
			}
			if _, err := os.Stat(path); err != nil {
				continue
			}
			_ = os.Chtimes(path, now, now)
			n++
		}
	}
	_ = filepath.Separator
	return n
}
