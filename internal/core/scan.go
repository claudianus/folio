package core

import (
	"os"
	"path/filepath"
	"strings"
)

type ScanHit struct {
	Dir     string
	Matched string
}

func ScanSupport(home string, packs []AppPack) (matched, unknown []ScanHit) {
	roots := []string{
		filepath.Join(home, "Library", "Application Support"),
		filepath.Join(home, "Library", "Containers"),
		filepath.Join(home, "Library", "Group Containers"),
		os.Getenv("LOCALAPPDATA"),
		os.Getenv("APPDATA"),
	}
	known := map[string]string{}
	for _, p := range packs {
		for _, r := range p.Identity.ProfileRoots {
			exp := strings.ToLower(ExpandHome(r, home))
			known[exp] = p.ID
			known[strings.ToLower(filepath.Dir(exp))] = p.ID
		}
	}
	seen := map[string]struct{}{}
	for _, root := range roots {
		ents, err := os.ReadDir(root)
		if err != nil {
			continue
		}
		for _, e := range ents {
			if !e.IsDir() {
				continue
			}
			dir := filepath.Join(root, e.Name())
			low := strings.ToLower(dir)
			if _, ok := seen[low]; ok {
				continue
			}
			seen[low] = struct{}{}
			if id, ok := known[low]; ok {
				matched = append(matched, ScanHit{Dir: dir, Matched: id})
				continue
			}
			hit := ""
			for k, id := range known {
				if strings.HasPrefix(low, k+string(os.PathSeparator)) || strings.HasPrefix(k, low+string(os.PathSeparator)) {
					hit = id
					break
				}
			}
			if hit != "" {
				matched = append(matched, ScanHit{Dir: dir, Matched: hit})
				continue
			}
			unknown = append(unknown, ScanHit{Dir: dir})
		}
	}
	return matched, unknown
}

func SuggestPack(dir string) string {
	n := strings.ToLower(filepath.Base(dir))
	switch {
	case strings.Contains(n, "chrome"):
		return "chrome"
	case strings.Contains(n, "slack"):
		return "slack"
	case strings.Contains(n, "discord"):
		return "discord"
	case strings.Contains(n, "code"):
		return "vscode"
	case strings.Contains(n, "zoom"):
		return "zoom"
	case strings.Contains(n, "notion"):
		return "notion"
	case strings.Contains(n, "whatsapp"):
		return "whatsapp"
	default:
		return ""
	}
}
