package ctconfig_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/janmz/churchtools-utilities/ctconfig"
)

// TestMain lets sconfig accept config files in the temp directory used by
// t.TempDir() and fixes the machine identity used for encryption.
func TestMain(m *testing.M) {
	ctconfig.SetTestEnvironment(os.TempDir())
	os.Exit(m.Run())
}

// sampleConfig uses the sconfig naming convention for secrets.
type sampleConfig struct {
	BaseURL                  string `json:"base_url"`
	LoginTokenPassword       string `json:"login_token,omitempty"`
	LoginTokenSecurePassword string `json:"login_token_secure,omitempty"`
	Extra                    int    `json:"extra,omitempty"`
}

func TestLoadSecureEncryptsPlaintextOnDisk(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(path, []byte(`{"base_url":"https://x.church.tools","login_token":"klartext-token"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	var cfg sampleConfig
	if err := ctconfig.CheckSize(path); err != nil {
		t.Fatal(err)
	}
	if err := ctconfig.LoadSecure(&cfg, path); err != nil {
		t.Fatalf("LoadSecure: %v", err)
	}
	if cfg.LoginTokenPassword != "klartext-token" {
		t.Fatalf("decrypted token = %q", cfg.LoginTokenPassword)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), "klartext-token") || !strings.Contains(string(data), `"login_token_secure"`) {
		t.Fatalf("token not encrypted on disk:\n%s", data)
	}
}

func TestSaveSecureRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	cfg := sampleConfig{BaseURL: "https://x.church.tools", LoginTokenPassword: "neu", Extra: 7}
	if err := ctconfig.SaveSecure(&cfg, path); err != nil {
		t.Fatalf("SaveSecure: %v", err)
	}
	var loaded sampleConfig
	if err := ctconfig.LoadSecure(&loaded, path); err != nil {
		t.Fatal(err)
	}
	if loaded.LoginTokenPassword != "neu" || loaded.Extra != 7 {
		t.Fatalf("loaded = %+v", loaded)
	}
	if err := ctconfig.SaveSecure(cfg, path); err == nil {
		t.Fatal("SaveSecure must reject a non-pointer")
	}
}

func TestSetJSONKeyPreservesOtherKeys(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(path, []byte(`{"base_url":"https://x.church.tools","unknown":{"a":1}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := ctconfig.SetJSONKey(path, "campus_id", 4); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var raw map[string]any
	if err := json.Unmarshal(data, &raw); err != nil {
		t.Fatal(err)
	}
	if raw["campus_id"] != float64(4) || raw["base_url"] != "https://x.church.tools" || raw["unknown"] == nil {
		t.Fatalf("raw = %v", raw)
	}
}

func TestConnectionValidate(t *testing.T) {
	tests := []struct {
		name    string
		conn    ctconfig.Connection
		wantErr string
		wantURL string
	}{
		{"instance name", ctconfig.Connection{BaseURL: "Gemeinde", LoginToken: "t"}, "", "https://gemeinde.church.tools"},
		{"api suffix", ctconfig.Connection{BaseURL: "https://x.church.tools/api/", LoginToken: "t"}, "", "https://x.church.tools"},
		{"localhost http", ctconfig.Connection{BaseURL: "http://localhost:8080", LoginToken: "t"}, "", "http://localhost:8080"},
		{"remote http", ctconfig.Connection{BaseURL: "http://x.church.tools", LoginToken: "t"}, "https", ""},
		{"missing url", ctconfig.Connection{LoginToken: "t"}, "base_url fehlt", ""},
		{"missing login", ctconfig.Connection{BaseURL: "https://x.church.tools", Username: "u"}, "login_token", ""},
		{"bad main", ctconfig.Connection{BaseURL: "https://x.church.tools", MainURL: "ftp://y", LoginToken: "t"}, "main_url", ""},
		{"password", ctconfig.Connection{BaseURL: "https://x.church.tools", Username: "u", Password: " p "}, "", "https://x.church.tools"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			conn := tt.conn
			err := conn.Validate()
			if tt.wantErr == "" {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				if conn.BaseURL != tt.wantURL {
					t.Fatalf("BaseURL = %q, want %q", conn.BaseURL, tt.wantURL)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("error = %v, want %q", err, tt.wantErr)
			}
		})
	}
}

func TestApplyConnectionEnv(t *testing.T) {
	t.Setenv("CT_BASE_URL", " https://env.church.tools ")
	t.Setenv("CT_PASSWORD", " mit leerzeichen ")
	t.Setenv("CT_USERNAME", "")
	base, main, token, user, pass := "https://file.church.tools", "", "", "datei", ""
	ctconfig.ApplyConnectionEnv(&base, &main, &token, &user, &pass)
	if base != "https://env.church.tools" || user != "datei" || pass != " mit leerzeichen " {
		t.Fatalf("base=%q user=%q pass=%q", base, user, pass)
	}
}

func TestParseCommaSeparatedNamesAndRange(t *testing.T) {
	got := ctconfig.ParseCommaSeparatedNames(" a, ,b ,")
	if len(got) != 2 || got[0] != "a" || got[1] != "b" {
		t.Fatalf("names = %q", got)
	}
	if err := ctconfig.ValidateRange("delay_ms", 70000, 0, 60000); err == nil {
		t.Fatal("expected range error")
	}
}

func TestBaseURLFromInstanceNameRejectsInvalid(t *testing.T) {
	for _, name := range []string{"", "a b", "x/y", "ä"} {
		if _, err := ctconfig.BaseURLFromInstanceName(name); err == nil {
			t.Fatalf("%q accepted", name)
		}
	}
}
