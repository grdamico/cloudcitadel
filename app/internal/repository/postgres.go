package repository

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"strings"

	"github.com/grdamico/cloudcitadel/app/internal/config"
	"github.com/grdamico/cloudcitadel/app/internal/domain"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Postgres struct{ pool *pgxpool.Pool }

func New(pool *pgxpool.Pool) *Postgres { return &Postgres{pool: pool} }

const columns = "id::text, name, description, version, environment, status, owner, created_at, updated_at"

func classify(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, context.Canceled) {
		return context.Canceled
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.ErrNotFound
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch {
		case pgErr.Code == "23505" && pgErr.ConstraintName == "services_name_environment_unique":
			return domain.ErrConflict
		case strings.HasPrefix(pgErr.Code, "08"), pgErr.Code == "57014", pgErr.Code == "57P01", pgErr.Code == "57P02", pgErr.Code == "57P03", pgErr.Code == "53300":
			return domain.ErrUnavailable
		}
		return err
	}
	var connect *pgconn.ConnectError
	var network net.Error
	if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, io.EOF) ||
		errors.Is(err, io.ErrUnexpectedEOF) || errors.As(err, &connect) || errors.As(err, &network) || pgconn.Timeout(err) {
		return domain.ErrUnavailable
	}
	return err
}

func scan(row interface{ Scan(...any) error }) (domain.Service, error) {
	var s domain.Service
	err := row.Scan(&s.ID, &s.Name, &s.Description, &s.Version, &s.Environment, &s.Status, &s.Owner, &s.CreatedAt, &s.UpdatedAt)
	s.CreatedAt = s.CreatedAt.UTC()
	s.UpdatedAt = s.UpdatedAt.UTC()
	return s, classify(err)
}

func (p *Postgres) Create(ctx context.Context, s domain.Metadata) (domain.Service, error) {
	ctx, cancel := context.WithTimeout(ctx, config.DatabaseTimeout)
	defer cancel()
	return scan(p.pool.QueryRow(ctx, `INSERT INTO services(name,description,version,environment,status,owner)
 VALUES ($1,$2,$3,$4,$5,$6) RETURNING `+columns, s.Name, s.Description, s.Version, s.Environment, s.Status, s.Owner))
}

func (p *Postgres) Get(ctx context.Context, id string) (domain.Service, error) {
	ctx, cancel := context.WithTimeout(ctx, config.DatabaseTimeout)
	defer cancel()
	return scan(p.pool.QueryRow(ctx, "SELECT "+columns+" FROM services WHERE id=$1", id))
}

func (p *Postgres) Update(ctx context.Context, id string, s domain.Patch) (domain.Service, error) {
	ctx, cancel := context.WithTimeout(ctx, config.DatabaseTimeout)
	defer cancel()
	return scan(p.pool.QueryRow(ctx, `UPDATE services SET
 name=COALESCE($2,name), description=CASE WHEN $3::boolean THEN $4::text ELSE description END,
 version=COALESCE($5,version), environment=COALESCE($6,environment),
 status=COALESCE($7,status), owner=COALESCE($8,owner), updated_at=clock_timestamp()
 WHERE id=$1 RETURNING `+columns, id, s.Name, s.DescriptionSet, s.Description, s.Version, s.Environment, s.Status, s.Owner))
}

func (p *Postgres) Delete(ctx context.Context, id string) error {
	ctx, cancel := context.WithTimeout(ctx, config.DatabaseTimeout)
	defer cancel()
	tag, err := p.pool.Exec(ctx, "DELETE FROM services WHERE id=$1", id)
	if err != nil {
		return classify(err)
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (p *Postgres) List(ctx context.Context, q domain.Query) (domain.Page, error) {
	ctx, cancel := context.WithTimeout(ctx, config.DatabaseTimeout)
	defer cancel()
	tx, err := p.pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		return domain.Page{}, classify(err)
	}
	defer func() {
		cleanup, stop := context.WithTimeout(context.WithoutCancel(ctx), config.DatabaseTimeout)
		defer stop()
		_ = tx.Rollback(cleanup)
	}()

	const filtered = ` FROM services WHERE ($1::text IS NULL OR name=$1)
 AND ($2::text IS NULL OR environment=$2) AND ($3::text IS NULL OR status=$3)
 AND ($4::text IS NULL OR owner=$4)`
	args := []any{q.Name, q.Environment, q.Status, q.Owner}
	page := domain.Page{Items: make([]domain.Service, 0), Pagination: domain.Pagination{Limit: q.Limit, Offset: q.Offset}}
	if err := tx.QueryRow(ctx, "SELECT count(*)"+filtered, args...).Scan(&page.Pagination.Total); err != nil {
		return domain.Page{}, classify(err)
	}
	rows, err := tx.Query(ctx, "SELECT "+columns+filtered+" ORDER BY created_at DESC, id DESC LIMIT $5 OFFSET $6", append(args, q.Limit, q.Offset)...)
	if err != nil {
		return domain.Page{}, classify(err)
	}
	defer rows.Close()
	for rows.Next() {
		s, err := scan(rows)
		if err != nil {
			return domain.Page{}, err
		}
		page.Items = append(page.Items, s)
	}
	if err := rows.Err(); err != nil {
		return domain.Page{}, classify(err)
	}
	if err := tx.Commit(ctx); err != nil {
		return domain.Page{}, fmt.Errorf("complete list transaction: %w", classify(err))
	}
	return page, nil
}
