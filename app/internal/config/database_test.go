package config

import (
	"strings"
	"testing"
)

func TestLoadDatabase(t *testing.T) {
	tests := []struct {
		name      string
		dsn       string
		local     string
		wantError bool
	}{
		{name: "verified TLS", dsn: "postgres://test@localhost:5432/test"},
		{name: "explicit loopback test", dsn: "postgres://test@127.0.0.1:5432/test?sslmode=disable", local: "1"},
		{name: "missing", wantError: true},
		{name: "malformed", dsn: "postgres://test:invented-secret@%broken/test", wantError: true},
		{name: "missing database", dsn: "postgres://test@localhost:5432", wantError: true},
		{name: "override host", dsn: "postgres://test@127.0.0.1/test?host=example.com", wantError: true},
		{name: "unverified TLS", dsn: "postgres://test@localhost/test?sslmode=require", wantError: true},
		{name: "plaintext without opt-in", dsn: "postgres://test@127.0.0.1/test?sslmode=disable", wantError: true},
		{name: "nonlocal plaintext", dsn: "postgres://test@192.0.2.1/test?sslmode=disable", local: "1", wantError: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("DATABASE_URL", tt.dsn)
			t.Setenv("CLOUDCITADEL_LOCAL_DB_TEST", tt.local)
			cfg, err := LoadDatabase()
			if (err != nil) != tt.wantError {
				t.Fatalf("unexpected validation result: %v", err)
			}
			if err != nil {
				if strings.Contains(err.Error(), "invented-secret") {
					t.Fatal("configuration error leaks credentials")
				}
				return
			}
			if cfg.ConnConfig.ConnectTimeout != DatabaseTimeout ||
				cfg.ConnConfig.RuntimeParams["statement_timeout"] != "3000" ||
				(cfg.ConnConfig.TLSConfig == nil) != (tt.local == "1") {
				t.Fatal("unexpected database timeout or TLS settings")
			}
		})
	}
}
