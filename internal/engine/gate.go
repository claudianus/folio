package engine

import (
	"errors"
	"runtime"

	"github.com/claudianus/folio/internal/platform"
)

func CheckDiskEnc() error {
	p := LoadPolicy()
	if !p.RequireDiskEnc {
		return nil
	}
	if runtime.GOOS != "darwin" {
		return nil
	}
	f := platform.New().Collect(p.USBAllowlist, p.PeerStatusFile)
	if !f.DiskEnc {
		return errors.New("disk encryption is off; setup will not arm lock until it is on")
	}
	return nil
}
