package itop_test

import (
	"net/http"
	"net/url"
	"testing"

	"github.com/LeRoiBabar/go-itop"
)

type customAuth struct {
	called bool
}

func (a *customAuth) Apply(form url.Values, req *http.Request) error {
	a.called = true
	req.Header.Set("Authorization", "Bearer custom-secret")
	return nil
}

func TestNewClient_AuthValidation(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		baseURL string
		opts    []itop.ClientOption
		wantErr bool
	}{
		{
			name:    "valid token auth",
			baseURL: "https://itop.example.com",
			opts:    []itop.ClientOption{itop.WithToken("secret-token")},
		},
		{
			name:    "valid credentials auth",
			baseURL: "https://itop.example.com/",
			opts:    []itop.ClientOption{itop.WithCredentials("api-user", "api-pass")},
		},
		{
			name:    "valid custom authenticator",
			baseURL: "https://itop.example.com/itop",
			opts:    []itop.ClientOption{itop.WithAuthenticator(&customAuth{})},
		},
		{
			name:    "missing authenticator fails",
			baseURL: "https://itop.example.com",
			wantErr: true,
		},
		{
			name:    "empty token fails",
			baseURL: "https://itop.example.com",
			opts:    []itop.ClientOption{itop.WithToken("")},
			wantErr: true,
		},
		{
			name:    "empty username fails",
			baseURL: "https://itop.example.com",
			opts:    []itop.ClientOption{itop.WithCredentials("", "pass")},
			wantErr: true,
		},
		{
			name:    "empty password fails",
			baseURL: "https://itop.example.com",
			opts:    []itop.ClientOption{itop.WithCredentials("user", "")},
			wantErr: true,
		},
		{
			name:    "invalid baseURL fails",
			baseURL: "://bad-url",
			opts:    []itop.ClientOption{itop.WithToken("secret-token")},
			wantErr: true,
		},
		{
			name:    "empty baseURL fails",
			baseURL: "",
			opts:    []itop.ClientOption{itop.WithToken("secret-token")},
			wantErr: true,
		},
		{
			name:    "empty version fails",
			baseURL: "https://itop.example.com",
			opts:    []itop.ClientOption{itop.WithToken("secret-token"), itop.WithVersion("")},
			wantErr: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			client, err := itop.NewClient(tc.baseURL, tc.opts...)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected error, got nil (client=%v)", client)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if client == nil {
				t.Fatal("expected non-nil client")
			}
		})
	}
}
