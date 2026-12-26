//go:build !windows

package main

import "os/exec"

// Only needed on Windows, see hidewindow_windows.go.
func hideWindow(cmd *exec.Cmd) {}
