package engine

import (
	"crypto/rand"
	"io"
	"os"
	"path/filepath"
)

type EraseResult struct {
	Path    string
	Existed bool
	Removed bool
	DryRun  bool
	Detail  string
}

func Erase(path string, dryRun bool) EraseResult {
	st, err := os.Stat(path)
	if err != nil {
		return EraseResult{Path: path, Existed: false, Removed: true, DryRun: dryRun, Detail: "absent"}
	}
	if dryRun {
		return EraseResult{Path: path, Existed: true, Removed: false, DryRun: true, Detail: "preview"}
	}
	if st.IsDir() {
		if err := eraseDir(path); err != nil {
			return EraseResult{Path: path, Existed: true, Detail: err.Error()}
		}
	} else if err := eraseFile(path); err != nil {
		return EraseResult{Path: path, Existed: true, Detail: err.Error()}
	}
	_, err = os.Stat(path)
	return EraseResult{Path: path, Existed: true, Removed: err != nil, Detail: "cleared"}
}

func eraseDir(path string) error {
	return filepath.Walk(path, func(p string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.Mode().IsRegular() {
			_ = eraseFile(p)
		}
		return nil
	})
}

func eraseFile(path string) error {
	f, err := os.OpenFile(path, os.O_WRONLY, 0)
	if err != nil {
		return os.Remove(path)
	}
	st, err := f.Stat()
	if err != nil {
		f.Close()
		return err
	}
	buf := make([]byte, 8192)
	left := st.Size()
	for left > 0 {
		n := int64(len(buf))
		if left < n {
			n = left
		}
		_, _ = rand.Read(buf[:n])
		if _, err := f.Write(buf[:n]); err != nil {
			f.Close()
			return err
		}
		left -= n
	}
	_ = f.Sync()
	f.Close()
	dir := filepath.Dir(path)
	tmp := filepath.Join(dir, "."+randomName())
	if err := os.Rename(path, tmp); err != nil {
		return os.Remove(path)
	}
	return os.Remove(tmp)
}

func randomName() string {
	b := make([]byte, 8)
	_, _ = io.ReadFull(rand.Reader, b)
	const hex = "0123456789abcdef"
	out := make([]byte, 16)
	for i, v := range b {
		out[i*2] = hex[v>>4]
		out[i*2+1] = hex[v&0x0f]
	}
	return string(out)
}
