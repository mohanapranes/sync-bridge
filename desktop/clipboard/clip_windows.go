//go:build windows

package clipboard

import (
	"fmt"
	"os/exec"
	"strings"
)

func Read() (string, error) {
	cmd := exec.Command("powershell", "-NoProfile", "-NonInteractive",
		"-Command", "Get-Clipboard")
	out, err := cmd.Output()
	if err != nil {
		return "", err
	}
	return strings.TrimRight(string(out), "\r\n"), nil
}

func Write(text string) error {
	script := fmt.Sprintf(`Set-Clipboard -Value "%s"`, text)
	cmd := exec.Command("powershell", "-NoProfile", "-NonInteractive",
		"-Command", script)
	return cmd.Run()
}
