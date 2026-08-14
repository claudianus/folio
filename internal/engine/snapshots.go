package engine

import (
	"os/exec"
	"runtime"
	"strings"
)

func PurgeLocalSnapshots() {
	if runtime.GOOS != "darwin" {
		return
	}
	out, err := exec.Command("/usr/bin/tmutil", "listlocalsnapshots", "/").Output()
	if err != nil {
		return
	}
	for _, line := range strings.Split(string(out), "\n") {
		line = strings.TrimSpace(line)
		if !strings.Contains(line, "com.apple.os.update") && !strings.HasPrefix(line, "Snapshots") {
			if i := strings.LastIndex(line, "com.apple.TimeMachine"); i >= 0 {
				date := strings.TrimPrefix(line[i:], "com.apple.TimeMachine.")
				date = strings.TrimSuffix(date, ".local")
				if date != "" {
					_ = exec.Command("/usr/bin/tmutil", "deletelocalsnapshots", date).Run()
				}
			}
		}
	}
	_, _ = exec.Command("/usr/bin/tmutil", "thinlocalsnapshots", "/", "10000000000", "4").Output()
}
