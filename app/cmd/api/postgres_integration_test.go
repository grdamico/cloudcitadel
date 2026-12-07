//go:build integration

package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"io"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/grdamico/cloudcitadel/app/internal/config"
	"github.com/grdamico/cloudcitadel/app/internal/migration"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/moby/moby/api/types/container"
	"github.com/moby/moby/api/types/network"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
)

const postgresImage = "postgres:18.7"
const smokeAddress = "127.0.0.1:18080"
const smokeApplicationName = "cloudcitadel-m25-smoke-api"

func TestPostgreSQL(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Minute)
	defer cancel()
	password := make([]byte, 24)
	if _, err := rand.Read(password); err != nil {
		t.Fatal("generate disposable database password")
	}
	secret := hex.EncodeToString(password)
	port := network.MustParsePort("5432/tcp")
	req := testcontainers.ContainerRequest{
		Image: postgresImage,
		Env: map[string]string{
			"POSTGRES_USER": "testuser", "POSTGRES_PASSWORD": secret, "POSTGRES_DB": "cloudcitadel_test",
		},
		Labels:       map[string]string{"cloudcitadel.milestone": "m2.5"},
		ExposedPorts: []string{"5432/tcp"},
		HostConfigModifier: func(hc *container.HostConfig) {
			hc.PortBindings = network.PortMap{port: {{HostIP: netip.MustParseAddr("127.0.0.1")}}}
		},
		WaitingFor: wait.ForLog("database system is ready to accept connections").WithOccurrence(2).WithStartupTimeout(time.Minute),
	}
	db, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{ContainerRequest: req, Started: true})
	testcontainers.CleanupContainer(t, db)
	if err != nil {
		t.Fatalf("start disposable PostgreSQL: %v", err)
	}
	hostPort := verifyDatabaseBinding(t, ctx, db, port)
	dsn := url.URL{
		Scheme: "postgres", User: url.UserPassword("testuser", secret),
		Host: net.JoinHostPort("127.0.0.1", hostPort), Path: "/cloudcitadel_test", RawQuery: "sslmode=disable",
	}
	t.Setenv("DATABASE_URL", dsn.String())
	t.Setenv("CLOUDCITADEL_LOCAL_DB_TEST", "1")
	t.Setenv("CLOUDCITADEL_LISTEN_ADDR", smokeAddress)
	cfg, err := config.LoadDatabase()
	if err != nil {
		t.Fatal(err)
	}
	binDir := t.TempDir()
	apiBin := buildCommand(t, ctx, binDir, "api")
	migrateBin := buildCommand(t, ctx, binDir, "migrate")
	probeBin := buildCommand(t, ctx, binDir, "healthprobe")
	source := "../../migrations"

	t.Run("schema and reversible migrations", func(t *testing.T) {
		runMigrationCommand(t, ctx, migrateBin, source, "migrations applied")
		runMigrationCommand(t, ctx, migrateBin, source, "migrations already up to date")
		verifySchema(t, ctx, cfg.ConnConfig)

		m, err := migration.Open(source, cfg.ConnConfig)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() {
			if err := migration.Close(m); err != nil {
				t.Error(err)
			}
		})
		if err := m.Down(); err != nil {
			t.Fatal("down migration failed on disposable database")
		}
		verifyTableRemoved(t, ctx, cfg.ConnConfig)
		if changed, err := migration.Up(m); err != nil || !changed {
			t.Fatal("up migration after rollback failed")
		}
		verifySchema(t, ctx, cfg.ConnConfig)
	})
	t.Run("repository CRUD and concurrency", func(t *testing.T) {
		verifyRepository(t, ctx, cfg)
	})
	t.Run("real HTTP failure and recovery", func(t *testing.T) {
		verifyRecovery(t, ctx, db, port, hostPort, apiBin, probeBin, cfg.ConnConfig, syscall.SIGTERM)
	})
	t.Run("independent SIGINT", func(t *testing.T) {
		verifyRecovery(t, ctx, db, port, hostPort, apiBin, probeBin, cfg.ConnConfig, syscall.SIGINT)
	})
	t.Run("dirty migration and controlled recovery", func(t *testing.T) {
		verifyDirtyRecovery(t, ctx, migrateBin, source, cfg.ConnConfig)
	})
}

func verifyDatabaseBinding(t *testing.T, ctx context.Context, db testcontainers.Container, port network.Port) string {
	t.Helper()
	info, err := db.Inspect(ctx)
	if err != nil {
		t.Fatal("inspect disposable PostgreSQL")
	}
	bindings := info.NetworkSettings.Ports[port]
	if info.HostConfig.Privileged || len(info.NetworkSettings.Ports) != 1 || len(bindings) != 1 ||
		bindings[0].HostIP != netip.MustParseAddr("127.0.0.1") || bindings[0].HostPort == "" {
		t.Fatal("PostgreSQL must be unprivileged with a single loopback port binding")
	}
	t.Logf("verified PostgreSQL loopback binding on 127.0.0.1:%s", bindings[0].HostPort)
	return bindings[0].HostPort
}

func buildCommand(t *testing.T, ctx context.Context, dir, name string) string {
	t.Helper()
	bin := filepath.Join(dir, name)
	args := []string{"build"}
	switch os.Getenv("CLOUDCITADEL_SUBPROCESS_MODE") {
	case "coverage":
		args = append(args, "-cover", "-covermode=atomic", "-coverpkg=./...")
	case "race":
		args = append(args, "-race")
	case "":
	default:
		t.Fatal("unknown subprocess instrumentation mode")
	}
	args = append(args, "-o", bin, "./cmd/"+name)
	cmd := exec.CommandContext(ctx, "go", args...)
	cmd.Dir = "../.."
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("build %s: %v\n%s", name, err, output)
	}
	return bin
}

func runMigrationCommand(t *testing.T, ctx context.Context, binary, source, want string) {
	t.Helper()
	cmd := exec.CommandContext(ctx, binary, "-source", source)
	verifyCoverage := instrumentCommand(t, cmd, "migrate")
	out, err := cmd.CombinedOutput()
	if err != nil || !bytes.Contains(out, []byte(want)) {
		t.Fatalf("migration command did not report %q: %v\n%s", want, err, out)
	}
	verifyCoverage()
	t.Log(want)
}

func schemaConnection(t *testing.T, ctx context.Context, cfg *pgx.ConnConfig) (*pgx.Conn, context.Context) {
	t.Helper()
	conn, err := pgx.ConnectConfig(ctx, cfg)
	if err != nil {
		t.Fatal("connect to disposable database")
	}
	t.Cleanup(func() {
		closeCtx, cancel := context.WithTimeout(context.Background(), config.DatabaseTimeout)
		defer cancel()
		if err := conn.Close(closeCtx); err != nil {
			t.Error("close disposable database connection")
		}
	})
	op, cancel := context.WithTimeout(ctx, config.DatabaseTimeout)
	t.Cleanup(cancel)
	return conn, op
}

func verifyTableRemoved(t *testing.T, ctx context.Context, cfg *pgx.ConnConfig) {
	t.Helper()
	conn, op := schemaConnection(t, ctx, cfg)
	var missing bool
	if err := conn.QueryRow(op, "SELECT to_regclass('public.services') IS NULL").Scan(&missing); err != nil || !missing {
		t.Fatal("down migration did not remove the services table")
	}
}

func verifySchema(t *testing.T, ctx context.Context, cfg *pgx.ConnConfig) {
	t.Helper()
	conn, op := schemaConnection(t, ctx, cfg)
	var version string
	if err := conn.QueryRow(op, "SHOW server_version_num").Scan(&version); err != nil || version != "180007" {
		t.Fatalf("unexpected PostgreSQL version number %q", version)
	}
	rows, err := conn.Query(op, `SELECT column_name || ':' || udt_name || ':' || is_nullable || ':' ||
		COALESCE(character_maximum_length::text, '-')
		FROM information_schema.columns WHERE table_schema = 'public' AND table_name = 'services'
		ORDER BY ordinal_position`)
	if err != nil {
		t.Fatal("query services metadata")
	}
	columns, err := pgx.CollectRows(rows, pgx.RowTo[string])
	want := "id:uuid:NO:-,name:varchar:NO:100,description:text:YES:-,version:varchar:NO:50,environment:varchar:NO:20,status:varchar:NO:20,owner:varchar:NO:100,created_at:timestamptz:NO:-,updated_at:timestamptz:NO:-"
	if err != nil || strings.Join(columns, ",") != want {
		t.Fatalf("unexpected services columns: %v", columns)
	}
	var id pgtype.UUID
	var created, updated time.Time
	const insert = `INSERT INTO services(name, version, environment, status, owner) VALUES ($1,$2,$3,$4,$5)`
	if err := conn.QueryRow(op, insert+" RETURNING id, created_at, updated_at",
		"orders-api", "1.0", "development", "active", "team").Scan(&id, &created, &updated); err != nil ||
		!id.Valid || id.Bytes == [16]byte{} || created.IsZero() || !created.Equal(updated) {
		t.Fatal("valid insert or generated fields did not match the schema")
	}
	if _, err := conn.Exec(op, insert, "orders-api", "1.0", "production", "active", "team"); err != nil {
		t.Fatal("same name in a different environment should be accepted")
	}

	cases := []struct {
		name, code string
		values     []any
	}{
		{"duplicate in environment", "23505", []any{"orders-api", "1.0", "development", "active", "team"}},
		{"bad environment", "23514", []any{"worker", "1.0", "test", "active", "team"}},
		{"bad status", "23514", []any{"worker", "1.0", "staging", "unknown", "team"}},
		{"bad name", "23514", []any{"Worker_API", "1.0", "staging", "active", "team"}},
		{"empty name", "23514", []any{"", "1.0", "staging", "active", "team"}},
		{"empty version", "23514", []any{"worker", "", "staging", "active", "team"}},
		{"empty environment", "23514", []any{"worker", "1.0", "", "active", "team"}},
		{"empty status", "23514", []any{"worker", "1.0", "staging", "", "team"}},
		{"blank owner", "23514", []any{"worker", "1.0", "staging", "active", " \t"}},
	}
	for i, name := range []string{"name", "version", "environment", "status", "owner"} {
		values := []any{"worker", "1.0", "staging", "active", "team"}
		values[i] = nil
		cases = append(cases, struct {
			name, code string
			values     []any
		}{"missing " + name, "23502", values})
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := conn.Exec(op, insert, tc.values...)
			var pgErr *pgconn.PgError
			if !errors.As(err, &pgErr) || pgErr.Code != tc.code {
				t.Errorf("expected PostgreSQL SQLSTATE %s", tc.code)
			}
		})
	}
}

func verifyRecovery(t *testing.T, ctx context.Context, db testcontainers.Container, port network.Port, hostPort, binary, probeBinary string, cfg *pgx.ConnConfig, signal syscall.Signal) {
	t.Helper()
	probe, err := net.Listen("tcp4", smokeAddress)
	if err != nil {
		t.Fatal("port 18080 must be free for the smoke test")
	}
	_ = probe.Close()

	// Pausing the real database interrupts its responses while preserving the
	// dynamically assigned host port throughout failure and recovery.
	paused := false
	t.Cleanup(func() {
		if paused {
			cleanupCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			if err := exec.CommandContext(cleanupCtx, "docker", "unpause", db.GetContainerID()).Run(); err != nil {
				t.Error("unpause disposable PostgreSQL before cleanup")
			}
		}
	})
	setDatabasePaused := func(wantPaused bool) {
		action := "unpause"
		if wantPaused {
			action = "pause"
		}
		if err := exec.CommandContext(ctx, "docker", action, db.GetContainerID()).Run(); err != nil {
			t.Fatalf("%s disposable PostgreSQL: %v", action, err)
		}
		paused = wantPaused
		info, err := db.Inspect(ctx)
		if err != nil || info.State.Paused != wantPaused {
			t.Fatal("disposable PostgreSQL did not reach the expected pause state")
		}
		if !wantPaused && verifyDatabaseBinding(t, ctx, db, port) != hostPort {
			t.Fatal("disposable PostgreSQL loopback port changed")
		}
	}

	setDatabasePaused(true)
	cmd := exec.CommandContext(ctx, binary)
	cmd.Env = append(os.Environ(), "PGAPPNAME="+smokeApplicationName)
	verifyCoverage := instrumentCommand(t, cmd, "api")
	logPath := filepath.Join(t.TempDir(), "api.log")
	log, err := os.Create(logPath)
	if err != nil {
		t.Fatal(err)
	}
	defer log.Close()
	cmd.Stderr = log
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	waited := false
	t.Cleanup(func() {
		if !waited {
			_ = cmd.Process.Kill()
			<-done
		}
	})

	client := &http.Client{Transport: &http.Transport{}, Timeout: 3 * time.Second}
	defer client.CloseIdleConnections()
	check := func(ready int) {
		t.Helper()
		expectHTTP(t, ctx, client, "/healthz", 200, `{"status":"ok"}`)
		if ready == 200 {
			expectHTTP(t, ctx, client, "/readyz", 200, `{"status":"ready"}`)
		} else {
			expectHTTP(t, ctx, client, "/readyz", 503, `{"error":{"code":"SERVICE_UNAVAILABLE","message":"Service unavailable"}}`)
		}
	}
	check(503)
	probeCommand := exec.CommandContext(ctx, probeBinary)
	verifyProbeCoverage := instrumentCommand(t, probeCommand, "healthprobe")
	if out, err := probeCommand.CombinedOutput(); err != nil {
		t.Fatalf("liveness subprocess: %v %s", err, out)
	}
	verifyProbeCoverage()
	listeners, err := exec.CommandContext(ctx, "ss", "-H", "-ltn", "sport = :18080").Output()
	fields := strings.Fields(string(listeners))
	if err != nil || len(fields) < 5 || strings.Count(strings.TrimSpace(string(listeners)), "\n") != 0 || fields[3] != smokeAddress {
		t.Fatal("expected exactly one API listener bound to IPv4 loopback on port 18080")
	}
	t.Logf("verified API listener on %s", smokeAddress)
	setDatabasePaused(false)
	check(200)
	remaining := verifyCRUDSmoke(t, ctx, client, cfg)
	setDatabasePaused(true)
	check(503)
	expectServiceRequest(t, ctx, client, "GET", "/api/v1/services/"+remaining, "", 503, "SERVICE_UNAVAILABLE")
	setDatabasePaused(false)
	check(200)
	expectServiceRequest(t, ctx, client, "GET", "/api/v1/services/"+remaining, "", 200, "")
	verifyConcurrentHTTP(t, ctx, client, cfg)
	expectServiceRequest(t, ctx, client, "DELETE", "/api/v1/services/"+remaining, "", 204, "")
	t.Log("same API process served health/readiness 200/503 at startup, then 200/200, 200/503, 200/200")

	monitor, op := schemaConnection(t, ctx, cfg)
	const sessionQuery = "SELECT count(*) FROM pg_stat_activity WHERE application_name = $1 AND pid <> pg_backend_pid()"
	var active int
	if err := monitor.QueryRow(op, sessionQuery, smokeApplicationName).Scan(&active); err != nil || active < 1 {
		t.Fatal("expected a PostgreSQL session owned by the API before signal")
	}

	if err := cmd.Process.Signal(signal); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-done:
		waited = true
		if err != nil {
			captured, readErr := os.ReadFile(logPath)
			if readErr != nil {
				t.Fatalf("API exit: %v (read logs: %v)", err, readErr)
			}
			t.Fatalf("API exit: %v\n%s", err, captured)
		}
	case <-time.After(12 * time.Second):
		t.Fatal("API did not shut down after signal")
	}
	logged, err := os.ReadFile(logPath)
	if err != nil || !bytes.Contains(logged, []byte("HTTP server stopped")) ||
		!bytes.Contains(logged, []byte("PostgreSQL connection pool closed")) {
		t.Fatal("missing HTTP shutdown or pool closure evidence")
	}
	if conn, err := net.DialTimeout("tcp4", smokeAddress, time.Second); err == nil {
		_ = conn.Close()
		t.Fatal("API listener remains reachable")
	}
	cleanupCtx, cancel := context.WithTimeout(ctx, config.DatabaseTimeout)
	defer cancel()
	tick := time.NewTicker(50 * time.Millisecond)
	defer tick.Stop()
	for {
		var remaining int
		if err := monitor.QueryRow(cleanupCtx, sessionQuery, smokeApplicationName).Scan(&remaining); err != nil {
			t.Fatal("query remaining API sessions")
		}
		if remaining == 0 {
			break
		}
		select {
		case <-cleanupCtx.Done():
			t.Fatal("API database sessions remained after shutdown")
		case <-tick.C:
		}
	}
	verifyCoverage()
	if bytes.Contains(logged, []byte("WARNING: DATA RACE")) {
		t.Fatalf("race in API subprocess:\n%s", logged)
	}
	t.Logf("%s exit 0, pool closure logged, HTTP listener closed, PostgreSQL API sessions %d → 0", signal, active)
}

func expectHTTP(t *testing.T, parent context.Context, client *http.Client, path string, status int, body string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(parent, 15*time.Second)
	defer cancel()
	tick := time.NewTicker(100 * time.Millisecond)
	defer tick.Stop()
	for {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://"+smokeAddress+path, nil)
		if err != nil {
			t.Fatal(err)
		}
		resp, err := client.Do(req)
		if err == nil {
			actual, readErr := io.ReadAll(resp.Body)
			_ = resp.Body.Close()
			if readErr == nil && resp.StatusCode == status && resp.Header.Get("Content-Type") == "application/json" &&
				strings.TrimSpace(string(actual)) == body {
				return
			}
		}
		select {
		case <-ctx.Done():
			t.Fatalf("%s did not return expected HTTP %d before the deadline", path, status)
		case <-tick.C:
		}
	}
}
