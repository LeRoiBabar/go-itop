package transport

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

// HTTPDoer executes an HTTP request and returns the HTTP response.
type HTTPDoer interface {
	Do(req *http.Request) (*http.Response, error)
}

// Authenticator injects authentication data into the form payload or HTTP request.
type Authenticator interface {
	Apply(form url.Values, req *http.Request) error
}

// Sender transmits JSON payloads to the iTop REST endpoint using form-urlencoded POST.
type Sender struct {
	endpoint  string
	version   string
	userAgent string
	doer      HTTPDoer
	auth      Authenticator
}

// New constructs a transport Sender.
func New(endpoint, version, userAgent string, doer HTTPDoer, auth Authenticator) *Sender {
	return &Sender{
		endpoint:  endpoint,
		version:   version,
		userAgent: userAgent,
		doer:      doer,
		auth:      auth,
	}
}

// BuildEndpointURL validates baseURL and builds <baseURL>/webservices/rest.php?version=<version>.
func BuildEndpointURL(baseURL, version string) (string, error) {
	trimmed := strings.TrimSpace(baseURL)
	if trimmed == "" {
		return "", errors.New("itop: baseURL must not be empty")
	}

	parsed, err := url.Parse(trimmed)
	if err != nil {
		return "", fmt.Errorf("itop: invalid baseURL: %w", err)
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return "", fmt.Errorf("itop: baseURL must use http or https scheme, got %q", parsed.Scheme)
	}
	if parsed.Host == "" {
		return "", errors.New("itop: baseURL must include a host")
	}

	parsed.Path = strings.TrimRight(parsed.Path, "/") + "/webservices/rest.php"
	q := parsed.Query()
	q.Set("version", version)
	parsed.RawQuery = q.Encode()

	return parsed.String(), nil
}

// Send encodes payload as json_data in an application/x-www-form-urlencoded POST
// request, applies authentication, executes the request, and verifies a 2xx status.
func (s *Sender) Send(ctx context.Context, payload []byte) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("itop: build request: %w", err)
	}

	req.Header.Set("Content-Type", "application/x-www-form-urlencoded; charset=UTF-8")
	req.Header.Set("Accept", "application/json")
	if s.userAgent != "" {
		req.Header.Set("User-Agent", s.userAgent)
	}

	form := url.Values{}
	form.Set("version", s.version)
	form.Set("json_data", string(payload))

	if err := s.auth.Apply(form, req); err != nil {
		return nil, err
	}

	encoded := form.Encode()
	req.Body = io.NopCloser(strings.NewReader(encoded))
	req.ContentLength = int64(len(encoded))
	req.GetBody = func() (io.ReadCloser, error) {
		return io.NopCloser(strings.NewReader(encoded)), nil
	}

	resp, err := s.doer.Do(req)
	if err != nil {
		return nil, fmt.Errorf("itop: execute request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("itop: read response body: %w", err)
	}

	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return nil, fmt.Errorf("itop: unexpected HTTP status %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}

	return body, nil
}
