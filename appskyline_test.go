package appskyline

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func testClient(t *testing.T, handler http.HandlerFunc) *Client {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	return &Client{BaseURL: server.URL, APIKey: "test-key"}
}

func TestAppsSendsBasicAuth(t *testing.T) {
	client := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/apps" {
			t.Errorf("path = %q", r.URL.Path)
		}
		if r.Header.Get("Authorization") != "Basic dGVzdC1rZXk=" {
			t.Errorf("authorization = %q", r.Header.Get("Authorization"))
		}
		json.NewEncoder(w).Encode([]App{{ID: "a1", Name: "DodoDentist", Store: "ios-app-store"}})
	})

	apps, err := client.Apps(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(apps) != 1 || apps[0].Name != "DodoDentist" {
		t.Fatalf("apps = %+v", apps)
	}
}

func TestAppReadsOne(t *testing.T) {
	client := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/apps/a1" {
			t.Errorf("path = %q", r.URL.Path)
		}
		json.NewEncoder(w).Encode(App{ID: "a1", Name: "Hotelumo"})
	})

	app, err := client.App(context.Background(), "a1")
	if err != nil {
		t.Fatal(err)
	}
	if app.Name != "Hotelumo" {
		t.Fatalf("app = %+v", app)
	}
}

func TestKeywordsAndErrors(t *testing.T) {
	client := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/keywords" {
			json.NewEncoder(w).Encode([]Keyword{{ID: "k1", SearchTerms: []string{"dental software"}, Country: "us"}})
			return
		}
		w.WriteHeader(http.StatusForbidden)
		json.NewEncoder(w).Encode(map[string]any{"name": "ForbiddenError", "message": "missing scope", "status": 403})
	})

	keywords, err := client.Keywords(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(keywords) != 1 || keywords[0].SearchTerms[0] != "dental software" {
		t.Fatalf("keywords = %+v", keywords)
	}

	if _, err := client.App(context.Background(), "nope"); err == nil {
		t.Fatal("expected an error")
	} else if apiError, ok := err.(*APIError); !ok || apiError.StatusCode != 403 {
		t.Fatalf("err = %v", err)
	}
}

func TestRequiresAPIKey(t *testing.T) {
	client := &Client{BaseURL: "http://127.0.0.1:0"}
	if _, err := client.Apps(context.Background()); err == nil {
		t.Fatal("expected an error without an API key")
	}
}
