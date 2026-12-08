package itop

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"time"

	"github.com/LeRoiBabar/go-itop/internal/transport"
)

const defaultHTTPTimeout = 30 * time.Second

// Authenticator injects authentication parameters or headers into an outgoing
// iTop REST request before the form body is serialized (Hexagonal outbound port).
type Authenticator interface {
	Apply(form url.Values, req *http.Request) error
}

// HTTPDoer abstracts HTTP request execution, allowing *http.Client or custom
// mocks and adapters to be injected (Hexagonal outbound port).
type HTTPDoer interface {
	Do(req *http.Request) (*http.Response, error)
}

// Client executes Combodo iTop REST API operations using Go 1.27 generic methods.
type Client struct {
	sender *transport.Sender
}

// NewClient constructs a new iTop REST Client targeting baseURL
// (for example, "https://itop.example.com").
func NewClient(baseURL string, opts ...ClientOption) (*Client, error) {
	cfg := clientConfig{
		version: defaultAPIVersion,
		doer: &http.Client{
			Timeout: defaultHTTPTimeout,
		},
	}

	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
		if cfg.err != nil {
			return nil, cfg.err
		}
	}

	if cfg.auth == nil {
		return nil, errors.New("itop: an authenticator is required (use WithToken, WithCredentials, or WithAuthenticator)")
	}

	endpoint, err := transport.BuildEndpointURL(baseURL, cfg.version)
	if err != nil {
		return nil, err
	}

	return &Client{
		sender: transport.New(endpoint, cfg.version, cfg.userAgent, cfg.doer, cfg.auth),
	}, nil
}

func (c *Client) execute(ctx context.Context, operation string, reqPayload any) ([]byte, error) {
	rawReq, err := json.Marshal(reqPayload)
	if err != nil {
		return nil, fmt.Errorf("itop: marshal %s request: %w", operation, err)
	}

	rawResp, err := c.sender.Send(ctx, rawReq)
	if err != nil {
		return nil, err
	}

	var base baseEnvelope
	if err := json.Unmarshal(rawResp, &base); err != nil {
		return nil, fmt.Errorf("itop: decode %s response envelope: %w", operation, err)
	}
	if base.Code != CodeOK {
		return nil, &APIError{
			Operation: operation,
			Code:      base.Code,
			Message:   base.Message,
		}
	}

	return rawResp, nil
}

// CallRaw executes an arbitrary iTop REST operation (such as a custom extension verb)
// and decodes the JSON response into Resp after checking the global iTop status code.
func (c *Client) CallRaw[Resp any, Req any](ctx context.Context, operation string, req Req) (Resp, error) {
	var zero Resp
	rawResp, err := c.execute(ctx, operation, req)
	if err != nil {
		return zero, err
	}

	var out Resp
	if err := json.Unmarshal(rawResp, &out); err != nil {
		return zero, fmt.Errorf("itop: decode %s response: %w", operation, err)
	}
	return out, nil
}

// CheckCredentials verifies whether the provided user and password are valid and active in iTop.
func (c *Client) CheckCredentials(ctx context.Context, user, password string) (bool, error) {
	if user == "" || password == "" {
		return false, errors.New("itop: user and password must not be empty")
	}

	req := struct {
		Operation string `json:"operation"`
		User      string `json:"user"`
		Password  string `json:"password"`
	}{
		Operation: "core/check_credentials",
		User:      user,
		Password:  password,
	}

	resp, err := c.CallRaw[checkCredentialsResponse](ctx, "core/check_credentials", req)
	if err != nil {
		return false, err
	}
	return resp.Authorized, nil
}

// ListOperations retrieves all REST operations enabled on the target iTop instance.
func (c *Client) ListOperations(ctx context.Context) ([]OperationInfo, error) {
	req := struct {
		Operation string `json:"operation"`
	}{
		Operation: "list_operations",
	}

	resp, err := c.CallRaw[listOperationsResponse](ctx, "list_operations", req)
	if err != nil {
		return nil, err
	}
	return resp.Operations, nil
}
