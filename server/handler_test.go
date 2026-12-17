package server_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/damap-org/damap-integration/backend"
	"github.com/damap-org/damap-integration/domain"
	"github.com/damap-org/damap-integration/server"
)

type noLeaderBackend struct {
	backend.ConfiguredBackend
}

type lookupErrorBackend struct {
	backend.ConfiguredBackend
	err error
}

func (b lookupErrorBackend) GetProject(string) (*domain.DAMAPProject, error) {
	return nil, b.err
}

func (b lookupErrorBackend) GetPerson(string) (*domain.Person, error) {
	return nil, b.err
}

func TestMissingLookups(t *testing.T) {
	for _, path := range []string{"/api/projects/42", "/api/persons/42"} {
		t.Run(path, func(t *testing.T) {
			for _, tc := range []struct {
				name   string
				err    error
				status int
			}{
				{"wrapped value", fmt.Errorf("lookup: %w", domain.NotFoundError{Message: "not found"}), http.StatusNotFound},
				{"wrapped pointer", fmt.Errorf("lookup: %w", &domain.NotFoundError{Message: "not found"}), http.StatusNotFound},
				{"internal error", domain.InternalError{Message: "lookup failed"}, http.StatusInternalServerError},
			} {
				t.Run(tc.name, func(t *testing.T) {
					response := httptest.NewRecorder()
					server.NewHandler(lookupErrorBackend{err: tc.err}).ServeHTTP(response, httptest.NewRequest(http.MethodGet, path, nil))
					if response.Code != tc.status {
						t.Fatalf("expected HTTP %d, got %d: %s", tc.status, response.Code, response.Body.String())
					}
					if tc.status == http.StatusNotFound {
						if got := response.Header().Get("Content-Type"); got != "application/json" {
							t.Fatalf("expected application/json, got %q", got)
						}
						var body domain.NotFoundError
						if err := json.NewDecoder(response.Body).Decode(&body); err != nil {
							t.Fatal(err)
						}
						if body.Message != tc.err.Error() {
							t.Fatalf("expected message %q, got %q", tc.err.Error(), body.Message)
						}
					}
				})
			}
		})
	}
}

func (noLeaderBackend) GetLeaderForProject(id string) (*domain.Person, error) {
	return nil, fmt.Errorf("%w: project %q has no marked leader", domain.NotFoundError{Message: "not found"}, id)
}

func TestGetLeaderForProjectNotFound(t *testing.T) {
	response := httptest.NewRecorder()
	server.NewHandler(noLeaderBackend{}).ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/api/projects/42/leader", nil))

	if response.Code != http.StatusNotFound {
		t.Fatalf("expected HTTP 404, got %d: %s", response.Code, response.Body.String())
	}
	if got := response.Header().Get("Content-Type"); got != "application/json" {
		t.Fatalf("expected application/json, got %q", got)
	}
	var body domain.NotFoundError
	if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if want := `not found: project "42" has no marked leader`; body.Message != want {
		t.Fatalf("expected message %q, got %q", want, body.Message)
	}
}
