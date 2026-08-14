package core

import "time"

func Evaluate(policy Policy, state AgentState, packs []AppPack, snap TriggerSnapshot) Decision {
	next := state.Clone()
	next.UpdatedUTC = snap.Now
	if snap.AuthFailCount > next.AuthFailCount {
		next.AuthFailCount = snap.AuthFailCount
	}

	if snap.Manual == ManualPresence {
		if policy.RequireSecondFactor && (snap.PeerNearby == nil || !*snap.PeerNearby) {
			next.LastDecision = "need-pair"
			return Decision{Plan: NonePlan("companion required"), Next: next}
		}
		next.LastPresenceUTC = snap.Now
		next.PeerLostSinceUTC = nil
		next.LastDecision = "ok"
		next.LastApplied = 0
		next.SensitiveUnlocked = true
		return Decision{Plan: NonePlan("check-in"), Next: next}
	}

	if snap.IdleFor != nil && *snap.IdleFor < 20*time.Second {
		next.LastPresenceUTC = snap.Now
		// Typing on a seized machine must not undo lock. Only a fresh companion
		// (or a lock weaker than hot) may reopen.
		if !next.SensitiveDead {
			peerOK := snap.PeerNearby != nil && *snap.PeerNearby
			weak := PlanDepth(next.LastApplied) < DepthHotSeize
			if policy.RequireSecondFactor && !peerOK {
				// keep locked
			} else if !weak && !peerOK {
				// keep seized
			} else {
				next.LastApplied = 0
				next.SensitiveUnlocked = true
			}
		}
	}

	updatePeer(&policy, &next, snap)
	updateAC(&next, snap)

	depth, reason := selectDepth(policy, next, snap)
	if depth == DepthNone {
		next.LastDecision = "none"
		return Decision{Plan: NonePlan(reason), Next: next}
	}
	if next.SensitiveDead && depth < DepthDeadman {
		next.LastDecision = "done"
		return Decision{Plan: NonePlan("already retired"), Next: next}
	}
	if snap.Manual == ManualNone && depth <= PlanDepth(next.LastApplied) {
		next.LastDecision = "held"
		return Decision{Plan: NonePlan("already applied"), Next: next}
	}

	plan := BuildPlan(policy, packs, depth, reason)
	applyState(&next, plan, snap)
	return Decision{Plan: plan, Next: next, Changed: true}
}

func updatePeer(policy *Policy, next *AgentState, snap TriggerSnapshot) {
	if !policy.HotSeize.OnPeerLost || snap.PeerNearby == nil {
		return
	}
	if !*snap.PeerNearby {
		if next.PeerLostSinceUTC == nil {
			t := snap.Now
			next.PeerLostSinceUTC = &t
		}
		return
	}
	next.PeerLostSinceUTC = nil
}

func updateAC(next *AgentState, snap TriggerSnapshot) {
	if snap.OnAcPower == nil {
		return
	}
	if !*snap.OnAcPower {
		if next.AcLostSinceUTC == nil {
			t := snap.Now
			next.AcLostSinceUTC = &t
		}
		return
	}
	next.AcLostSinceUTC = nil
}

func selectDepth(policy Policy, state AgentState, snap TriggerSnapshot) (PlanDepth, string) {
	switch snap.Manual {
	case ManualBurn:
		return DepthBurn, "manual purge"
	case ManualPanic:
		return DepthPanic, "manual tidy"
	case ManualLeak:
		return DepthDeadman, "credential rotate"
	case ManualLost:
		return DepthPanic, "manual missing"
	case ManualHotSeize:
		return DepthHotSeize, "manual lock"
	case ManualDecoy:
		return DepthDeadman, "guest profile"
	}
	if snap.WatchedEpoch > state.Epoch {
		return DepthDeadman, "generation ahead"
	}
	if snap.AuthFailCount >= policy.AuthFailThreshold && policy.AuthFailThreshold > 0 {
		return DepthDeadman, "auth budget"
	}
	if snap.AgentKillAttempt {
		return DepthHotSeize, "helper stop"
	}
	if policy.HotSeize.OnUnknownUSB && snap.UnknownUSB {
		return DepthHotSeize, "unknown accessory"
	}
	if policy.HotSeize.OnPeerLost && state.PeerLostSinceUTC != nil &&
		snap.Now.Sub(*state.PeerLostSinceUTC) >= policy.HotSeize.PeerGraceSpan() {
		return DepthHotSeize, "companion away"
	}
	if policy.HotSeize.OnDockUnplug && state.AcLostSinceUTC != nil &&
		snap.Now.Sub(*state.AcLostSinceUTC) >= 2*time.Second {
		return DepthHotSeize, "power removed"
	}
	if policy.HotSeize.OnLidClose && snap.LidClosed != nil && *snap.LidClosed {
		return DepthHotSeize, "lid"
	}
	if snap.ScreenLocked {
		return DepthSoftLock, "screen"
	}
	if snap.IdleFor != nil {
		if *snap.IdleFor >= policy.DeadmanLeaseSpan() {
			return DepthDeadman, "input quiet"
		}
		if *snap.IdleFor >= policy.PresenceLeaseSpan() {
			return DepthSoftLock, "input idle"
		}
		return DepthNone, "idle"
	}
	if !state.LastPresenceUTC.IsZero() && snap.Now.Sub(state.LastPresenceUTC) >= policy.DeadmanLeaseSpan() {
		return DepthDeadman, "quiet too long"
	}
	if !state.LastPresenceUTC.IsZero() && snap.Now.Sub(state.LastPresenceUTC) >= policy.PresenceLeaseSpan() {
		return DepthSoftLock, "idle"
	}
	return DepthNone, "idle"
}

func applyState(next *AgentState, plan Plan, snap TriggerSnapshot) {
	next.LastDecision = plan.Depth.String()
	if plan.Depth > PlanDepth(next.LastApplied) {
		next.LastApplied = int(plan.Depth)
		next.LastAppliedUTC = snap.Now
	}
	if plan.Depth >= DepthSoftLock {
		next.SensitiveUnlocked = false
	}
	if plan.Depth >= DepthDeadman {
		next.SensitiveDead = true
		if snap.Manual == ManualLeak {
			if next.Epoch < snap.WatchedEpoch {
				next.Epoch = snap.WatchedEpoch
			}
			next.Epoch++
		} else if snap.WatchedEpoch > next.Epoch {
			next.Epoch = snap.WatchedEpoch
		}
	}
}
