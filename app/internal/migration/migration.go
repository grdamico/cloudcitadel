package migration

import (
	"errors"
	"fmt"
	"net/url"
	"path/filepath"

	"github.com/golang-migrate/migrate/v4"
	migratepgx "github.com/golang-migrate/migrate/v4/database/pgx/v5"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/grdamico/cloudcitadel/app/internal/config"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"
)

func Open(path string, cfg *pgx.ConnConfig) (*migrate.Migrate, error) {
	if path == "" {
		return nil, errors.New("migration source path is required")
	}
	path, err := filepath.Abs(path)
	if err != nil {
		return nil, errors.New("resolve migration source")
	}
	db := stdlib.OpenDB(*cfg)
	driver, err := migratepgx.WithInstance(db, &migratepgx.Config{
		DatabaseName: cfg.Database, SchemaName: "public", StatementTimeout: config.DatabaseTimeout,
	})
	if err != nil {
		_ = db.Close()
		return nil, errors.New("initialize PostgreSQL migration driver")
	}
	source := (&url.URL{Scheme: "file", Path: path}).String()
	m, err := migrate.NewWithDatabaseInstance(source, cfg.Database, driver)
	if err != nil {
		_ = driver.Close()
		return nil, errors.New("open migration source")
	}
	m.LockTimeout = config.DatabaseTimeout
	return m, nil
}

func Close(m *migrate.Migrate) error {
	sourceErr, dbErr := m.Close()
	if sourceErr != nil || dbErr != nil {
		return errors.New("close migration resources")
	}
	return nil
}

func Up(m *migrate.Migrate) (changed bool, err error) {
	err = m.Up()
	if errors.Is(err, migrate.ErrNoChange) {
		return false, nil
	}
	if err != nil {
		var dirty migrate.ErrDirty
		if errors.As(err, &dirty) {
			return false, fmt.Errorf("migration version %d is dirty; manual review required", dirty.Version)
		}
		if version, dirty, versionErr := m.Version(); versionErr == nil && dirty {
			return false, fmt.Errorf("migration failed at version %d and left it dirty; manual review required", version)
		}
		return false, errors.New("apply migrations failed")
	}
	return true, nil
}
