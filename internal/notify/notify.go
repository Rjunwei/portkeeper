package notify

import (
	"fmt"
	"os/exec"
	"runtime"
)

func Desktop(title, body string) {
	if title == "" {
		title = "PortKeeper"
	}
	switch runtime.GOOS {
	case "linux":
		_ = exec.Command("notify-send", "-a", "PortKeeper", title, body).Start()
	case "windows":
		ps := fmt.Sprintf(`New-BurntToastNotification -Text '%s','%s'`, escape(title), escape(body))
		_ = exec.Command("powershell", "-NoProfile", "-Command", ps).Start()
	case "darwin":
		script := fmt.Sprintf(`display notification %q with title %q`, body, title)
		_ = exec.Command("osascript", "-e", script).Start()
	}
}

func escape(s string) string {
	out := make([]rune, 0, len(s))
	for _, r := range s {
		if r == '\'' {
			continue
		}
		out = append(out, r)
	}
	return string(out)
}
