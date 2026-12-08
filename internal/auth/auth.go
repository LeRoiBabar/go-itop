package auth

import (
	"errors"
	"net/http"
	"net/url"
)

// Token authenticates iTop REST requests using a personal or application token (auth_token).
type Token struct {
	value string
}

// NewToken validates and creates a Token authenticator.
func NewToken(token string) (Token, error) {
	if token == "" {
		return Token{}, errors.New("itop: token must not be empty")
	}
	return Token{value: token}, nil
}

// Apply injects auth_token into the outgoing form payload.
func (t Token) Apply(form url.Values, _ *http.Request) error {
	if t.value == "" {
		return errors.New("itop: authentication token must not be empty")
	}
	form.Set("auth_token", t.value)
	return nil
}

// Credentials authenticates iTop REST requests using form-based username and password.
type Credentials struct {
	user     string
	password string
}

// NewCredentials validates and creates a Credentials authenticator.
func NewCredentials(user, password string) (Credentials, error) {
	if user == "" || password == "" {
		return Credentials{}, errors.New("itop: username and password must not be empty")
	}
	return Credentials{user: user, password: password}, nil
}

// Apply injects auth_user and auth_pwd into the outgoing form payload.
func (c Credentials) Apply(form url.Values, _ *http.Request) error {
	if c.user == "" || c.password == "" {
		return errors.New("itop: username and password must not be empty")
	}
	form.Set("auth_user", c.user)
	form.Set("auth_pwd", c.password)
	return nil
}
