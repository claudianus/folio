package engine

import (
	"os/exec"
	"runtime"

	"github.com/claudianus/folio/internal/cover"
)

func Notify(body string) {
	if runtime.GOOS != "darwin" {
		return
	}
	_ = exec.Command("/usr/bin/osascript", "-e",
		`display notification "`+escapeAS(body)+`" with title "`+escapeAS(cover.Name)+`"`).Run()
}

func escapeAS(s string) string {
	out := make([]byte, 0, len(s))
	for i := 0; i < len(s); i++ {
		if s[i] == '"' || s[i] == '\\' {
			out = append(out, '\\')
		}
		out = append(out, s[i])
	}
	return string(out)
}
