package main

import (
	"context"
	"errors"
	"flag"
	"log/slog"
	"os"

	"github.com/grdamico/cloudcitadel/app/internal/config"
	"github.com/grdamico/cloudcitadel/app/internal/migration"
	"github.com/jackc/pgx/v5"
)

func main() {
	source := flag.String("source", "", "path to the SQL migration directory")
	flag.Parse()
	logger := slog.New(slog.NewJSONHandler(os.Stderr, nil))
	logger.Info("migration runner starting", "uid", os.Geteuid())
	if err := run(*source, logger); err != nil {
		logger.Error("migration failed", "error", err)
		os.Exit(1)
	}
}

func run(source string, logger *slog.Logger) (err error) {
	cfg, err := config.LoadDatabase()
	if err != nil {
		return err
	}
	m, err := migration.Open(source, cfg.ConnConfig)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, migration.Close(m)) }()
	changed, err := migration.Up(m)
	if err != nil {
		return err
	}
	if os.Getenv("APP_MODE") == "container" {
		if err := grantRegistryAccess(cfg.ConnConfig); err != nil {
			return err
		}
	}
	if changed {
		logger.Info("migrations applied")
	} else {
		logger.Info("migrations already up to date")
	}
	return nil
}

// The local runtime role receives privileges only on the migrated business table.
func grantRegistryAccess(cfg *pgx.ConnConfig) error {
	ctx, cancel := context.WithTimeout(context.Background(), config.DatabaseTimeout)
	defer cancel()
	conn, err := pgx.ConnectConfig(ctx, cfg)
	if err != nil {
		return errors.New("connect to grant local registry privileges")
	}
	defer conn.Close(context.Background())
	if _, err := conn.Exec(ctx, "GRANT SELECT, INSERT, UPDATE, DELETE ON public.services TO registry_app"); err != nil {
		return errors.New("grant local registry privileges")
	}
	return nil
}
