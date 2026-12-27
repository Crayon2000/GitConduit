package application

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestGogsCreateRepoDescription(t *testing.T) {
	atLimit := strings.Repeat("a", 255)
	unicodeLimit := strings.Repeat("界", 254) + "🌍"

	for _, tt := range []struct {
		name     string
		endpoint ApiEndpoint
		input    string
		want     string
	}{
		{"empty", EndpointUser, "", ""},
		{"at limit", EndpointUser, atLimit, atLimit},
		{"over limit", EndpointUser, atLimit + "x", atLimit},
		{"multibyte at limit", EndpointOrganization, unicodeLimit, unicodeLimit},
		{"multibyte over limit", EndpointOrganization, unicodeLimit + "x", unicodeLimit},
	} {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				var payload struct{ Description string }
				if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
					t.Error(err)
					w.WriteHeader(http.StatusBadRequest)
					return
				}
				if payload.Description != tt.want {
					t.Errorf("sent description %q, want %q", payload.Description, tt.want)
				}
				w.WriteHeader(http.StatusCreated)
				w.Write([]byte(`{"owner":{},"name":"repo","full_name":"owner/repo","private":false,"clone_url":""}`))
			}))
			defer server.Close()

			app := &GogsApp{}
			app.SetApiUrl(server.URL)
			source := Repository{Name: "repo", Description: tt.input}
			if _, err := app.CreateRepo(tt.endpoint, "owner", source); err != nil {
				t.Fatal(err)
			}
		})
	}
}
