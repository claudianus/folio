package packs

import (
	"os"
	"strings"

	"github.com/claudianus/folio/internal/core"
	"github.com/claudianus/folio/internal/platform"
)

// Load prefers an on-disk override (dev), then the cloaked embed inside the binary.
func Load(host platform.Host) core.Catalog {
	osID := host.OSID()
	if osID == "stub" {
		osID = "macos"
	}
	var c core.Catalog
	if root := platform.PlatformPackRoot(osID); root != "" {
		if st, err := os.Stat(root); err == nil && st.IsDir() {
			if loaded, err := core.LoadCatalog(root, "macos"); err == nil {
				c = loaded
			}
		}
	}
	if len(c.Packs) == 0 {
		c = OpenEmbedded("macos")
	}
	c.Packs = mergePacks(c.Packs, builtInTracking())
	c.Packs = mergePacks(c.Packs, Discover(platform.Home()))
	return c
}

func mergePacks(dst, src []core.AppPack) []core.AppPack {
	seen := map[string]struct{}{}
	for _, p := range dst {
		seen[strings.ToLower(p.ID)] = struct{}{}
	}
	for _, p := range src {
		if _, ok := seen[strings.ToLower(p.ID)]; ok {
			continue
		}
		dst = append(dst, p)
	}
	return dst
}
