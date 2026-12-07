//go:build integration

package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/grdamico/cloudcitadel/app/internal/domain"
	"github.com/grdamico/cloudcitadel/app/internal/migration"
	"github.com/jackc/pgx/v5"
)

func instrumentCommand(t *testing.T, cmd *exec.Cmd, name string) func() {
	t.Helper()
	if os.Getenv("CLOUDCITADEL_SUBPROCESS_MODE") != "coverage" {
		return func() {}
	}
	root := os.Getenv("CLOUDCITADEL_SUBPROCESS_COVER")
	if root == "" {
		t.Fatal("subprocess coverage output directory is required")
	}
	dir, err := os.MkdirTemp(root, name+"-")
	if err != nil {
		t.Fatal(err)
	}
	cmd.Env = append(cmd.Environ(), "GOCOVERDIR="+dir)
	return func() {
		t.Helper()
		metadata, _ := filepath.Glob(filepath.Join(dir, "covmeta.*"))
		counters, _ := filepath.Glob(filepath.Join(dir, "covcounters.*"))
		if len(metadata) == 0 || len(counters) == 0 {
			t.Fatalf("missing coverage data for %s", name)
		}
		t.Logf("verified coverage files for %s", name)
	}
}

func verifyDirtyRecovery(t *testing.T, ctx context.Context, binary, source string, cfg *pgx.ConnConfig) {
	t.Helper()
	conn, op := schemaConnection(t, ctx, cfg)
	var original string
	if err := conn.QueryRow(op, "SELECT md5(string_agg(column_name || ':' || data_type, ',' ORDER BY ordinal_position)) FROM information_schema.columns WHERE table_name='services' AND table_schema='public'").Scan(&original); err != nil {
		t.Fatal(err)
	}
	state := func(wantVersion int, wantDirty bool) {
		t.Helper()
		var version int
		var dirty, fixture bool
		if err := conn.QueryRow(ctx, "SELECT version, dirty, to_regclass('public.m28_validation_fixture') IS NOT NULL FROM schema_migrations").Scan(&version, &dirty, &fixture); err != nil || version != wantVersion || dirty != wantDirty || fixture {
			t.Fatalf("migration state: version=%d dirty=%v fixture=%v err=%v", version, dirty, fixture, err)
		}
	}
	state(1, false)
	fixture := t.TempDir()
	entries, err := filepath.Glob(filepath.Join(source, "*.sql"))
	if err != nil || len(entries) != 2 {
		t.Fatal("expected approved migration pair")
	}
	for _, file := range entries {
		b, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		if err = os.WriteFile(filepath.Join(fixture, filepath.Base(file)), b, 0600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(fixture, "000002_deliberate_failure.up.sql"),
		[]byte("CREATE TABLE m28_validation_fixture(id integer); SELECT 1 / 0;"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(fixture, "000002_deliberate_failure.down.sql"), []byte("DROP TABLE m28_validation_fixture;"), 0600); err != nil {
		t.Fatal(err)
	}
	expectFailure := func(path, message string) {
		t.Helper()
		cmd := exec.CommandContext(ctx, binary, "-source", path)
		verifyCoverage := instrumentCommand(t, cmd, "migrate-failure")
		out, err := cmd.CombinedOutput()
		exit, ok := err.(*exec.ExitError)
		if !ok || exit.ExitCode() != 1 || !bytes.Contains(out, []byte(message)) || bytes.Contains(out, []byte("WARNING: DATA RACE")) {
			t.Fatalf("unexpected migration failure: %v %s", err, out)
		}
		verifyCoverage()
	}
	expectFailure(fixture, "left it dirty")
	state(2, true)
	expectFailure(source, "version 2 is dirty")
	state(2, true)
	// The failing transaction rolled back the fixture table. Only metadata
	// needs reconciliation. Force is deliberately test-only and this DB is disposable.
	m, err := migration.Open(source, cfg)
	if err != nil {
		t.Fatal(err)
	}
	forceErr := m.Force(1)
	closeErr := migration.Close(m)
	if forceErr != nil || closeErr != nil {
		t.Fatalf("manual disposable recovery: %v %v", forceErr, closeErr)
	}
	state(1, false)
	var restored string
	if err := conn.QueryRow(ctx, "SELECT md5(string_agg(column_name || ':' || data_type, ',' ORDER BY ordinal_position)) FROM information_schema.columns WHERE table_name='services' AND table_schema='public'").Scan(&restored); err != nil || restored != original {
		t.Fatal("recovered schema differs from approved schema")
	}
	var name string
	if err := conn.QueryRow(ctx, "INSERT INTO services(name,version,environment,status,owner) VALUES ($1,$2,$3,$4,$5) RETURNING name",
		"recovery-check", "1", "development", "active", "testing").Scan(&name); err != nil || name != "recovery-check" {
		t.Fatalf("recovered database operation: %v", err)
	}
	runMigrationCommand(t, ctx, binary, source, "migrations already up to date")
	t.Log("observed clean v1, dirty v2 with rollback, refusal, and manual recovery to clean v1")
}

func verifyConcurrentHTTP(t *testing.T, ctx context.Context, client *http.Client, cfg *pgx.ConnConfig) {
	t.Helper()
	const route = "/api/v1/services"
	const body = `{"name":"concurrent-smoke","version":"nightly","environment":"development","status":"active","owner":"before"}`
	type result struct {
		status int
		body   []byte
		err    error
	}
	call := func(method, path, data string) result {
		req, err := http.NewRequestWithContext(ctx, method, "http://"+smokeAddress+path, strings.NewReader(data))
		if err != nil {
			return result{err: err}
		}
		req.Header.Set("Content-Type", "application/json")
		resp, err := client.Do(req)
		if err != nil {
			return result{err: err}
		}
		defer resp.Body.Close()
		payload, err := io.ReadAll(resp.Body)
		return result{resp.StatusCode, payload, err}
	}
	responses := make(chan result, 2)
	invoke := func(method, path, data string) func() error {
		return func() error { responses <- call(method, path, data); return nil }
	}
	parallelWrites(invoke("POST", route, body), invoke("POST", route, body))
	a, b := <-responses, <-responses
	if a.status == 409 {
		a, b = b, a
	}
	var created domain.Service
	if a.err != nil || b.err != nil || a.status != 201 || b.status != 409 || json.Unmarshal(a.body, &created) != nil || created.ID == "" {
		t.Fatalf("simultaneous POSTs: %d and %d (%v, %v)", a.status, b.status, a.err, b.err)
	}
	item := route + "/" + created.ID
	parallelWrites(invoke("PATCH", item, `{"owner":"after"}`), invoke("PATCH", item, `{"status":"inactive"}`))
	for range 2 {
		r := <-responses
		if r.err != nil || r.status != 200 {
			t.Fatalf("simultaneous PATCH: %d %v", r.status, r.err)
		}
	}
	response, _ := expectServiceRequest(t, ctx, client, "GET", item, "", 200, "")
	var fetched domain.Service
	if err := json.Unmarshal(response, &fetched); err != nil || fetched.Owner != "after" || fetched.Status != "inactive" {
		t.Fatal("concurrent HTTP updates lost a field")
	}
	verifyCanceledHTTP(t, ctx, client, cfg, item, created.ID)
	expectServiceRequest(t, ctx, client, "DELETE", item, "", 204, "")
	t.Logf("real API concurrent POST statuses %d/%d and both disjoint PATCH fields persisted", a.status, b.status)
}

func verifyCanceledHTTP(t *testing.T, ctx context.Context, client *http.Client, cfg *pgx.ConnConfig, path, id string) {
	t.Helper()
	lockConn, lockCtx := schemaConnection(t, ctx, cfg)
	tx, err := lockConn.Begin(lockCtx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, err := tx.Exec(lockCtx, "SELECT id FROM services WHERE id=$1 FOR UPDATE", id); err != nil {
		t.Fatal(err)
	}
	monitor, observe := schemaConnection(t, ctx, cfg)
	reqCtx, cancel := context.WithCancel(ctx)
	defer cancel()
	req, err := http.NewRequestWithContext(reqCtx, "PATCH", "http://"+smokeAddress+path, strings.NewReader(`{"owner":"canceled"}`))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	done := make(chan error, 1)
	go func() {
		resp, err := client.Do(req)
		if resp != nil {
			_ = resp.Body.Close()
		}
		done <- err
	}()
	const waiting = "SELECT EXISTS (SELECT 1 FROM pg_stat_activity WHERE application_name=$1 AND wait_event_type='Lock')"
	waitForLock := func(want bool) {
		t.Helper()
		ticker := time.NewTicker(20 * time.Millisecond)
		defer ticker.Stop()
		for {
			var blocked bool
			if err := monitor.QueryRow(observe, waiting, smokeApplicationName).Scan(&blocked); err != nil {
				t.Fatal(err)
			}
			if blocked == want {
				return
			}
			select {
			case <-observe.Done():
				t.Fatal("API did not reach expected lock state")
			case <-ticker.C:
			}
		}
	}
	waitForLock(true)
	cancel()
	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("request cancellation: %v", err)
		}
	case <-observe.Done():
		t.Fatal("canceled HTTP request did not return")
	}
	waitForLock(false)
	if err := tx.Rollback(lockCtx); err != nil {
		t.Fatal(err)
	}
	response, _ := expectServiceRequest(t, ctx, client, "GET", path, "", 200, "")
	var fetched domain.Service
	if err := json.Unmarshal(response, &fetched); err != nil || fetched.Owner != "after" {
		t.Fatal("canceled PATCH changed persisted data")
	}
	t.Log("canceled HTTP PATCH released PostgreSQL lock wait and preserved the row")
}
