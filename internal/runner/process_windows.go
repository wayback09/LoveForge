//go:build windows

package runner

import (
	"os"
	"os/exec"
	"strconv"
)

// configureProcess keeps the default process attributes on Windows.
func configureProcess(cmd *exec.Cmd) {}

// terminateProcess ends the playtest and any child processes it started.
func terminateProcess(p *os.Process) error {
	if p == nil {
		return nil
	}
	err := exec.Command("taskkill", "/T", "/F", "/PID", strconv.Itoa(p.Pid)).Run()
	if err != nil {
		return p.Kill()
	}
	return nil
}
