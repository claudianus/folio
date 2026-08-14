package main

import (
	"os"

	"github.com/claudianus/folio/internal/cli"
)

func main() {
	os.Exit(cli.Run(os.Args[1:]))
}
