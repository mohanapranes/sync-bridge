//go:build windows

package notification

import (
	"fmt"
	"os/exec"
)

func Show(appName, title, body string) error {
	script := fmt.Sprintf(`
[void][System.Reflection.Assembly]::LoadWithPartialName("System.Windows.Forms")
$icon = [System.Drawing.SystemIcons]::Application
$n = New-Object System.Windows.Forms.NotifyIcon
$n.Icon = $icon
$n.BalloonTipTitle = "%s - %s"
$n.BalloonTipText = "%s"
$n.Visible = $true
$n.ShowBalloonTip(5000)
Start-Sleep -Milliseconds 5500
$n.Dispose()
`, appName, title, body)
	cmd := exec.Command("powershell", "-NoProfile", "-NonInteractive", "-Command", script)
	return cmd.Run()
}
