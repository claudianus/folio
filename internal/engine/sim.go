package engine

import (
	"time"

	"github.com/claudianus/folio/internal/core"
	"github.com/claudianus/folio/internal/packs"
	"github.com/claudianus/folio/internal/platform"
)

func Simulate(name string) (core.Plan, core.Decision) {
	p := LoadPolicy()
	cat := packs.Load(platform.New())
	st := core.NewState()
	now := time.Now().UTC()
	far := false
	near := true
	snap := core.TriggerSnapshot{Now: now, WatchedEpoch: st.Epoch, PeerNearby: &near}
	switch name {
	case "idle":
		idle := p.PresenceLeaseSpan() + time.Minute
		snap.IdleFor = &idle
		snap.PeerNearby = &near
	case "away":
		snap.PeerNearby = &far
		lost := now.Add(-p.HotSeize.PeerGraceSpan() - time.Second)
		st.PeerLostSinceUTC = &lost
	case "missing", "lost":
		snap.Manual = core.ManualLost
	case "rotate", "leak":
		snap.Manual = core.ManualLeak
	case "lock":
		snap.Manual = core.ManualHotSeize
	case "guest":
		snap.Manual = core.ManualDecoy
	case "auth":
		snap.AuthFailCount = p.AuthFailThreshold
	default:
		snap.Manual = core.ManualHotSeize
	}
	d := core.Evaluate(p, st, cat.Resolve(p.Targets.Packs), snap)
	if d.Plan.Depth == core.DepthNone && name != "here" {
		d.Plan = core.BuildPlan(p, cat.Resolve(p.Targets.Packs), core.ParseDepth(name), "sim")
	}
	return d.Plan, d
}
