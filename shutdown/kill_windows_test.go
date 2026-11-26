//go:build windows
// +build windows

package shutdown

import (
	"errors"
	"syscall"
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestDefaultKillProcess_Unsupported keeps the Windows contract pinned: asking for
// a POSIX signal must return the typed sentinel, not panic and not pretend success.
func TestDefaultKillProcess_Unsupported(t *testing.T) {
	err := defaultKillProcess(1, syscall.SIGTERM)
	assert.Error(t, err)
	assert.True(t, errors.Is(err, ErrSignalsUnsupported), "expected ErrSignalsUnsupported, got %v", err)
}

func TestErrSignalsUnsupported_Message(t *testing.T) {
	assert.Contains(t, ErrSignalsUnsupported.Error(), "signals")
}
