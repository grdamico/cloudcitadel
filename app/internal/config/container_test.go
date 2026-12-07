package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestContainerConfiguration(t *testing.T) {
	const verified = "postgresql://test@db:5432/registry?sslmode=verify-full"
	cases := []struct {
		name, mode, address, body string
		direct, missing           bool
		wantAddress, wantError    string
	}{
		{name: "native default", mode: "local", body: verified, wantAddress: "127.0.0.1:18080"},
		{name: "container default", mode: "container", body: verified, wantAddress: "0.0.0.0:18080"},
		{name: "container explicit", mode: "container", address: "0.0.0.0:18080", body: verified, wantAddress: "0.0.0.0:18080"},
		{name: "native wildcard", mode: "local", address: "0.0.0.0:18080", body: verified, wantError: "IPv4 loopback"},
		{name: "container wrong interface", mode: "container", address: "127.0.0.1:18080", body: verified, wantError: "container mode"},
		{name: "container wrong port", mode: "container", address: "0.0.0.0:8080", body: verified, wantError: "container mode"},
		{name: "unknown mode", mode: "docker", body: verified, wantError: "APP_MODE"},
		{name: "missing file", mode: "container", missing: true, wantError: "cannot open DATABASE_URL_FILE"},
		{name: "empty file", mode: "container", wantError: "required"},
		{name: "conflict", mode: "container", direct: true, body: verified, wantError: "set only one"},
		{name: "plaintext even with local opt-in", mode: "container", body: "postgres://test@127.0.0.1:5432/registry?sslmode=disable", wantError: "verify-full"},
		{name: "unverified TLS", mode: "container", body: "postgres://test@db:5432/registry?sslmode=require", wantError: "verify-full"},
		{name: "invalid CA", mode: "container", body: verified + "&sslrootcert=/nonexistent-cloudcitadel-ca", wantError: "configured securely"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("APP_MODE", tc.mode)
			t.Setenv("CLOUDCITADEL_LOCAL_DB_TEST", "1")
			t.Setenv(ListenAddressEnv, tc.address)
			if tc.address == "" {
				if err := os.Unsetenv(ListenAddressEnv); err != nil {
					t.Fatal(err)
				}
			}
			t.Setenv("DATABASE_URL", verified)
			if !tc.direct {
				if err := os.Unsetenv("DATABASE_URL"); err != nil {
					t.Fatal(err)
				}
			}
			path := filepath.Join(t.TempDir(), "dsn")
			if !tc.missing {
				if err := os.WriteFile(path, []byte(tc.body+"\n"), 0400); err != nil {
					t.Fatal(err)
				}
			}
			t.Setenv("DATABASE_URL_FILE", path)
			cfg, err := Load()
			if tc.wantError != "" {
				if err == nil || !strings.Contains(err.Error(), tc.wantError) {
					t.Fatalf("expected %q, got %v", tc.wantError, err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			tls := cfg.Database.ConnConfig.TLSConfig
			if cfg.ListenAddress != tc.wantAddress || tls == nil || tls.InsecureSkipVerify || tls.ServerName != "db" {
				t.Fatal("unexpected listener or PostgreSQL TLS verification configuration")
			}
		})
	}
}

func TestContainerRequiresSecretFile(t *testing.T) {
	t.Setenv("APP_MODE", "container")
	t.Setenv("DATABASE_URL", "postgres://test@db:5432/registry")
	t.Setenv("DATABASE_URL_FILE", "")
	if err := os.Unsetenv("DATABASE_URL_FILE"); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadDatabase(); err == nil || !strings.Contains(err.Error(), "DATABASE_URL_FILE is required") {
		t.Fatalf("expected a required file error, got %v", err)
	}
}
