package core

import (
	"testing"
	"time"
)

func ts(s string) time.Time {
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		panic(err)
	}
	return t
}

func TestPresenceLeaseSoftLocks(t *testing.T) {
	p := DefaultPolicy()
	p.PresenceLease = "00:05:00"
	p.DeadmanLease = "1.00:00:00"
	st := NewState()
	st.LastPresenceUTC = ts("2026-01-01T00:00:00Z")
	d := Evaluate(p, st, nil, TriggerSnapshot{Now: ts("2026-01-01T00:06:00Z")})
	if d.Plan.Depth != DepthSoftLock {
		t.Fatalf("got %s", d.Plan.Depth)
	}
	if d.Next.SensitiveUnlocked {
		t.Fatal("should lock sensitive")
	}
}

func TestDeadmanLease(t *testing.T) {
	p := DefaultPolicy()
	p.PresenceLease = "00:05:00"
	p.DeadmanLease = "01:00:00"
	st := NewState()
	st.LastPresenceUTC = ts("2026-01-01T00:00:00Z")
	d := Evaluate(p, st, nil, TriggerSnapshot{Now: ts("2026-01-01T01:01:00Z")})
	if d.Plan.Depth != DepthDeadman {
		t.Fatalf("got %s", d.Plan.Depth)
	}
	if !d.Next.SensitiveDead {
		t.Fatal("expected dead")
	}
}

func TestPeerLostAfterGrace(t *testing.T) {
	p := DefaultPolicy()
	p.HotSeize.PeerGrace = "00:00:05"
	st := NewState()
	st.LastPresenceUTC = ts("2026-01-01T12:00:00Z")
	far := false
	t0 := ts("2026-01-01T12:00:00Z")
	first := Evaluate(p, st, nil, TriggerSnapshot{Now: t0, PeerNearby: &far})
	second := Evaluate(p, first.Next, nil, TriggerSnapshot{Now: t0.Add(6 * time.Second), PeerNearby: &far})
	if second.Plan.Depth != DepthHotSeize {
		t.Fatalf("got %s", second.Plan.Depth)
	}
}

func TestAuthFailDeadman(t *testing.T) {
	p := DefaultPolicy()
	p.AuthFailThreshold = 5
	st := NewState()
	d := Evaluate(p, st, nil, TriggerSnapshot{Now: time.Now().UTC(), AuthFailCount: 5})
	if d.Plan.Depth != DepthDeadman {
		t.Fatalf("got %s", d.Plan.Depth)
	}
}

func TestLeakBumpsEpoch(t *testing.T) {
	p := DefaultPolicy()
	st := NewState()
	st.Epoch = 3
	d := Evaluate(p, st, nil, TriggerSnapshot{Now: time.Now().UTC(), Manual: ManualLeak, WatchedEpoch: 3})
	if d.Plan.Depth != DepthDeadman || d.Next.Epoch != 4 {
		t.Fatalf("depth=%s epoch=%d", d.Plan.Depth, d.Next.Epoch)
	}
}

func TestWatchEpochAhead(t *testing.T) {
	p := DefaultPolicy()
	st := NewState()
	st.Epoch = 1
	d := Evaluate(p, st, nil, TriggerSnapshot{Now: time.Now().UTC(), WatchedEpoch: 9})
	if d.Plan.Depth != DepthDeadman || d.Next.Epoch != 9 {
		t.Fatalf("depth=%s epoch=%d", d.Plan.Depth, d.Next.Epoch)
	}
}

func TestAlreadyDeadSkipsWeaker(t *testing.T) {
	p := DefaultPolicy()
	st := NewState()
	st.SensitiveDead = true
	d := Evaluate(p, st, nil, TriggerSnapshot{Now: time.Now().UTC(), Manual: ManualHotSeize})
	if d.Plan.Depth != DepthNone {
		t.Fatalf("got %s", d.Plan.Depth)
	}
}

func TestRecoverRequiresCompanion(t *testing.T) {
	p := DefaultPolicy()
	p.RequireSecondFactor = true
	st := NewState()
	far := false
	d := Evaluate(p, st, nil, TriggerSnapshot{Now: time.Now().UTC(), Manual: ManualPresence, PeerNearby: &far})
	if d.Plan.Reason != "companion required" {
		t.Fatalf("got %s", d.Plan.Reason)
	}
	near := true
	ok := Evaluate(p, st, nil, TriggerSnapshot{Now: time.Now().UTC(), Manual: ManualPresence, PeerNearby: &near})
	if ok.Plan.Reason != "check-in" {
		t.Fatalf("near should check in: %s", ok.Plan.Reason)
	}
}

func TestInputIdleUsesSensor(t *testing.T) {
	p := DefaultPolicy()
	p.PresenceLease = "00:01:00"
	p.DeadmanLease = "1.00:00:00"
	st := NewState()
	idle := 2 * time.Minute
	d := Evaluate(p, st, nil, TriggerSnapshot{Now: time.Now().UTC(), IdleFor: &idle})
	if d.Plan.Depth != DepthSoftLock {
		t.Fatalf("got %s", d.Plan.Depth)
	}
}

func TestActiveInputAutoRecovers(t *testing.T) {
	p := DefaultPolicy()
	p.RequireSecondFactor = false
	st := NewState()
	st.LastApplied = int(DepthSoftLock)
	st.SensitiveUnlocked = false
	idle := 2 * time.Second
	d := Evaluate(p, st, nil, TriggerSnapshot{Now: time.Now().UTC(), IdleFor: &idle})
	if d.Next.LastApplied != 0 || !d.Next.SensitiveUnlocked {
		t.Fatalf("expected auto recover %+v", d.Next)
	}
}

func TestTypingDoesNotUndoSeizeWithoutPeer(t *testing.T) {
	p := DefaultPolicy()
	p.RequireSecondFactor = false
	st := NewState()
	st.LastApplied = int(DepthHotSeize)
	st.SensitiveUnlocked = false
	idle := 2 * time.Second
	d := Evaluate(p, st, nil, TriggerSnapshot{Now: time.Now().UTC(), IdleFor: &idle})
	if d.Next.LastApplied != int(DepthHotSeize) || d.Next.SensitiveUnlocked {
		t.Fatalf("thief typing must not undo lock %+v", d.Next)
	}
}

func TestDoesNotRefireSameDepth(t *testing.T) {
	p := DefaultPolicy()
	p.PresenceLease = "00:01:00"
	p.DeadmanLease = "1.00:00:00"
	st := NewState()
	st.LastPresenceUTC = ts("2026-01-01T00:00:00Z")
	first := Evaluate(p, st, nil, TriggerSnapshot{Now: ts("2026-01-01T00:02:00Z")})
	if first.Plan.Depth != DepthSoftLock {
		t.Fatalf("first %s", first.Plan.Depth)
	}
	second := Evaluate(p, first.Next, nil, TriggerSnapshot{Now: ts("2026-01-01T00:03:00Z")})
	if second.Plan.Depth != DepthNone {
		t.Fatalf("second %s", second.Plan.Depth)
	}
}

func TestPresenceClearsPeerLoss(t *testing.T) {
	p := DefaultPolicy()
	p.RequireSecondFactor = false
	st := NewState()
	lost := time.Now().UTC()
	st.PeerLostSinceUTC = &lost
	d := Evaluate(p, st, nil, TriggerSnapshot{Now: time.Now().UTC(), Manual: ManualPresence})
	if d.Next.PeerLostSinceUTC != nil || d.Plan.Depth != DepthNone {
		t.Fatal("expected clear")
	}
}
