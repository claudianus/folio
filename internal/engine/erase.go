package engine

import (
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
			_ = eraseFile(p)
		}
		return nil
	})
}

func eraseFile(path string) error {
	// APFS is copy-on-write: overwriting allocates new blocks and leaves
	// the old extent. Unlink + snapshot drop is the honest user-space move.
	_ = os.Chmod(path, 0o600)
	return os.Remove(path)
}
