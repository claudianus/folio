package engine

import (
	"os"

	"github.com/claudianus/folio/internal/core"
	"github.com/claudianus/folio/internal/platform"
)

type Check struct {
	Pack    string
	Path    string
	Want    string
	Ok      bool
	Present bool
}

func Verify(plan core.Plan, packs []core.AppPack, home, app string, dry bool) []Check {
	if dry || plan.Depth < core.DepthHotSeize {
		return nil
	}
	var out []Check
	byID := map[string]core.AppPack{}
	for _, p := range packs {
		byID[p.ID] = p
	}
	for _, a := range plan.Actions {
		pack, ok := byID[a.Pack]
		if !ok || len(pack.Verify.MustAbsent) == 0 {
			continue
		}
		if a.Verb != core.VerbSessionKill && a.Verb != core.VerbProfileRetire && a.Verb != core.VerbResidueSweep {
			continue
		}
		want := pack.Verify.MustAbsent
		if a.Verb == core.VerbResidueSweep && len(want) == 0 {
			want = pack.PathsFor("residue")
		}
		expanded := core.ExpandPackPaths(pack, pack.Verify.MustAbsent, a.Role, home, nil)
		allowed, _ := platform.Filter(expanded, home, app)
		for _, p := range allowed {
			_, err := os.Stat(p)
			present := err == nil
			out = append(out, Check{
				Pack:    pack.ID,
				Path:    p,
				Want:    "absent",
				Ok:      !present,
				Present: present,
			})
		}
	}
	return out
}
