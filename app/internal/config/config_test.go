package config

import (
	"os"
	"testing"
)

func TestLoad(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://test@localhost:5432/test")
	tests := []struct {
		name    string
		value   string
		unset   bool
		want    string
		wantErr bool
	}{
		{name: "default", unset: true, want: "127.0.0.1:18080"},
		{name: "loopback override", value: "127.0.0.2:18080", want: "127.0.0.2:18080"},
		{name: "empty", wantErr: true},
		{name: "malformed", value: "127.0.0.1", wantErr: true},
		{name: "hostname", value: "localhost:18080", wantErr: true},
		{name: "wildcard", value: "0.0.0.0:18080", wantErr: true},
		{name: "external interface", value: "192.0.2.1:18080", wantErr: true},
		{name: "IPv6", value: "[::1]:18080", wantErr: true},
		{name: "superseded port", value: "127.0.0.1:8080", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv(ListenAddressEnv, tt.value)
			if tt.unset {
				if err := os.Unsetenv(ListenAddressEnv); err != nil {
					t.Fatal(err)
				}
			}
			got, err := Load()
			if (err != nil) != tt.wantErr || got.ListenAddress != tt.want {
				t.Fatalf("Load() = %+v, %v; want address %q, error %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}
