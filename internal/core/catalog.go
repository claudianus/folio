package core

import (
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

type Catalog struct {
	Root  string
	Packs []AppPack
}

func LoadCatalog(root, platform string) (Catalog, error) {
	c := Catalog{Root: root}
	if root == "" {
		return c, nil
	}
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		if !strings.HasSuffix(strings.ToLower(d.Name()), ".yaml") && !strings.HasSuffix(strings.ToLower(d.Name()), ".yml") {
			return nil
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		var pack AppPack
		if err := yaml.Unmarshal(raw, &pack); err != nil || pack.ID == "" {
			return nil
		}
		if pack.Platform != "" && !strings.EqualFold(pack.Platform, platform) && !strings.EqualFold(pack.Platform, "any") {
			return nil
		}
		c.Packs = append(c.Packs, pack)
		return nil
	})
	return c, err
}

func LoadCatalogBytes(files map[string][]byte, platform string) Catalog {
	c := Catalog{Root: "embedded"}
	for _, raw := range files {
		var pack AppPack
		if err := yaml.Unmarshal(raw, &pack); err != nil || pack.ID == "" {
			continue
		}
		if pack.Platform != "" && !strings.EqualFold(pack.Platform, platform) && !strings.EqualFold(pack.Platform, "any") {
			continue
		}
		c.Packs = append(c.Packs, pack)
	}
	return c
}

func (c Catalog) Resolve(ids []string) []AppPack {
	byID := map[string]AppPack{}
	for _, p := range c.Packs {
		byID[strings.ToLower(p.ID)] = p
	}
	var out []AppPack
	for _, id := range ids {
		if p, ok := byID[strings.ToLower(id)]; ok {
			out = append(out, p)
		}
	}
	return out
}

func (c Catalog) Find(id string) *AppPack {
	for i := range c.Packs {
		if strings.EqualFold(c.Packs[i].ID, id) {
			return &c.Packs[i]
		}
	}
	return nil
}
