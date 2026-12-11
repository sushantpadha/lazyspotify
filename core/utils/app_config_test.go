package utils

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/spf13/viper"
)

func TestAppConfigSpotifyClientIDPrefersAuthClientID(t *testing.T) {
	cfg := AppConfig{}
	cfg.Auth.ClientID = "auth-client-id"

	if got := cfg.SpotifyClientID(); got != "auth-client-id" {
		t.Fatalf("SpotifyClientID() = %q, want %q", got, "auth-client-id")
	}
}

func TestAppConfigSpotifyClientIDTrimsWhitespace(t *testing.T) {
	cfg := AppConfig{}
	cfg.Auth.ClientID = " auth-client-id "

	if got := cfg.SpotifyClientID(); got != "auth-client-id" {
		t.Fatalf("SpotifyClientID() = %q, want %q", got, "auth-client-id")
	}
}

func TestValidateStartupConfigRequiresSpotifyClientID(t *testing.T) {
	err := validateStartupConfig(AppConfig{})
	if err == nil {
		t.Fatal("validateStartupConfig() returned nil, want error")
	}
	want := "missing required config value `auth.client_id`"
	if got := err.Error(); !strings.HasPrefix(got, want) {
		t.Fatalf("validateStartupConfig() error = %q, want prefix %q", got, want)
	}
}

func TestValidateStartupConfigAcceptsConfiguredSpotifyClientID(t *testing.T) {
	cfg := AppConfig{}
	cfg.Auth.ClientID = "configured-client-id"
	cfg.Auth.TokenStore.Key = "token-v2"

	if err := validateStartupConfig(cfg); err != nil {
		t.Fatalf("validateStartupConfig() error = %v, want nil", err)
	}
}

func TestValidateStartupConfigRejectsPlaceholderSpotifyClientID(t *testing.T) {
	cfg := AppConfig{}
	cfg.Auth.ClientID = spotifyClientIDPlaceholder

	err := validateStartupConfig(cfg)
	if err == nil {
		t.Fatal("validateStartupConfig() returned nil, want error")
	}
	want := "missing required config value `auth.client_id`"
	if got := err.Error(); !strings.HasPrefix(got, want) {
		t.Fatalf("validateStartupConfig() error = %q, want prefix %q", got, want)
	}
}

func TestGetDefaultAppConfigUsesErrorLogLevels(t *testing.T) {
	cfg := getDefaultAppConfig()

	if got := cfg.LogLevel; got != "ERROR" {
		t.Fatalf("getDefaultAppConfig().LogLevel = %q, want %q", got, "ERROR")
	}
	if got := cfg.Librespot.Daemon.LogLevel; got != "ERROR" {
		t.Fatalf("getDefaultAppConfig().Librespot.Daemon.LogLevel = %q, want %q", got, "ERROR")
	}
}

func TestGetDefaultAppConfigVolumeStepIsPercentage(t *testing.T) {
	cfg := getDefaultAppConfig()

	if got := cfg.Librespot.VolumeStep; got != 20 {
		t.Fatalf("getDefaultAppConfig().Librespot.VolumeStep = %d, want 20", got)
	}
}

func TestLoadConfigCreatesConfigYMLWhenMissing(t *testing.T) {
	homeDir := t.TempDir()
	t.Setenv("HOME", homeDir)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(homeDir, ".config"))

	cfg, err := LoadConfig()
	if err != nil {
		t.Fatalf("LoadConfig() error = %v, want nil", err)
	}

	configPath := filepath.Join(getConfigDir(), appConfigFileName)
	got, err := os.ReadFile(configPath)
	if err != nil {
		t.Fatalf("os.ReadFile(%q) error = %v, want nil", configPath, err)
	}
	if string(got) != defaultAppConfigFileContent {
		t.Fatalf("config file contents = %q, want %q", string(got), defaultAppConfigFileContent)
	}
	if cfg.Auth.ClientID != spotifyClientIDPlaceholder {
		t.Fatalf("LoadConfig().Auth.ClientID = %q, want %q", cfg.Auth.ClientID, spotifyClientIDPlaceholder)
	}
}

func TestLoadConfigUsesExistingConfigYML(t *testing.T) {
	homeDir := t.TempDir()
	t.Setenv("HOME", homeDir)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(homeDir, ".config"))

	configDir := getConfigDir()
	if err := EnsureExists(configDir); err != nil {
		t.Fatalf("EnsureExists(%q) error = %v, want nil", configDir, err)
	}

	configPath := filepath.Join(configDir, appConfigFileName)
	wantConfig := "auth:\n  client_id: existing-client-id\n"
	if err := os.WriteFile(configPath, []byte(wantConfig), 0644); err != nil {
		t.Fatalf("os.WriteFile(%q) error = %v, want nil", configPath, err)
	}

	cfg, err := LoadConfig()
	if err != nil {
		t.Fatalf("LoadConfig() error = %v, want nil", err)
	}
	if cfg.Auth.ClientID != "existing-client-id" {
		t.Fatalf("LoadConfig().Auth.ClientID = %q, want %q", cfg.Auth.ClientID, "existing-client-id")
	}

	got, err := os.ReadFile(configPath)
	if err != nil {
		t.Fatalf("os.ReadFile(%q) error = %v, want nil", configPath, err)
	}
	if string(got) != wantConfig {
		t.Fatalf("config file contents = %q, want %q", string(got), wantConfig)
	}
}

func TestNormalizeTokenStoreBackend(t *testing.T) {
	tests := []struct {
		in   string
		want string
	}{
		{in: "", want: TokenStoreBackendKeyring},
		{in: "  ", want: TokenStoreBackendKeyring},
		{in: "keyring", want: TokenStoreBackendKeyring},
		{in: "FILE", want: TokenStoreBackendFile},
		{in: " Command ", want: TokenStoreBackendCommand},
	}

	for _, tt := range tests {
		t.Run(tt.in, func(t *testing.T) {
			if got := NormalizeTokenStoreBackend(tt.in); got != tt.want {
				t.Fatalf("NormalizeTokenStoreBackend(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}

func TestSupportedTokenStoreBackendsIsACopy(t *testing.T) {
	backends := SupportedTokenStoreBackends()
	backends[0] = "mutated"

	if got := SupportedTokenStoreBackends()[0]; got != TokenStoreBackendKeyring {
		t.Fatalf("SupportedTokenStoreBackends()[0] = %q, want %q after mutating a previous copy", got, TokenStoreBackendKeyring)
	}
}

func TestGetDefaultAppConfigUsesSystemKeyring(t *testing.T) {
	cfg := getDefaultAppConfig()

	if got := cfg.Auth.TokenStore.Backend; got != TokenStoreBackendKeyring {
		t.Fatalf("Auth.TokenStore.Backend = %q, want %q", got, TokenStoreBackendKeyring)
	}
	if got := cfg.Auth.TokenStore.Command.Timeout; got != defaultTokenStoreCommandTimeout {
		t.Fatalf("Auth.TokenStore.Command.Timeout = %d, want %d", got, defaultTokenStoreCommandTimeout)
	}
	if got := cfg.Auth.TokenStore.Key; got != "" {
		t.Fatalf("Auth.TokenStore.Key = %q, want empty (the resolver owns the default)", got)
	}
	if got := cfg.AuthTokenKey(); got != defaultTokenKey {
		t.Fatalf("AuthTokenKey() = %q, want %q", got, defaultTokenKey)
	}
}

func TestValidateStartupConfigAcceptsTokenStoreBackends(t *testing.T) {
	fileCfg := validConfig()
	fileCfg.Auth.TokenStore.Backend = TokenStoreBackendFile
	if err := validateStartupConfig(fileCfg); err != nil {
		t.Fatalf("validateStartupConfig(file) error = %v, want nil", err)
	}

	commandCfg := validConfig()
	commandCfg.Auth.TokenStore.Backend = TokenStoreBackendCommand
	commandCfg.Auth.TokenStore.Command.Get = []string{"pass", "show", "lazyspotify/token"}
	commandCfg.Auth.TokenStore.Command.Set = []string{"pass", "insert", "-m", "-f", "lazyspotify/token"}
	if err := validateStartupConfig(commandCfg); err != nil {
		t.Fatalf("validateStartupConfig(command) error = %v, want nil", err)
	}
}

func TestValidateStartupConfigRejectsUnknownTokenStoreBackend(t *testing.T) {
	cfg := validConfig()
	cfg.Auth.TokenStore.Backend = "carrier-pigeon"

	err := validateStartupConfig(cfg)
	if err == nil {
		t.Fatal("validateStartupConfig() = nil, want error")
	}
	if !strings.Contains(err.Error(), "auth.token-store.backend") {
		t.Fatalf("validateStartupConfig() = %q, want auth.token-store.backend context", err.Error())
	}
}

func TestValidateStartupConfigRejectsIncompleteCommandTokenStore(t *testing.T) {
	cfg := validConfig()
	cfg.Auth.TokenStore.Backend = TokenStoreBackendCommand

	err := validateStartupConfig(cfg)
	if err == nil {
		t.Fatal("validateStartupConfig() = nil, want error")
	}
	if !strings.Contains(err.Error(), "auth.token-store.command.get") {
		t.Fatalf("validateStartupConfig() = %q, want missing get command context", err.Error())
	}

	cfg.Auth.TokenStore.Command.Get = []string{"pass", "show", "lazyspotify/token"}
	err = validateStartupConfig(cfg)
	if err == nil {
		t.Fatal("validateStartupConfig() = nil, want error")
	}
	if !strings.Contains(err.Error(), "auth.token-store.command.set") {
		t.Fatalf("validateStartupConfig() = %q, want missing set command context", err.Error())
	}
}

func TestLoadConfigReadsTokenStoreSettings(t *testing.T) {
	homeDir := t.TempDir()
	t.Setenv("HOME", homeDir)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(homeDir, ".config"))

	configDir := getConfigDir()
	if err := EnsureExists(configDir); err != nil {
		t.Fatalf("EnsureExists(%q) error = %v, want nil", configDir, err)
	}
	configPath := filepath.Join(configDir, appConfigFileName)
	wantConfig := strings.Join([]string{
		"auth:",
		"  client_id: existing-client-id",
		"  token-store:",
		"    backend: command",
		"    command:",
		"      get:",
		"        - pass",
		"        - show",
		"        - lazyspotify/token",
		"      set:",
		"        - pass",
		"        - insert",
		"        - -m",
		"        - -f",
		"        - lazyspotify/token",
		"      timeout: 25",
		"",
	}, "\n")
	if err := os.WriteFile(configPath, []byte(wantConfig), 0644); err != nil {
		t.Fatalf("os.WriteFile(%q) error = %v, want nil", configPath, err)
	}

	cfg, err := LoadConfig()
	if err != nil {
		t.Fatalf("LoadConfig() error = %v, want nil", err)
	}
	if got := cfg.Auth.TokenStore.Backend; got != TokenStoreBackendCommand {
		t.Fatalf("Auth.TokenStore.Backend = %q, want %q", got, TokenStoreBackendCommand)
	}
	wantGet := "pass show lazyspotify/token"
	if got := strings.Join(cfg.Auth.TokenStore.Command.Get, " "); got != wantGet {
		t.Fatalf("Auth.TokenStore.Command.Get = %q, want %q", got, wantGet)
	}
	wantSet := "pass insert -m -f lazyspotify/token"
	if got := strings.Join(cfg.Auth.TokenStore.Command.Set, " "); got != wantSet {
		t.Fatalf("Auth.TokenStore.Command.Set = %q, want %q", got, wantSet)
	}
	if got := cfg.Auth.TokenStore.Command.Timeout; got != 25 {
		t.Fatalf("Auth.TokenStore.Command.Timeout = %d, want 25", got)
	}
}

func TestLoadConfigAllowsTokenStoreBackendEnvOverride(t *testing.T) {
	homeDir := t.TempDir()
	t.Setenv("HOME", homeDir)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(homeDir, ".config"))
	t.Setenv("AUTH_TOKEN_STORE_BACKEND", "file")

	cfg, err := LoadConfig()
	if err != nil {
		t.Fatalf("LoadConfig() error = %v, want nil", err)
	}
	if got := cfg.Auth.TokenStore.Backend; got != TokenStoreBackendFile {
		t.Fatalf("Auth.TokenStore.Backend = %q, want %q", got, TokenStoreBackendFile)
	}
}

func TestLoadConfigAllowsTokenStoreFilePathEnvOverride(t *testing.T) {
	homeDir := t.TempDir()
	t.Setenv("HOME", homeDir)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(homeDir, ".config"))
	want := filepath.Join(homeDir, "elsewhere", "token.json")
	t.Setenv("AUTH_TOKEN_STORE_FILE_PATH", want)

	cfg, err := LoadConfig()
	if err != nil {
		t.Fatalf("LoadConfig() error = %v, want nil", err)
	}
	if got := cfg.Auth.TokenStore.File.Path; got != want {
		t.Fatalf("Auth.TokenStore.File.Path = %q, want %q", got, want)
	}
}

func TestLoadConfigAllowsTokenStoreCommandEnvOverrides(t *testing.T) {
	homeDir := t.TempDir()
	t.Setenv("HOME", homeDir)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(homeDir, ".config"))
	t.Setenv("AUTH_TOKEN_STORE_COMMAND_TIMEOUT", "42")

	cfg, err := LoadConfig()
	if err != nil {
		t.Fatalf("LoadConfig() error = %v, want nil", err)
	}
	if got := cfg.Auth.TokenStore.Command.Timeout; got != 42 {
		t.Fatalf("Auth.TokenStore.Command.Timeout = %d, want 42", got)
	}
}

func TestLoadConfigSplitsCommandEnvIntoArgv(t *testing.T) {
	tests := []struct {
		name string
		env  string
		want []string
	}{
		{
			name: "space separated",
			env:  "pass show lazyspotify/token",
			want: []string{"pass", "show", "lazyspotify/token"},
		},
		{
			name: "quoted arguments keep spaces",
			env:  `pass insert -m -f "lazyspotify/work token"`,
			want: []string{"pass", "insert", "-m", "-f", "lazyspotify/work token"},
		},
		{
			name: "single quotes",
			env:  `cmd 'one two' three`,
			want: []string{"cmd", "one two", "three"},
		},
		{
			name: "escaped space",
			env:  `cmd one\ two three`,
			want: []string{"cmd", "one two", "three"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			homeDir := t.TempDir()
			t.Setenv("HOME", homeDir)
			t.Setenv("XDG_CONFIG_HOME", filepath.Join(homeDir, ".config"))
			t.Setenv("AUTH_TOKEN_STORE_BACKEND", "command")
			t.Setenv("AUTH_TOKEN_STORE_COMMAND_GET", tt.env)
			t.Setenv("AUTH_TOKEN_STORE_COMMAND_SET", `sh -c "cat > /dev/null"`)

			cfg, err := LoadConfig()
			if err != nil {
				t.Fatalf("LoadConfig() error = %v, want nil", err)
			}
			if got := strings.Join(cfg.Auth.TokenStore.Command.Get, "\x00"); got != strings.Join(tt.want, "\x00") {
				t.Fatalf("Command.Get = %#v, want %#v", cfg.Auth.TokenStore.Command.Get, tt.want)
			}
		})
	}
}

func TestLoadConfigSplitsCommandStringFromYAML(t *testing.T) {
	homeDir := t.TempDir()
	t.Setenv("HOME", homeDir)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(homeDir, ".config"))

	configDir := getConfigDir()
	if err := EnsureExists(configDir); err != nil {
		t.Fatalf("EnsureExists(%q) error = %v, want nil", configDir, err)
	}
	configPath := filepath.Join(configDir, appConfigFileName)
	config := strings.Join([]string{
		"auth:",
		"  client_id: existing-client-id",
		"  token-store:",
		"    backend: command",
		"    command:",
		"      get: pass show lazyspotify/token",
		"      set: pass insert -m -f lazyspotify/token",
		"",
	}, "\n")
	if err := os.WriteFile(configPath, []byte(config), 0644); err != nil {
		t.Fatalf("os.WriteFile(%q) error = %v, want nil", configPath, err)
	}

	cfg, err := LoadConfig()
	if err != nil {
		t.Fatalf("LoadConfig() error = %v, want nil", err)
	}
	want := "pass show lazyspotify/token"
	if got := strings.Join(cfg.Auth.TokenStore.Command.Get, " "); got != want {
		t.Fatalf("Command.Get = %q, want %q split into argv", got, want)
	}
}

func TestLoadConfigRejectsUnbalancedCommandEnvQuotes(t *testing.T) {
	homeDir := t.TempDir()
	t.Setenv("HOME", homeDir)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(homeDir, ".config"))
	t.Setenv("AUTH_TOKEN_STORE_BACKEND", "command")
	t.Setenv("AUTH_TOKEN_STORE_COMMAND_GET", `pass "show`)
	t.Setenv("AUTH_TOKEN_STORE_COMMAND_SET", "pass insert")

	_, err := LoadConfig()
	if err == nil {
		t.Fatal("LoadConfig() = nil error, want unbalanced quote error")
	}
	if !strings.Contains(err.Error(), "unbalanced") {
		t.Fatalf("LoadConfig() = %q, want quote context", err.Error())
	}
}

func TestValidateTokenStoreConfigRejectsBadFilePaths(t *testing.T) {
	for _, path := range []string{"~", "~/", "~other/token.json", "/var/lib/lazyspotify/"} {
		cfg := validConfig()
		cfg.Auth.TokenStore.Backend = TokenStoreBackendFile
		cfg.Auth.TokenStore.File.Path = path

		err := validateStartupConfig(cfg)
		if err == nil {
			t.Fatalf("validateStartupConfig(path=%q) = nil error, want error", path)
		}
		if !strings.Contains(err.Error(), "auth.token-store.file.path") {
			t.Fatalf("validateStartupConfig(path=%q) = %q, want the config key", path, err.Error())
		}
	}
}

func TestValidateTokenStoreConfigRejectsNonPositiveNotFoundExitCode(t *testing.T) {
	for _, code := range []int{-1, 0} {
		cfg := validConfig()
		cfg.Auth.TokenStore.Backend = TokenStoreBackendCommand
		cfg.Auth.TokenStore.Command.Get = []string{"pass", "show", "lazyspotify/token"}
		cfg.Auth.TokenStore.Command.Set = []string{"pass", "insert", "-m", "-f", "lazyspotify/token"}
		cfg.Auth.TokenStore.Command.NotFoundExitCodes = []int{code}

		err := validateStartupConfig(cfg)
		if err == nil {
			t.Fatalf("validateStartupConfig(code=%d) = nil error, want error", code)
		}
		if !strings.Contains(err.Error(), "not-found-exit-codes") || !strings.Contains(err.Error(), "positive") {
			t.Fatalf("validateStartupConfig(code=%d) = %q, want the config key and positive-code guidance", code, err.Error())
		}
	}
}

func TestLoadConfigReadsTokenStoreKeyAndExitCodes(t *testing.T) {
	homeDir := t.TempDir()
	t.Setenv("HOME", homeDir)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(homeDir, ".config"))

	configDir := getConfigDir()
	if err := EnsureExists(configDir); err != nil {
		t.Fatalf("EnsureExists(%q) error = %v, want nil", configDir, err)
	}
	configPath := filepath.Join(configDir, appConfigFileName)
	config := strings.Join([]string{
		"auth:",
		"  client_id: existing-client-id",
		"  token-store:",
		"    backend: command",
		"    key: custom-key",
		"    command:",
		"      get: [pass, show, lazyspotify/token]",
		"      set: [pass, insert, -m, -f, lazyspotify/token]",
		"      not-found-exit-codes: [1, 3]",
		"",
	}, "\n")
	if err := os.WriteFile(configPath, []byte(config), 0644); err != nil {
		t.Fatalf("os.WriteFile(%q) error = %v, want nil", configPath, err)
	}

	cfg, err := LoadConfig()
	if err != nil {
		t.Fatalf("LoadConfig() error = %v, want nil", err)
	}
	if got := cfg.AuthTokenKey(); got != "custom-key" {
		t.Fatalf("AuthTokenKey() = %q, want %q", got, "custom-key")
	}
	if got := cfg.Auth.TokenStore.Command.NotFoundExitCodes; len(got) != 2 || got[0] != 1 || got[1] != 3 {
		t.Fatalf("NotFoundExitCodes = %v, want [1 3]", got)
	}
}

func TestAuthTokenKeyResolution(t *testing.T) {
	cfg := AppConfig{}
	if got := cfg.AuthTokenKey(); got != defaultTokenKey {
		t.Fatalf("AuthTokenKey() = %q, want the default %q", got, defaultTokenKey)
	}

	cfg.Auth.Keyring.Key = "legacy-key"
	if got := cfg.AuthTokenKey(); got != "legacy-key" {
		t.Fatalf("AuthTokenKey() = %q, want %q from the deprecated key", got, "legacy-key")
	}

	cfg.Auth.TokenStore.Key = "canonical-key"
	if got := cfg.AuthTokenKey(); got != "canonical-key" {
		t.Fatalf("AuthTokenKey() = %q, want %q to prefer the canonical key", got, "canonical-key")
	}
}

func TestLoadConfigAllowsNotFoundExitCodesEnvOverride(t *testing.T) {
	homeDir := t.TempDir()
	t.Setenv("HOME", homeDir)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(homeDir, ".config"))
	t.Setenv("AUTH_TOKEN_STORE_COMMAND_NOT_FOUND_EXIT_CODES", "1,3")

	cfg, err := LoadConfig()
	if err != nil {
		t.Fatalf("LoadConfig() error = %v, want nil", err)
	}
	got := cfg.Auth.TokenStore.Command.NotFoundExitCodes
	if len(got) != 2 || got[0] != 1 || got[1] != 3 {
		t.Fatalf("NotFoundExitCodes = %v, want [1 3]", got)
	}
}

func TestLoadConfigAppliesDeprecatedKeyringKeyAlias(t *testing.T) {
	homeDir := t.TempDir()
	t.Setenv("HOME", homeDir)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(homeDir, ".config"))

	configDir := getConfigDir()
	if err := EnsureExists(configDir); err != nil {
		t.Fatalf("EnsureExists(%q) error = %v, want nil", configDir, err)
	}
	config := strings.Join([]string{
		"auth:",
		"  client_id: existing-client-id",
		"  keyring:",
		"    key: legacy-key",
		"",
	}, "\n")
	if err := os.WriteFile(filepath.Join(configDir, appConfigFileName), []byte(config), 0644); err != nil {
		t.Fatalf("os.WriteFile() error = %v, want nil", err)
	}

	cfg, err := LoadConfig()
	if err != nil {
		t.Fatalf("LoadConfig() error = %v, want nil", err)
	}
	if got := cfg.AuthTokenKey(); got != "legacy-key" {
		t.Fatalf("AuthTokenKey() = %q, want %q from the deprecated alias", got, "legacy-key")
	}
}

func TestLoadConfigCanonicalTokenKeyWinsOverAlias(t *testing.T) {
	homeDir := t.TempDir()
	t.Setenv("HOME", homeDir)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(homeDir, ".config"))

	configDir := getConfigDir()
	if err := EnsureExists(configDir); err != nil {
		t.Fatalf("EnsureExists(%q) error = %v, want nil", configDir, err)
	}
	config := strings.Join([]string{
		"auth:",
		"  client_id: existing-client-id",
		"  keyring:",
		"    key: legacy-key",
		"  token-store:",
		"    key: canonical-key",
		"",
	}, "\n")
	if err := os.WriteFile(filepath.Join(configDir, appConfigFileName), []byte(config), 0644); err != nil {
		t.Fatalf("os.WriteFile() error = %v, want nil", err)
	}

	cfg, err := LoadConfig()
	if err != nil {
		t.Fatalf("LoadConfig() error = %v, want nil", err)
	}
	if got := cfg.AuthTokenKey(); got != "canonical-key" {
		t.Fatalf("AuthTokenKey() = %q, want %q", got, "canonical-key")
	}
}

func TestLoadConfigAppliesDeprecatedKeyringKeyEnvAlias(t *testing.T) {
	homeDir := t.TempDir()
	t.Setenv("HOME", homeDir)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(homeDir, ".config"))
	t.Setenv("AUTH_KEYRING_KEY", "legacy-env-key")

	cfg, err := LoadConfig()
	if err != nil {
		t.Fatalf("LoadConfig() error = %v, want nil", err)
	}
	if got := cfg.AuthTokenKey(); got != "legacy-env-key" {
		t.Fatalf("AuthTokenKey() = %q, want %q from AUTH_KEYRING_KEY", got, "legacy-env-key")
	}
}

func TestLoadConfigReportsIntegerParseErrors(t *testing.T) {
	homeDir := t.TempDir()
	t.Setenv("HOME", homeDir)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(homeDir, ".config"))
	t.Setenv("AUTH_TOKEN_STORE_COMMAND_NOT_FOUND_EXIT_CODES", "one")

	_, err := LoadConfig()
	if err == nil {
		t.Fatal("LoadConfig() = nil error, want integer parse error")
	}
	if !strings.Contains(err.Error(), "failed to parse config") || !strings.Contains(err.Error(), "invalid integer") {
		t.Fatalf("LoadConfig() = %q, want parse context", err.Error())
	}
}

func TestLoadConfigAllowsTokenStoreKeyEnvOverride(t *testing.T) {
	homeDir := t.TempDir()
	t.Setenv("HOME", homeDir)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(homeDir, ".config"))
	t.Setenv("AUTH_TOKEN_STORE_KEY", "env-key")

	cfg, err := LoadConfig()
	if err != nil {
		t.Fatalf("LoadConfig() error = %v, want nil", err)
	}
	if got := cfg.AuthTokenKey(); got != "env-key" {
		t.Fatalf("AuthTokenKey() = %q, want %q", got, "env-key")
	}
}

func validConfig() AppConfig {
	cfg := getDefaultAppConfig()
	cfg.Auth.ClientID = "configured-client-id"
	return cfg
}

func writeTestConfig(t *testing.T, content string) {
	t.Helper()
	homeDir := t.TempDir()
	t.Setenv("HOME", homeDir)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(homeDir, ".config"))
	if content == "" {
		return
	}
	if err := EnsureExists(getConfigDir()); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(getConfigDir(), appConfigFileName), []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
}

func TestLoadConfigHeadlineDefaults(t *testing.T) {
	writeTestConfig(t, "")
	cfg, err := LoadConfig()
	if err != nil {
		t.Fatal(err)
	}
	if !cfg.History.Enabled || cfg.History.MaxEntries != 500 || !cfg.Session.Resume ||
		!cfg.Visualizer.Enabled || cfg.Visualizer.FPS != 20 {
		t.Fatalf("headline defaults = %+v %+v %+v", cfg.History, cfg.Session, cfg.Visualizer)
	}
	got, _ := os.ReadFile(filepath.Join(getConfigDir(), appConfigFileName))
	for _, k := range []string{"history:", "max_entries: 500", "session:", "resume: true", "visualizer:", "fps: 20"} {
		if !strings.Contains(string(got), k) {
			t.Fatalf("default config file missing %q:\n%s", k, got)
		}
	}
}

func TestLoadConfigHeadlineOverrides(t *testing.T) {
	writeTestConfig(t, "history:\n  enabled: false\n  max_entries: 7\nsession:\n  resume: false\nvisualizer:\n  enabled: false\n  fps: 12\n")
	cfg, err := LoadConfig()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.History.Enabled || cfg.History.MaxEntries != 7 || cfg.Session.Resume ||
		cfg.Visualizer.Enabled || cfg.Visualizer.FPS != 12 {
		t.Fatalf("headline overrides = %+v %+v %+v", cfg.History, cfg.Session, cfg.Visualizer)
	}
}

func TestLoadConfigClampsVisualizerFPS(t *testing.T) {
	for _, tt := range []struct{ in, want int }{{0, 1}, {-5, 1}, {1, 1}, {30, 30}, {120, 30}} {
		writeTestConfig(t, fmt.Sprintf("visualizer:\n  fps: %d\n", tt.in))
		cfg, err := LoadConfig()
		if err != nil {
			t.Fatal(err)
		}
		if cfg.Visualizer.FPS != tt.want {
			t.Errorf("fps %d -> %d, want %d", tt.in, cfg.Visualizer.FPS, tt.want)
		}
	}
}

func TestSetConfigRestores(t *testing.T) {
	before := GetConfig()
	t.Run("override", func(t *testing.T) {
		cfg := GetConfig()
		cfg.History.MaxEntries = 3
		t.Cleanup(SetConfig(cfg))
		if got := GetConfig().History.MaxEntries; got != 3 {
			t.Fatalf("GetConfig().History.MaxEntries = %d, want 3", got)
		}
	})
	if got := GetConfig(); got.History.MaxEntries != before.History.MaxEntries {
		t.Fatalf("config not restored: max_entries = %d, want %d", got.History.MaxEntries, before.History.MaxEntries)
	}
}

func TestLoadConfigLyrics(t *testing.T) {
	writeTestConfig(t, "")
	cfg, err := LoadConfig()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Lyrics.Enabled || cfg.Lyrics.Provider != "lrclib" {
		t.Fatalf("lyrics defaults = %+v", cfg.Lyrics)
	}
	writeTestConfig(t, "lyrics:\n  enabled: false\n  provider: other\n")
	if cfg, err = LoadConfig(); err != nil {
		t.Fatal(err)
	}
	if cfg.Lyrics.Enabled || cfg.Lyrics.Provider != "other" {
		t.Fatalf("lyrics overrides = %+v", cfg.Lyrics)
	}
}

func TestLoadConfigReadsDaemonAudioBackend(t *testing.T) {
	homeDir := t.TempDir()
	t.Setenv("HOME", homeDir)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(homeDir, ".config"))
	configDir := getConfigDir()
	if err := EnsureExists(configDir); err != nil {
		t.Fatal(err)
	}
	cfg, err := LoadConfig()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Librespot.Daemon.AudioBackend != "" {
		t.Fatalf("default audio_backend = %q, want auto (empty)", cfg.Librespot.Daemon.AudioBackend)
	}

	yaml := "auth:\n  client_id: existing-client-id\nlibrespot:\n  daemon:\n    audio_backend: pulseaudio\n"
	if err := os.WriteFile(filepath.Join(configDir, appConfigFileName), []byte(yaml), 0644); err != nil {
		t.Fatal(err)
	}
	if cfg, err = LoadConfig(); err != nil {
		t.Fatal(err)
	}
	if cfg.Librespot.Daemon.AudioBackend != "pulseaudio" {
		t.Fatalf("audio_backend = %q, want pulseaudio", cfg.Librespot.Daemon.AudioBackend)
	}
}

func TestLoadConfigThemeDefaults(t *testing.T) {
	writeTestConfig(t, "")
	cfg, err := LoadConfig()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Theme.Name != ThemeDefault || len(cfg.Theme.Colors) != 0 {
		t.Fatalf("theme defaults = %+v", cfg.Theme)
	}
	got, _ := os.ReadFile(filepath.Join(getConfigDir(), appConfigFileName))
	if !strings.Contains(string(got), "theme:\n  name: default\n") {
		t.Fatalf("default config file missing theme:\n%s", got)
	}
}

func TestLoadConfigThemeOverrides(t *testing.T) {
	writeTestConfig(t, "theme:\n  name: Gruvbox\n  colors:\n    accent: \"#AABBCC\"\n    muted: \"#123456\"\n")
	cfg, err := LoadConfig()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Theme.Name != "gruvbox" {
		t.Fatalf("theme.name = %q, want gruvbox", cfg.Theme.Name)
	}
	want := map[string]string{"accent": "#aabbcc", "muted": "#123456"}
	if !reflect.DeepEqual(cfg.Theme.Colors, want) {
		t.Fatalf("theme.colors = %v, want %v", cfg.Theme.Colors, want)
	}
}

func TestLoadConfigUnknownThemeFallsBackToDefaultAndWarns(t *testing.T) {
	writeTestConfig(t, "theme:\n  name: solarized\n")
	ConfigWarnings() // drain
	cfg, err := LoadConfig()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Theme.Name != ThemeDefault {
		t.Fatalf("theme.name = %q, want %q", cfg.Theme.Name, ThemeDefault)
	}
	warns := ConfigWarnings()
	if len(warns) != 1 || !strings.Contains(warns[0], "solarized") {
		t.Fatalf("warnings = %q, want one naming solarized", warns)
	}
	if again := ConfigWarnings(); len(again) != 0 {
		t.Fatalf("warnings not drained: %q", again)
	}
}

func TestLoadConfigIgnoresBadHexOverrides(t *testing.T) {
	writeTestConfig(t, "theme:\n  colors:\n    accent: \"#12345\"\n    muted: red\n    text: \"#zzzzzz\"\n    error: \"#ff0000\"\n")
	ConfigWarnings()
	cfg, err := LoadConfig()
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{"error": "#ff0000"}
	if !reflect.DeepEqual(cfg.Theme.Colors, want) {
		t.Fatalf("theme.colors = %v, want %v", cfg.Theme.Colors, want)
	}
	if warns := ConfigWarnings(); len(warns) != 3 {
		t.Fatalf("warnings = %q, want 3", warns)
	}
}

func TestNormalizeThemeConfigWarnings(t *testing.T) {
	ConfigWarnings()
	out := normalizeThemeConfig(ThemeConfig{Colors: map[string]string{"bogus": "#112233", "accent": "", "muted": "red", "text": "#ABCDEF"}})
	warns := strings.Join(ConfigWarnings(), "\n")
	for _, want := range []string{"unknown theme.colors.bogus", "theme.colors.accent: quote hex colours", `theme.colors.muted "red"`} {
		if !strings.Contains(warns, want) {
			t.Errorf("warnings missing %q:\n%s", want, warns)
		}
	}
	if len(out.Colors) != 1 || out.Colors["text"] != "#abcdef" {
		t.Fatalf("colors = %v", out.Colors)
	}
}

func TestUnquotedHexColourWarns(t *testing.T) {
	ConfigWarnings() // drain
	v := viper.New()
	v.SetConfigType("yaml")
	if err := v.ReadConfig(strings.NewReader("theme:\n  name: gruvbox\n  colors:\n    accent: #8ec07c\n")); err != nil {
		t.Fatal(err)
	}
	var c AppConfig
	if err := v.Unmarshal(&c); err != nil {
		t.Fatal(err)
	}
	keepNullThemeColors(v, &c.Theme)
	got := normalizeThemeConfig(c.Theme)
	if len(got.Colors) != 0 {
		t.Fatalf("colors = %v, want none", got.Colors)
	}
	warns := strings.Join(ConfigWarnings(), "\n")
	if !strings.Contains(warns, "theme.colors.accent: quote hex colours") {
		t.Fatalf("warnings = %q, want quote hint for accent", warns)
	}
}

func TestNormalizeUIConfig(t *testing.T) {
	ConfigWarnings()
	out := normalizeUIConfig(UIConfig{Cassette: " Minimal ", PanelWidth: "huge"})
	if out.Cassette != CassetteMinimal || out.PanelWidth != PanelMedium {
		t.Fatalf("out = %+v", out)
	}
	warns := strings.Join(ConfigWarnings(), "\n")
	if !strings.Contains(warns, `ui.panel_width "huge"`) || strings.Contains(warns, "ui.cassette") {
		t.Fatalf("warnings = %q", warns)
	}
	if out := normalizeUIConfig(UIConfig{}); out != DefaultConfig().UI {
		t.Fatalf("empty -> %+v", out)
	}
}
