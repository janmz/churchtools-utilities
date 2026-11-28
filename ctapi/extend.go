package ctapi

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// This file exposes the request layer to tool-specific packages that add
// their own endpoints (e.g. invitations, relationships, service planning).
// All of them go through callAPI/doRequest, so authentication, CSRF, size
// limits, the 429 retry and the single re-login on 401 always apply.

// CallAPI performs a REST call below /api (path like "/persons/1"). On HTTP
// 401 it logs in again once and repeats the request. The caller interprets
// the status code; use NewAPIError for unexpected ones.
func (c *Client) CallAPI(method, path string, query url.Values, payload any) (int, []byte, error) {
	return c.callAPI(method, path, query, payload)
}

// GetAPI performs a GET request and returns the body of a 200 response.
func (c *Client) GetAPI(path string, query url.Values) ([]byte, error) {
	return c.getAPI(path, query)
}

// GetJSONData performs a GET request and returns the raw "data" member of
// the response envelope. errMessage describes a non-200 response.
func (c *Client) GetJSONData(path, errMessage string) (json.RawMessage, error) {
	return c.getJSONData(path, errMessage)
}

// GetJSONDataQuery is GetJSONData with query parameters.
func (c *Client) GetJSONDataQuery(path string, query url.Values, errMessage string) (json.RawMessage, error) {
	status, body, err := c.callAPI(http.MethodGet, path, query, nil)
	if err != nil {
		return nil, err
	}
	if status != http.StatusOK {
		return nil, newAPIError(status, errMessage, body)
	}
	var envelope struct {
		Data json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(body, &envelope); err != nil {
		return nil, fmt.Errorf("antwort von %s parsen: %w", path, err)
	}
	return envelope.Data, nil
}

// PostAPI sends a JSON POST request and returns status code and body.
func (c *Client) PostAPI(path string, payload any) (int, []byte, error) {
	return c.postAPI(path, payload)
}

// PutAPI sends a JSON PUT request and returns status code and body.
func (c *Client) PutAPI(path string, payload any) (int, []byte, error) {
	return c.putAPI(path, payload)
}

// FetchAPIPages loads all pages of a paginated list endpoint (with the
// page and total size limits of this package).
func (c *Client) FetchAPIPages(path string, query url.Values) ([]json.RawMessage, error) {
	return c.fetchAPIPages(path, query)
}

// FetchAPIList loads an unpaginated list endpoint.
func (c *Client) FetchAPIList(path string, query url.Values) ([]json.RawMessage, error) {
	return c.fetchAPIList(path, query)
}

// PostLegacyAJAX posts a JSON payload to the legacy AJAX endpoint of a
// module (e.g. module "churchdb" → /?q=churchdb/ajax). A CSRF token is
// loaded first when the session has none yet. No re-login is attempted.
func (c *Client) PostLegacyAJAX(module string, payload any) (int, []byte, error) {
	if strings.TrimSpace(c.csrfToken) == "" {
		token, err := c.fetchCSRFToken()
		if err != nil {
			return 0, nil, err
		}
		c.csrfToken = token
	}
	data, err := json.Marshal(payload)
	if err != nil {
		return 0, nil, err
	}
	reqURL := strings.TrimSuffix(c.baseURL, "/") + "/?q=" + url.QueryEscape(module) + "/ajax"
	// QueryEscape turns the "/" in module names into %2F; ChurchTools
	// expects it literally.
	reqURL = strings.ReplaceAll(reqURL, "%2F", "/")
	return c.doRequest(http.MethodPost, reqURL, data, true)
}

// NewAPIError builds an APIError with a shortened, printable response body.
func NewAPIError(status int, message string, body []byte) *APIError {
	return newAPIError(status, message, body)
}

// APIBodyMessage extracts the human-readable message from a ChurchTools
// error body, or returns fallback.
func APIBodyMessage(body []byte, fallback string) string {
	return apiBodyMessage(body, fallback)
}

// CleanMessage makes server text safe for terminal output.
func CleanMessage(text string) string {
	return cleanMessage(text)
}

// IsUnauthorized reports a ChurchTools 401 response.
func IsUnauthorized(err error) bool {
	return isUnauthorized(err)
}

// IsInvalidRequest reports a ChurchTools 400 or 422 response.
func IsInvalidRequest(err error) bool {
	return isInvalidRequest(err)
}

// DecodePerson decodes a person record including the flexible account,
// address and campus fields.
func DecodePerson(data json.RawMessage) (Person, error) {
	return decodePerson(data)
}

// IntFromAny converts a decoded JSON number (or numeric string) to int, for
// tool packages that decode loosely typed API fields themselves.
func IntFromAny(value any) (int, bool) {
	return intFromAny(value)
}

// SetSleepForTest replaces the wait used for HTTP 429 retries and returns
// a function that restores the previous one. Tests only.
func SetSleepForTest(fn func(time.Duration)) (restore func()) {
	previous := sleep
	sleep = fn
	return func() { sleep = previous }
}
