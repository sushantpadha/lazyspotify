package librespot

import (
	"errors"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/dubeyKartikay/lazyspotify/core/utils"
	"go.yaml.in/yaml/v3"
)

func TestAudioBackendFor(t *testing.T) {
	pactlOK := func(name string, args ...string) error { return nil }
	pactlFails := func(name string, args ...string) error { return errors.New("pactl: not found") }
	tests := []struct {
		name       string
		goos       string
		configured string
		run        commandRunner
		want       string
	}{
		{"auto, pactl works", "linux", "", pactlOK, "pulseaudio"},
		{"auto, pactl fails", "linux", "", pactlFails, "alsa"},
		{"auto on another unix", "freebsd", "", pactlFails, "alsa"},
		{"config alsa beats working pactl", "linux", "alsa", pactlOK, "alsa"},
		{"config pulseaudio beats failing pactl", "linux", "pulseaudio", pactlFails, "pulseaudio"},
		{"config is case and space insensitive", "linux", " PulseAudio ", pactlFails, "pulseaudio"},
		{"unknown config falls back to auto", "linux", "jack", pactlOK, "pulseaudio"},
		{"darwin keeps audio-toolbox", "darwin", "", pactlOK, "audio-toolbox"},
		{"darwin ignores config", "darwin", "alsa", pactlOK, "audio-toolbox"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := audioBackendFor(tt.goos, tt.configured, tt.run); got != tt.want {
				t.Fatalf("audioBackendFor(%q, %q) = %q, want %q", tt.goos, tt.configured, got, tt.want)
			}
		})
	}
}

func TestAudioBackendAutoRunsPactlInfo(t *testing.T) {
	var gotName string
	var gotArgs []string
	audioBackendFor("linux", "", func(name string, args ...string) error {
		gotName, gotArgs = name, args
		return nil
	})
	if gotName != "pactl" || !slices.Equal(gotArgs, []string{"info"}) {
		t.Fatalf("ran %s %v, want pactl info", gotName, gotArgs)
	}
}

func TestAudioBackendConfigSkipsPactl(t *testing.T) {
	audioBackendFor("linux", "alsa", func(string, ...string) error {
		t.Fatal("pactl ran although the backend is configured")
		return nil
	})
}

func TestMakeLibrespotConfigUsesConfiguredAudioBackend(t *testing.T) {
	t.Cleanup(setCommandRunner(func(string, ...string) error { return errors.New("no pactl") }))
	cfg := utils.AppConfig{}
	cfg.Librespot.Daemon.AudioBackend = "pulseaudio"

	got := makeLibrespotConfig(cfg)

	want := "pulseaudio"
	if runtime.GOOS == "darwin" {
		want = "audio-toolbox"
	}
	if got.AudioBackend != want {
		t.Fatalf("makeLibrespotConfig(...).AudioBackend = %q, want %q", got.AudioBackend, want)
	}
}

func TestMprisEnabledForOS(t *testing.T) {
	tests := []struct {
		goos string
		want bool
	}{
		{goos: "linux", want: true},
		{goos: "darwin", want: false},
		{goos: "freebsd", want: true},
	}

	for _, tt := range tests {
		if got := mprisEnabledForOS(tt.goos); got != tt.want {
			t.Fatalf("mprisEnabledForOS(%q) = %t, want %t", tt.goos, got, tt.want)
		}
	}
}

func TestMakeLibrespotConfigUsesConfiguredDaemonLogLevel(t *testing.T) {
	cfg := utils.AppConfig{}
	cfg.Librespot.Host = "127.0.0.1"
	cfg.Librespot.Port = 4040
	cfg.Librespot.Daemon.LogLevel = "WARN"

	got := makeLibrespotConfig(cfg)

	if got.LogLevel != "warn" {
		t.Fatalf("makeLibrespotConfig(...).LogLevel = %q, want %q", got.LogLevel, "warn")
	}
}

func TestMakeLibrespotConfigDefaultsDaemonLogLevelToError(t *testing.T) {
	cfg := utils.AppConfig{}
	cfg.Librespot.Host = "127.0.0.1"
	cfg.Librespot.Port = 4040

	got := makeLibrespotConfig(cfg)

	if got.LogLevel != "error" {
		t.Fatalf("makeLibrespotConfig(...).LogLevel = %q, want %q", got.LogLevel, "error")
	}
}

func TestMakeLibrespotConfigEnablesMprisOnLinux(t *testing.T) {
	cfg := utils.AppConfig{}
	cfg.Librespot.Host = "127.0.0.1"
	cfg.Librespot.Port = 4040

	got := makeLibrespotConfig(cfg)

	if runtime.GOOS == "linux" && !got.MprisEnabled {
		t.Fatal("makeLibrespotConfig(...).MprisEnabled = false, want true on linux")
	}

	if runtime.GOOS != "linux" && got.MprisEnabled {
		t.Fatalf("makeLibrespotConfig(...).MprisEnabled = true, want false on %s", runtime.GOOS)
	}
}

func TestMakeLibrespotConfigUsesDeviceAuthCredentials(t *testing.T) {
	got := makeLibrespotConfig(utils.AppConfig{})

	if got.Credentials.Type != "device_auth" {
		t.Fatalf("makeLibrespotConfig(...).Credentials.Type = %q, want %q", got.Credentials.Type, "device_auth")
	}
	if got.ZeroconfEnabled {
		t.Fatal("makeLibrespotConfig(...).ZeroconfEnabled = true, want false")
	}

	encoded, err := yaml.Marshal(got)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(encoded), "access_token") || strings.Contains(string(encoded), "spotify_token") {
		t.Fatal("config contains legacy OAuth credentials")
	}
}
