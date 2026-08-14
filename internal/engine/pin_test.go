package engine

import "testing"

func TestPinsRealAndGuest(t *testing.T) {
	t.Setenv("FOLIO_HOME", t.TempDir())
	if err := SetPins("1111", "0000"); err != nil {
		t.Fatal(err)
	}
	if CheckPIN("1111") != "real" {
		t.Fatal("real")
	}
	if CheckPIN("0000") != "guest" {
		t.Fatal("guest")
	}
	if CheckPIN("9999") != "" {
		t.Fatal("unknown")
	}
}

func TestWrapRoundTrip(t *testing.T) {
	t.Setenv("FOLIO_HOME", t.TempDir())
	dek := []byte("0123456789abcdef0123456789abcdef")
	if err := WrapKey(dek, "pair-secret"); err != nil {
		t.Fatal(err)
	}
	got, err := UnwrapKey("pair-secret")
	if err != nil || string(got) != string(dek) {
		t.Fatalf("%q %v", got, err)
	}
	if _, err := UnwrapKey("wrong"); err == nil {
		t.Fatal("wrong secret")
	}
}

func TestSimulateGuest(t *testing.T) {
	t.Setenv("FOLIO_HOME", t.TempDir())
	plan, d := Simulate("guest")
	if d.Plan.Reason != "guest profile" && plan.Depth.String() != "rotate" {
		t.Fatalf("guest %s %s", plan.Depth, d.Plan.Reason)
	}
}