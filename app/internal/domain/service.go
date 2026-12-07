package domain

import (
	"errors"
	"time"
)

var (
	ErrNotFound    = errors.New("service not found")
	ErrConflict    = errors.New("service already exists")
	ErrUnavailable = errors.New("database unavailable")
)

type Metadata struct {
	Name        string  `json:"name"`
	Description *string `json:"description"`
	Version     string  `json:"version"`
	Environment string  `json:"environment"`
	Status      string  `json:"status"`
	Owner       string  `json:"owner"`
}

type Service struct {
	ID string `json:"id"`
	Metadata
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Patch struct {
	Name, Version, Environment, Status, Owner *string
	Description                               *string
	DescriptionSet                            bool
}

type Query struct {
	Name, Environment, Status, Owner *string
	Limit                            int
	Offset                           int64
}

type Pagination struct {
	Limit  int   `json:"limit"`
	Offset int64 `json:"offset"`
	Total  int64 `json:"total"`
}

type Page struct {
	Items      []Service  `json:"items"`
	Pagination Pagination `json:"pagination"`
}

type ValidationError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

func (e *ValidationError) Error() string { return e.Field + ": " + e.Message }
