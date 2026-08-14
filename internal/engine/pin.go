package engine

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"os"
	"path/filepath"

	"github.com/claudianus/folio/internal/platform"
)

func pinDir() string { return filepath.Join(platform.AppHome(), "keys") }

func SetPins(realPIN, decoyPIN string) error {
	if err := os.MkdirAll(pinDir(), 0o700); err != nil {
		return err
	}
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(pinDir(), "pin.salt"), []byte(hex.EncodeToString(salt)), 0o600); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(pinDir(), "pin.real"), []byte(hashPIN(salt, realPIN)), 0o600); err != nil {
		return err
	}
	if decoyPIN != "" && decoyPIN != realPIN {
		if err := os.WriteFile(filepath.Join(pinDir(), "pin.decoy"), []byte(hashPIN(salt, decoyPIN)), 0o600); err != nil {
			return err
		}
	}
	return nil
}

func hashPIN(salt []byte, pin string) string {
	var sum [32]byte
	copy(sum[:], salt)
	msg := []byte(pin)
	for i := 0; i < 120000; i++ {
		h := sha256.New()
		_, _ = h.Write(sum[:])
		_, _ = h.Write(msg)
		_, _ = h.Write([]byte{byte(i), byte(i >> 8), byte(i >> 16)})
		copy(sum[:], h.Sum(nil))
	}
	return hex.EncodeToString(sum[:])
}

func loadSalt() ([]byte, error) {
	raw, err := os.ReadFile(filepath.Join(pinDir(), "pin.salt"))
	if err != nil {
		return nil, err
	}
	return hex.DecodeString(string(raw))
}

// CheckPIN returns "real", "guest", or "".
func CheckPIN(pin string) string {
	salt, err := loadSalt()
	if err != nil {
		return ""
	}
	sum := hashPIN(salt, pin)
	if b, err := os.ReadFile(filepath.Join(pinDir(), "pin.real")); err == nil && subtle.ConstantTimeCompare([]byte(string(b)), []byte(sum)) == 1 {
		return "real"
	}
	if b, err := os.ReadFile(filepath.Join(pinDir(), "pin.decoy")); err == nil && subtle.ConstantTimeCompare([]byte(string(b)), []byte(sum)) == 1 {
		return "guest"
	}
	return ""
}
