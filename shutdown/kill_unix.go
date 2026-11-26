//go:build !windows
// +build !windows

package shutdown

import "syscall"

// defaultKillProcess delivers sig to pid through the platform's signal API.
//
// On Unix this is syscall.Kill. The call lives behind a build tag so the package
// keeps compiling where that symbol does not exist; see kill_windows.go.
func defaultKillProcess(pid int, sig syscall.Signal) error {
	return syscall.Kill(pid, sig)
}
