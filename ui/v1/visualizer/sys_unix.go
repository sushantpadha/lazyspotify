//go:build unix && !linux

package visualizer

import (
	"os/exec"
	"syscall"
)

// Own process group so kill reaches cava and anything it spawned. There is no
// Pdeathsig here; if the app dies, cava gets SIGPIPE on its next write.
func setProcAttr(c *exec.Cmd) { c.SysProcAttr = &syscall.SysProcAttr{Setpgid: true} }

func kill(c *exec.Cmd) { _ = syscall.Kill(-c.Process.Pid, syscall.SIGKILL) }
