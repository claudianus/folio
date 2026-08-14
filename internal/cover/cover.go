// Package cover holds the product name and version shown in the CLI.
package cover

import "os"

var (
	// Overridden at link time: -X github.com/claudianus/folio/internal/cover.Name=...
	Name      = "Folio"
	Version   = "2.2.0"
	BundleID  = "com.folioapp.helper"
	Tagline   = "Local storage maintenance"
	Copyright = "Folio Labs"
)

func HomeEnv() string { return "FOLIO_HOME" }

func PacksEnv() string { return "FOLIO_PACKS" }

func DevMode() bool {
	return os.Getenv("FOLIO_DEV") == "1"
}

func ProductDirName() string { return Name }
