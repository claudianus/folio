package core

import "strings"

var defaultLimits = []string{
	"remote account copies stay where they are",
	"flash storage overwrite is not a guarantee; key retirement is the primitive",
	"whatever was already on screen is out of scope",
}

func BuildPlan(policy Policy, packs []AppPack, depth PlanDepth, reason string) Plan {
	if depth == DepthNone {
		return NonePlan(reason)
	}
	keep := policy.ParsedMachineMode() == MachineKeep && depth != DepthBurn
	if depth == DepthBurn && policy.ParsedMachineMode() != MachineBurn {
		return Plan{
			Depth:       DepthNone,
			Reason:      "purge refused: keep mode",
			KeepMachine: true,
			Conflicts:   []string{"purge is optional and blocked by default policy"},
			Limits:      append([]string{}, defaultLimits...),
		}
	}

	enabled := filterPacksEx(packs, policy.Targets)
	actions := globalActions(depth)
	for _, pack := range enabled {
		actions = append(actions, packActions(pack, depth, policy)...)
	}
	if len(policy.Targets.ExtraPaths) > 0 && depth >= DepthPanic {
		actions = append(actions, PlannedAction{
			Verb:  VerbProfileRetire,
			Pack:  "extra",
			Role:  RoleSensitive,
			Paths: append([]string{}, policy.Targets.ExtraPaths...),
			Note:  "extra",
		})
	}
	plan := Plan{
		Depth:       depth,
		Reason:      reason,
		KeepMachine: keep,
		Actions:     actions,
		Limits:      append([]string{}, defaultLimits...),
	}
	plan.Conflicts = AnalyzeConflicts(policy, plan, enabled)
	return plan
}

func filterPacks(packs []AppPack, ids []string) []AppPack {
	return filterPacksEx(packs, Targets{Packs: ids})
}

func filterPacksEx(packs []AppPack, t Targets) []AppPack {
	ex := map[string]struct{}{"folio": {}, "folioapp": {}}
	for _, id := range t.Exclude {
		ex[strings.ToLower(id)] = struct{}{}
	}
	if t.Discover {
		var out []AppPack
		for _, p := range packs {
			if _, skip := ex[strings.ToLower(p.ID)]; skip {
				continue
			}
			out = append(out, p)
		}
		return out
	}
	want := map[string]struct{}{}
	for _, id := range t.Packs {
		want[strings.ToLower(id)] = struct{}{}
	}
	var out []AppPack
	for _, p := range packs {
		if _, skip := ex[strings.ToLower(p.ID)]; skip {
			continue
		}
		if _, ok := want[strings.ToLower(p.ID)]; ok {
			out = append(out, p)
		}
	}
	return out
}

func globalActions(depth PlanDepth) []PlannedAction {
	var a []PlannedAction
	if depth >= DepthSoftLock {
		a = append(a,
			PlannedAction{Verb: VerbLockScreen, Note: "session"},
			PlannedAction{Verb: VerbDekEvict, Note: "memory"},
			PlannedAction{Verb: VerbPreserveDecoy, Note: "keep-daily"},
		)
	}
	if depth >= DepthHotSeize {
		a = append(a,
			PlannedAction{Verb: VerbQuitApps, Note: "release-locks"},
			PlannedAction{Verb: VerbVaultLock, Pack: "vault"},
			PlannedAction{Verb: VerbArmAuthFail, Note: "arm"},
		)
	}
	if depth >= DepthDeadman {
		a = append(a,
			PlannedAction{Verb: VerbKeyKill, Pack: "vault", Note: "retire-key"},
			PlannedAction{Verb: VerbRefuseUnlock, Note: "refuse"},
		)
	}
	return a
}

func packActions(pack AppPack, depth PlanDepth, policy Policy) []PlannedAction {
	key := depthKey(depth)
	names, defined := pack.Actions[key]
	if !defined {
		names = inherited(depth)
	}
	var out []PlannedAction
	for _, name := range names {
		verb, ok := ParseVerb(name)
		if !ok {
			continue
		}
		role := verbRole(verb, policy, pack)
		var paths []string
		seen := map[string]struct{}{}
		for _, class := range classesFor(verb) {
			for _, p := range pack.PathsFor(class) {
				if _, ok := seen[strings.ToLower(p)]; ok {
					continue
				}
				seen[strings.ToLower(p)] = struct{}{}
				paths = append(paths, p)
			}
		}
		out = append(out, PlannedAction{Verb: verb, Pack: pack.ID, Role: role, Paths: paths, Note: pack.Title})
	}
	return out
}

func inherited(depth PlanDepth) []string {
	switch depth {
	case DepthSoftLock:
		return []string{"session_kill"}
	case DepthHotSeize:
		return []string{"session_kill", "workspace_unmount"}
	case DepthPanic:
		return []string{"session_kill", "profile_retire", "residue_sweep", "cloud_unlink_self"}
	case DepthDeadman, DepthBurn:
		return []string{"session_kill", "profile_retire", "residue_sweep", "key_kill"}
	default:
		return nil
	}
}

func verbRole(verb Verb, policy Policy, pack AppPack) ProfileRole {
	if verb == VerbPreserveDecoy {
		return RoleDecoy
	}
	if policy.Decoy.PreserveDefaultBrowserProfile &&
		strings.EqualFold(pack.Category, "browser") &&
		(verb == VerbProfileRetire || verb == VerbSessionKill || verb == VerbResidueSweep) {
		return RoleSensitive
	}
	return RoleSensitive
}

func classesFor(verb Verb) []string {
	switch verb {
	case VerbSessionKill:
		return []string{"session"}
	case VerbProfileRetire:
		return []string{"session", "corpus"}
	case VerbResidueSweep:
		return []string{"residue"}
	case VerbKeyKill:
		return []string{"keys"}
	case VerbWorkspaceUnmount:
		return []string{"corpus"}
	case VerbCloudUnlinkSelf:
		return []string{"cloud"}
	case VerbPreserveDecoy:
		return []string{"preserve"}
	default:
		return nil
	}
}

func AnalyzeConflicts(policy Policy, plan Plan, packs []AppPack) []string {
	var c []string
	if policy.ParsedMachineMode() == MachineKeep && plan.Depth == DepthBurn {
		c = append(c, "keep mode refuses purge")
	}
	if policy.Decoy.PreserveMachineUsable && plan.Depth == DepthBurn {
		c = append(c, "usable-machine decoy refuses host destruction")
	}
	byID := map[string]AppPack{}
	for _, p := range packs {
		byID[strings.ToLower(p.ID)] = p
	}
	ids := map[string]bool{}
	for _, p := range packs {
		ids[strings.ToLower(p.ID)] = true
	}
	if ids["chrome"] && ids["bitwarden"] && plan.Depth >= DepthPanic {
		c = append(c, "browser logins and the vault both rotate; pick one as the daily login store")
	}
	if ids["notes"] && plan.Depth >= DepthPanic {
		c = append(c, "notes: only local copies; hosted notes stay")
	}
	if ids["secrets"] && plan.Depth < DepthDeadman {
		c = append(c, "secrets pack waits for rotate; lock leaves ssh/aws keys")
	}
	if policy.RequireDiskEnc && plan.Depth >= DepthHotSeize {
		c = append(c, "disk encryption should be on or lock only protects this login")
	}
	for _, a := range plan.Actions {
		pack, ok := byID[strings.ToLower(a.Pack)]
		if !ok {
			continue
		}
		if (a.Verb == VerbProfileRetire || a.Verb == VerbSessionKill) &&
			a.Role == RoleDecoy &&
			policy.Decoy.PreserveDefaultBrowserProfile &&
			strings.EqualFold(pack.Category, "browser") {
			c = append(c, pack.ID+": daily browser profile is kept")
		}
	}
	return c
}
