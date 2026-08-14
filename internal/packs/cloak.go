package packs

import (
	"embed"
	"path"
	"strings"

	"github.com/claudianus/folio/internal/core"
)

//go:embed cloaked/*
var cloaked embed.FS

//go:embed cloaked-win/*
var cloakedWin embed.FS

// Key is replaced at link time so casual string scans of one build
// do not match another. This is not cryptography against a lab.
var Key = "folio-dev-key"

func xor(b []byte, key string) []byte {
	if key == "" {
		return b
	}
	out := make([]byte, len(b))
	kb := []byte(key)
	for i := range b {
		out[i] = b[i] ^ kb[i%len(kb)]
	}
	return out
}

func OpenEmbedded(platform string) core.Catalog {
	fs, dir := cloaked, "cloaked"
	if platform == "windows" {
		fs, dir = cloakedWin, "cloaked-win"
	}
	entries, err := fs.ReadDir(dir)
	if err != nil {
		return core.Catalog{Root: "embedded"}
	}
	files := map[string][]byte{}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".bin") {
			continue
		}
		raw, err := fs.ReadFile(path.Join(dir, e.Name()))
		if err != nil {
			continue
		}
		files[e.Name()] = xor(raw, Key)
	}
	return core.LoadCatalogBytes(files, platform)
}

func Cloak(plain []byte) []byte { return xor(plain, Key) }
