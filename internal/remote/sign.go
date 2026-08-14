package remote

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strconv"
	"strings"
	"time"
)

const MaxAge = 24 * time.Hour

type Command struct {
	Op    string `yaml:"op" json:"op"`
	TS    int64  `yaml:"ts" json:"ts"`
	Nonce string `yaml:"nonce" json:"nonce"`
	MAC   string `yaml:"mac" json:"mac"`
}

func NewSecret() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

func NewNonce() string {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func Sign(secret, op, nonce string, ts int64) string {
	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = mac.Write([]byte(op))
	_, _ = mac.Write([]byte("|"))
	_, _ = mac.Write([]byte(strconv.FormatInt(ts, 10)))
	_, _ = mac.Write([]byte("|"))
	_, _ = mac.Write([]byte(nonce))
	return hex.EncodeToString(mac.Sum(nil))
}

func Issue(secret, op string) Command {
	ts := time.Now().Unix()
	n := NewNonce()
	return Command{Op: op, TS: ts, Nonce: n, MAC: Sign(secret, op, n, ts)}
}

func Verify(secret string, c Command, now time.Time, maxAge time.Duration) error {
	switch c.Op {
	case "lock", "rotate", "here", "away":
	default:
		return fmt.Errorf("op")
	}
	if c.Nonce == "" || c.TS == 0 {
		return fmt.Errorf("fields")
	}
	if maxAge <= 0 {
		maxAge = MaxAge
	}
	if now.Unix()-c.TS > int64(maxAge.Seconds()) || c.TS-now.Unix() > 120 {
		return fmt.Errorf("expired")
	}
	want := Sign(secret, c.Op, c.Nonce, c.TS)
	if !hmac.Equal([]byte(strings.ToLower(c.MAC)), []byte(strings.ToLower(want))) {
		return fmt.Errorf("mac")
	}
	return nil
}
