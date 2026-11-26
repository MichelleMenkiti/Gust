//go:build windows
// +build windows

package shutdown

import (
	"errors"
	"syscall"
)

// ErrSignalsUnsupported reports that a caller asked for POSIX signal delivery on
// a platform that does not have it.
//
// Windows can terminate a process but cannot deliver SIGTERM/SIGUSR2 semantics, so
// shutdown hooks that depend on a graceful signal must handle this error rather than
// assume the signal was sent.
var ErrSignalsUnsupported = errors.New("shutdown: POSIX signals are not supported on this platform")

// defaultKillProcess keeps the package buildable on Windows and fails loudly when a
// caller reaches the signal path, instead of relying on a symbol the platform lacks.
func defaultKillProcess(pid int, sig syscall.Signal) error {
	return ErrSignalsUnsupported
}
