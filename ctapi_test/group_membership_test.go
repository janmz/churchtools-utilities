package ctapi_test

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/janmz/churchtools-utilities/ctapi"
)

func TestRequestGroupMembershipUsesPublicSignupOnForbidden(t *testing.T) {
	var tokenCalls int
	mux := http.NewServeMux()
	mux.HandleFunc("/api/whoami", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"data": map[string]any{"id": 77, "firstName": "Max", "lastName": "Muster", "email": "max@example.org"},
		})
	})
	mux.HandleFunc("/api/csrftoken", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"data": "csrf"})
	})
	mux.HandleFunc("/api/groups/955/members/77", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPut {
			http.Error(w, "method", http.StatusMethodNotAllowed)
			return
		}
		w.WriteHeader(http.StatusForbidden)
		_, _ = w.Write([]byte(`{"message":"error.forbidden.add.group.member"}`))
	})
	mux.HandleFunc("/api/publicgroups/955/form", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "method", http.StatusMethodNotAllowed)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"data": map[string]any{
				"token": "form-token",
				"group": map[string]any{
					"id":         955,
					"name":       "ChurchTools Admin",
					"autoAccept": true,
				},
			},
		})
	})
	// The membership status is not readable (403), so the person's own
	// group list is checked first: not yet a member.
	mux.HandleFunc("/api/persons/77/groups", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"data": []map[string]any{}})
	})
	mux.HandleFunc("/api/publicgroups/955/token", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method", http.StatusMethodNotAllowed)
			return
		}
		tokenCalls++
		body, _ := io.ReadAll(r.Body)
		if !strings.Contains(string(body), `"personId":77`) {
			t.Fatalf("unexpected token body: %s", body)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"data": map[string]any{"token": "signup-token"},
		})
	})
	mux.HandleFunc("/api/publicgroups/955/signup", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method", http.StatusMethodNotAllowed)
			return
		}
		body, _ := io.ReadAll(r.Body)
		if !strings.Contains(string(body), `"token":"signup-token"`) {
			t.Fatalf("unexpected signup body: %s", body)
		}
		w.WriteHeader(http.StatusNoContent)
	})

	server := httptest.NewServer(mux)
	defer server.Close()

	client := ctapi.NewClient(server.URL, "token", "", "")
	if err := client.Login(); err != nil {
		t.Fatal(err)
	}

	// Without confirmation the public signup must not be used.
	denied, err := client.RequestGroupMembership(955, 77)
	if err != nil {
		t.Fatal(err)
	}
	if denied.Status != ctapi.MembershipDenied || tokenCalls != 0 {
		t.Fatalf("unconfirmed: status = %q, tokenCalls = %d", denied.Status, tokenCalls)
	}

	asked := 0
	client.SetPublicSignupConfirm(func(groupID, personID int) bool {
		asked++
		return groupID == 955 && personID == 77
	})
	result, err := client.RequestGroupMembership(955, 77)
	if err != nil {
		t.Fatal(err)
	}
	if asked != 1 {
		t.Fatalf("confirm called %d times, want 1", asked)
	}
	if result.Status != ctapi.MembershipActive {
		t.Fatalf("status = %q message = %q", result.Status, result.Message)
	}
	if result.Message == "" {
		t.Fatalf("expected non-empty message for active signup, got %q", result.Message)
	}
	if tokenCalls != 1 {
		t.Fatalf("tokenCalls = %d", tokenCalls)
	}
}
