//go:build !windows

package runner

import (
	"os"
	"os/exec"
	"syscall"
)

// configureProcess puts the playtest in its own process group so Stop can
// take down wrappers such as the LÖVE AppImage launcher with it.
func configureProcess(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
}

func terminateProcess(p *os.Process) error {
	if p == nil {
		return nil
	}
	// The negative pid signals the whole process group. Ignore an error
	// from a group that already exited and fall back to the process.
	_ = syscall.Kill(-p.Pid, syscall.SIGKILL)
	return p.Kill()
}
