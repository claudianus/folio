//go:build windows

package platform

import (
	"os/exec"
	"strings"
	"syscall"
	"time"
	"unsafe"

	"github.com/claudianus/folio/internal/core"
)

type Win struct{}

func newWinHost() Host { return Win{} }

func (Win) OSID() string { return "windows" }

func (Win) Collect(usbAllow []string, peerFile string) core.Facts {
	f := core.Facts{OSID: "windows", Home: Home(), DiskEnc: windowsDiskEnc()}
	f.PeerNearby = readPeer(peerFile)
	f.IdleFor = windowsIdle()
	if v := readFlag("ac.power"); v != nil {
		f.OnAcPower = v
	}
	if v := readFlag("usb.unknown"); v != nil {
		f.UnknownUSB = *v
	}
	return f
}

func (Win) LockScreen() {
	u32 := syscall.NewLazyDLL("user32.dll")
	proc := u32.NewProc("LockWorkStation")
	_, _, _ = proc.Call()
}

func (Win) AuthFailures() int { return readFailCount() }

func (Win) QuitApps(bundleIDs, processNames []string) []string {
	var done []string
	for _, name := range processNames {
		if !safeIdent(name) {
			continue
		}
		_ = exec.Command("taskkill", "/F", "/IM", name+".exe").Run()
		_ = exec.Command("taskkill", "/F", "/IM", name).Run()
		done = append(done, name)
	}
	_ = bundleIDs
	return done
}

type lastInputInfo struct {
	cbSize uint32
	dwTime uint32
}

func windowsIdle() *time.Duration {
	u32 := syscall.NewLazyDLL("user32.dll")
	k32 := syscall.NewLazyDLL("kernel32.dll")
	getLast := u32.NewProc("GetLastInputInfo")
	getTick := k32.NewProc("GetTickCount")
	var li lastInputInfo
	li.cbSize = uint32(unsafe.Sizeof(li))
	r, _, _ := getLast.Call(uintptr(unsafe.Pointer(&li)))
	if r == 0 {
		return nil
	}
	tick, _, _ := getTick.Call()
	idle := time.Duration(uint32(tick)-li.dwTime) * time.Millisecond
	return &idle
}

func windowsDiskEnc() bool {
	out, err := exec.Command("manage-bde", "-status", "C:").Output()
	if err != nil {
		return false
	}
	s := string(out)
	return strings.Contains(s, "Protection On") || strings.Contains(strings.ToLower(s), "protection status: on")
}
