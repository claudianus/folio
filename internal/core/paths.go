package core

import (
	"os"
	"path/filepath"
	"strings"
)

func ExpandHome(path, home string) string {
	path = strings.TrimSpace(path)
	path = os.ExpandEnv(path)
	if path == "~" {
		return home
	}
	if strings.HasPrefix(path, "~/") || strings.HasPrefix(path, "~\\") {
		rel := strings.TrimLeft(path[1:], `/\`)
		return filepath.Join(home, filepath.FromSlash(rel))
	}
	return path
}

func DiscoverProfiles(roots []string) []string {
	var found []string
	for _, root := range roots {
		entries, err := os.ReadDir(root)
		if err != nil {
			continue
		}
		var named, others []string
		for _, e := range entries {
			if !e.IsDir() {
				continue
			}
			name := e.Name()
			switch strings.ToLower(name) {
			case "system profile", "guest profile", "crashpad", "shadercache", "grshadercache", "cache", "cacheddata", "gpuCache":
				continue
			}
			p := filepath.Join(root, name)
			if isProfileName(name) {
				named = append(named, p)
			} else {
				others = append(others, p)
			}
		}
		switch {
		case len(named) > 0:
			found = append(found, named...)
		case len(others) > 0:
			found = append(found, others...)
		default:
			found = append(found, root)
		}
	}
	return found
}

func isProfileName(name string) bool {
	l := strings.ToLower(name)
	return l == "default" || strings.HasPrefix(l, "profile ") || l == "default user"
}

func ExpandPackPaths(pack AppPack, templates []string, role ProfileRole, home string, existing []string) []string {
	var roots []string
	for _, r := range pack.Identity.ProfileRoots {
		roots = append(roots, ExpandHome(r, home))
	}
	discovered := existing
	if discovered == nil {
		discovered = DiscoverProfiles(roots)
	}
	wanted := filterProfiles(pack, discovered, role)
	seen := map[string]struct{}{}
	var out []string
	add := func(p string) {
		k := strings.ToLower(p)
		if _, ok := seen[k]; ok {
			return
		}
		seen[k] = struct{}{}
		out = append(out, p)
	}
	for _, tmpl := range templates {
		expanded := ExpandHome(tmpl, home)
		if strings.Contains(strings.ToLower(expanded), "{profile}") {
			for _, profile := range wanted {
				add(replaceFold(expanded, "{profile}", profile))
			}
			continue
		}
		add(expanded)
	}
	return WithSidecars(out)
}

// WithSidecars adds SQLite/LevelDB companion files examiners recover first.
func WithSidecars(paths []string) []string {
	seen := map[string]struct{}{}
	var out []string
	add := func(p string) {
		k := strings.ToLower(p)
		if _, ok := seen[k]; ok {
			return
		}
		seen[k] = struct{}{}
		out = append(out, p)
	}
	suffixes := []string{"-wal", "-shm", "-journal", ".db-wal", ".db-shm"}
	for _, p := range paths {
		add(p)
		for _, s := range suffixes {
			add(p + s)
		}
	}
	return out
}

func filterProfiles(pack AppPack, discovered []string, role ProfileRole) []string {
	if role == RoleAny || len(discovered) == 0 {
		return discovered
	}
	decoy := map[string]struct{}{}
	for _, p := range pack.Profiles {
		if p.ParsedRole() == RoleDecoy {
			decoy[strings.ToLower(p.Name)] = struct{}{}
		}
	}
	var out []string
	for _, dir := range discovered {
		name := strings.ToLower(filepath.Base(dir))
		_, isDecoy := decoy[name]
		if role == RoleDecoy && isDecoy {
			out = append(out, dir)
		}
		if role == RoleSensitive && !isDecoy {
			out = append(out, dir)
		}
	}
	return out
}

func replaceFold(s, old, neu string) string {
	l := strings.ToLower(s)
	o := strings.ToLower(old)
	idx := strings.Index(l, o)
	if idx < 0 {
		return s
	}
	return s[:idx] + neu + s[idx+len(old):]
}
