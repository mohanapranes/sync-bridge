//go:build linux

package clipboard

import (
	"bytes"
	"fmt"
	"os/exec"
	"strings"
)

func tool() (read, write string, ok bool) {
	if _, err := exec.LookPath("wl-paste"); err == nil {
		return "wl-paste", "wl-copy", true
	}
	if _, err := exec.LookPath("xclip"); err == nil {
		return "xclip", "xclip", true
	}
	if _, err := exec.LookPath("xsel"); err == nil {
		return "xsel", "xsel", true
	}
	return "", "", false
}

func Read() (string, error) {
	read, _, ok := tool()
	if !ok {
		return "", fmt.Errorf("no clipboard tool found (install wl-clipboard, xclip, or xsel)")
	}
	var cmd *exec.Cmd
	if read == "wl-paste" {
		cmd = exec.Command("wl-paste", "--no-newline")
	} else if read == "xclip" {
		cmd = exec.Command("xclip", "-selection", "clipboard", "-o")
	} else {
		cmd = exec.Command("xsel", "--clipboard", "--output")
	}
	out, err := cmd.Output()
	if err != nil {
		return "", err
	}
	return strings.TrimRight(string(out), "\n"), nil
}

func Write(text string) error {
	_, write, ok := tool()
	if !ok {
		return fmt.Errorf("no clipboard tool found (install wl-clipboard, xclip, or xsel)")
	}
	var cmd *exec.Cmd
	if write == "wl-copy" {
		cmd = exec.Command("wl-copy")
	} else if write == "xclip" {
		cmd = exec.Command("xclip", "-selection", "clipboard")
	} else {
		cmd = exec.Command("xsel", "--clipboard", "--input")
	}
	cmd.Stdin = bytes.NewBufferString(text)
	return cmd.Run()
}
