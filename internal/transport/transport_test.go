package transport_test

import (
	"context"
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/LeRoiBabar/go-itop/internal/auth"
	"github.com/LeRoiBabar/go-itop/internal/transport"
)

type spyDoer struct {
	req  *http.Request
	body string
	resp *http.Response
}

func (s *spyDoer) Do(req *http.Request) (*http.Response, error) {
	s.req = req
	if req.Body != nil {
		b, _ := io.ReadAll(req.Body)
		s.body = string(b)
	}
	return s.resp, nil
}

func TestBuildEndpointURL(t *testing.T) {
	t.Parallel()

	got, err := transport.BuildEndpointURL("https://itop.example.com/app/", "1.3")
	if err != nil {
		t.Fatalf("BuildEndpointURL() error: %v", err)
	}
	want := "https://itop.example.com/app/webservices/rest.php?version=1.3"
	if got != want {
		t.Errorf("BuildEndpointURL() = %q, want %q", got, want)
	}
}

func TestSender_Send(t *testing.T) {
	t.Parallel()

	doer := &spyDoer{
		resp: &http.Response{
			StatusCode: http.StatusOK,
			Body:       io.NopCloser(strings.NewReader(`{"code":0}`)),
		},
	}

	tok, err := auth.NewToken("tok-abc")
	if err != nil {
		t.Fatalf("NewToken() error: %v", err)
	}

	sender := transport.New("https://itop.example.com/webservices/rest.php?version=1.3", "1.3", "go-itop/1.0", doer, tok)
	body, err := sender.Send(context.Background(), []byte(`{"operation":"list_operations"}`))
	if err != nil {
		t.Fatalf("Send() error: %v", err)
	}
	if string(body) != `{"code":0}` {
		t.Errorf("body = %s, want {\"code\":0}", string(body))
	}
	if doer.req.Header.Get("User-Agent") != "go-itop/1.0" {
		t.Errorf("User-Agent = %q, want go-itop/1.0", doer.req.Header.Get("User-Agent"))
	}

	form, err := url.ParseQuery(doer.body)
	if err != nil {
		t.Fatalf("ParseQuery() error: %v", err)
	}
	if form.Get("auth_token") != "tok-abc" {
		t.Errorf("auth_token = %q, want tok-abc", form.Get("auth_token"))
	}
}
