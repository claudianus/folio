package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/claudianus/folio/internal/packs"
)

func main() {
	in := flag.String("in", "packs/macos", "plaintext pack dir")
	out := flag.String("out", "internal/packs/cloaked", "output dir")
	flag.Parse()
	_ = os.MkdirAll(*out, 0o755)
	entries, err := os.ReadDir(*in)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	n := 0
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".yaml") {
			continue
		}
		raw, err := os.ReadFile(filepath.Join(*in, e.Name()))
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		name := strings.TrimSuffix(e.Name(), ".yaml") + ".bin"
		if err := os.WriteFile(filepath.Join(*out, name), packs.Cloak(raw), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		n++
	}
	fmt.Printf("cloaked %d packs -> %s\n", n, *out)
}
