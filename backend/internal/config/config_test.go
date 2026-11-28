package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadDefaultsWithoutEnvFile(t *testing.T) {
	setAuthEnvForTest(t)
	t.Chdir(t.TempDir())
	t.Setenv("HOST", "")
	t.Setenv("PORT", "")
	t.Setenv("DATABASE_URL", "postgres://example")

	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Address() != "127.0.0.1:8080" || cfg.DatabaseURL != "postgres://example" {
		t.Fatalf("unexpected config: %+v", cfg)
	}
}

func TestLoadEnvFilePreservesExistingEnvironment(t *testing.T) {
	setAuthEnvForTest(t)
	dir := t.TempDir()
	t.Chdir(dir)
	if err := os.WriteFile(filepath.Join(dir, ".env"), []byte("HOST=0.0.0.0\nPORT=9000\nDATABASE_URL=postgres://from-file\n"), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOST", "127.0.0.9")
	unsetenvForTest(t, "PORT")
	unsetenvForTest(t, "DATABASE_URL")

	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Address() != "127.0.0.9:9000" || cfg.DatabaseURL != "postgres://from-file" {
		t.Fatalf("unexpected config: %+v", cfg)
	}
}

func TestLoadRequiresDatabaseURL(t *testing.T) {
	t.Chdir(t.TempDir())
	unsetenvForTest(t, "DATABASE_URL")

	_, err := Load()
	if err == nil || !strings.Contains(err.Error(), "DATABASE_URL") {
		t.Fatalf("expected DATABASE_URL error, got %v", err)
	}
}

func unsetenvForTest(t *testing.T, name string) {
	t.Helper()
	previous, existed := os.LookupEnv(name)
	if err := os.Unsetenv(name); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if existed {
			_ = os.Setenv(name, previous)
		} else {
			_ = os.Unsetenv(name)
		}
	})
}

func setAuthEnvForTest(t *testing.T) {
	t.Helper()
	t.Setenv("TELEGRAM_CLIENT_ID", "test-client")
	t.Setenv("TELEGRAM_REDIRECT_URL", "https://example.test/callback")
	t.Setenv("TELEGRAM_RELAY_URL", "https://relay.example.test")
	t.Setenv("TELEGRAM_RELAY_SECRET", strings.Repeat("r", 32))
	t.Setenv("SESSION_SECRET", strings.Repeat("s", 32))
}

func TestLoadRejectsInvalidTelegramRelaySettings(t *testing.T) {
	for _, test := range []struct {
		name   string
		url    string
		secret string
	}{
		{name: "insecure URL", url: "http://relay.example.test", secret: strings.Repeat("r", 32)},
		{name: "URL with path", url: "https://relay.example.test/path", secret: strings.Repeat("r", 32)},
		{name: "short secret", url: "https://relay.example.test", secret: "short"},
	} {
		t.Run(test.name, func(t *testing.T) {
			setAuthEnvForTest(t)
			t.Chdir(t.TempDir())
			t.Setenv("DATABASE_URL", "postgres://example")
			t.Setenv("TELEGRAM_RELAY_URL", test.url)
			t.Setenv("TELEGRAM_RELAY_SECRET", test.secret)
			if _, err := Load(); err == nil {
				t.Fatal("Load() accepted invalid relay settings")
			}
		})
	}
}
