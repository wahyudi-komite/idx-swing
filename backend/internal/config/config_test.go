package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadDefaultsAndRedaction(t *testing.T) {
	t.Setenv("APP_HOST", "")
	t.Setenv("APP_PORT", "")
	t.Setenv("APP_TIMEZONE", "")
	t.Setenv("DATACEDAR_API_KEY", "dc-super-secret-123")
	t.Setenv("APICOID_API_KEY", "api-co-id-secret-456")
	t.Setenv("DB_PASSWORD", "db-pass-789")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() unexpected error: %v", err)
	}
	if cfg.ListenAddr() != "127.0.0.1:3100" {
		t.Fatalf("expected loopback default 127.0.0.1:3100, got %s", cfg.ListenAddr())
	}
	if cfg.Timezone != "Asia/Jakarta" || cfg.Location == nil {
		t.Fatalf("expected Asia/Jakarta location, got %q", cfg.Timezone)
	}

	rawErr := "request failed with key dc-super-secret-123 and fallback api-co-id-secret-456 (db=db-pass-789)"
	redacted := cfg.Redact(rawErr)
	want := "request failed with key [REDACTED] and fallback [REDACTED] (db=[REDACTED])"
	if redacted != want {
		t.Fatalf("Redact mismatch:\ngot:  %s\nwant: %s", redacted, want)
	}
}

func TestLoadEnvFileRespectsExistingEnv(t *testing.T) {
	dir := t.TempDir()
	envPath := filepath.Join(dir, ".env")
	content := "APP_PORT=4100\nAPP_HOST=127.0.0.1\nDB_NAME=idx_test\n"
	if err := os.WriteFile(envPath, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}

	t.Setenv("ENV_FILE", envPath)
	t.Setenv("APP_PORT", "4200")
	t.Setenv("DB_NAME", "")
	os.Unsetenv("DB_NAME")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() unexpected error: %v", err)
	}
	if cfg.Port != "4200" {
		t.Fatalf("expected existing env APP_PORT=4200 to win, got %s", cfg.Port)
	}
	if cfg.DB.Name != "idx_test" {
		t.Fatalf("expected DB_NAME=idx_test from file, got %s", cfg.DB.Name)
	}
}
