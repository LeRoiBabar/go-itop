package main_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"

	"github.com/LeRoiBabar/go-itop"
)

type UserRequest struct {
	Ref         string `json:"ref,omitempty"`
	Title       string `json:"title,omitempty"`
	Description string `json:"description,omitempty"`
	Status      string `json:"status,omitempty"`
	OrgID       int    `json:"org_id,omitempty"`
	CallerID    int    `json:"caller_id,omitempty"`
}

func (UserRequest) ClassName() string { return "UserRequest" }

var UserRequestFields = struct {
	Ref     itop.Field[UserRequest, string]
	Title   itop.Field[UserRequest, string]
	Status  itop.Field[UserRequest, string]
	AgentID itop.Field[UserRequest, int]
}{
	Ref:     itop.NewField[UserRequest, string]("ref"),
	Title:   itop.NewField[UserRequest, string]("title"),
	Status:  itop.NewField[UserRequest, string]("status"),
	AgentID: itop.NewField[UserRequest, int]("agent_id"),
}

func ExampleRepository() {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"code": 0,
			"message": "Found: 1",
			"objects": {
				"UserRequest::15": {
					"code": 0,
					"class": "UserRequest",
					"key": 15,
					"fields": {"ref": "R-000015", "title": "VPN unreachable", "status": "new"}
				}
			}
		}`))
	}))
	defer srv.Close()

	client, err := itop.NewClient(srv.URL, itop.WithToken("example-token"))
	if err != nil {
		panic(err)
	}

	tickets := itop.NewRepository[UserRequest](client)
	found, err := tickets.Get(
		context.Background(),
		itop.ByOQL("SELECT UserRequest WHERE status = 'new'"),
		itop.WithSelectedFields(
			UserRequestFields.Ref,
			UserRequestFields.Title,
			UserRequestFields.Status,
		),
		itop.WithPagination(1, 25),
	)
	if err != nil {
		panic(err)
	}

	fmt.Printf("%s: %s (%s)\n", found[0].Fields.Ref, found[0].Fields.Title, found[0].Fields.Status)
	// Output: R-000015: VPN unreachable (new)
}

func ExampleRepository_Update() {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"code": 0,
			"message": "Updated: 1",
			"objects": {
				"UserRequest::15": {
					"code": 0,
					"class": "UserRequest",
					"key": 15,
					"fields": {"ref": "R-000015", "title": "VPN unreachable (P1)"}
				}
			}
		}`))
	}))
	defer srv.Close()

	client, err := itop.NewClient(srv.URL, itop.WithToken("example-token"))
	if err != nil {
		panic(err)
	}

	type UserRequestPatch struct {
		Title *string `json:"title,omitempty"`
	}

	tickets := itop.NewRepository[UserRequest](client)
	updated, err := tickets.Update(
		context.Background(),
		itop.ByID(15),
		UserRequestPatch{Title: itop.Ptr("VPN unreachable (P1)")},
		itop.WithComment("Escalated by alert"),
	)
	if err != nil {
		panic(err)
	}

	fmt.Println(updated[0].Fields.Title)
	// Output: VPN unreachable (P1)
}

func ExampleAPIError() {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code": 1, "message": "Invalid login"}`))
	}))
	defer srv.Close()

	client, err := itop.NewClient(srv.URL, itop.WithCredentials("bad", "creds"))
	if err != nil {
		panic(err)
	}

	tickets := itop.NewRepository[UserRequest](client)
	_, err = tickets.GetOne(context.Background(), itop.ByID(1))
	fmt.Println(errors.Is(err, itop.ErrUnauthorized))
	// Output: true
}
