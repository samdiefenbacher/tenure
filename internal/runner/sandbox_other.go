//go:build !linux

package runner

import "os/exec"

// Local development on Windows/macOS: no privilege drop, just the timeout.
func sandbox(cmd *exec.Cmd, compiling bool) {}
