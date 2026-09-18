//go:build unix

package measured

import (
	"errors"
	"os"
	"os/exec"
	"syscall"
)

// attachProcessGroup puts the command in a process group of its own, so the
// kill below reaches everything the command starts (ROBUST-02, T-05-13): a
// build that leaves a compiler and a watcher behind cannot outlive its group.
func attachProcessGroup(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
}

// killProcessGroup signal-kills the group the command leads. The negative pid
// is the group. A group that is already gone is not a failure: the command
// finished between the context ending and this call, and ErrProcessDone is the
// runtime's own way of being told so.
func killProcessGroup(cmd *exec.Cmd) error {
	if err := syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL); err != nil {
		if errors.Is(err, syscall.ESRCH) {
			return os.ErrProcessDone
		}
		return err
	}
	return nil
}
