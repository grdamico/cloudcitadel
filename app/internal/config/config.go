package config

import (
	"fmt"
	"net/netip"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
)

const ListenAddressEnv = "CLOUDCITADEL_LISTEN_ADDR"

type Config struct {
	ListenAddress string
	Database      *pgxpool.Config
}

func Load() (Config, error) {
	mode, err := executionMode()
	if err != nil {
		return Config{}, err
	}
	address, set := os.LookupEnv(ListenAddressEnv)
	if !set {
		address = "127.0.0.1:18080"
		if mode == "container" {
			address = "0.0.0.0:18080"
		}
	}

	endpoint, err := netip.ParseAddrPort(address)
	if err != nil {
		return Config{}, fmt.Errorf("%s must be an IPv4 loopback address and port", ListenAddressEnv)
	}
	if mode == "container" && endpoint.String() != "0.0.0.0:18080" {
		return Config{}, fmt.Errorf("%s must be 0.0.0.0:18080 in container mode", ListenAddressEnv)
	}
	if mode == "local" && (!endpoint.Addr().Is4() || !endpoint.Addr().IsLoopback() || endpoint.Port() != 18080) {
		return Config{}, fmt.Errorf("%s must use IPv4 loopback and port 18080", ListenAddressEnv)
	}

	database, err := LoadDatabase()
	if err != nil {
		return Config{}, err
	}
	return Config{ListenAddress: endpoint.String(), Database: database}, nil
}

func executionMode() (string, error) {
	mode, set := os.LookupEnv("APP_MODE")
	if !set {
		return "local", nil
	}
	if mode != "local" && mode != "container" {
		return "", fmt.Errorf("APP_MODE must be local or container")
	}
	return mode, nil
}
