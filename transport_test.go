package itop_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/LeRoiBabar/go-itop"
)

type mockHTTPDoer struct {
	lastReq *http.Request
	rawBody string
	resp    *http.Response
	err     error
}

func (m *mockHTTPDoer) Do(req *http.Request) (*http.Response, error) {
	m.lastReq = req
	if req.Body != nil {
		b, _ := io.ReadAll(req.Body)
		m.rawBody = string(b)
	}
	if m.err != nil {
		return nil, m.err
	}
	return m.resp, nil
}

func TestClient_TransportFormEncodingAndAuth(t *testing.T) {
	t.Parallel()

	t.Run("token auth form request", func(t *testing.T) {
		t.Parallel()

		doer := &mockHTTPDoer{
			resp: &http.Response{
				StatusCode: http.StatusOK,
				Body:       io.NopCloser(strings.NewReader(`{"code":0,"message":"Operations: 0","operations":[]}`)),
			},
		}

		client, err := itop.NewClient(
			"https://itop.example.com/subpath/",
			itop.WithToken("tok-123"),
			itop.WithVersion("1.4"),
			itop.WithHTTPClient(doer),
		)
		if err != nil {
			t.Fatalf("NewClient() error: %v", err)
		}

		if _, err := client.ListOperations(context.Background()); err != nil {
			t.Fatalf("ListOperations() error: %v", err)
		}

		if doer.lastReq == nil {
			t.Fatal("expected HTTP request to be sent")
		}
		if doer.lastReq.Method != http.MethodPost {
			t.Errorf("Method = %s, want POST", doer.lastReq.Method)
		}
		wantURL := "https://itop.example.com/subpath/webservices/rest.php?version=1.4"
		if doer.lastReq.URL.String() != wantURL {
			t.Errorf("URL = %s, want %s", doer.lastReq.URL.String(), wantURL)
		}
		if ct := doer.lastReq.Header.Get("Content-Type"); !strings.HasPrefix(ct, "application/x-www-form-urlencoded") {
			t.Errorf("Content-Type = %q, want application/x-www-form-urlencoded", ct)
		}

		form, err := url.ParseQuery(doer.rawBody)
		if err != nil {
			t.Fatalf("ParseQuery() error: %v", err)
		}
		if form.Get("auth_token") != "tok-123" {
			t.Errorf("auth_token = %q, want tok-123", form.Get("auth_token"))
		}
		if form.Get("version") != "1.4" {
			t.Errorf("version = %q, want 1.4", form.Get("version"))
		}
		if form.Get("json_data") != `{"operation":"list_operations"}` {
			t.Errorf("json_data = %q, want {\"operation\":\"list_operations\"}", form.Get("json_data"))
		}
	})

	t.Run("credentials auth over httptest server", func(t *testing.T) {
		t.Parallel()

		var gotForm url.Values
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if err := r.ParseForm(); err != nil {
				t.Fatalf("ParseForm() error: %v", err)
			}
			gotForm = r.PostForm
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"code":0,"message":"","authorized":true}`))
		}))
		defer srv.Close()

		client, err := itop.NewClient(srv.URL, itop.WithCredentials("admin", "secret"))
		if err != nil {
			t.Fatalf("NewClient() error: %v", err)
		}

		ok, err := client.CheckCredentials(context.Background(), "john", "doe")
		if err != nil {
			t.Fatalf("CheckCredentials() error: %v", err)
		}
		if !ok {
			t.Error("expected CheckCredentials() == true")
		}
		if gotForm.Get("auth_user") != "admin" || gotForm.Get("auth_pwd") != "secret" {
			t.Errorf("unexpected auth form fields: %v", gotForm)
		}
	})

	t.Run("HTTP non-2xx status returns error", func(t *testing.T) {
		t.Parallel()

		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			http.Error(w, "bad gateway", http.StatusBadGateway)
		}))
		defer srv.Close()

		client, err := itop.NewClient(srv.URL, itop.WithToken("tok"))
		if err != nil {
			t.Fatalf("NewClient() error: %v", err)
		}

		if _, err := client.ListOperations(context.Background()); err == nil {
			t.Fatal("expected error on HTTP 502, got nil")
		}
	})
}
