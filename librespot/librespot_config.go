package librespot

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/dubeyKartikay/lazyspotify/core/utils"
	"go.yaml.in/yaml/v3"
)

type LibrespotConfig struct {
	LogLevel        string `yaml:"log_level"`
	ZeroconfEnabled bool   `yaml:"zeroconf_enabled"`
	MprisEnabled    bool   `yaml:"mpris_enabled"`
	AudioBackend    string `yaml:"audio_backend"`
	DeviceName      string `yaml:"device_name"`
	Credentials     struct {
		Type string `yaml:"type"`
	} `yaml:"credentials"`
	Server struct {
		Enabled     bool   `yaml:"enabled"`
		Address     string `yaml:"address"`
		Port        int    `yaml:"port"`
		AllowOrigin string `yaml:"allow_origin"`
		CertFile    string `yaml:"cert_file"`
		KeyFile     string `yaml:"key_file"`
		ImageSize   string `yaml:"image_size"`
	} `yaml:"server"`
}

func GetLibrespotConfigDir() string {
	configDir := utils.SafeGetConfigDir()
	librespotConfigDir := filepath.Join(configDir, "librespot")
	utils.EnsureExists(librespotConfigDir)
	return librespotConfigDir
}

func GetLibrespotConfigFile() string {
	return filepath.Join(GetLibrespotConfigDir(), "config.yml")
}

func InitLibrespotConfig(ctx context.Context) error {
	librespotConfig := makeLibrespotConfig(utils.GetConfig())
	configYaml, err := yaml.Marshal(librespotConfig)
	if err != nil {
		return err
	}
	return os.WriteFile(GetLibrespotConfigFile(), configYaml, 0644)
}

func makeLibrespotConfig(cfg utils.AppConfig) LibrespotConfig {
	var librespotConfig = LibrespotConfig{}

	librespotConfig.LogLevel = daemonLogLevel(cfg.Librespot.Daemon.LogLevel)
	librespotConfig.ZeroconfEnabled = cfg.Librespot.Daemon.ZeroconfEnabled
	librespotConfig.MprisEnabled = mprisEnabledForOS(runtime.GOOS)
	librespotConfig.AudioBackend = audioBackendFor(runtime.GOOS, cfg.Librespot.Daemon.AudioBackend, runCommand)
	librespotConfig.DeviceName = "lazyspotify"
	librespotConfig.Credentials.Type = "device_auth"
	librespotConfig.Server.Enabled = true
	librespotConfig.Server.Address = cfg.Librespot.Host
	librespotConfig.Server.Port = cfg.Librespot.Port
	librespotConfig.Server.AllowOrigin = "*"
	librespotConfig.Server.ImageSize = "small"

	return librespotConfig
}

func daemonLogLevel(raw string) string {
	normalized := strings.ToLower(strings.TrimSpace(raw))
	if normalized == "" {
		return "error"
	}
	return normalized
}

func mprisEnabledForOS(goos string) bool {
	return goos != "darwin"
}

// commandRunner runs a command and reports whether it exited 0.
type commandRunner func(name string, args ...string) error

var runCommand commandRunner = func(name string, args ...string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	return exec.CommandContext(ctx, name, args...).Run()
}

// setCommandRunner swaps runCommand for tests; call the result to restore it.
func setCommandRunner(r commandRunner) func() {
	prev := runCommand
	runCommand = r
	return func() { runCommand = prev }
}

// audioBackendFor picks the daemon's audio backend. darwin is always
// audio-toolbox. Elsewhere configured ("alsa" or "pulseaudio") wins; empty
// or unknown means auto: pulseaudio when `pactl info` succeeds, else alsa.
func audioBackendFor(goos, configured string, run commandRunner) string {
	if goos == "darwin" {
		return "audio-toolbox"
	}
	switch c := strings.ToLower(strings.TrimSpace(configured)); c {
	case "alsa", "pulseaudio":
		return c
	}
	if run("pactl", "info") == nil {
		return "pulseaudio"
	}
	return "alsa"
}

// ResolveAudioBackend is the backend the daemon runs with for cfg: "pulseaudio",
// "alsa" or "audio-toolbox".
func ResolveAudioBackend(cfg utils.AppConfig) string {
	return audioBackendFor(runtime.GOOS, cfg.Librespot.Daemon.AudioBackend, runCommand)
}
