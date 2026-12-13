package itop_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/LeRoiBabar/go-itop"
)

type testPerson struct {
	FirstName string `json:"first_name,omitempty"`
	LastName  string `json:"name,omitempty"`
	Email     string `json:"email,omitempty"`
}

func (testPerson) ClassName() string { return "Person" }

type testPersonPatch struct {
	Email *string `json:"email,omitempty"`
}

type testTicket struct {
	Ref         string `json:"ref,omitempty"`
	Title       string `json:"title,omitempty"`
	Description string `json:"description,omitempty"`
	Status      string `json:"status,omitempty"`
	OrgID       int    `json:"org_id,omitempty"`
	CallerID    int    `json:"caller_id,omitempty"`
}

func (testTicket) ClassName() string { return "UserRequest" }

type testTicketPatch struct {
	Title   *string `json:"title,omitempty"`
	Status  *string `json:"status,omitempty"`
	AgentID *int    `json:"agent_id,omitempty"`
}

type testServer struct {
	Name   string `json:"name,omitempty"`
	Status string `json:"status,omitempty"`
}

func (testServer) ClassName() string { return "Server" }

type testFunctionalCI struct {
	Name   string `json:"name,omitempty"`
	OrgID  int    `json:"org_id,omitempty"`
	Status string `json:"status,omitempty"`
}

func (testFunctionalCI) ClassName() string { return "FunctionalCI" }

type emptyClassEntity struct{}

func (emptyClassEntity) ClassName() string { return "" }

func newTestServerClient(t *testing.T, handler func(t *testing.T, jsonData map[string]json.RawMessage) string) *itop.Client {
	t.Helper()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Fatalf("ParseForm() error: %v", err)
		}
		raw := r.PostForm.Get("json_data")
		var payload map[string]json.RawMessage
		if err := json.Unmarshal([]byte(raw), &payload); err != nil {
			t.Fatalf("invalid json_data %q: %v", raw, err)
		}

		resp := handler(t, payload)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(resp))
	}))
	t.Cleanup(srv.Close)

	client, err := itop.NewClient(srv.URL, itop.WithToken("test-token"))
	if err != nil {
		t.Fatalf("NewClient() error: %v", err)
	}
	return client
}

func assertJSONFieldString(t *testing.T, payload map[string]json.RawMessage, field, want string) {
	t.Helper()
	raw, ok := payload[field]
	if !ok {
		t.Fatalf("missing field %q in payload %v", field, payload)
	}
	var got string
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatalf("field %q is not a JSON string (%s): %v", field, string(raw), err)
	}
	if got != want {
		t.Errorf("field %q = %q, want %q", field, got, want)
	}
}

func TestClient_Get(t *testing.T) {
	t.Parallel()

	t.Run("success with OQL, output_fields, and pagination", func(t *testing.T) {
		t.Parallel()

		client := newTestServerClient(t, func(t *testing.T, payload map[string]json.RawMessage) string {
			assertJSONFieldString(t, payload, "operation", "core/get")
			assertJSONFieldString(t, payload, "class", "Person")
			assertJSONFieldString(t, payload, "key", "SELECT Person WHERE email LIKE '%@example.com'")
			assertJSONFieldString(t, payload, "output_fields", "first_name, email")

			if string(payload["page"]) != "2" {
				t.Errorf("page = %s, want 2", string(payload["page"]))
			}
			if string(payload["limit"]) != "10" {
				t.Errorf("limit = %s, want 10", string(payload["limit"]))
			}

			return `{
				"code": 0,
				"message": "Found: 2",
				"objects": {
					"Person::20": {
						"code": 0,
						"message": "",
						"class": "Person",
						"key": "20",
						"fields": {"first_name": "Ada", "email": "ada@example.com"}
					},
					"Person::10": {
						"code": 0,
						"message": "",
						"class": "Person",
						"key": 10,
						"fields": {"first_name": "Alan", "email": "alan@example.com"}
					}
				}
			}`
		})

		got, err := client.Get[testPerson](
			context.Background(),
			itop.ByOQL("SELECT Person WHERE email LIKE '%@example.com'"),
			itop.WithOutputFields("first_name", "email"),
			itop.WithPagination(2, 10),
		)
		if err != nil {
			t.Fatalf("Get() error: %v", err)
		}
		if len(got) != 2 {
			t.Fatalf("len(got) = %d, want 2", len(got))
		}
		// Deterministic sorting by composite key ("Person::10" before "Person::20").
		if got[0].CompositeKey != "Person::10" || got[0].Fields.FirstName != "Alan" {
			t.Errorf("unexpected first object: %+v", got[0])
		}
		id1, err := got[1].Key.Int64()
		if err != nil || id1 != 20 {
			t.Errorf("got[1].Key.Int64() = (%d, %v), want (20, nil)", id1, err)
		}
	})

	t.Run("empty objects returns empty slice without error", func(t *testing.T) {
		t.Parallel()

		client := newTestServerClient(t, func(_ *testing.T, _ map[string]json.RawMessage) string {
			return `{"code": 0, "message": "Found: 0", "objects": null}`
		})

		got, err := client.Get[testPerson](context.Background(), itop.ByID(999))
		if err != nil {
			t.Fatalf("Get() error: %v", err)
		}
		if len(got) != 0 {
			t.Errorf("len(got) = %d, want 0", len(got))
		}
	})

	t.Run("global iTop error returns APIError", func(t *testing.T) {
		t.Parallel()

		client := newTestServerClient(t, func(_ *testing.T, _ map[string]json.RawMessage) string {
			return `{"code": 1, "message": "Invalid credentials"}`
		})

		_, err := client.Get[testPerson](context.Background(), itop.ByID(1))
		if !errors.Is(err, itop.ErrUnauthorized) {
			t.Fatalf("expected ErrUnauthorized, got %v", err)
		}
	})

	t.Run("per-object error returns ObjectError", func(t *testing.T) {
		t.Parallel()

		client := newTestServerClient(t, func(_ *testing.T, _ map[string]json.RawMessage) string {
			return `{
				"code": 0,
				"message": "Found: 1",
				"objects": {
					"Person::5": {
						"code": 3,
						"message": "Attribute not readable",
						"class": "Person",
						"key": 5,
						"fields": {}
					}
				}
			}`
		})

		_, err := client.Get[testPerson](context.Background(), itop.ByID(5))
		if !errors.Is(err, itop.ErrInvalidData) {
			t.Fatalf("expected ErrInvalidData, got %v", err)
		}
		var objErr *itop.ObjectError
		if !errors.As(err, &objErr) {
			t.Fatalf("expected *itop.ObjectError, got %T", err)
		}
	})

	t.Run("validation errors on empty class or invalid pagination", func(t *testing.T) {
		t.Parallel()

		client := newTestServerClient(t, func(t *testing.T, _ map[string]json.RawMessage) string {
			t.Fatal("server should not be called on client-side validation error")
			return ""
		})

		if _, err := client.Get[emptyClassEntity](context.Background(), itop.ByID(1)); err == nil {
			t.Error("expected error for empty ClassName")
		}
		if _, err := client.Get[testPerson](context.Background(), itop.ByID(1), itop.WithPagination(0, 10)); err == nil {
			t.Error("expected error for page < 1")
		}
	})
}

func TestClient_GetOne(t *testing.T) {
	t.Parallel()

	t.Run("returns single object", func(t *testing.T) {
		t.Parallel()

		client := newTestServerClient(t, func(_ *testing.T, _ map[string]json.RawMessage) string {
			return `{
				"code": 0,
				"message": "Found: 1",
				"objects": {
					"Person::7": {
						"code": 0,
						"message": "",
						"class": "Person",
						"key": 7,
						"fields": {"first_name": "Grace"}
					}
				}
			}`
		})

		obj, err := client.GetOne[testPerson](context.Background(), itop.ByID(7))
		if err != nil {
			t.Fatalf("GetOne() error: %v", err)
		}
		if obj.Fields.FirstName != "Grace" {
			t.Errorf("FirstName = %q, want Grace", obj.Fields.FirstName)
		}
	})

	t.Run("zero results returns ErrNotFound", func(t *testing.T) {
		t.Parallel()

		client := newTestServerClient(t, func(_ *testing.T, _ map[string]json.RawMessage) string {
			return `{"code": 0, "message": "Found: 0", "objects": {}}`
		})

		_, err := client.GetOne[testPerson](context.Background(), itop.ByID(404))
		if !errors.Is(err, itop.ErrNotFound) {
			t.Fatalf("expected ErrNotFound, got %v", err)
		}
	})

	t.Run("multiple results returns ErrMultipleObjects", func(t *testing.T) {
		t.Parallel()

		client := newTestServerClient(t, func(_ *testing.T, _ map[string]json.RawMessage) string {
			return `{
				"code": 0,
				"message": "Found: 2",
				"objects": {
					"Person::1": {"code": 0, "class": "Person", "key": 1, "fields": {"first_name": "A"}},
					"Person::2": {"code": 0, "class": "Person", "key": 2, "fields": {"first_name": "B"}}
				}
			}`
		})

		_, err := client.GetOne[testPerson](context.Background(), itop.ByOQL("SELECT Person"))
		if !errors.Is(err, itop.ErrMultipleObjects) {
			t.Fatalf("expected ErrMultipleObjects, got %v", err)
		}
	})
}

func TestClient_Create(t *testing.T) {
	t.Parallel()

	client := newTestServerClient(t, func(t *testing.T, payload map[string]json.RawMessage) string {
		assertJSONFieldString(t, payload, "operation", "core/create")
		assertJSONFieldString(t, payload, "class", "UserRequest")
		assertJSONFieldString(t, payload, "comment", "Opened via API")
		assertJSONFieldString(t, payload, "output_fields", "ref, title, status")

		var fields testTicket
		if err := json.Unmarshal(payload["fields"], &fields); err != nil {
			t.Fatalf("unmarshal fields: %v", err)
		}
		if fields.Title != "VPN down" || fields.OrgID != 3 {
			t.Errorf("unexpected create fields: %+v", fields)
		}

		return `{
			"code": 0,
			"message": "Created",
			"objects": {
				"UserRequest::101": {
					"code": 0,
					"message": "created",
					"class": "UserRequest",
					"key": 101,
					"fields": {"ref": "R-000101", "title": "VPN down", "status": "new"}
				}
			}
		}`
	})

	created, err := client.Create(
		context.Background(),
		testTicket{Title: "VPN down", OrgID: 3, CallerID: 12},
		itop.WithComment("Opened via API"),
		itop.WithOutputFields("ref", "title", "status"),
	)
	if err != nil {
		t.Fatalf("Create() error: %v", err)
	}
	id, err := created.Key.Int64()
	if err != nil || id != 101 {
		t.Errorf("created.Key = (%d, %v), want (101, nil)", id, err)
	}
	if created.Fields.Ref != "R-000101" {
		t.Errorf("created.Fields.Ref = %q, want R-000101", created.Fields.Ref)
	}
}

func TestClient_Update(t *testing.T) {
	t.Parallel()

	t.Run("partial update with typed patch struct (Option A)", func(t *testing.T) {
		t.Parallel()

		client := newTestServerClient(t, func(t *testing.T, payload map[string]json.RawMessage) string {
			assertJSONFieldString(t, payload, "operation", "core/update")
			assertJSONFieldString(t, payload, "class", "UserRequest")
			assertJSONFieldString(t, payload, "comment", "Escalated")

			var rawFields map[string]json.RawMessage
			if err := json.Unmarshal(payload["fields"], &rawFields); err != nil {
				t.Fatalf("unmarshal fields: %v", err)
			}
			if string(rawFields["title"]) != `"VPN down (P1)"` {
				t.Errorf("title = %s, want \"VPN down (P1)\"", string(rawFields["title"]))
			}
			if _, exists := rawFields["status"]; exists {
				t.Errorf("unexpected unset field status in patch: %v", rawFields)
			}

			return `{
				"code": 0,
				"message": "Updated: 1",
				"objects": {
					"UserRequest::15": {
						"code": 0,
						"class": "UserRequest",
						"key": 15,
						"fields": {"title": "VPN down (P1)"}
					}
				}
			}`
		})

		updated, err := client.Update[testTicket](
			context.Background(),
			itop.ByID(15),
			testTicketPatch{Title: itop.Ptr("VPN down (P1)")},
			itop.WithComment("Escalated"),
		)
		if err != nil {
			t.Fatalf("Update() error: %v", err)
		}
		if len(updated) != 1 || updated[0].Fields.Title != "VPN down (P1)" {
			t.Errorf("unexpected updated result: %+v", updated)
		}
	})

	t.Run("partial update clearing values with Fields builder", func(t *testing.T) {
		t.Parallel()

		client := newTestServerClient(t, func(t *testing.T, payload map[string]json.RawMessage) string {
			var rawFields map[string]json.RawMessage
			if err := json.Unmarshal(payload["fields"], &rawFields); err != nil {
				t.Fatalf("unmarshal fields: %v", err)
			}
			if string(rawFields["description"]) != `""` {
				t.Errorf("description = %s, want empty string", string(rawFields["description"]))
			}
			if string(rawFields["agent_id"]) != `null` {
				t.Errorf("agent_id = %s, want null", string(rawFields["agent_id"]))
			}

			return `{
				"code": 0,
				"message": "Updated: 1",
				"objects": {
					"UserRequest::15": {"code": 0, "class": "UserRequest", "key": 15, "fields": {}}
				}
			}`
		})

		_, err := client.Update[testTicket](
			context.Background(),
			itop.ByID(15),
			itop.NewFields().SetString("description", "").SetNull("agent_id"),
		)
		if err != nil {
			t.Fatalf("Update() error: %v", err)
		}
	})
}

func TestClient_Delete(t *testing.T) {
	t.Parallel()

	client := newTestServerClient(t, func(t *testing.T, payload map[string]json.RawMessage) string {
		assertJSONFieldString(t, payload, "operation", "core/delete")
		assertJSONFieldString(t, payload, "class", "UserRequest")
		assertJSONFieldString(t, payload, "comment", "Dry run cleanup")
		if string(payload["simulate"]) != "true" {
			t.Errorf("simulate = %s, want true", string(payload["simulate"]))
		}

		return `{
			"code": 0,
			"message": "Simulated deletion",
			"objects": {
				"UserRequest::15": {
					"code": 0,
					"message": "Object deleted as per the initial request.",
					"class": "UserRequest",
					"key": 15,
					"fields": {"id": 15}
				},
				"Attachment::88": {
					"code": 2,
					"message": "Object will be deleted automatically.",
					"class": "Attachment",
					"key": 88,
					"fields": {"id": 88}
				}
			}
		}`
	})

	report, err := client.Delete[testTicket](
		context.Background(),
		itop.ByID(15),
		itop.WithComment("Dry run cleanup"),
		itop.WithSimulate(true),
	)
	if err != nil {
		t.Fatalf("Delete() error: %v", err)
	}
	if len(report) != 2 {
		t.Fatalf("len(report) = %d, want 2", len(report))
	}
	if report[0].CompositeKey != "Attachment::88" || report[0].Code != 2 {
		t.Errorf("unexpected first report entry: %+v", report[0])
	}
}

func TestClient_ApplyStimulus(t *testing.T) {
	t.Parallel()

	t.Run("with typed patch fields", func(t *testing.T) {
		t.Parallel()

		client := newTestServerClient(t, func(t *testing.T, payload map[string]json.RawMessage) string {
			assertJSONFieldString(t, payload, "operation", "core/apply_stimulus")
			assertJSONFieldString(t, payload, "class", "UserRequest")
			assertJSONFieldString(t, payload, "stimulus", "ev_assign")
			assertJSONFieldString(t, payload, "comment", "Assigning ticket")

			var rawFields map[string]json.RawMessage
			if err := json.Unmarshal(payload["fields"], &rawFields); err != nil {
				t.Fatalf("unmarshal fields: %v", err)
			}
			if string(rawFields["agent_id"]) != "57" {
				t.Errorf("agent_id = %s, want 57", string(rawFields["agent_id"]))
			}

			return `{
				"code": 0,
				"message": "Stimulus applied",
				"objects": {
					"UserRequest::15": {
						"code": 0,
						"class": "UserRequest",
						"key": 15,
						"fields": {"status": "assigned"}
					}
				}
			}`
		})

		obj, err := client.ApplyStimulus[testTicket](
			context.Background(),
			itop.ByID(15),
			"ev_assign",
			testTicketPatch{AgentID: itop.Ptr(57)},
			itop.WithComment("Assigning ticket"),
		)
		if err != nil {
			t.Fatalf("ApplyStimulus() error: %v", err)
		}
		if obj.Fields.Status != "assigned" {
			t.Errorf("Status = %q, want assigned", obj.Fields.Status)
		}
	})

	t.Run("without fields using NoFields", func(t *testing.T) {
		t.Parallel()

		client := newTestServerClient(t, func(t *testing.T, payload map[string]json.RawMessage) string {
			if _, exists := payload["fields"]; exists {
				t.Errorf("expected fields to be omitted when NoFields() is passed, got %s", string(payload["fields"]))
			}
			return `{
				"code": 0,
				"message": "Stimulus applied",
				"objects": {
					"UserRequest::15": {"code": 0, "class": "UserRequest", "key": 15, "fields": {"status": "closed"}}
				}
			}`
		})

		obj, err := client.ApplyStimulus[testTicket](
			context.Background(),
			itop.ByID(15),
			"ev_close",
			itop.NoFields(),
		)
		if err != nil {
			t.Fatalf("ApplyStimulus() error: %v", err)
		}
		if obj.Fields.Status != "closed" {
			t.Errorf("Status = %q, want closed", obj.Fields.Status)
		}
	})
}

func TestClient_GetRelated(t *testing.T) {
	t.Parallel()

	client := newTestServerClient(t, func(t *testing.T, payload map[string]json.RawMessage) string {
		assertJSONFieldString(t, payload, "operation", "core/get_related")
		assertJSONFieldString(t, payload, "class", "Server")
		assertJSONFieldString(t, payload, "relation", "impacts")
		assertJSONFieldString(t, payload, "direction", "down")
		assertJSONFieldString(t, payload, "output_fields", "name, status")
		if string(payload["depth"]) != "2" {
			t.Errorf("depth = %s, want 2", string(payload["depth"]))
		}
		if string(payload["redundancy"]) != "false" {
			t.Errorf("redundancy = %s, want false", string(payload["redundancy"]))
		}

		return `{
			"code": 0,
			"message": "Scope: 1; Found: Server=1, VirtualMachine=1",
			"objects": {
				"Server::1": {
					"code": 0,
					"class": "Server",
					"key": 1,
					"fields": {"name": "Web-01", "status": "production"}
				},
				"VirtualMachine::12": {
					"code": 0,
					"class": "VirtualMachine",
					"key": 12,
					"fields": {"name": "VM-Frontend", "status": "production"}
				}
			},
			"relations": {
				"Server::1": [{"key": "VirtualMachine::12"}]
			}
		}`
	})

	res, err := client.GetRelated[testServer, testFunctionalCI](
		context.Background(),
		itop.ByID(1),
		"impacts",
		itop.WithDepth(2),
		itop.WithDirection("down"),
		itop.WithRedundancy(false),
		itop.WithOutputFields("name", "status"),
	)
	if err != nil {
		t.Fatalf("GetRelated() error: %v", err)
	}
	if len(res.Objects) != 2 {
		t.Fatalf("len(Objects) = %d, want 2", len(res.Objects))
	}
	if links := res.Relations["Server::1"]; len(links) != 1 || links[0].Key != "VirtualMachine::12" {
		t.Errorf("unexpected relations: %+v", res.Relations)
	}
}

func TestClient_CallRaw(t *testing.T) {
	t.Parallel()

	type customReq struct {
		Operation string `json:"operation"`
		CustomArg string `json:"custom_arg"`
	}
	type customResp struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
		Result  string `json:"result"`
	}

	client := newTestServerClient(t, func(t *testing.T, payload map[string]json.RawMessage) string {
		assertJSONFieldString(t, payload, "operation", "ext/custom_op")
		assertJSONFieldString(t, payload, "custom_arg", "ping")
		return `{"code": 0, "message": "ok", "result": "pong"}`
	})

	resp, err := client.CallRaw[customResp](
		context.Background(),
		"ext/custom_op",
		customReq{Operation: "ext/custom_op", CustomArg: "ping"},
	)
	if err != nil {
		t.Fatalf("CallRaw() error: %v", err)
	}
	if resp.Result != "pong" {
		t.Errorf("Result = %q, want pong", resp.Result)
	}
}

func TestClient_GetAll_And_AllKey(t *testing.T) {
	t.Parallel()

	t.Run("GetAll sends SELECT <Class>", func(t *testing.T) {
		t.Parallel()

		client := newTestServerClient(t, func(t *testing.T, payload map[string]json.RawMessage) string {
			assertJSONFieldString(t, payload, "operation", "core/get")
			assertJSONFieldString(t, payload, "class", "Person")
			assertJSONFieldString(t, payload, "key", "SELECT Person")
			assertJSONFieldString(t, payload, "output_fields", "first_name, name, email")
			return `{
				"code": 0,
				"message": "Found: 1",
				"objects": {
					"Person::1": {"code": 0, "class": "Person", "key": 1, "fields": {"first_name": "Ada"}}
				}
			}`
		})

		got, err := client.GetAll[testPerson](context.Background(), itop.WithStructFields())
		if err != nil {
			t.Fatalf("GetAll() error: %v", err)
		}
		if len(got) != 1 || got[0].Fields.FirstName != "Ada" {
			t.Errorf("unexpected GetAll() result: %+v", got)
		}
	})

	t.Run("Get with All() sends SELECT <Class>", func(t *testing.T) {
		t.Parallel()

		client := newTestServerClient(t, func(t *testing.T, payload map[string]json.RawMessage) string {
			assertJSONFieldString(t, payload, "key", "SELECT Person")
			return `{"code": 0, "message": "Found: 0", "objects": {}}`
		})

		if _, err := client.Get[testPerson](context.Background(), itop.All()); err != nil {
			t.Fatalf("Get(All()) error: %v", err)
		}
	})

	t.Run("All() is rejected on Update, Delete, ApplyStimulus, and GetRelated", func(t *testing.T) {
		t.Parallel()

		client := newTestServerClient(t, func(t *testing.T, _ map[string]json.RawMessage) string {
			t.Fatal("server should not be called when All() is passed to non-Get operations")
			return ""
		})

		if _, err := client.Update[testPerson](context.Background(), itop.All(), testPersonPatch{Email: itop.Ptr("x@y.z")}); err == nil {
			t.Error("expected Update(All()) to fail")
		}
		if _, err := client.Delete[testPerson](context.Background(), itop.All()); err == nil {
			t.Error("expected Delete(All()) to fail")
		}
		if _, err := client.ApplyStimulus[testTicket](context.Background(), itop.All(), "ev_close", itop.NoFields()); err == nil {
			t.Error("expected ApplyStimulus(All()) to fail")
		}
		if _, err := client.GetRelated[testServer, testFunctionalCI](context.Background(), itop.All(), "impacts"); err == nil {
			t.Error("expected GetRelated(All()) to fail")
		}
	})
}
