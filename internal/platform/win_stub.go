//go:build !windows

package platform

import "time"

func newWinHost() Host { return Stub{} }

func windowsIdle() *time.Duration { return nil }

func windowsDiskEnc() bool { return false }
