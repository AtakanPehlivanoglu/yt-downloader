//go:build windows

package main

import (
	"os/exec"
	"syscall"
)

// The server is built without a console (-H=windowsgui), so Windows would pop
// up a new console window for every yt-dlp run. CREATE_NO_WINDOW stops that.
const createNoWindow = 0x08000000

func hideWindow(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: createNoWindow}
}
