package doctor

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"time"

	"github.com/dubeyKartikay/lazyspotify/core/auth"
	"github.com/dubeyKartikay/lazyspotify/core/utils"
	"github.com/dubeyKartikay/lazyspotify/librespot"
	"github.com/godbus/dbus/v5"
)

// Env holds the config and every external probe, so tests can fake them.
type Env struct {
	Cfg          utils.AppConfig
	ResolveCmd   func(configured []string) ([]string, error)
	ReadToken    func() error // nil or auth.ErrTokenNotFound when readable
	LookPath     func(name string) (string, error)
	Stat         func(path string) error
	Getenv       func(key string) string
	Dial         func(addr string) error
	HTTPStatus   func(url string) (int, error)
	PortOwner    func(port int) string // best effort, "" if unknown
	AudioBackend func() string
	SecretOnBus  func() (bool, error)
}

// RealEnv probes the real system with the loaded app config.
func RealEnv() Env {
	cfg := utils.GetConfig()
	return Env{
		Cfg:        cfg,
		ResolveCmd: utils.ResolveLibrespotDaemonCmd,
		ReadToken: func() error {
			store, err := auth.NewTokenStoreFromConfig(cfg)
			if err != nil {
				return err
			}
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			_, err = store.Get(ctx, cfg.AuthTokenKey())
			return err
		},
		LookPath: exec.LookPath,
		Stat:     func(p string) error { _, err := os.Stat(p); return err },
		Getenv:   os.Getenv,
		Dial: func(addr string) error {
			c, err := net.DialTimeout("tcp", addr, 2*time.Second)
			if err == nil {
				c.Close()
			}
			return err
		},
		HTTPStatus: func(url string) (int, error) {
			resp, err := (&http.Client{Timeout: 2 * time.Second}).Get(url)
			if err != nil {
				return 0, err
			}
			resp.Body.Close()
			return resp.StatusCode, nil
		},
		PortOwner: func(port int) string {
			out, err := exec.Command("ss", "-ltnpH", fmt.Sprintf("sport = :%d", port)).Output()
			if err != nil {
				return ""
			}
			return string(out)
		},
		AudioBackend: func() string { return librespot.ResolveAudioBackend(cfg) },
		SecretOnBus: func() (bool, error) {
			conn, err := dbus.ConnectSessionBus()
			if err != nil {
				return false, err
			}
			defer conn.Close()
			return nameHasOwner(conn, "org.freedesktop.secrets")
		},
	}
}

func nameHasOwner(conn *dbus.Conn, name string) (bool, error) {
	var has bool
	err := conn.BusObject().Call("org.freedesktop.DBus.NameHasOwner", 0, name).Store(&has)
	return has, err
}
