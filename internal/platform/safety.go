package platform

import (
	"path/filepath"
	"runtime"
	"strings"
)

func Allowed(path, home, appHome string) bool {
	if strings.TrimSpace(path) == "" {
		return false
	}
	full, err := filepath.Abs(path)
	if err != nil {
		return false
	}
	if denied(full) {
		return false
	}
	if !under(full, home) && !under(full, appHome) {
		return false
	}
	if resolved, err := filepath.EvalSymlinks(full); err == nil {
		if denied(resolved) {
			return false
		}
		if !under(resolved, home) && !under(resolved, appHome) {
			return false
		}
	}
	return true
}

func Filter(paths []string, home, appHome string) (allowed, skipped []string) {
	seen := map[string]struct{}{}
	for _, p := range paths {
		if !Allowed(p, home, appHome) {
			skipped = append(skipped, p)
			continue
		}
		full, _ := filepath.Abs(p)
		k := strings.ToLower(full)
		if _, ok := seen[k]; ok {
			continue
		}
		seen[k] = struct{}{}
		allowed = append(allowed, full)
	}
	return allowed, skipped
}

func denied(full string) bool {
	n := norm(full)
	if runtime.GOOS == "windows" {
		return hasPrefix(n, norm(`C:\Windows`)) ||
			hasPrefix(n, norm(`C:\Program Files`)) ||
			hasPrefix(n, norm(`C:\Program Files (x86)`))
	}
	switch n {
	case "/", "/private":
		return true
	}
	for _, p := range []string{"/system", "/usr", "/bin", "/sbin", "/var", "/private/var", "/library", "/applications", "/cores"} {
		if hasPrefix(n, p) {
			return true
		}
	}
	return false
}

func under(full, root string) bool {
	n := norm(full)
	r := norm(root)
	return n == r || strings.HasPrefix(n, r+"/")
}

func norm(p string) string {
	abs, err := filepath.Abs(p)
	if err != nil {
		abs = p
	}
	s := strings.ReplaceAll(abs, `\`, `/`)
	s = strings.TrimRight(s, "/")
	if s == "" {
		return "/"
	}
	return s
}

func hasPrefix(path, prefix string) bool {
	return strings.EqualFold(path, prefix) || strings.HasPrefix(strings.ToLower(path), strings.ToLower(prefix)+"/")
}
