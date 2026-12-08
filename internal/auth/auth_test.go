package auth_test

import (
	"net/http"
	"net/url"
	"testing"

	"github.com/LeRoiBabar/go-itop/internal/auth"
)

func TestToken(t *testing.T) {
	t.Parallel()

	if _, err := auth.NewToken(""); err == nil {
		t.Fatal("expected error for empty token")
	}

	tok, err := auth.NewToken("secret-token")
	if err != nil {
		t.Fatalf("NewToken() error: %v", err)
	}

	form := url.Values{}
	req, _ := http.NewRequest(http.MethodPost, "https://itop.example.com", nil)
	if err := tok.Apply(form, req); err != nil {
		t.Fatalf("Apply() error: %v", err)
	}
	if got := form.Get("auth_token"); got != "secret-token" {
		t.Errorf("auth_token = %q, want secret-token", got)
	}
}

func TestCredentials(t *testing.T) {
	t.Parallel()

	if _, err := auth.NewCredentials("", "pwd"); err == nil {
		t.Fatal("expected error for empty username")
	}
	if _, err := auth.NewCredentials("user", ""); err == nil {
		t.Fatal("expected error for empty password")
	}

	creds, err := auth.NewCredentials("api-user", "api-pass")
	if err != nil {
		t.Fatalf("NewCredentials() error: %v", err)
	}

	form := url.Values{}
	req, _ := http.NewRequest(http.MethodPost, "https://itop.example.com", nil)
	if err := creds.Apply(form, req); err != nil {
		t.Fatalf("Apply() error: %v", err)
	}
	if got := form.Get("auth_user"); got != "api-user" {
		t.Errorf("auth_user = %q, want api-user", got)
	}
	if got := form.Get("auth_pwd"); got != "api-pass" {
		t.Errorf("auth_pwd = %q, want api-pass", got)
	}
}
