//go:build !unix

package measured

import "os/exec"

// attachProcessGroup is a no-op where the platform has no process groups
// (Windows): the command still runs under the same bound, and only the kill
// below differs.
func attachProcessGroup(cmd *exec.Cmd) {}

// killProcessGroup kills the command process alone. Windows terminates one
// process and not the group it may have started, so a descendant can survive
// the kill; WaitDelay still bounds how long the runtime waits for the output
// pipes those descendants hold. A process that is already done comes back as
// ErrProcessDone, the same outcome the Unix half reports for a gone group.
func killProcessGroup(cmd *exec.Cmd) error {
	return cmd.Process.Kill()
}
