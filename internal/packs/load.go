package packs

import (
	"os"

	"github.com/claudianus/folio/internal/core"
	"github.com/claudianus/folio/internal/platform"
)

// Load prefers an on-disk override (dev), then the cloaked embed inside the binary.
func Load(host platform.Host) core.Catalog {
	osID := host.OSID()
	if osID == "stub" {
		osID = "macos"
	}
	if root := platform.PlatformPackRoot(osID); root != "" {
		if st, err := os.Stat(root); err == nil && st.IsDir() {
			if c, err := core.LoadCatalog(root, "macos"); err == nil && len(c.Packs) > 0 {
				return c
			}
		}
	}
	return OpenEmbedded("macos")
}
