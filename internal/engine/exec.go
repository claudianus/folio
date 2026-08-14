package engine

import (
	"fmt"
	"strconv"

	"github.com/claudianus/folio/internal/core"
	"github.com/claudianus/folio/internal/platform"
)

type Report struct {
	Plan   core.Plan
	DryRun bool
	Lines  []string
	Erases []EraseResult
	Checks []Check
}

func Execute(host platform.Host, policy core.Policy, plan core.Plan, packs []core.AppPack, dry bool) Report {
	r := Report{Plan: plan, DryRun: dry}
	home := platform.Home()
	app := platform.AppHome()
	if plan.Depth < core.DepthDeadman {
		_ = EnsureVault()
	}

	for _, a := range plan.Actions {
		switch a.Verb {
		case core.VerbLockScreen:
			r.Lines = append(r.Lines, line(dry, "lock"))
			if !dry {
				host.LockScreen()
			}
		case core.VerbQuitApps:
			quit := quitTargets(packs, policy)
			r.Lines = append(r.Lines, line(dry, "quit")+" n="+strconv.Itoa(len(quit.ids)+len(quit.names)))
			if !dry {
				for _, s := range host.QuitApps(quit.ids, quit.names) {
					r.Lines = append(r.Lines, "  quit "+s)
				}
			}
		case core.VerbDekEvict:
			r.Lines = append(r.Lines, "evict")
			if !dry {
				EvictNote()
			}
		case core.VerbVaultLock:
			r.Lines = append(r.Lines, "vault")
			if !dry {
				LockVault()
			}
		case core.VerbKeyKill:
			r.Lines = append(r.Lines, "key")
			r.Erases = append(r.Erases, KillVault(dry))
		case core.VerbRefuseUnlock, core.VerbPreserveDecoy, core.VerbArmAuthFail:
			r.Lines = append(r.Lines, a.Verb.String())
		case core.VerbSessionKill, core.VerbProfileRetire, core.VerbResidueSweep, core.VerbWorkspaceUnmount, core.VerbCloudUnlinkSelf:
			applyPaths(policy, packs, a, home, app, dry, &r)
		}
	}
	r.Checks = Verify(plan, packs, home, app, dry)
	if !dry && plan.Depth >= core.DepthPanic {
		PurgeLocalSnapshots()
	}
	if !dry && plan.Depth >= core.DepthDeadman {
		SelfClean(plan.Depth)
		platform.LockLoginKeychain()
	}
	if !dry && plan.Depth >= core.DepthHotSeize {
		Notify("Storage maintenance finished")
	}
	return r
}

type quitSet struct{ ids, names []string }

func quitTargets(packs []core.AppPack, policy core.Policy) quitSet {
	enabled := map[string]struct{}{}
	for _, id := range policy.Targets.Packs {
		enabled[id] = struct{}{}
	}
	var q quitSet
	seen := map[string]struct{}{}
	add := func(list *[]string, v string) {
		if v == "" {
			return
		}
		if _, ok := seen[v]; ok {
			return
		}
		seen[v] = struct{}{}
		*list = append(*list, v)
	}
	for _, p := range packs {
		if _, ok := enabled[p.ID]; !ok && len(enabled) > 0 {
			// still allow if pack was resolved already
		}
		if p.Identity.QuitOnLock != nil && !*p.Identity.QuitOnLock {
			continue
		}
		for _, id := range p.Identity.BundleIDs {
			add(&q.ids, id)
		}
		for _, n := range p.Identity.ProcessNames {
			add(&q.names, n)
		}
	}
	return q
}



func applyPaths(policy core.Policy, packs []core.AppPack, a core.PlannedAction, home, app string, dry bool, r *Report) {
	var expanded []string
	var pack *core.AppPack
	for i := range packs {
		if packs[i].ID == a.Pack {
			pack = &packs[i]
			break
		}
	}
	if pack == nil {
		for _, p := range a.Paths {
			expanded = append(expanded, core.ExpandHome(p, home))
		}
	} else {
		expanded = core.ExpandPackPaths(*pack, a.Paths, a.Role, home, nil)
	}
	allowed, skipped := platform.Filter(expanded, home, app)
	r.Lines = append(r.Lines, fmt.Sprintf("%s %s n=%d skip=%d", a.Verb.String(), a.Pack, len(allowed), len(skipped)))
	for _, p := range allowed {
		if a.Verb == core.VerbWorkspaceUnmount && dry {
			r.Lines = append(r.Lines, "  preview "+p)
			continue
		}
		r.Erases = append(r.Erases, Erase(p, dry))
	}
	_ = policy
}

func line(dry bool, s string) string {
	if dry {
		return s + " (preview)"
	}
	return s
}
