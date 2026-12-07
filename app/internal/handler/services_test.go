package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/grdamico/cloudcitadel/app/internal/domain"
	"github.com/grdamico/cloudcitadel/app/internal/service"
)

const testServiceID = "00000000-0000-0000-0000-000000000001"
const validBody = `{"name":"registry-api","version":"nightly","environment":"development","status":"active","owner":"platform"}`

type repositoryStub struct {
	err   error
	query domain.Query
	patch domain.Patch
}

func (s *repositoryStub) Create(_ context.Context, m domain.Metadata) (domain.Service, error) {
	return domain.Service{ID: testServiceID, Metadata: m, CreatedAt: time.Unix(1, 0).UTC(), UpdatedAt: time.Unix(1, 0).UTC()}, s.err
}
func (s *repositoryStub) Get(context.Context, string) (domain.Service, error) {
	return domain.Service{ID: testServiceID}, s.err
}
func (s *repositoryStub) List(_ context.Context, q domain.Query) (domain.Page, error) {
	s.query = q
	return domain.Page{Items: []domain.Service{}, Pagination: domain.Pagination{Limit: q.Limit, Offset: q.Offset, Total: 4}}, s.err
}
func (s *repositoryStub) Update(_ context.Context, _ string, p domain.Patch) (domain.Service, error) {
	s.patch = p
	return domain.Service{ID: testServiceID}, s.err
}
func (s *repositoryStub) Delete(context.Context, string) error { return s.err }

func request(repo *repositoryStub, method, path, media, body string) *httptest.ResponseRecorder {
	mux := New(func(context.Context) error { return nil })
	RegisterServices(mux, service.New(repo))
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", media)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	return w
}
func TestServicesSuccess(t *testing.T) {
	repo := &repositoryStub{}
	item := servicesPath + "/" + testServiceID
	create := request(repo, "POST", servicesPath, "application/json; charset=utf-8", validBody)
	var created domain.Service
	if create.Code != 201 || create.Header().Get("Location") != item || create.Header().Get("Content-Type") != "application/json" ||
		json.Unmarshal(create.Body.Bytes(), &created) != nil || created.ID != testServiceID || created.Version != "nightly" || created.CreatedAt.IsZero() {
		t.Fatalf("unexpected create response: %d %v %s", create.Code, create.Header(), create.Body)
	}
	get := request(repo, "GET", item, "", "")
	var got domain.Service
	if get.Code != 200 || get.Header().Get("Content-Type") != "application/json" || json.Unmarshal(get.Body.Bytes(), &got) != nil || got.ID != testServiceID {
		t.Fatal("get failed")
	}
	listed := request(repo, "GET", servicesPath+"?limit=1&offset=2&name=registry-api&owner=platform&status=active&environment=development", "", "")
	var page domain.Page
	if listed.Code != 200 || listed.Header().Get("Content-Type") != "application/json" || json.Unmarshal(listed.Body.Bytes(), &page) != nil ||
		page.Items == nil || page.Pagination != (domain.Pagination{Limit: 1, Offset: 2, Total: 4}) || repo.query.Owner == nil || *repo.query.Owner != "platform" {
		t.Fatalf("list: %s", listed.Body)
	}
	defaults := request(repo, "GET", servicesPath, "", "")
	if defaults.Code != 200 || repo.query.Limit != 20 || repo.query.Offset != 0 {
		t.Fatal("wrong defaults")
	}
	patched := request(repo, "PATCH", item, "application/json", `{"description":null,"owner":"new-owner"}`)
	if patched.Code != 200 || patched.Header().Get("Content-Type") != "application/json" || json.Unmarshal(patched.Body.Bytes(), &got) != nil ||
		got.ID != testServiceID || !repo.patch.DescriptionSet || repo.patch.Description != nil || repo.patch.Owner == nil || *repo.patch.Owner != "new-owner" || repo.patch.Name != nil {
		t.Fatal("unexpected PATCH semantics")
	}
	deleted := request(repo, "DELETE", item, "", "")
	if deleted.Code != 204 || deleted.Body.Len() != 0 {
		t.Fatal("delete must return empty 204")
	}
}

func TestServicesErrors(t *testing.T) {
	item := servicesPath + "/" + testServiceID
	cases := []struct {
		name, method, path, media, body string
		status                          int
		code, allow                     string
		err                             error
	}{
		{"bad UUID", "GET", servicesPath + "/invalid", "", "", 400, "VALIDATION_ERROR", "", nil},
		{"bad UUID delete", "DELETE", servicesPath + "/invalid", "", "", 400, "VALIDATION_ERROR", "", nil},
		{"bad JSON", "POST", servicesPath, "application/json", `{"name":`, 400, "VALIDATION_ERROR", "", nil},
		{"unknown field", "POST", servicesPath, "application/json", `{"extra":"x"}`, 400, "VALIDATION_ERROR", "", nil},
		{"duplicate key", "POST", servicesPath, "application/json", `{"name":"x","na\u006de":"y"}`, 400, "VALIDATION_ERROR", "", nil},
		{"trailing JSON", "POST", servicesPath, "application/json", validBody + `{}`, 400, "VALIDATION_ERROR", "", nil},
		{"not object", "POST", servicesPath, "application/json", `[]`, 400, "VALIDATION_ERROR", "", nil},
		{"oversized", "PATCH", item, "application/json", strings.Repeat(" ", maxBody+1), 413, "PAYLOAD_TOO_LARGE", "", nil},
		{"media type", "POST", servicesPath, "text/plain", validBody, 415, "UNSUPPORTED_MEDIA_TYPE", "", nil},
		{"malformed media type", "POST", servicesPath, "application/json; invalid", validBody, 415, "UNSUPPORTED_MEDIA_TYPE", "", nil},
		{"collection method", "PUT", servicesPath, "", "", 405, "METHOD_NOT_ALLOWED", "GET, POST", nil},
		{"item method", "POST", item, "", "", 405, "METHOD_NOT_ALLOWED", "GET, PATCH, DELETE", nil},
		{"empty PATCH", "PATCH", item, "application/json", `{}`, 400, "VALIDATION_ERROR", "", nil},
		{"required null", "PATCH", item, "application/json", `{"owner":null}`, 400, "VALIDATION_ERROR", "", nil},
		{"immutable ID", "POST", servicesPath, "application/json", `{"id":"x"}`, 400, "VALIDATION_ERROR", "", nil},
		{"immutable created", "PATCH", item, "application/json", `{"created_at":"x"}`, 400, "VALIDATION_ERROR", "", nil},
		{"immutable updated", "PATCH", item, "application/json", `{"updated_at":null}`, 400, "VALIDATION_ERROR", "", nil},
		{"wrong JSON value type", "PATCH", item, "application/json", `{"owner":2}`, 400, "VALIDATION_ERROR", "", nil},
		{"invalid filter", "GET", servicesPath + "?status=unknown", "", "", 400, "VALIDATION_ERROR", "", nil},
		{"repeat filter", "GET", servicesPath + "?owner=a&owner=b", "", "", 400, "VALIDATION_ERROR", "", nil},
		{"unknown query", "GET", servicesPath + "?sort=created_at", "", "", 400, "VALIDATION_ERROR", "", nil},
		{"malformed query", "GET", servicesPath + "?owner=%", "", "", 400, "VALIDATION_ERROR", "", nil},
		{"negative offset", "GET", servicesPath + "?offset=-1", "", "", 400, "VALIDATION_ERROR", "", nil},
		{"limit above max", "GET", servicesPath + "?limit=101", "", "", 400, "VALIDATION_ERROR", "", nil},
		{"zero limit", "GET", servicesPath + "?limit=0", "", "", 400, "VALIDATION_ERROR", "", nil},
		{"offset overflow", "GET", servicesPath + "?offset=9223372036854775808", "", "", 400, "VALIDATION_ERROR", "", nil},
		{"duplicate service", "POST", servicesPath, "application/json", validBody, 409, "SERVICE_ALREADY_EXISTS", "", domain.ErrConflict},
		{"update conflict", "PATCH", item, "application/json", `{"owner":"user"}`, 409, "SERVICE_ALREADY_EXISTS", "", domain.ErrConflict},
		{"absent service", "GET", item, "", "", 404, "SERVICE_NOT_FOUND", "", domain.ErrNotFound},
		{"absent delete", "DELETE", item, "", "", 404, "SERVICE_NOT_FOUND", "", domain.ErrNotFound},
		{"absent update", "PATCH", item, "application/json", `{"owner":"user"}`, 404, "SERVICE_NOT_FOUND", "", domain.ErrNotFound},
		{"unavailable", "GET", item, "", "", 503, "SERVICE_UNAVAILABLE", "", domain.ErrUnavailable},
		{"timeout", "GET", servicesPath, "", "", 503, "SERVICE_UNAVAILABLE", "", context.DeadlineExceeded},
		{"internal error", "GET", item, "", "", 500, "INTERNAL_ERROR", "", errors.New("sensitive driver failure")},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := request(&repositoryStub{err: tc.err}, tc.method, tc.path, tc.media, tc.body)
			var body struct {
				Error struct{ Code, Message string }
			}
			if w.Code != tc.status || w.Header().Get("Allow") != tc.allow || w.Header().Get("Content-Type") != "application/json" ||
				json.Unmarshal(w.Body.Bytes(), &body) != nil || body.Error.Code != tc.code || body.Error.Message == "" || strings.Contains(w.Body.String(), "sensitive") {
				t.Fatalf("unexpected error: %d %v %s", w.Code, w.Header(), w.Body)
			}
		})
	}
}
