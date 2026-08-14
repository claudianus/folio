package remote

import (
	"os"
	"path/filepath"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

func Write(dir string, c Command) (string, error) {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	name := c.Op + "-" + c.Nonce + ".yaml"
	path := filepath.Join(dir, name)
	raw, err := yaml.Marshal(c)
	if err != nil {
		return "", err
	}
	return path, os.WriteFile(path, raw, 0o600)
}

func Read(path string) (Command, error) {
	var c Command
	raw, err := os.ReadFile(path)
	if err != nil {
		return c, err
	}
	err = yaml.Unmarshal(raw, &c)
	return c, err
}

func List(dir string) []string {
	ents, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	var out []string
	for _, e := range ents {
		if e.IsDir() {
			continue
		}
		n := strings.ToLower(e.Name())
		if strings.HasSuffix(n, ".yaml") || strings.HasSuffix(n, ".yml") {
			out = append(out, filepath.Join(dir, e.Name()))
		}
	}
	return out
}

func Consume(path string) {
	_ = os.Remove(path)
	_ = os.WriteFile(path+".done", []byte(time.Now().UTC().Format(time.RFC3339)), 0o600)
}
