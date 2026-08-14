package core

import "testing"

func samplePolicy() Policy {
	p := DefaultPolicy()
	p.Targets.Packs = []string{"chrome"}
	return p
}

func samplePacks() []AppPack {
	return []AppPack{{
		ID:       "chrome",
		Category: "browser",
		Title:    "Chrome",
		Actions: map[string][]string{
			"lock":   {"session_kill"},
			"tidy":   {"session_kill", "profile_retire"},
			"rotate": {"session_kill", "profile_retire"},
		},
		Paths: map[string][]string{
			"session": {"{profile}/Cookies"},
			"corpus":  {"{profile}/History"},
		},
	}}
}

func TestHotSeizeLocksWithoutKeyKill(t *testing.T) {
	plan := BuildPlan(samplePolicy(), samplePacks(), DepthHotSeize, "test")
	if !hasVerb(plan, VerbLockScreen, "") {
		t.Fatal("expected lock")
	}
	if !hasVerb(plan, VerbQuitApps, "") {
		t.Fatal("expected quit")
	}
	if !hasVerb(plan, VerbSessionKill, "chrome") {
		t.Fatal("expected session")
	}
	if hasVerb(plan, VerbKeyKill, "chrome") {
		t.Fatal("did not expect chrome key rotate")
	}
	if !plan.KeepMachine {
		t.Fatal("keep machine")
	}
}

func TestDeadmanKillsVaultKey(t *testing.T) {
	plan := BuildPlan(samplePolicy(), samplePacks(), DepthDeadman, "idle")
	if !hasVerb(plan, VerbKeyKill, "vault") {
		t.Fatal("expected vault key")
	}
}

func TestBurnRefusedInKeepMode(t *testing.T) {
	plan := BuildPlan(samplePolicy(), samplePacks(), DepthBurn, "no")
	if plan.Depth != DepthNone {
		t.Fatalf("depth %s", plan.Depth)
	}
	if len(plan.Conflicts) == 0 {
		t.Fatal("expected conflict")
	}
}

func TestDiscoverIncludesUnlisted(t *testing.T) {
	p := DefaultPolicy()
	p.Targets.Discover = true
	p.Targets.Packs = []string{"chrome"}
	extra := AppPack{ID: "auto-support-foo", Category: "other", Title: "foo"}
	plan := BuildPlan(p, append(samplePacks(), extra), DepthHotSeize, "t")
	if !hasVerb(plan, VerbSessionKill, "auto-support-foo") && !hasPack(plan, "auto-support-foo") {
		t.Fatal("discover should include auto pack")
	}
}

func hasPack(plan Plan, id string) bool {
	for _, a := range plan.Actions {
		if a.Pack == id {
			return true
		}
	}
	return false
}

func TestExtraPathsJoinPanic(t *testing.T) {
	p := samplePolicy()
	p.Targets.ExtraPaths = []string{"~/secret/notes"}
	plan := BuildPlan(p, samplePacks(), DepthPanic, "x")
	found := false
	for _, a := range plan.Actions {
		if a.Pack == "extra" {
			found = true
		}
	}
	if !found {
		t.Fatal("extra missing")
	}
}

func hasVerb(plan Plan, v Verb, pack string) bool {
	for _, a := range plan.Actions {
		if a.Verb == v && (pack == "" || a.Pack == pack) {
			return true
		}
	}
	return false
}
