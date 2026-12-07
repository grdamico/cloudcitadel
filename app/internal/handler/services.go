package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/grdamico/cloudcitadel/app/internal/domain"
)

const servicesPath = "/api/v1/services"
const maxBody = 1 << 20

type registry interface {
	Create(context.Context, domain.Metadata) (domain.Service, error)
	Get(context.Context, string) (domain.Service, error)
	List(context.Context, domain.Query) (domain.Page, error)
	Update(context.Context, string, domain.Patch) (domain.Service, error)
	Delete(context.Context, string) error
}

type serviceHandler struct{ registry registry }

func RegisterServices(mux *http.ServeMux, registry registry) {
	h := serviceHandler{registry: registry}
	mux.HandleFunc(servicesPath, h.collection)
	mux.HandleFunc(servicesPath+"/{id}", h.item)
}

func (h serviceHandler) collection(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		p, ok := readMetadata(w, r)
		if !ok {
			return
		}
		// Missing values are left empty for domain validation.
		value := func(p *string) string {
			if p == nil {
				return ""
			}
			return *p
		}
		data := domain.Metadata{Name: value(p.Name), Description: p.Description, Version: value(p.Version),
			Environment: value(p.Environment), Status: value(p.Status), Owner: value(p.Owner)}
		created, err := h.registry.Create(r.Context(), data)
		if err != nil {
			writeServiceError(w, err)
			return
		}
		w.Header().Set("Location", servicesPath+"/"+created.ID)
		respond(w, http.StatusCreated, created)
	case http.MethodGet:
		q, err := parseQuery(r.URL.RawQuery)
		if err != nil {
			writeServiceError(w, err)
			return
		}
		page, err := h.registry.List(r.Context(), q)
		if err != nil {
			writeServiceError(w, err)
			return
		}
		respond(w, http.StatusOK, page)
	default:
		methodNotAllowed(w, "GET, POST")
	}
}

func (h serviceHandler) item(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	switch r.Method {
	case http.MethodGet:
		found, err := h.registry.Get(r.Context(), id)
		if err != nil {
			writeServiceError(w, err)
			return
		}
		respond(w, http.StatusOK, found)
	case http.MethodPatch:
		p, ok := readMetadata(w, r)
		if !ok {
			return
		}
		updated, err := h.registry.Update(r.Context(), id, p)
		if err != nil {
			writeServiceError(w, err)
			return
		}
		respond(w, http.StatusOK, updated)
	case http.MethodDelete:
		if err := h.registry.Delete(r.Context(), id); err != nil {
			writeServiceError(w, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	default:
		methodNotAllowed(w, "GET, PATCH, DELETE")
	}
}

func methodNotAllowed(w http.ResponseWriter, allow string) {
	w.Header().Set("Allow", allow)
	apiError(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "Method not allowed", nil)
}

func respond(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func apiError(w http.ResponseWriter, status int, code, message string, details []domain.ValidationError) {
	respond(w, status, map[string]any{"error": struct {
		Code    string                   `json:"code"`
		Message string                   `json:"message"`
		Details []domain.ValidationError `json:"details,omitempty"`
	}{code, message, details}})
}

func writeServiceError(w http.ResponseWriter, err error) {
	var invalid *domain.ValidationError
	switch {
	case errors.As(err, &invalid):
		apiError(w, 400, "VALIDATION_ERROR", "Invalid request", []domain.ValidationError{*invalid})
	case errors.Is(err, domain.ErrNotFound):
		apiError(w, 404, "SERVICE_NOT_FOUND", "Service not found", nil)
	case errors.Is(err, domain.ErrConflict):
		apiError(w, 409, "SERVICE_ALREADY_EXISTS", "Service already exists in this environment", nil)
	case errors.Is(err, domain.ErrUnavailable), errors.Is(err, context.DeadlineExceeded):
		apiError(w, 503, "SERVICE_UNAVAILABLE", "Service unavailable", nil)
	case errors.Is(err, context.Canceled):
		// There is no client left to receive an error.
	default:
		apiError(w, 500, "INTERNAL_ERROR", "Internal error", nil)
	}
}

func invalid(field, message string) error {
	return &domain.ValidationError{Field: field, Message: message}
}

func readMetadata(w http.ResponseWriter, r *http.Request) (domain.Patch, bool) {
	media, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || media != "application/json" {
		apiError(w, 415, "UNSUPPORTED_MEDIA_TYPE", "Content-Type must be application/json", nil)
		return domain.Patch{}, false
	}
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxBody))
	var tooLarge *http.MaxBytesError
	if errors.As(err, &tooLarge) {
		apiError(w, 413, "PAYLOAD_TOO_LARGE", "Request body exceeds 1 MiB", nil)
		return domain.Patch{}, false
	}
	if err != nil || !utf8.Valid(body) {
		writeServiceError(w, invalid("body", "Must be a valid JSON object"))
		return domain.Patch{}, false
	}
	patch, err := decodeMetadata(body)
	if err != nil {
		writeServiceError(w, err)
		return domain.Patch{}, false
	}
	return patch, true
}

func decodeMetadata(body []byte) (domain.Patch, error) {
	var p domain.Patch
	decoder := json.NewDecoder(bytes.NewReader(body))
	badJSON := invalid("body", "Must be a single valid JSON object")
	start, err := decoder.Token()
	if err != nil || start != json.Delim('{') {
		return p, badJSON
	}
	seen := make(map[string]bool)
	for decoder.More() {
		token, err := decoder.Token()
		if err != nil {
			return p, badJSON
		}
		key, ok := token.(string)
		if !ok {
			return p, badJSON
		}
		if seen[key] {
			return p, invalid(key, "Duplicate field")
		}
		seen[key] = true

		var dest **string
		switch key {
		case "name":
			dest = &p.Name
		case "description":
			dest = &p.Description
			p.DescriptionSet = true
		case "version":
			dest = &p.Version
		case "environment":
			dest = &p.Environment
		case "status":
			dest = &p.Status
		case "owner":
			dest = &p.Owner
		case "id", "created_at", "updated_at":
			return p, invalid(key, "Field is managed by the server")
		default:
			return p, invalid("body", "Unknown field")
		}
		if err := decoder.Decode(dest); err != nil {
			return p, invalid(key, "Must be a string")
		}
		if *dest == nil && key != "description" {
			return p, invalid(key, "Must not be null")
		}
	}
	if end, err := decoder.Token(); err != nil || end != json.Delim('}') {
		return p, badJSON
	}
	if _, err := decoder.Token(); !errors.Is(err, io.EOF) {
		return p, badJSON
	}
	return p, nil
}

func parseQuery(raw string) (domain.Query, error) {
	q := domain.Query{Limit: 20}
	values, err := url.ParseQuery(raw)
	if err != nil {
		return q, invalid("query", "Malformed query parameters")
	}
	for key, vals := range values {
		if len(vals) != 1 {
			return q, invalid("query", "Repeated query parameter")
		}
		v := vals[0]
		switch key {
		case "name":
			q.Name = &v
		case "environment":
			q.Environment = &v
		case "status":
			q.Status = &v
		case "owner":
			q.Owner = &v
		case "limit", "offset":
			if v == "" || strings.IndexFunc(v, func(r rune) bool { return r < '0' || r > '9' }) >= 0 {
				return q, invalid(key, "Must be a non-negative integer")
			}
			n, err := strconv.ParseUint(v, 10, 63)
			if err != nil || (key == "limit" && (n < 1 || n > 100)) {
				return q, invalid(key, "Outside the supported range")
			}
			if key == "limit" {
				q.Limit = int(n)
			} else {
				q.Offset = int64(n)
			}
		default:
			return q, invalid("query", "Unsupported query parameter")
		}
	}
	return q, nil
}
