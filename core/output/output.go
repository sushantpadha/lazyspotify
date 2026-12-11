// Package output lists audio output devices for the daemon's backend and
// remembers the chosen one.
package output

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"strings"
	"time"

	"github.com/dubeyKartikay/lazyspotify/core/state"
)

const (
	fileName    = "output.json"
	dataVersion = 1
)

// Runner runs a command and returns its stdout.
type Runner func(name string, args ...string) ([]byte, error)

// Exec is the real Runner, with a 3 s timeout.
func Exec(name string, args ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	return exec.CommandContext(ctx, name, args...).Output()
}

// List returns the device names for backend ("pulseaudio" or "alsa"). Other
// backends have no listing and return nil.
func List(run Runner, backend string) ([]string, error) {
	switch backend {
	case "pulseaudio":
		out, err := run("pactl", "list", "short", "sinks")
		return ParsePulse(out), wrap(err)
	case "alsa":
		out, err := run("aplay", "-L")
		return ParseALSA(out), wrap(err)
	}
	return nil, nil
}

func wrap(err error) error {
	if err != nil {
		return fmt.Errorf("listing outputs: %w", err)
	}
	return nil
}

// ParsePulse reads `pactl list short sinks`: tab-separated, name in column 2.
func ParsePulse(out []byte) []string {
	var names []string
	for _, line := range strings.Split(string(out), "\n") {
		if f := strings.Split(line, "\t"); len(f) >= 2 && f[1] != "" {
			names = append(names, f[1])
		}
	}
	return names
}

// ParseALSA reads `aplay -L`: device names start at column 0, descriptions are indented.
func ParseALSA(out []byte) []string {
	var names []string
	for _, line := range strings.Split(string(bytes.TrimSpace(out)), "\n") {
		line = strings.TrimRight(line, "\r")
		if line == "" || line[0] == ' ' || line[0] == '\t' || line == "null" {
			continue
		}
		names = append(names, line)
	}
	return names
}

type file struct {
	Version int    `json:"version"`
	Device  string `json:"device"`
}

// Load returns the saved device ("" = system default).
func Load() (string, error) {
	f, err := state.Load[file](fileName)
	return f.Device, err
}

func Save(device string) error {
	return state.Save(fileName, file{Version: dataVersion, Device: device})
}
