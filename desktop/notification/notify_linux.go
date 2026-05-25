//go:build linux

package notification

import (
	"fmt"
	"os/exec"
)

func Show(appName, title, body string) error {
	summary := fmt.Sprintf("[%s] %s", appName, title)
	cmd := exec.Command("notify-send", "--app-name=SyncBridge", summary, body)
	return cmd.Run()
}
