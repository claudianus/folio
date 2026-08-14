package engine

import (
	"context"
	"time"

	"github.com/claudianus/folio/internal/core"
	"github.com/claudianus/folio/internal/packs"
	"github.com/claudianus/folio/internal/platform"
)

func Tick(host platform.Host, policy core.Policy, cat core.Catalog, state *core.AgentState, manual core.ManualTrigger, dry bool) *Report {
	resolved := cat.Resolve(policy.Targets.Packs)
	facts := host.Collect(policy.USBAllowlist, policy.PeerStatusFile)
	fails := host.AuthFailures()
	if state.AuthFailCount > fails {
		fails = state.AuthFailCount
	}
	snap := core.TriggerSnapshot{
		Now:              time.Now().UTC(),
		WatchedEpoch:     HighestEpoch(policy, state.Epoch),
		AuthFailCount:    fails,
		PeerNearby:       facts.PeerNearby,
		OnAcPower:        facts.OnAcPower,
		LidClosed:        facts.LidClosed,
		UnknownUSB:       facts.UnknownUSB,
		AgentKillAttempt: manual == core.ManualNone && HeartbeatStale(12*time.Second),
		ScreenLocked:     facts.ScreenLocked,
		IdleFor:          facts.IdleFor,
		Manual:           manual,
		DiskEnc:          facts.DiskEnc,
	}
	d := core.Evaluate(policy, *state, resolved, snap)
	*state = d.Next
	_ = SaveState(*state)
	if !d.Changed {
		return nil
	}
	Journal(d.Plan.Depth.String(), d.Plan.Reason)
	rep := Execute(host, policy, d.Plan, resolved, dry)
	return &rep
}

func RunLoop(ctx context.Context, host platform.Host, dry bool) error {
	cat := packs.Load(host)
	state := LoadState()
	if HeartbeatStale(12 * time.Second) {
		Tick(host, LoadPolicy(), cat, &state, core.ManualHotSeize, dry)
	}
	for {
		TouchHeartbeat()
		DrainInbox(host, dry)
		policy := LoadPolicy()
		Tick(host, policy, cat, &state, core.ManualNone, dry)
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(2 * time.Second):
		}
	}
}

func RunGuard(ctx context.Context, host platform.Host, dry bool) error {
	cat := packs.Load(host)
	state := LoadState()
	for {
		if HeartbeatStale(8 * time.Second) {
			Tick(host, LoadPolicy(), cat, &state, core.ManualHotSeize, dry)
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(2 * time.Second):
		}
	}
}
