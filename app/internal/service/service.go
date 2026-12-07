package service

import (
	"context"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/grdamico/cloudcitadel/app/internal/domain"
)

type repository interface {
	Create(context.Context, domain.Metadata) (domain.Service, error)
	Get(context.Context, string) (domain.Service, error)
	List(context.Context, domain.Query) (domain.Page, error)
	Update(context.Context, string, domain.Patch) (domain.Service, error)
	Delete(context.Context, string) error
}

type Registry struct{ repo repository }

func New(repo repository) *Registry { return &Registry{repo: repo} }

var (
	namePattern = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)
	idPattern   = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)
)

func invalid(field, message string) error {
	return &domain.ValidationError{Field: field, Message: message}
}

func validate(field, value string, max int) error {
	if strings.TrimSpace(value) == "" || strings.ContainsRune(value, 0) || !utf8.ValidString(value) || utf8.RuneCountInString(value) > max {
		return invalid(field, "Must be nonblank text within the field length limit")
	}
	switch field {
	case "name":
		if !namePattern.MatchString(value) {
			return invalid(field, "Must follow lowercase kebab-case")
		}
	case "environment":
		if value != "development" && value != "staging" && value != "production" {
			return invalid(field, "Must be development, staging or production")
		}
	case "status":
		if value != "active" && value != "inactive" {
			return invalid(field, "Must be active or inactive")
		}
	}
	return nil
}

func validateDescription(value *string) error {
	if value != nil && (strings.ContainsRune(*value, 0) || !utf8.ValidString(*value)) {
		return invalid("description", "Must be valid text")
	}
	return nil
}

func validateFields(name, version, environment, status, owner *string) error {
	for _, field := range []struct {
		name  string
		value *string
		max   int
	}{
		{"name", name, 100}, {"version", version, 50}, {"environment", environment, 20}, {"status", status, 20}, {"owner", owner, 100},
	} {
		if field.value != nil {
			if err := validate(field.name, *field.value, field.max); err != nil {
				return err
			}
		}
	}
	return nil
}

func (r *Registry) Create(ctx context.Context, data domain.Metadata) (domain.Service, error) {
	if err := validateFields(&data.Name, &data.Version, &data.Environment, &data.Status, &data.Owner); err != nil {
		return domain.Service{}, err
	}
	if err := validateDescription(data.Description); err != nil {
		return domain.Service{}, err
	}
	return r.repo.Create(ctx, data)
}

func (r *Registry) Get(ctx context.Context, id string) (domain.Service, error) {
	if !idPattern.MatchString(id) {
		return domain.Service{}, invalid("id", "Must be a UUID")
	}
	return r.repo.Get(ctx, id)
}

func (r *Registry) List(ctx context.Context, q domain.Query) (domain.Page, error) {
	if q.Limit < 1 || q.Limit > 100 {
		return domain.Page{}, invalid("limit", "Must be an integer from 1 through 100")
	}
	if q.Offset < 0 {
		return domain.Page{}, invalid("offset", "Must be a non-negative integer")
	}
	if err := validateFields(q.Name, nil, q.Environment, q.Status, q.Owner); err != nil {
		return domain.Page{}, err
	}
	return r.repo.List(ctx, q)
}

func (r *Registry) Update(ctx context.Context, id string, p domain.Patch) (domain.Service, error) {
	if !idPattern.MatchString(id) {
		return domain.Service{}, invalid("id", "Must be a UUID")
	}
	if p.Name == nil && p.Version == nil && p.Environment == nil && p.Status == nil && p.Owner == nil && !p.DescriptionSet {
		return domain.Service{}, invalid("body", "At least one mutable field is required")
	}
	if err := validateFields(p.Name, p.Version, p.Environment, p.Status, p.Owner); err != nil {
		return domain.Service{}, err
	}
	if err := validateDescription(p.Description); err != nil {
		return domain.Service{}, err
	}
	return r.repo.Update(ctx, id, p)
}

func (r *Registry) Delete(ctx context.Context, id string) error {
	if !idPattern.MatchString(id) {
		return invalid("id", "Must be a UUID")
	}
	return r.repo.Delete(ctx, id)
}
