package platform

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/claudianus/folio/internal/core"
)

type Host interface {
	OSID() string
	Collect(usbAllow []string, peerFile string) core.Facts
	LockScreen()
	AuthFailures() int
	QuitApps(bundleIDs, processNames []string) []string
}

func New() Host {
	if runtime.GOOS == "darwin" {
		return Mac{}
	}
	if runtime.GOOS == "windows" {
		return newWinHost()
	}
	return Stub{}
}

func CurrentOSID() string {
	switch runtime.GOOS {
	case "darwin":
		return "macos"
	default:
		return runtime.GOOS
	}
}

type Mac struct{}

func (Mac) OSID() string { return "macos" }

func (Mac) Collect(usbAllow []string, peerFile string) core.Facts {
	f := core.Facts{OSID: "macos", Home: Home(), DiskEnc: diskEncOn()}
	if !f.DiskEnc {
		f.Notes = append(f.Notes, "disk protection is off")
	}
	f.PeerNearby = readPeer(peerFile)
	f.OnAcPower = acPower()
	f.LidClosed = lidClosed()
	f.UnknownUSB = unknownUSB(usbAllow)
	f.ScreenLocked = screenLocked()
	f.IdleFor = hidIdle()
	return f
}

func (Mac) LockScreen() {
	_ = exec.Command("/usr/bin/osascript", "-e",
		`tell application "System Events" to keystroke "q" using {control down, command down}`).Run()
}

func (Mac) AuthFailures() int { return readFailCount() }

func (m Mac) QuitApps(bundleIDs, processNames []string) []string {
	var done []string
	for _, id := range bundleIDs {
		if !safeIdent(id) {
			continue
		}
		_ = exec.Command("/usr/bin/osascript", "-e",
			`tell application id "`+id+`" to quit`).Run()
		done = append(done, id)
	}
	for _, name := range processNames {
		if !safeIdent(name) {
			continue
		}
		_ = exec.Command("/usr/bin/killall", "-q", name).Run()
		done = append(done, name)
	}
	return done
}

func diskEncOn() bool {
	out, err := exec.Command("/usr/bin/fdesetup", "status").Output()
	if err != nil {
		return false
	}
	return strings.Contains(string(out), "is On")
}

func acPower() *bool {
	out, err := exec.Command("/usr/bin/pmset", "-g", "ps").Output()
	if err != nil {
		return nil
	}
	s := string(out)
	if strings.Contains(s, "AC Power") {
		return boolPtr(true)
	}
	if strings.Contains(s, "Battery Power") {
		return boolPtr(false)
	}
	return nil
}

func lidClosed() *bool {
	out, err := exec.Command("/usr/sbin/ioreg", "-r", "-k", "AppleClamshellState", "-d", "4").Output()
	if err != nil {
		return nil
	}
	s := string(out)
	if strings.Contains(s, `"AppleClamshellState" = Yes`) {
		return boolPtr(true)
	}
	if strings.Contains(s, `"AppleClamshellState" = No`) {
		return boolPtr(false)
	}
	return nil
}

var (
	usbCache    []string
	usbCachedAt time.Time
)

func unknownUSB(allow []string) bool {
	if len(allow) == 0 {
		return false
	}
	ids := usbIDs()
	allowSet := map[string]struct{}{}
	for _, a := range allow {
		allowSet[strings.ToLower(a)] = struct{}{}
	}
	for _, id := range ids {
		if _, ok := allowSet[strings.ToLower(id)]; !ok {
			return true
		}
	}
	return false
}

func usbIDs() []string {
	if time.Since(usbCachedAt) < 5*time.Second && usbCache != nil {
		return usbCache
	}
	out, err := exec.Command("/usr/sbin/ioreg", "-p", "IOUSB", "-l").Output()
	if err != nil {
		return nil
	}
	var ids []string
	for _, line := range strings.Split(string(out), "\n") {
		if strings.Contains(line, `"USB Serial Number"`) {
			parts := strings.Split(line, `"`)
			if len(parts) >= 2 {
				ids = append(ids, parts[len(parts)-2])
			}
		}
	}
	usbCache = ids
	usbCachedAt = time.Now()
	return ids
}

func readPeer(configured string) *bool {
	path := PeerPath(configured)
	st, err := os.Stat(path)
	if err != nil {
		return nil
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	s := strings.TrimSpace(string(raw))
	switch strings.ToLower(s) {
	case "near", "1", "ok":
		// A leftover "near" on a stolen disk must not stay true forever.
		if time.Since(st.ModTime()) > 2*time.Minute {
			return nil
		}
		return boolPtr(true)
	case "far", "0", "away":
		return boolPtr(false)
	default:
		return nil
	}
}

func hidIdle() *time.Duration {
	out, err := exec.Command("/usr/sbin/ioreg", "-c", "IOHIDSystem").Output()
	if err != nil {
		return nil
	}
	for _, line := range strings.Split(string(out), "\n") {
		if !strings.Contains(line, "HIDIdleTime") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) == 0 {
			continue
		}
		raw := strings.TrimSpace(fields[len(fields)-1])
		ns, err := strconv.ParseInt(raw, 10, 64)
		if err != nil {
			return nil
		}
		d := time.Duration(ns)
		return &d
	}
	return nil
}

func screenLocked() bool {
	out, err := exec.Command("/usr/sbin/ioreg", "-n", "Root", "-d", "1").Output()
	if err != nil {
		return false
	}
	s := string(out)
	return strings.Contains(s, "CGSSessionScreenIsLocked\" = Yes") ||
		strings.Contains(s, "CGSSessionScreenIsLocked = Yes")
}

func readDuration(name string) (time.Duration, bool) {
	raw, err := os.ReadFile(filepath.Join(AppHome(), "sim", name))
	if err != nil {
		return 0, false
	}
	sec, err := strconv.Atoi(strings.TrimSpace(string(raw)))
	if err != nil {
		return 0, false
	}
	return time.Duration(sec) * time.Second, true
}

func safeIdent(s string) bool {
	if s == "" || len(s) > 80 {
		return false
	}
	for _, r := range s {
		if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' {
			continue
		}
		switch r {
		case '.', '-', '_', ' ':
			continue
		default:
			return false
		}
	}
	return true
}

func boolPtr(v bool) *bool { return &v }

func readFailCount() int {
	for _, p := range []string{
		filepath.Join(AppHome(), "runtime", "fails"),
		filepath.Join(AppHome(), "sim", "auth.fails"),
	} {
		raw, err := os.ReadFile(p)
		if err != nil {
			continue
		}
		n, err := strconv.Atoi(strings.TrimSpace(string(raw)))
		if err == nil {
			return n
		}
	}
	return 0
}

type Stub struct{}

func (Stub) OSID() string { return "stub" }

func (Stub) Collect(_ []string, peerFile string) core.Facts {
	f := core.Facts{
		OSID:  "stub",
		Home:  Home(),
		Notes: []string{"desktop helper sensors are inactive on this host"},
	}
	f.PeerNearby = readPeer(peerFile)
	f.OnAcPower = readFlag("ac.power")
	f.LidClosed = readFlag("lid.closed")
	if v := readFlag("usb.unknown"); v != nil {
		f.UnknownUSB = *v
	}
	if v := readFlag("screen.locked"); v != nil {
		f.ScreenLocked = *v
	}
	if d, ok := readDuration("idle.seconds"); ok {
		f.IdleFor = &d
	}
	return f
}

func (Stub) LockScreen() {
	_ = os.MkdirAll(AppHome(), 0o700)
	_ = os.WriteFile(AppHome()+"/last-lock.txt", []byte(time.Now().UTC().Format(time.RFC3339)), 0o600)
}

func (Stub) AuthFailures() int { return readFailCount() }

func (Stub) QuitApps(bundleIDs, processNames []string) []string {
	dir := filepath.Join(AppHome(), "runtime")
	_ = os.MkdirAll(dir, 0o700)
	var done []string
	done = append(done, bundleIDs...)
	done = append(done, processNames...)
	_ = os.WriteFile(filepath.Join(dir, "quit.log"), []byte(strings.Join(done, "\n")), 0o600)
	return done
}

func readFlag(name string) *bool {
	raw, err := os.ReadFile(AppHome() + "/sim/" + name)
	if err != nil {
		return nil
	}
	switch strings.TrimSpace(strings.ToLower(string(raw))) {
	case "1", "true", "yes":
		return boolPtr(true)
	case "0", "false", "no":
		return boolPtr(false)
	default:
		return nil
	}
}
