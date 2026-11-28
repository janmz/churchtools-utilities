package ctapi_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/janmz/churchtools-utilities/ctapi"
)

func TestLoginAndCurrentUserCampus(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/whoami", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Login test-token" {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"data": map[string]any{"id": 1, "campusId": 3, "firstName": "Admin", "lastName": "User"},
		})
	})
	mux.HandleFunc("/api/csrftoken", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"data": "csrf-test"})
	})
	server := httptest.NewServer(mux)
	defer server.Close()

	client := ctapi.NewClient(server.URL, "test-token", "", "")
	if err := client.Login(); err != nil {
		t.Fatalf("Login: %v", err)
	}
	campusID, err := client.CurrentUserCampusID()
	if err != nil || campusID != 3 {
		t.Fatalf("campusID = %d, %v", campusID, err)
	}
	if client.PersonID() != 1 {
		t.Fatalf("PersonID = %d", client.PersonID())
	}
}

func TestExtensionAPISendsCSRFAndQuery(t *testing.T) {
	mux := http.NewServeMux()
	var postCSRF, gotQuery string
	mux.HandleFunc("/api/things", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			gotQuery = r.URL.RawQuery
			_ = json.NewEncoder(w).Encode(map[string]any{"data": []map[string]any{{"id": 1}, {"id": 2}}})
		case http.MethodPost:
			postCSRF = r.Header.Get("CSRF-Token")
			w.WriteHeader(http.StatusCreated)
		}
	})
	client := newLoggedInClient(t, mux)

	data, err := client.GetJSONDataQuery("/things", url.Values{"from": {"2026-01-01"}}, "")
	if err != nil {
		t.Fatal(err)
	}
	var items []map[string]int
	if err := json.Unmarshal(data, &items); err != nil || len(items) != 2 {
		t.Fatalf("items = %v, %v", items, err)
	}
	if gotQuery != "from=2026-01-01" {
		t.Fatalf("query = %q", gotQuery)
	}
	list, err := client.FetchAPIList("/things", nil)
	if err != nil || len(list) != 2 {
		t.Fatalf("FetchAPIList = %d, %v", len(list), err)
	}
	status, _, err := client.PostAPI("/things", map[string]int{"a": 1})
	if err != nil || status != http.StatusCreated {
		t.Fatalf("PostAPI = %d, %v", status, err)
	}
	if postCSRF != "csrf" {
		t.Fatalf("CSRF-Token = %q", postCSRF)
	}
}

func TestGetJSONDataQueryReturnsAPIError(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/missing", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusForbidden)
		_, _ = w.Write([]byte(`{"message":"keine Rechte"}`))
	})
	client := newLoggedInClient(t, mux)
	_, err := client.GetJSONDataQuery("/missing", nil, "Liste laden")
	if !ctapi.IsForbidden(err) {
		t.Fatalf("expected forbidden, got %v", err)
	}
	if !strings.Contains(err.Error(), "keine Rechte") {
		t.Fatalf("server message missing: %v", err)
	}
}

func TestPostLegacyAJAXUsesModulePath(t *testing.T) {
	mux := http.NewServeMux()
	var gotQuery, gotCSRF string
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		gotQuery = r.URL.RawQuery
		gotCSRF = r.Header.Get("CSRF-Token")
		_, _ = w.Write([]byte(`{"status":"success"}`))
	})
	client := newLoggedInClient(t, mux)
	status, body, err := client.PostLegacyAJAX("churchdb", map[string]string{"func": "x"})
	if err != nil || status != http.StatusOK || !strings.Contains(string(body), "success") {
		t.Fatalf("PostLegacyAJAX = %d %s %v", status, body, err)
	}
	if gotQuery != "q=churchdb/ajax" || gotCSRF != "csrf" {
		t.Fatalf("query %q csrf %q", gotQuery, gotCSRF)
	}
}

func TestRetryAfter429UsesSleepStub(t *testing.T) {
	var waited time.Duration
	restore := ctapi.SetSleepForTest(func(d time.Duration) { waited += d })
	defer restore()

	mux := http.NewServeMux()
	calls := 0
	mux.HandleFunc("/api/busy", func(w http.ResponseWriter, r *http.Request) {
		calls++
		if calls == 1 {
			w.Header().Set("Retry-After", "3")
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"data": "ok"})
	})
	client := newLoggedInClient(t, mux)
	if _, err := client.GetJSONData("/busy", ""); err != nil {
		t.Fatal(err)
	}
	if calls != 2 || waited != 3*time.Second {
		t.Fatalf("calls %d waited %v", calls, waited)
	}
}

func TestIsForbidden(t *testing.T) {
	if !ctapi.IsForbidden(&ctapi.APIError{StatusCode: 403}) {
		t.Fatal("expected forbidden")
	}
	if ctapi.IsForbidden(&ctapi.APIError{StatusCode: 404}) {
		t.Fatal("expected not forbidden")
	}
}

func TestLogin(t *testing.T) {
	mux := http.NewServeMux()

	mux.HandleFunc("/api/whoami", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Login test-token" {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"data": map[string]any{
				"id":        1,
				"campusId":  3,
				"firstName": "Admin",
				"lastName":  "User",
				"email":     "admin@example.org",
			},
		})
	})

	mux.HandleFunc("/api/csrftoken", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"data": "csrf-test"})
	})

	server := httptest.NewServer(mux)
	defer server.Close()

	client := ctapi.NewClient(server.URL, "test-token", "", "")
	if err := client.Login(); err != nil {
		t.Fatalf("Login: %v", err)
	}

	campusID, err := client.CurrentUserCampusID()
	if err != nil {
		t.Fatalf("CurrentUserCampusID: %v", err)
	}
	if campusID != 3 {
		t.Fatalf("campusID = %d", campusID)
	}
}
