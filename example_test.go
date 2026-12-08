package itop_test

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

type UserRequestPatch struct {
	Title   *string `json:"title,omitempty"`
	AgentID *int    `json:"agent_id,omitempty"`
}

func ExampleClient_Get() {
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

	tickets, err := client.Get[UserRequest](
		context.Background(),
		itop.ByOQL("SELECT UserRequest WHERE status = 'new'"),
		itop.WithOutputFields("ref", "title", "status"),
		itop.WithPagination(1, 25),
	)
	if err != nil {
		panic(err)
	}

	fmt.Printf("%s: %s (%s)\n", tickets[0].Fields.Ref, tickets[0].Fields.Title, tickets[0].Fields.Status)
	// Output: R-000015: VPN unreachable (new)
}

func ExampleRepository() {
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

	_, err = client.GetOne[UserRequest](context.Background(), itop.ByID(1))
	fmt.Println(errors.Is(err, itop.ErrUnauthorized))
	// Output: true
}
