package core

import "testing"

func TestSecretsPackSkipsLock(t *testing.T) {
	pack := AppPack{
		ID:      "secrets",
		Actions: map[string][]string{"lock": {}, "rotate": {"key_kill"}},
	}
	p := DefaultPolicy()
	p.Targets.Packs = []string{"secrets"}
	lock := BuildPlan(p, []AppPack{pack}, DepthHotSeize, "t")
	for _, a := range lock.Actions {
		if a.Pack == "secrets" && a.Verb == VerbSessionKill {
			t.Fatal("secrets should stay on lock")
		}
	}
	rot := BuildPlan(p, []AppPack{pack}, DepthDeadman, "t")
	found := false
	for _, a := range rot.Actions {
		if a.Pack == "secrets" && a.Verb == VerbKeyKill {
			found = true
		}
	}
	if !found {
		t.Fatal("secrets should rotate")
	}
}

func TestSuggestPack(t *testing.T) {
	if SuggestPack("/Users/x/Library/Application Support/Slack") != "slack" {
		t.Fatal("slack")
	}
}
