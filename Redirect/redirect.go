package redirect

import (
	"fmt"
	"os/exec"
	"runtime"
)

func Redirect(url string) error {
	var cmd *exec.Cmd

	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)

	case "linux":
		cmd = exec.Command("xdg-open", url)

	case "darwin":
		cmd = exec.Command("open", url)

	case "android":
		cmd = exec.Command("am", "start", "-a", "android.intent.action.VIEW", "-d", url)

	default:
		return fmt.Errorf("unsupported operating system: %s", runtime.GOOS)
	}

	return cmd.Start()
}
