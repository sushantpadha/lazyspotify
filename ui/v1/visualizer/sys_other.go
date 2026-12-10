//go:build !unix

package visualizer

import "os/exec"

func setProcAttr(*exec.Cmd) {}

func kill(c *exec.Cmd) { _ = c.Process.Kill() }
