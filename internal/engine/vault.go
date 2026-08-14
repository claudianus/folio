package engine

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/claudianus/folio/internal/platform"
)

func vaultDir() string { return filepath.Join(platform.AppHome(), "objects") }

func loadKey() ([]byte, error) {
	if sec, err := LoadPairSecret(); err == nil && HasWrap() {
		if b, err := UnwrapKey(sec); err == nil {
			return b, nil
		}
	}
	if b, ok := platform.KeychainGet(); ok {
		return b, nil
	}
	if err := EnsureVault(); err != nil {
		return nil, err
	}
	return os.ReadFile(platform.KeyPath())
}

func aead(key []byte) (cipher.AEAD, error) {
	sum := sha256.Sum256(key)
	block, err := aes.NewCipher(sum[:])
	if err != nil {
		return nil, err
	}
	return cipher.NewGCM(block)
}

// Absorb encrypts a user-owned file into the local vault and erases the plaintext.
func Absorb(path string, dry bool) (string, error) {
	if dry {
		return "", nil
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	key, err := loadKey()
	if err != nil {
		return "", err
	}
	a, err := aead(key)
	if err != nil {
		return "", err
	}
	nonce := make([]byte, a.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", err
	}
	blob := append(nonce, a.Seal(nil, nonce, raw, []byte(filepath.Base(path)))...)
	sum := sha256.Sum256(blob)
	name := hex.EncodeToString(sum[:16])
	if err := os.MkdirAll(vaultDir(), 0o700); err != nil {
		return "", err
	}
	dest := filepath.Join(vaultDir(), name)
	if err := os.WriteFile(dest, blob, 0o600); err != nil {
		return "", err
	}
	meta := dest + ".name"
	_ = os.WriteFile(meta, []byte(path+"\n"+time.Now().UTC().Format(time.RFC3339)), 0o600)
	_ = Erase(path, false)
	return dest, nil
}

func OpenBlob(dest string) ([]byte, error) {
	key, err := loadKey()
	if err != nil {
		return nil, err
	}
	a, err := aead(key)
	if err != nil {
		return nil, err
	}
	blob, err := os.ReadFile(dest)
	if err != nil {
		return nil, err
	}
	if len(blob) < a.NonceSize() {
		return nil, errors.New("short")
	}
	nonce, ct := blob[:a.NonceSize()], blob[a.NonceSize():]
	name, _ := os.ReadFile(dest + ".name")
	ad := filepath.Base(dest)
	if len(name) > 0 {
		// AD was original basename stored in first line of meta? we used filepath.Base(path)
	}
	_ = ad
	// try basename from meta first line
	plain, err := a.Open(nil, nonce, ct, []byte(filepath.Base(firstLine(string(name)))))
	if err != nil {
		return a.Open(nil, nonce, ct, nil)
	}
	return plain, nil
}

func firstLine(s string) string {
	for i := 0; i < len(s); i++ {
		if s[i] == '\n' {
			return s[:i]
		}
	}
	return s
}
