package doctor

import (
	"errors"
	"fmt"
	"net"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/dubeyKartikay/lazyspotify/core/auth"
	"github.com/dubeyKartikay/lazyspotify/core/utils"
)

func checkClientID(e Env) Result {
	id := e.Cfg.SpotifyClientID()
	if id == "" || id == "your_spotify_app_client_id" {
		return Result{Fail, "auth.client_id is not set", "set auth.client_id in config.yml; see " + utils.SpotifyClientIDHelpURL}
	}
	return Result{OK, "auth.client_id is set", ""}
}

func checkTokenStore(e Env) Result {
	backend := utils.NormalizeTokenStoreBackend(e.Cfg.Auth.TokenStore.Backend)
	err := e.ReadToken()
	switch {
	case err == nil:
		return Result{OK, backend + " store holds a saved login", ""}
	case errors.Is(err, auth.ErrTokenNotFound):
		return Result{Warn, backend + " store is readable but holds no login yet", "start lazyspotify and log in"}
	default:
		return Result{Fail, fmt.Sprintf("%s store unreadable: %v", backend, err),
			`check auth.token-store settings, or set auth.token-store.backend to "file"`}
	}
}

func checkDaemonBinary(e Env) Result {
	cmd, err := e.ResolveCmd(e.Cfg.Librespot.Daemon.Cmd)
	if err != nil {
		return Result{Fail, err.Error(), "set librespot.daemon.cmd in config.yml or reinstall the package"}
	}
	// The daemon has no --version flag, so only check that it can be run.
	path, err := e.LookPath(cmd[0])
	if err != nil {
		return Result{Fail, fmt.Sprintf("%s is not an executable file: %v", cmd[0], err), "reinstall the daemon or fix librespot.daemon.cmd"}
	}
	return Result{OK, "daemon found at " + path, ""}
}

func checkDaemonPort(e Env) Result {
	host, port := e.Cfg.Librespot.Host, e.Cfg.Librespot.Port
	addr := net.JoinHostPort(host, strconv.Itoa(port))
	if e.Dial(addr) != nil {
		return Result{OK, addr + " is free", ""}
	}
	if st, err := e.HTTPStatus("http://" + addr + "/"); err == nil && st == 200 {
		return Result{OK, addr + " is held by a running daemon", ""}
	}
	detail := addr + " is in use by another program"
	if o := strings.TrimSpace(e.PortOwner(port)); o != "" {
		detail += ": " + o
	}
	return Result{Fail, detail, "stop that program or change librespot.port in config.yml"}
}

func checkAudio(e Env) Result {
	backend := e.AudioBackend()
	var path, hint string
	switch backend {
	case "alsa":
		path, hint = "/dev/snd", "install ALSA and make sure your user is in the audio group"
	case "pulseaudio":
		dir := e.Getenv("XDG_RUNTIME_DIR")
		path, hint = filepath.Join(dir, "pulse", "native"), "start PulseAudio or PipeWire (pipewire-pulse)"
	default:
		return Result{OK, backend + " backend, couldn't verify", ""}
	}
	if err := e.Stat(path); err != nil {
		return Result{Warn, fmt.Sprintf("%s backend: couldn't verify, %s is missing", backend, path), hint}
	}
	return Result{OK, fmt.Sprintf("%s backend, %s present (couldn't verify playback)", backend, path), ""}
}

func checkCava(e Env) Result {
	p, err := e.LookPath("cava")
	if err != nil {
		return Result{Warn, "cava not found; the visualizer will be empty", "install cava (apt install cava)"}
	}
	return Result{OK, p, ""}
}

func checkSecretService(e Env) Result {
	if utils.NormalizeTokenStoreBackend(e.Cfg.Auth.TokenStore.Backend) != utils.TokenStoreBackendKeyring {
		return Result{OK, "not needed, token store is not the keyring", ""}
	}
	has, err := e.SecretOnBus()
	if err != nil || !has {
		d := "no Secret Service on D-Bus"
		if err != nil {
			d += ": " + err.Error()
		}
		return Result{Fail, d, `start gnome-keyring or KWallet, or set auth.token-store.backend to "file"`}
	}
	return Result{OK, "org.freedesktop.secrets is on D-Bus", ""}
}
