//go:build !windows
// +build !windows

package shutdown

import (
	"os/exec"
	"syscall"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func alive(pid int) bool {
	return syscall.Kill(pid, 0) == nil
}

// TestDefaultKillProcess_DeliversSignal pins the Unix path: the build-tagged
// default really delivers the signal, rather than only compiling.
func TestDefaultKillProcess_DeliversSignal(t *testing.T) {
	cmd := exec.Command("sleep", "30")
	require.NoError(t, cmd.Start())
	defer func() { _ = cmd.Process.Kill() }()

	pid := cmd.Process.Pid
	require.True(t, alive(pid), "helper process %d is not running", pid)
	require.NoError(t, defaultKillProcess(pid, syscall.SIGTERM))

	assert.Eventually(t, func() bool {
		return cmd.ProcessState == nil && !alive(pid)
	}, 3*time.Second, 25*time.Millisecond, "pid %d still alive after SIGTERM", pid)

	_, _ = cmd.Process.Wait()
}

// TestDefaultKillProcess_RejectsUnknownPID keeps the error contract honest for a
// pid that cannot receive a signal.
func TestDefaultKillProcess_RejectsUnknownPID(t *testing.T) {
	err := defaultKillProcess(1<<30, syscall.SIGTERM)
	assert.ErrorIs(t, err, syscall.ESRCH)
}
