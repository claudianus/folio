package engine

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/claudianus/folio/internal/core"
	"github.com/claudianus/folio/internal/platform"
	"gopkg.in/yaml.v3"
)

type Receipt struct {
	Schema     int             `yaml:"schema"`
	When       string          `yaml:"when"`
	Depth      string          `yaml:"depth"`
	Reason     string          `yaml:"reason"`
	Keep       bool            `yaml:"keep_machine"`
	DiskEnc    bool            `yaml:"disk_enc"`
	Targeted   int             `yaml:"targeted"`
	Removed    int             `yaml:"removed"`
	Leftover   int             `yaml:"leftover"`
	Skipped    int             `yaml:"absent_already"`
	Method     string          `yaml:"method"`
	Items      []ReceiptItem   `yaml:"items"`
	Limits     []string        `yaml:"limits"`
}

type ReceiptItem struct {
	Path    string `yaml:"path"`
	Ref     string `yaml:"ref"`
	Existed bool   `yaml:"existed"`
	Removed bool   `yaml:"removed"`
	Detail  string `yaml:"detail"`
	Method  string `yaml:"method"`
}

func BuildReceipt(plan core.Plan, report Report, diskEnc bool) Receipt {
	r := Receipt{
		Schema:  1,
		When:    time.Now().UTC().Format(time.RFC3339),
		Depth:   plan.Depth.String(),
		Reason:  plan.Reason,
		Keep:    plan.KeepMachine,
		DiskEnc: diskEnc,
		Limits:  append([]string{}, plan.Limits...),
	}
	r.Limits = append(r.Limits,
		"this receipt only covers this volume after the run",
		"unified log and hosts outside $HOME are out of scope",
		"apfs overwrite is not a purge; volume encryption + unlink + snapshots is the nist-aligned path",
	)
	for _, e := range report.Erases {
		item := ReceiptItem{
			Path:    e.Path,
			Ref:     pathRef(e.Path),
			Existed: e.Existed,
			Removed: e.Removed,
			Detail:  e.Detail,
			Method:  e.Method,
		}
		if e.Method != "" && r.Method == "" {
			r.Method = e.Method
		}
		r.Items = append(r.Items, item)
		if !e.Existed {
			r.Skipped++
			continue
		}
		r.Targeted++
		if e.Removed {
			r.Removed++
		} else {
			r.Leftover++
		}
	}
	return r
}

func (r Receipt) Save(path string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	raw, err := yaml.Marshal(r)
	if err != nil {
		return err
	}
	return os.WriteFile(path, raw, 0o600)
}

func ReceiptPath() string {
	return filepath.Join(platform.AppHome(), "runtime", "last-receipt.yaml")
}

func Reprove(path string) (ok int, leftover []string, err error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return 0, nil, err
	}
	var r Receipt
	if err := yaml.Unmarshal(raw, &r); err != nil {
		return 0, nil, err
	}
	for _, it := range r.Items {
		if !it.Existed || !it.Removed {
			continue
		}
		if _, e := os.Stat(it.Path); e == nil {
			leftover = append(leftover, it.Path)
			continue
		}
		ok++
	}
	return ok, leftover, nil
}

func pathRef(p string) string {
	s := sha256.Sum256([]byte(p))
	return hex.EncodeToString(s[:8])
}

func (r Receipt) Summary() string {
	return fmt.Sprintf("targeted=%d removed=%d leftover=%d already_absent=%d disk_enc=%v",
		r.Targeted, r.Removed, r.Leftover, r.Skipped, r.DiskEnc)
}
