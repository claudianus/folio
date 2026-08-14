package remote

import (
	"testing"
	"time"
)

func TestSignRoundTrip(t *testing.T) {
	sec := "aabbccddeeff00112233445566778899aabbccddeeff00112233445566778899"
	c := Issue(sec, "lock")
	if err := Verify(sec, c, time.Now(), time.Hour); err != nil {
		t.Fatal(err)
	}
	c.MAC = "00"
	if err := Verify(sec, c, time.Now(), time.Hour); err == nil {
		t.Fatal("bad mac accepted")
	}
}

func TestRejectsUnknownOp(t *testing.T) {
	sec := "x"
	c := Issue(sec, "wipe")
	if err := Verify(sec, c, time.Now(), time.Hour); err == nil {
		t.Fatal("bad op")
	}
}

func TestRejectsExpired(t *testing.T) {
	sec := "x"
	c := Issue(sec, "lock")
	c.TS = time.Now().Add(-48 * time.Hour).Unix()
	c.MAC = Sign(sec, c.Op, c.Nonce, c.TS)
	if err := Verify(sec, c, time.Now(), 24*time.Hour); err == nil {
		t.Fatal("expired")
	}
}

func TestInboxWriteRead(t *testing.T) {
	dir := t.TempDir()
	c := Issue("secret", "rotate")
	p, err := Write(dir, c)
	if err != nil {
		t.Fatal(err)
	}
	got, err := Read(p)
	if err != nil || got.Op != "rotate" || got.MAC != c.MAC {
		t.Fatalf("%+v %v", got, err)
	}
}
