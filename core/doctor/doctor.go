// Package doctor runs the environment checks behind `lazyspotify doctor`.
package doctor

import (
	"fmt"
	"io"
)

type Status int

const (
	OK Status = iota
	Warn
	Fail
)

// Result is what one check reports. Hint is shown for Warn and Fail only.
type Result struct {
	Status Status
	Detail string
	Hint   string
}

type Check struct {
	Name string
	Run  func(Env) Result
}

// Checks returns the seven checks in report order.
func Checks() []Check {
	return []Check{
		{"Client ID", checkClientID},
		{"Token store", checkTokenStore},
		{"Daemon binary", checkDaemonBinary},
		{"Daemon port", checkDaemonPort},
		{"Audio backend", checkAudio},
		{"cava", checkCava},
		{"Secret Service", checkSecretService},
	}
}

var marks = map[Status]string{OK: "✓", Warn: "!", Fail: "✗"}

// Run executes every check, prints the report to w and returns the process
// exit code: 1 if any check failed, else 0. None of the checks need the
// network today, so noNetwork is accepted for the smoke-test contract only.
func Run(w io.Writer, env Env, noNetwork bool) int {
	_ = noNetwork
	code := 0
	for _, c := range Checks() {
		r := c.Run(env)
		fmt.Fprintf(w, "%s %s: %s\n", marks[r.Status], c.Name, r.Detail)
		if r.Status != OK && r.Hint != "" {
			fmt.Fprintf(w, "    fix: %s\n", r.Hint)
		}
		if r.Status == Fail {
			code = 1
		}
	}
	return code
}
