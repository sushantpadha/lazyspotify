package librespot

import (
	"errors"
	"os"
	"testing"
)

// TestMain keeps every test off the real pactl; tests that care call setCommandRunner.
func TestMain(m *testing.M) {
	runCommand = func(string, ...string) error { return errors.New("pactl stubbed in tests") }
	os.Exit(m.Run())
}
