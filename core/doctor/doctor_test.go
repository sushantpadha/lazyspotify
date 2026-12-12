package doctor

import (
	"bytes"
	"errors"
	"flag"
	"os"
	"path/filepath"
	"testing"

	"github.com/dubeyKartikay/lazyspotify/core/auth"
	"github.com/dubeyKartikay/lazyspotify/core/utils"
)

var update = flag.Bool("update", false, "rewrite golden files")

func okEnv() Env {
	cfg := utils.AppConfig{}
	cfg.Auth.ClientID = "abc123"
	cfg.Librespot.Host = "127.0.0.1"
	cfg.Librespot.Port = 4040
	return Env{
		Cfg:          cfg,
		ResolveCmd:   func([]string) ([]string, error) { return []string{"/usr/bin/daemon"}, nil },
		ReadToken:    func() error { return nil },
		LookPath:     func(n string) (string, error) { return "/usr/bin/" + n, nil },
		Stat:         func(string) error { return nil },
		Getenv:       func(string) string { return "/run/user/1000" },
		Dial:         func(string) error { return errors.New("refused") },
		HTTPStatus:   func(string) (int, error) { return 0, errors.New("no") },
		PortOwner:    func(int) string { return "" },
		AudioBackend: func() string { return "pulseaudio" },
		SecretOnBus:  func() (bool, error) { return true, nil },
	}
}

func TestReports(t *testing.T) {
	cases := []struct {
		name string
		mod  func(*Env)
		code int
	}{
		{"all_ok", func(*Env) {}, 0},
		{"no_client_id", func(e *Env) { e.Cfg.Auth.ClientID = "" }, 1},
		{"token_unreadable", func(e *Env) { e.ReadToken = func() error { return errors.New("boom") } }, 1},
		{"token_missing", func(e *Env) { e.ReadToken = func() error { return auth.ErrTokenNotFound } }, 0},
		{"daemon_unresolved", func(e *Env) {
			e.ResolveCmd = func([]string) ([]string, error) { return nil, errors.New("no daemon") }
		}, 1},
		{"daemon_not_executable", func(e *Env) {
			e.LookPath = func(n string) (string, error) {
				if n == "cava" {
					return "/usr/bin/cava", nil
				}
				return "", errors.New("permission denied")
			}
		}, 1},
		{"port_ours", func(e *Env) {
			e.Dial = func(string) error { return nil }
			e.HTTPStatus = func(string) (int, error) { return 200, nil }
		}, 0},
		{"port_taken", func(e *Env) {
			e.Dial = func(string) error { return nil }
			e.PortOwner = func(int) string { return "users:((\"nginx\",pid=1))" }
		}, 1},
		{"audio_missing", func(e *Env) { e.Stat = func(string) error { return os.ErrNotExist } }, 0},
		{"no_cava", func(e *Env) {
			e.LookPath = func(n string) (string, error) {
				if n == "cava" {
					return "", errors.New("nf")
				}
				return "/usr/bin/" + n, nil
			}
		}, 0},
		{"no_secret_service", func(e *Env) { e.SecretOnBus = func() (bool, error) { return false, nil } }, 1},
		{"file_store_skips_secret_service", func(e *Env) {
			e.Cfg.Auth.TokenStore.Backend = "file"
			e.SecretOnBus = func() (bool, error) { return false, nil }
		}, 0},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			env := okEnv()
			c.mod(&env)
			var buf bytes.Buffer
			if code := Run(&buf, env, true); code != c.code {
				t.Errorf("exit code = %d, want %d\n%s", code, c.code, buf.String())
			}
			path := filepath.Join("testdata", c.name+".golden")
			if *update {
				_ = os.MkdirAll("testdata", 0o755)
				_ = os.WriteFile(path, buf.Bytes(), 0o644)
			}
			want, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(want, buf.Bytes()) {
				t.Errorf("report differs from %s:\n%s", path, buf.String())
			}
		})
	}
}
