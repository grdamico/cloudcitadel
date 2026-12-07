//go:build integration

package main

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/grdamico/cloudcitadel/app/internal/domain"
	"github.com/grdamico/cloudcitadel/app/internal/repository"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func strptr(s string) *string { return &s }

func verifyRepository(t *testing.T, ctx context.Context, cfg *pgxpool.Config) {
	t.Helper()
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal("initialize integration pool")
	}
	defer pool.Close()
	repo := repository.New(pool)
	base := domain.Metadata{Name: "repository-test", Description: strptr("original"), Version: "nightly", Environment: "development", Status: "active", Owner: "O'Reilly (SELECT example)"}
	original, err := repo.Create(ctx, base)
	if err != nil || original.ID == "" || original.CreatedAt.IsZero() || !original.CreatedAt.Equal(original.UpdatedAt) ||
		original.CreatedAt.Location() != time.UTC || original.Owner != base.Owner || original.Description == nil || *original.Description != *base.Description {
		t.Fatalf("unexpected generated or persisted metadata: %v", err)
	}
	got, err := repo.Get(ctx, original.ID)
	if err != nil || got.ID != original.ID || got.Name != original.Name || got.Owner != original.Owner || !got.CreatedAt.Equal(original.CreatedAt) {
		t.Fatalf("read: %v", err)
	}
	if _, err := repo.Create(ctx, base); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("duplicate: %v", err)
	}
	other := base
	other.Environment = "production"
	other.Status = "inactive"
	other.Owner = "other owner"
	second, err := repo.Create(ctx, other)
	if err != nil {
		t.Fatalf("cross-environment name: %v", err)
	}

	raceMetadata := base
	raceMetadata.Name = "repository-race"
	results := parallelWrites(func() error { _, err := repo.Create(ctx, raceMetadata); return err },
		func() error { _, err := repo.Create(ctx, raceMetadata); return err })
	if !((results[0] == nil && errors.Is(results[1], domain.ErrConflict)) || (results[1] == nil && errors.Is(results[0], domain.ErrConflict))) {
		t.Fatalf("concurrent creates: %v", results)
	}
	racePage, err := repo.List(ctx, domain.Query{Name: &raceMetadata.Name, Limit: 100})
	if err != nil || racePage.Pagination.Total != 1 {
		t.Fatalf("concurrent creation persisted unexpected count: %v", err)
	}

	cases := []struct {
		name  string
		query domain.Query
		total int64
	}{
		{"name", domain.Query{Name: &base.Name}, 2},
		{"environment", domain.Query{Name: &base.Name, Environment: &other.Environment}, 1},
		{"status", domain.Query{Name: &base.Name, Status: &other.Status}, 1},
		{"owner with SQL-like text", domain.Query{Owner: &base.Owner}, 2},
		{"combined", domain.Query{Name: &base.Name, Environment: &other.Environment, Status: &base.Status}, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			q := tc.query
			q.Limit = 100
			page, err := repo.List(ctx, q)
			if err != nil || page.Items == nil || page.Pagination.Total != tc.total || int64(len(page.Items)) != tc.total {
				t.Fatalf("filtered page: total=%d items=%d err=%v", page.Pagination.Total, len(page.Items), err)
			}
		})
	}

	latest, err := repo.List(ctx, domain.Query{Name: &base.Name, Limit: 1})
	if err != nil || latest.Pagination.Total != 2 || len(latest.Items) != 1 || latest.Items[0].ID != second.ID {
		t.Fatalf("created_at ordering: %v", err)
	}
	// Exercise the UUID tie-breaker using two equal creation timestamps.
	conn, op := schemaConnection(t, ctx, cfg.ConnConfig)
	if _, err := conn.Exec(op, "UPDATE services SET created_at=$1 WHERE id IN ($2,$3)", original.CreatedAt, original.ID, second.ID); err != nil {
		t.Fatal(err)
	}
	wantIDs := []string{original.ID, second.ID}
	if wantIDs[0] < wantIDs[1] {
		wantIDs[0], wantIDs[1] = wantIDs[1], wantIDs[0]
	}
	for i, id := range wantIDs {
		page, err := repo.List(ctx, domain.Query{Name: &base.Name, Limit: 1, Offset: int64(i)})
		if err != nil || page.Pagination.Total != 2 || len(page.Items) != 1 || page.Items[0].ID != id {
			t.Fatalf("tie-break page %d: %v", i, err)
		}
	}
	empty, err := repo.List(ctx, domain.Query{Name: &base.Name, Limit: 1, Offset: 10})
	if err != nil || empty.Items == nil || len(empty.Items) != 0 || empty.Pagination.Total != 2 {
		t.Fatalf("empty page: %v", err)
	}

	updated, err := repo.Update(ctx, original.ID, domain.Patch{DescriptionSet: true, Version: strptr("2026 build")})
	if err != nil || updated.Description != nil || updated.Version != "2026 build" || updated.Owner != base.Owner ||
		!updated.CreatedAt.Equal(original.CreatedAt) || !updated.UpdatedAt.After(original.UpdatedAt) {
		t.Fatalf("partial update: %v", err)
	}
	if _, err := repo.Update(ctx, original.ID, domain.Patch{Environment: &other.Environment, Owner: strptr("must not persist")}); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("update uniqueness: %v", err)
	}
	got, err = repo.Get(ctx, original.ID)
	if err != nil || got.Owner != base.Owner || got.Environment != base.Environment || !got.UpdatedAt.Equal(updated.UpdatedAt) {
		t.Fatalf("conflicting PATCH was not atomic: %v", err)
	}

	results = parallelWrites(func() error {
		_, err := repo.Update(ctx, original.ID, domain.Patch{Owner: strptr("new owner")})
		return err
	},
		func() error {
			_, err := repo.Update(ctx, original.ID, domain.Patch{Status: strptr("inactive")})
			return err
		})
	got, err = repo.Get(ctx, original.ID)
	if results[0] != nil || results[1] != nil || err != nil || got.Owner != "new owner" || got.Status != "inactive" || got.Version != "2026 build" {
		t.Fatalf("lost concurrent PATCH fields: %v %v", results, err)
	}

	lockCtx, cancelLock := context.WithTimeout(ctx, 10*time.Second)
	defer cancelLock()
	lock, err := pool.Begin(lockCtx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = lock.Rollback(t.Context()) }()
	if _, err := lock.Exec(lockCtx, "SELECT id FROM services WHERE id=$1 FOR UPDATE", original.ID); err != nil {
		t.Fatal(err)
	}
	start := time.Now()
	_, err = repo.Update(ctx, original.ID, domain.Patch{Owner: strptr("blocked")})
	if !errors.Is(err, domain.ErrUnavailable) || time.Since(start) > 4*time.Second {
		t.Fatalf("operation deadline: %v after %v", err, time.Since(start))
	}
	canceled, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := repo.Update(canceled, original.ID, domain.Patch{Owner: strptr("canceled")}); !errors.Is(err, context.Canceled) {
		t.Fatalf("request cancellation: %v", err)
	}
	if err := lock.Rollback(lockCtx); err != nil {
		t.Fatal(err)
	}

	if err := repo.Delete(ctx, original.ID); err != nil {
		t.Fatal(err)
	}
	assertAbsent(t, ctx, cfg.ConnConfig, original.ID)
	if _, err := repo.Get(ctx, original.ID); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("missing get: %v", err)
	}
	if _, err := repo.Update(ctx, original.ID, domain.Patch{Owner: strptr("absent")}); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("missing update: %v", err)
	}
	if err := repo.Delete(ctx, original.ID); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("missing delete: %v", err)
	}
}

func parallelWrites(first, second func() error) [2]error {
	start := make(chan struct{})
	ready := make(chan struct{}, 2)
	results := make(chan error, 2)
	for _, write := range []func() error{first, second} {
		go func() { ready <- struct{}{}; <-start; results <- write() }()
	}
	<-ready
	<-ready
	close(start)
	return [2]error{<-results, <-results}
}

func assertAbsent(t *testing.T, ctx context.Context, cfg *pgx.ConnConfig, id string) {
	t.Helper()
	conn, op := schemaConnection(t, ctx, cfg)
	var exists bool
	if err := conn.QueryRow(op, "SELECT EXISTS (SELECT 1 FROM services WHERE id=$1)", id).Scan(&exists); err != nil || exists {
		t.Fatalf("deleted record remains or query failed: %v", err)
	}
}

func verifyCRUDSmoke(t *testing.T, ctx context.Context, client *http.Client, cfg *pgx.ConnConfig) string {
	t.Helper()
	const path = "/api/v1/services"
	const body = `{"name":"smoke-api","version":"nightly","description":"smoke","environment":"development","status":"active","owner":"smoke team"}`
	created, headers := expectServiceRequest(t, ctx, client, "POST", path, body, 201, "")
	var first domain.Service
	if err := json.Unmarshal(created, &first); err != nil || first.ID == "" || first.CreatedAt.IsZero() ||
		headers.Get("Location") != path+"/"+first.ID {
		t.Fatal("POST did not return generated resource and Location")
	}
	item := path + "/" + first.ID
	fetched, _ := expectServiceRequest(t, ctx, client, "GET", item, "", 200, "")
	var got domain.Service
	if json.Unmarshal(fetched, &got) != nil || got.ID != first.ID || got.Owner != first.Owner {
		t.Fatal("GET did not return persisted service")
	}
	expectServiceRequest(t, ctx, client, "POST", path, body, 409, "SERVICE_ALREADY_EXISTS")
	otherBody, _ := expectServiceRequest(t, ctx, client, "POST", path, strings.Replace(body, "development", "production", 1), 201, "")
	var other domain.Service
	if json.Unmarshal(otherBody, &other) != nil || other.ID == "" || other.ID == first.ID || other.Environment != "production" {
		t.Fatal("other environment not persisted")
	}
	list, _ := expectServiceRequest(t, ctx, client, "GET", path+"?name=smoke-api&status=active&limit=1&offset=1", "", 200, "")
	var page domain.Page
	if json.Unmarshal(list, &page) != nil || page.Pagination != (domain.Pagination{Limit: 1, Offset: 1, Total: 2}) || len(page.Items) != 1 || page.Items[0].ID != first.ID {
		t.Fatal("filtered pagination did not return expected service and total")
	}
	patched, _ := expectServiceRequest(t, ctx, client, "PATCH", item, `{"description":null,"status":"inactive"}`, 200, "")
	var update domain.Service
	if json.Unmarshal(patched, &update) != nil || update.ID != first.ID || update.Description != nil || update.Status != "inactive" ||
		update.Owner != first.Owner || update.Name != first.Name || update.Version != first.Version || !update.CreatedAt.Equal(first.CreatedAt) || !update.UpdatedAt.After(first.UpdatedAt) {
		t.Fatal("PATCH did not clear description and preserve omitted fields")
	}
	expectServiceRequest(t, ctx, client, "DELETE", item, "", 204, "")
	expectServiceRequest(t, ctx, client, "GET", item, "", 404, "SERVICE_NOT_FOUND")
	assertAbsent(t, ctx, cfg, first.ID)
	t.Log("actual CLI API smoke: create, retrieve, 409 duplicate, cross-environment create, filtered page, atomic PATCH, hard delete and 404")
	return other.ID
}

func expectServiceRequest(t *testing.T, ctx context.Context, client *http.Client, method, path, body string, status int, code string) ([]byte, http.Header) {
	t.Helper()
	req, err := http.NewRequestWithContext(ctx, method, "http://"+smokeAddress+path, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	// CRUD uses the three-second database budget plus time to deliver the HTTP response.
	crudClient := http.Client{Transport: client.Transport, Timeout: 5 * time.Second}
	resp, err := crudClient.Do(req)
	if err != nil {
		t.Fatalf("%s %s: %v", method, path, err)
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil || resp.StatusCode != status {
		t.Fatalf("%s %s returned %d, want %d: %s", method, path, resp.StatusCode, status, data)
	}
	if status == 204 {
		if len(data) != 0 {
			t.Fatal("204 returned a response body")
		}
	} else if resp.Header.Get("Content-Type") != "application/json" {
		t.Fatal("expected JSON response")
	}
	if code != "" {
		var response struct{ Error struct{ Code string } }
		if json.Unmarshal(data, &response) != nil || response.Error.Code != code {
			t.Fatalf("expected error %s: %s", code, data)
		}
	}
	return data, resp.Header
}
