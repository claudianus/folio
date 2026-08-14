package engine

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"io"
	"os"
	"path/filepath"

	"github.com/claudianus/folio/internal/platform"
)

func wrapPath() string { return filepath.Join(platform.AppHome(), "keys", "material.wrap") }

func WrapKey(dek []byte, pairSecret string) error {
	sum := sha256.Sum256([]byte(pairSecret))
	block, err := aes.NewCipher(sum[:])
	if err != nil {
		return err
	}
	a, err := cipher.NewGCM(block)
	if err != nil {
		return err
	}
	nonce := make([]byte, a.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return err
	}
	blob := append(nonce, a.Seal(nil, nonce, dek, []byte("folio-wrap"))...)
	if err := os.MkdirAll(filepath.Dir(wrapPath()), 0o700); err != nil {
		return err
	}
	return os.WriteFile(wrapPath(), blob, 0o600)
}

func UnwrapKey(pairSecret string) ([]byte, error) {
	blob, err := os.ReadFile(wrapPath())
	if err != nil {
		return nil, err
	}
	sum := sha256.Sum256([]byte(pairSecret))
	block, err := aes.NewCipher(sum[:])
	if err != nil {
		return nil, err
	}
	a, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	if len(blob) < a.NonceSize() {
		return nil, os.ErrInvalid
	}
	nonce, ct := blob[:a.NonceSize()], blob[a.NonceSize():]
	return a.Open(nil, nonce, ct, []byte("folio-wrap"))
}

func HasWrap() bool {
	_, err := os.Stat(wrapPath())
	return err == nil
}
