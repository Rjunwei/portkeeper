package launch

import (
	"fmt"
	"os/exec"
	"runtime"

	"portkeeper/internal/model"
)

func OpenURL(url string) error {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	case "darwin":
		cmd = exec.Command("open", url)
	default:
		cmd = exec.Command("xdg-open", url)
	}
	return cmd.Start()
}

func Run(l model.Launch) error {
	switch l.Kind {
	case "", "none":
		return nil
	case "browser":
		if l.URLOrCmd == "" {
			return fmt.Errorf("empty url")
		}
		return OpenURL(l.URLOrCmd)
	case "command":
		if l.URLOrCmd == "" {
			return fmt.Errorf("empty command")
		}
		cmd := exec.Command(l.URLOrCmd, l.Args...)
		return cmd.Start()
	default:
		return fmt.Errorf("unknown launch kind %s", l.Kind)
	}
}
