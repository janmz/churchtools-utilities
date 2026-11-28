// Package ctconfig contains the tool-independent parts of a ChurchTools tool
// configuration: instance URL normalisation and validation, credential
// checks, environment overrides and the sconfig-based storage of secrets
// (machine-bound encryption of fields named *Password / *SecurePassword).
//
// Each tool keeps its own Config struct (with its own JSON keys and
// defaults) and calls these helpers, so fixes to the shared logic reach all
// tools at once.
package ctconfig

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"strings"

	"github.com/janmz/churchtools-utilities/fileacl"
	"github.com/janmz/churchtools-utilities/iolimit"
	"github.com/janmz/sconfig/v3"
)

// DefaultConfigName is the usual config file name next to the tool.
const DefaultConfigName = "config.json"

// hardwareIDFunc replaces the machine identity for sconfig (tests only).
var hardwareIDFunc func() (uint64, error)

// SetTestEnvironment prepares sconfig for tests: config files below homeDir
// are accepted (sconfig only allows paths under the executable directory,
// the working directory or the home directory) and a fixed machine identity
// makes encryption independent of the test host. Not for production use.
func SetTestEnvironment(homeDir string) {
	sconfig.ResetForTest()
	sconfig.SetHomeDirForTest(homeDir)
	hardwareIDFunc = func() (uint64, error) { return 0x5eed, nil }
}

// CheckSize fails when the file at path is missing, unreadable or larger
// than iolimit.MaxConfigBytes. Call it before LoadSecure, which has no limit.
func CheckSize(path string) error {
	if _, err := iolimit.ReadFile(path, iolimit.MaxConfigBytes); err != nil {
		return fmt.Errorf("config lesen (%s): %w", path, err)
	}
	return nil
}

// LoadSecure reads path into cfg (a pointer to a struct) with sconfig:
// plaintext secrets are encrypted in the file, cfg receives the decrypted
// values. The file is then restricted to the current user, because sconfig
// may have rewritten it; if that fails, only a warning is printed.
func LoadSecure(cfg any, path string) error {
	if err := loadSecureNoACL(cfg, path); err != nil {
		return err
	}
	fileacl.RestrictOrWarn(path)
	return nil
}

// SaveSecure writes cfg (a pointer to a struct) with encrypted secrets and
// restricts the file to the current user.
func SaveSecure(cfg any, path string) error {
	value := reflect.ValueOf(cfg)
	if value.Kind() != reflect.Pointer || value.IsNil() {
		return errors.New("config speichern: zeiger auf struct erwartet")
	}
	// sconfig.UpdateConfig requires an initialised key state: load once into
	// a scratch value of the same type (a missing file is not created).
	scratch := reflect.New(value.Elem().Type()).Interface()
	if err := loadSecureNoACL(scratch, path); err != nil {
		return err
	}
	if err := sconfig.UpdateConfig(cfg, path); err != nil {
		return fmt.Errorf("config speichern: %w", err)
	}
	fileacl.RestrictOrWarn(path)
	return nil
}

func loadSecureNoACL(cfg any, path string) error {
	var err error
	if hardwareIDFunc != nil {
		err = sconfig.LoadConfig(cfg, 0, path, false, false, hardwareIDFunc)
	} else {
		err = sconfig.LoadConfig(cfg, 0, path, false, false)
	}
	if err != nil {
		return fmt.Errorf("config lesen (%s): %w", path, err)
	}
	return nil
}

// Exists reports whether a file exists at path.
func Exists(path string) bool {
	_, err := os.Stat(path)
	return !errors.Is(err, os.ErrNotExist)
}

// SetJSONKey stores one top-level key in a JSON config file without touching
// any other key (unknown keys are preserved, environment values are never
// written). A missing file is created.
func SetJSONKey(path, key string, value any) error {
	raw := map[string]any{}
	if Exists(path) {
		data, err := iolimit.ReadFile(path, iolimit.MaxConfigBytes)
		if err != nil {
			return fmt.Errorf("config lesen (%s): %w", path, err)
		}
		if err := json.Unmarshal(data, &raw); err != nil {
			return fmt.Errorf("config parsen: %w", err)
		}
	}
	raw[key] = value
	return WriteJSON(path, raw)
}

// WriteJSON writes value as indented JSON, atomically and restricted to the
// current user (a failed write never leaves an empty file behind).
func WriteJSON(path string, value any) error {
	if dir := filepath.Dir(path); dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return fmt.Errorf("config-verzeichnis anlegen: %w", err)
		}
	}
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return fmt.Errorf("config serialisieren: %w", err)
	}
	data = append(data, '\n')
	if err := fileacl.WriteAtomic(path, func(w io.Writer) error {
		_, err := w.Write(data)
		return err
	}); err != nil {
		return fmt.Errorf("config speichern: %w", err)
	}
	return nil
}

// Connection is the login-related part of a tool configuration.
type Connection struct {
	BaseURL    string
	MainURL    string
	LoginToken string
	Username   string
	Password   string
}

// Validate normalises BaseURL/MainURL in place and checks that the URLs are
// usable and that a login token or username/password is present.
func (c *Connection) Validate() error {
	if strings.TrimSpace(c.BaseURL) == "" {
		return errors.New("base_url fehlt (config oder CT_BASE_URL)")
	}
	c.BaseURL = NormalizeBaseURL(c.BaseURL)
	if err := ValidateInstanceURL("base_url", c.BaseURL); err != nil {
		return err
	}
	if strings.TrimSpace(c.MainURL) != "" {
		c.MainURL = NormalizeBaseURL(c.MainURL)
		if err := ValidateInstanceURL("main_url", c.MainURL); err != nil {
			return err
		}
	}
	hasToken := strings.TrimSpace(c.LoginToken) != ""
	hasPassword := strings.TrimSpace(c.Username) != "" && strings.TrimSpace(c.Password) != ""
	if !hasToken && !hasPassword {
		return errors.New("login_token oder username/password erforderlich")
	}
	return nil
}

// ApplyConnectionEnv overrides the connection fields from CT_BASE_URL,
// CT_MAIN_URL, CT_LOGIN_TOKEN, CT_USERNAME and CT_PASSWORD. The password is
// taken verbatim (spaces may be part of it). Never save a config afterwards.
func ApplyConnectionEnv(baseURL, mainURL, loginToken, username, password *string) {
	ApplyEnv(baseURL, "CT_BASE_URL")
	ApplyEnv(mainURL, "CT_MAIN_URL")
	ApplyEnv(loginToken, "CT_LOGIN_TOKEN")
	ApplyEnv(username, "CT_USERNAME")
	if v := os.Getenv("CT_PASSWORD"); strings.TrimSpace(v) != "" && password != nil {
		*password = v
	}
}

// ApplyEnv sets *dst to the trimmed value of the environment variable name
// when that is not empty.
func ApplyEnv(dst *string, name string) {
	if dst == nil {
		return
	}
	if v := strings.TrimSpace(os.Getenv(name)); v != "" {
		*dst = v
	}
}

// ValidateRange checks an integer setting (e.g. delay_ms) against bounds.
func ValidateRange(field string, value, minValue, maxValue int) error {
	if value < minValue || value > maxValue {
		return fmt.Errorf("%s muss zwischen %d und %d liegen (ist %d)", field, minValue, maxValue, value)
	}
	return nil
}

// ParseCommaSeparatedNames splits a comma-separated list and drops empty entries.
func ParseCommaSeparatedNames(raw string) []string {
	parts := strings.Split(raw, ",")
	names := make([]string, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		names = append(names, part)
	}
	return names
}

// NormalizeBaseURL removes trailing slashes and /api suffixes. When raw is
// only an instance name (no scheme), https://{name}.church.tools is assumed.
func NormalizeBaseURL(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	if !strings.Contains(raw, "://") {
		if u, err := BaseURLFromInstanceName(raw); err == nil {
			return u
		}
	}
	u := strings.TrimSuffix(raw, "/")
	return strings.TrimSuffix(u, "/api")
}

// BaseURLFromInstanceName builds https://{name}.church.tools from an instance
// name. Also accepts names with a .church.tools suffix or a full base URL.
func BaseURLFromInstanceName(name string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return "", errors.New("instanzname fehlt")
	}
	if strings.Contains(name, "://") {
		return NormalizeBaseURL(name), nil
	}
	name = strings.TrimSuffix(name, "/")
	name = strings.TrimSuffix(name, ".church.tools")
	if name == "" {
		return "", errors.New("instanzname fehlt")
	}
	for _, r := range name {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '-' {
			continue
		}
		return "", fmt.Errorf("ungültiger instanzname: %q", name)
	}
	return "https://" + strings.ToLower(name) + ".church.tools", nil
}

// ValidateInstanceURL accepts only https URLs; plain http is allowed for
// localhost (tests, local proxies) because credentials never leave the PC.
func ValidateInstanceURL(field, raw string) error {
	if raw == "" {
		return nil
	}
	parsed, err := url.Parse(raw)
	if err != nil || parsed.Host == "" {
		return fmt.Errorf("%s ungültig: %q", field, raw)
	}
	switch strings.ToLower(parsed.Scheme) {
	case "https":
		return nil
	case "http":
		host := strings.ToLower(parsed.Hostname())
		if host == "localhost" || host == "127.0.0.1" || host == "::1" {
			return nil
		}
		return fmt.Errorf("%s muss https verwenden (http nur für localhost): %q", field, raw)
	default:
		return fmt.Errorf("%s: nicht unterstütztes Schema %q", field, parsed.Scheme)
	}
}
