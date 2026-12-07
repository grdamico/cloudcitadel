package config

import (
	"errors"
	"io"
	"net/netip"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

const DatabaseTimeout = 3 * time.Second

func LoadDatabase() (*pgxpool.Config, error) {
	mode, err := executionMode()
	if err != nil {
		return nil, err
	}
	raw, err := databaseURL(mode)
	if err != nil {
		return nil, err
	}

	invalid := errors.New("DATABASE_URL must be a PostgreSQL URL with a host, user and database")
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "postgres" && u.Scheme != "postgresql") ||
		u.Hostname() == "" || u.User == nil || u.User.Username() == "" ||
		strings.TrimPrefix(u.Path, "/") == "" || u.Fragment != "" {
		return nil, invalid
	}

	params, err := url.ParseQuery(u.RawQuery)
	if err != nil {
		return nil, invalid
	}
	for name, values := range params {
		if len(values) != 1 || (name != "sslmode" && name != "sslrootcert") {
			return nil, errors.New("DATABASE_URL supports only sslmode and sslrootcert query parameters")
		}
	}
	if params.Get("sslmode") == "" {
		params.Set("sslmode", "verify-full")
	}
	switch params.Get("sslmode") {
	case "verify-full":
	case "disable":
		if mode == "container" {
			return nil, errors.New("container PostgreSQL requires sslmode=verify-full")
		}
		address, err := netip.ParseAddr(u.Hostname())
		if os.Getenv("CLOUDCITADEL_LOCAL_DB_TEST") != "1" || err != nil || !address.IsLoopback() {
			return nil, errors.New("plaintext PostgreSQL requires explicit local test mode and a literal loopback address")
		}
	default:
		return nil, errors.New("DATABASE_URL requires sslmode=verify-full outside local plaintext tests")
	}
	params.Set("connect_timeout", "3")
	params.Set("statement_timeout", "3000")
	u.RawQuery = params.Encode()
	cfg, err := pgxpool.ParseConfig(u.String())
	if err != nil || cfg.ConnConfig.Host != u.Hostname() || len(cfg.ConnConfig.Fallbacks) != 0 ||
		(params.Get("sslmode") == "verify-full" && cfg.ConnConfig.TLSConfig == nil) {
		return nil, errors.New("DATABASE_URL could not be configured securely")
	}
	// The API starts even when the database is temporarily unavailable.
	cfg.MinConns = 0
	cfg.MinIdleConns = 0
	return cfg, nil
}

func databaseURL(mode string) (string, error) {
	raw, direct := os.LookupEnv("DATABASE_URL")
	path, file := os.LookupEnv("DATABASE_URL_FILE")
	if direct && file {
		return "", errors.New("set only one of DATABASE_URL and DATABASE_URL_FILE")
	}
	if mode == "container" && !file {
		return "", errors.New("DATABASE_URL_FILE is required in container mode")
	}
	if file {
		f, err := os.Open(path)
		if err != nil {
			return "", errors.New("cannot open DATABASE_URL_FILE")
		}
		defer f.Close()
		const maxSecretSize = 8192
		data, err := io.ReadAll(io.LimitReader(f, maxSecretSize+1))
		if err != nil || len(data) > maxSecretSize {
			return "", errors.New("invalid DATABASE_URL_FILE contents")
		}
		raw = strings.TrimSpace(string(data))
	}
	if raw == "" {
		return "", errors.New("DATABASE_URL or DATABASE_URL_FILE is required")
	}
	return raw, nil
}
