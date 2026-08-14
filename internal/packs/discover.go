package packs

import (
	"os"
	"path/filepath"
	"strings"
	"unicode"

	"github.com/claudianus/folio/internal/core"
)

var skipNames = map[string]struct{}{
	"folio": {}, "crashreporter": {}, "cloudkit": {}, "dock": {},
	"com.apple.tcc": {}, "callhistorydb": {}, "callhistorytransactions": {},
	"knowledge": {}, "addressbook": {}, "icloud": {},
	"packages": {}, "temp": {}, "tmp": {}, "nuget": {}, "pip": {},
	"nvidia": {}, "d3dscache": {}, "crashdumps": {}, "programs": {},
}

func Discover(home string) []core.AppPack {
	var out []core.AppPack
	seen := map[string]struct{}{}
	add := func(p core.AppPack) {
		id := strings.ToLower(p.ID)
		if _, ok := seen[id]; ok {
			return
		}
		seen[id] = struct{}{}
		out = append(out, p)
	}
	walkKids(filepath.Join(home, "Library", "Application Support"), func(dir string) {
		if p, ok := classify(dir, "support"); ok {
			add(p)
		}
	})
	walkKids(filepath.Join(home, "Library", "Containers"), func(dir string) {
		data := filepath.Join(dir, "Data", "Library")
		if st, err := os.Stat(data); err == nil && st.IsDir() {
			if p, ok := classify(dir, "container"); ok {
				add(p)
			}
		}
	})
	walkKids(filepath.Join(home, "Library", "Group Containers"), func(dir string) {
		if p, ok := classify(dir, "group"); ok {
			add(p)
		}
	})
	walkKids(filepath.Join(home, "Library", "Caches"), func(dir string) {
		if p, ok := classify(dir, "cache"); ok {
			add(p)
		}
	})
	walkKids(filepath.Join(home, "Library", "Logs"), func(dir string) {
		if p, ok := classify(dir, "log"); ok {
			add(p)
		}
	})
	for _, root := range []string{os.Getenv("LOCALAPPDATA"), os.Getenv("APPDATA")} {
		if root == "" {
			continue
		}
		walkKids(root, func(dir string) {
			if p, ok := classify(dir, "win"); ok {
				add(p)
			}
		})
	}
	return out
}

func walkKids(root string, fn func(string)) {
	ents, err := os.ReadDir(root)
	if err != nil {
		return
	}
	for _, e := range ents {
		name := e.Name()
		if strings.HasPrefix(name, ".") {
			continue
		}
		if _, skip := skipNames[strings.ToLower(name)]; skip {
			continue
		}
		p := filepath.Join(root, name)
		if e.IsDir() {
			fn(p)
		}
	}
}

func classify(dir, kind string) (core.AppPack, bool) {
	base := filepath.Base(dir)
	id := autoID(kind, base)
	if id == "auto-support-folio" || strings.Contains(strings.ToLower(base), "folio") {
		return core.AppPack{}, false
	}
	pack := core.AppPack{
		ID:       id,
		Platform: "macos",
		Category: "other",
		Title:    base,
		Identity: core.PackIdentity{ProfileRoots: []string{dir}},
		Paths:    map[string][]string{},
		Actions: map[string][]string{
			"lock":   {"session_kill"},
			"tidy":   {"session_kill", "residue_sweep"},
			"rotate": {"session_kill", "profile_retire", "residue_sweep"},
		},
	}
	if kind == "cache" || kind == "log" {
		pack.Paths["residue"] = []string{dir}
		pack.Actions["lock"] = []string{}
		pack.Actions["tidy"] = []string{"residue_sweep"}
		pack.Actions["rotate"] = []string{"residue_sweep", "profile_retire"}
		return pack, true
	}
	if chromiumRoot(dir) {
		pack.Category = "browser"
		pack.Identity.ProfileRoots = chromiumProfiles(dir)
		pack.Paths = map[string][]string{
			"session": {
				"{profile}/Cookies", "{profile}/Network/Cookies",
				"{profile}/Login Data", "{profile}/Web Data",
				"{profile}/Sessions", "{profile}/Session Storage",
			},
			"corpus": {
				"{profile}/History", "{profile}/Visited Links",
				"{profile}/Local Storage", "{profile}/IndexedDB",
				"{profile}/File System", "{profile}/Service Worker",
			},
			"residue": {
				"{profile}/Cache", "{profile}/Code Cache", "{profile}/GPUCache",
			},
		}
		return pack, true
	}
	dbs := findNames(dir, 3, func(name string, isDir bool) bool {
		l := strings.ToLower(name)
		return !isDir && (strings.HasSuffix(l, ".db") || strings.HasSuffix(l, ".sqlite") ||
			l == "cookies" || strings.Contains(l, "chat") || strings.Contains(l, "message") ||
			strings.Contains(l, "history") || strings.HasSuffix(l, ".ldb"))
	})
	if len(dbs) > 0 {
		pack.Paths["session"] = dbs
		pack.Paths["corpus"] = []string{dir}
		pack.Paths["residue"] = []string{dir}
		return pack, true
	}
	pack.Paths["session"] = []string{dir}
	pack.Paths["corpus"] = []string{dir}
	pack.Paths["residue"] = []string{dir}
	return pack, true
}

func chromiumRoot(dir string) bool {
	cands := []string{
		filepath.Join(dir, "Cookies"),
		filepath.Join(dir, "Network", "Cookies"),
		filepath.Join(dir, "Default", "Cookies"),
		filepath.Join(dir, "Default", "Network", "Cookies"),
		filepath.Join(dir, "User Data", "Default", "Cookies"),
		filepath.Join(dir, "User Data", "Default", "Network", "Cookies"),
	}
	for _, c := range cands {
		if fileExists(c) {
			return true
		}
	}
	return dirExists(filepath.Join(dir, "Local Storage")) && dirExists(filepath.Join(dir, "IndexedDB"))
}

func chromiumProfiles(dir string) []string {
	for _, p := range []string{
		filepath.Join(dir, "User Data"),
		dir,
	} {
		if dirExists(filepath.Join(p, "Default")) || dirExists(filepath.Join(p, "Profile 1")) {
			return []string{p}
		}
	}
	return []string{dir}
}

func findNames(root string, depth int, ok func(string, bool) bool) []string {
	var out []string
	var walk func(string, int)
	walk = func(p string, d int) {
		if d < 0 || len(out) > 80 {
			return
		}
		ents, err := os.ReadDir(p)
		if err != nil {
			return
		}
		for _, e := range ents {
			name := e.Name()
			full := filepath.Join(p, name)
			if ok(name, e.IsDir()) {
				out = append(out, full)
			}
			if e.IsDir() && d > 0 && !strings.EqualFold(name, "Cache") && !strings.EqualFold(name, "Code Cache") {
				walk(full, d-1)
			}
		}
	}
	walk(root, depth)
	return out
}

func autoID(kind, name string) string {
	var b strings.Builder
	b.WriteString("auto-")
	b.WriteString(kind)
	b.WriteByte('-')
	for _, r := range strings.ToLower(name) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
		} else {
			b.WriteByte('-')
		}
		if b.Len() > 48 {
			break
		}
	}
	return strings.Trim(b.String(), "-")
}

func fileExists(p string) bool {
	st, err := os.Stat(p)
	return err == nil && !st.IsDir()
}

func dirExists(p string) bool {
	st, err := os.Stat(p)
	return err == nil && st.IsDir()
}
