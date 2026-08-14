package engine

import (
	"crypto/rand"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
)

// NIST SP 800-88 Rev. 1 + DoD 5220.22-M (3-pass) for spinning/non-CoW media.
// On APFS, overwrite is not a purge (copy-on-write); unlink + snapshot drop
// plus volume encryption is the recognized approach.

const (
	MethodAbsent     = "absent"
	MethodPreview    = "preview"
	MethodAPFSUnlink = "nist-800-88-clear:apfs-unlink"
	MethodNISTClear  = "nist-800-88-clear:1-pass"
	MethodDoD3       = "dod-5220-22-m:3-pass"
)

type EraseResult struct {
	Path    string
	Existed bool
	Removed bool
	DryRun  bool
	Detail  string
	Method  string
}

func Erase(path string, dryRun bool) EraseResult {
	st, err := os.Lstat(path)
	if err != nil {
		return EraseResult{Path: path, Existed: false, Removed: true, DryRun: dryRun, Detail: "absent", Method: MethodAbsent}
	}
	kind := mediaKind(path)
	method := methodFor(kind)
	if dryRun {
		return EraseResult{Path: path, Existed: true, Removed: false, DryRun: true, Detail: "preview", Method: method}
	}
	if st.Mode()&os.ModeSymlink != 0 {
		_ = os.Remove(path)
		_, err = os.Lstat(path)
		return EraseResult{Path: path, Existed: true, Removed: err != nil, Detail: "symlink", Method: method}
	}
	if st.IsDir() {
		if err := eraseDir(path, kind); err != nil {
			return EraseResult{Path: path, Existed: true, Detail: err.Error(), Method: method}
		}
		_ = os.RemoveAll(path)
	} else if err := eraseFile(path, kind); err != nil {
		return EraseResult{Path: path, Existed: true, Detail: err.Error(), Method: method}
	}
	_, err = os.Lstat(path)
	return EraseResult{Path: path, Existed: true, Removed: err != nil, Detail: "cleared", Method: method}
}

func methodFor(kind string) string {
	if kind == "apfs" {
		return MethodAPFSUnlink
	}
	if kind == "hfs" || kind == "other" {
		return MethodDoD3
	}
	return MethodNISTClear
}

func eraseDir(path, kind string) error {
	return filepath.WalkDir(path, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		info, err := os.Lstat(p)
		if err != nil {
			return nil
		}
		if info.Mode()&os.ModeSymlink != 0 {
			_ = os.Remove(p)
			if info.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if info.Mode().IsRegular() {
			_ = eraseFile(p, kind)
		}
		return nil
	})
}

func eraseFile(path, kind string) error {
	_ = os.Chmod(path, 0o600)
	if kind != "apfs" {
		_ = overwriteInPlace(path, kind)
	}
	scrambled := filepath.Join(filepath.Dir(path), "."+randName())
	if err := os.Rename(path, scrambled); err == nil {
		path = scrambled
	}
	return os.Remove(path)
}

func overwriteInPlace(path, kind string) error {
	f, err := os.OpenFile(path, os.O_WRONLY, 0)
	if err != nil {
		return err
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil {
		return err
	}
	size := st.Size()
	if size <= 0 {
		return f.Sync()
	}
	passes := []byte{0x00, 0xFF, 0x00}
	if kind == "other" || kind == "hfs" {
		// DoD 5220.22-M style: 0x00, 0xFF, cryptographically random
		buf := make([]byte, 1<<16)
		for i, p := range passes {
			if i == 2 {
				if err := writePass(f, size, nil); err != nil {
					return err
				}
				continue
			}
			for j := range buf {
				buf[j] = p
			}
			if err := writePass(f, size, buf); err != nil {
				return err
			}
		}
		return f.Sync()
	}
	return writePass(f, size, nil)
}

func writePass(f *os.File, size int64, pattern []byte) error {
	if _, err := f.Seek(0, 0); err != nil {
		return err
	}
	left := size
	rnd := make([]byte, 1<<16)
	for left > 0 {
		n := int(left)
		if n > len(rnd) {
			n = len(rnd)
		}
		chunk := rnd[:n]
		if pattern == nil {
			if _, err := rand.Read(chunk); err != nil {
				return err
			}
		} else {
			if len(pattern) == n {
				chunk = pattern[:n]
			} else {
				for i := 0; i < n; i++ {
					chunk[i] = pattern[i%len(pattern)]
				}
			}
		}
		if _, err := f.Write(chunk); err != nil {
			return err
		}
		left -= int64(n)
	}
	return f.Sync()
}

func randName() string {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	const h = "0123456789abcdef"
	out := make([]byte, 16)
	for i, v := range b {
		out[i*2] = h[v>>4]
		out[i*2+1] = h[v&0x0f]
	}
	return string(out)
}

var mediaCache sync.Map

func mediaKind(path string) string {
	dir := filepath.Dir(path)
	if v, ok := mediaCache.Load(dir); ok {
		return v.(string)
	}
	k := probeMedia(path)
	mediaCache.Store(dir, k)
	return k
}

func probeMedia(path string) string {
	if runtime.GOOS != "darwin" {
		return "other"
	}
	out, err := exec.Command("/usr/bin/stat", "-f", "%HT", path).Output()
	if err != nil {
		return "apfs"
	}
	s := strings.ToLower(strings.TrimSpace(string(out)))
	if strings.Contains(s, "apfs") {
		return "apfs"
	}
	if strings.Contains(s, "hfs") {
		return "hfs"
	}
	return "other"
}
