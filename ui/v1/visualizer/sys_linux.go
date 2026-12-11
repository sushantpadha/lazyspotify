package visualizer

import (
	"os/exec"
	"syscall"
)

// Own process group so kill reaches cava and anything it spawned; Pdeathsig
// kills cava if the app dies without running Stop.
func setProcAttr(c *exec.Cmd) {
	c.SysProcAttr = &syscall.SysProcAttr{Setpgid: true, Pdeathsig: syscall.SIGKILL}
}

func kill(c *exec.Cmd) { _ = syscall.Kill(-c.Process.Pid, syscall.SIGKILL) }
