package engine

import (
	"os"
	"path/filepath"

	"github.com/claudianus/folio/internal/core"
	"gopkg.in/yaml.v3"
)

func ExportPolicy(path string) error {
	p := LoadPolicy()
	raw, err := yaml.Marshal(p)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil && filepath.Dir(path) != "." {
		return err
	}
	return os.WriteFile(path, raw, 0o600)
}

func ImportPolicy(path string) error {
	raw, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	var p core.Policy
	if err := yaml.Unmarshal(raw, &p); err != nil {
		return err
	}
	if p.Schema == 0 {
		p.Schema = 1
	}
	return SavePolicy(p)
}
