package service

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/grdamico/cloudcitadel/app/internal/domain"
)

const testID = "00000000-0000-0000-0000-000000000001"

type fakeRepository struct {
	calls int
	err   error
	patch domain.Patch
}

func (f *fakeRepository) Create(_ context.Context, m domain.Metadata) (domain.Service, error) {
	f.calls++
	return domain.Service{ID: testID, Metadata: m}, f.err
}
func (f *fakeRepository) Get(context.Context, string) (domain.Service, error) {
	f.calls++
	return domain.Service{}, f.err
}
func (f *fakeRepository) List(context.Context, domain.Query) (domain.Page, error) {
	f.calls++
	return domain.Page{}, f.err
}
func (f *fakeRepository) Update(_ context.Context, _ string, p domain.Patch) (domain.Service, error) {
	f.calls++
	f.patch = p
	return domain.Service{}, f.err
}
func (f *fakeRepository) Delete(context.Context, string) error { f.calls++; return f.err }
func validMetadata() domain.Metadata {
	return domain.Metadata{Name: "orders-api", Version: "custom build name", Environment: "development", Status: "active", Owner: "platform"}
}
func TestCreateValidation(t *testing.T) {
	cases := []struct {
		name  string
		edit  func(*domain.Metadata)
		field string
	}{
		{"missing name", func(m *domain.Metadata) { m.Name = "" }, "name"},
		{"invalid name", func(m *domain.Metadata) { m.Name = "Orders_API" }, "name"},
		{"long name", func(m *domain.Metadata) { m.Name = strings.Repeat("x", 101) }, "name"},
		{"missing version", func(m *domain.Metadata) { m.Version = "  " }, "version"},
		{"long version", func(m *domain.Metadata) { m.Version = strings.Repeat("é", 51) }, "version"},
		{"missing environment", func(m *domain.Metadata) { m.Environment = "" }, "environment"},
		{"invalid environment", func(m *domain.Metadata) { m.Environment = "qa" }, "environment"},
		{"missing status", func(m *domain.Metadata) { m.Status = "" }, "status"},
		{"invalid status", func(m *domain.Metadata) { m.Status = "healthy" }, "status"},
		{"blank owner", func(m *domain.Metadata) { m.Owner = "\t" }, "owner"},
		{"long owner", func(m *domain.Metadata) { m.Owner = strings.Repeat("x", 101) }, "owner"},
		{"invalid text", func(m *domain.Metadata) { s := "a\x00b"; m.Description = &s }, "description"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			repo := &fakeRepository{}
			m := validMetadata()
			tc.edit(&m)
			_, err := New(repo).Create(t.Context(), m)
			var invalid *domain.ValidationError
			if !errors.As(err, &invalid) || invalid.Field != tc.field || repo.calls != 0 {
				t.Fatalf("unexpected validation: %v", err)
			}
		})
	}
	repo := &fakeRepository{}
	m := validMetadata()
	got, err := New(repo).Create(t.Context(), m)
	if err != nil || got.Metadata != m || got.ID != testID {
		t.Fatalf("create: %+v %v", got, err)
	}
}
func TestRegistryPatchAndErrors(t *testing.T) {
	repo := &fakeRepository{}
	r := New(repo)
	ctx := t.Context()
	if _, err := r.Update(ctx, testID, domain.Patch{}); err == nil {
		t.Fatal("accepted empty PATCH")
	}
	if _, err := r.Update(ctx, testID, domain.Patch{DescriptionSet: true}); err != nil || !repo.patch.DescriptionSet || repo.patch.Description != nil || repo.patch.Owner != nil {
		t.Fatalf("description clearing did not preserve omitted fields: %+v %v", repo.patch, err)
	}
	if _, err := r.Get(ctx, "not-a-uuid"); err == nil {
		t.Fatal("accepted invalid UUID")
	}
	if err := r.Delete(ctx, "not-a-uuid"); err == nil {
		t.Fatal("accepted invalid UUID")
	}
	if _, err := r.Update(ctx, "not-a-uuid", domain.Patch{DescriptionSet: true}); err == nil {
		t.Fatal("accepted invalid UUID")
	}
	repo.err = domain.ErrConflict
	if _, err := r.Create(ctx, validMetadata()); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("conflict: %v", err)
	}
	if _, err := r.Update(ctx, testID, domain.Patch{DescriptionSet: true}); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("update conflict: %v", err)
	}
	repo.err = domain.ErrNotFound
	if _, err := r.Get(ctx, testID); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("missing: %v", err)
	}
	if err := r.Delete(ctx, testID); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("missing delete: %v", err)
	}
	failure := errors.New("repository failed")
	repo.err = failure
	if _, err := r.List(ctx, domain.Query{Limit: 20}); !errors.Is(err, failure) {
		t.Fatalf("unexpected error: %v", err)
	}
}
func TestListValidation(t *testing.T) {
	invalidOwner := " "
	for _, q := range []domain.Query{{Limit: 0}, {Limit: 101}, {Limit: 1, Offset: -1}, {Limit: 1, Owner: &invalidOwner}} {
		repo := &fakeRepository{}
		if _, err := New(repo).List(t.Context(), q); err == nil || repo.calls != 0 {
			t.Fatalf("invalid query was forwarded: %+v", q)
		}
	}
}
