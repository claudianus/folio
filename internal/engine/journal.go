package engine

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/claudianus/folio/internal/platform"
)

func journalPath() string {
	return filepath.Join(platform.AppHome(), "runtime", "activity.log")
}

func Journal(event, detail string) {
	dir := filepath.Dir(journalPath())
	_ = os.MkdirAll(dir, 0o700)
	sum := sha256.Sum256([]byte(detail))
	line := fmt.Sprintf("%s %s %s\n", time.Now().UTC().Format(time.RFC3339), event, hex.EncodeToString(sum[:6]))
	f, err := os.OpenFile(journalPath(), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return
	}
	_, _ = f.WriteString(line)
	_ = f.Close()
}

func ReadJournal() (string, error) {
	raw, err := os.ReadFile(journalPath())
	if err != nil {
		return "", err
	}
	return string(raw), nil
}
