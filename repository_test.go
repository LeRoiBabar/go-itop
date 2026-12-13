package itop_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/LeRoiBabar/go-itop"
)

// ticketPort verifies that Repository[T]'s non-generic CRUD methods can satisfy
// a clean Hexagonal domain port interface without leaking generics into interfaces.
type ticketPort interface {
	Get(ctx context.Context, key itop.Key, opts ...itop.GetOption) ([]itop.Object[testTicket], error)
	GetAll(ctx context.Context, opts ...itop.GetOption) ([]itop.Object[testTicket], error)
	GetOne(ctx context.Context, key itop.Key, opts ...itop.GetOption) (*itop.Object[testTicket], error)
	Create(ctx context.Context, entity testTicket, opts ...itop.WriteOption) (*itop.Object[testTicket], error)
	Delete(ctx context.Context, key itop.Key, opts ...itop.DeleteOption) ([]itop.DeletedObject, error)
}

func TestRepository_CRUDAndGo127GenericMethods(t *testing.T) {
	t.Parallel()

	client := newTestServerClient(t, func(t *testing.T, payload map[string]json.RawMessage) string {
		var op string
		if err := json.Unmarshal(payload["operation"], &op); err != nil {
			t.Fatalf("unmarshal operation: %v", err)
		}

		switch op {
		case "core/get":
			return `{
				"code": 0,
				"message": "Found: 1",
				"objects": {
					"UserRequest::42": {"code": 0, "class": "UserRequest", "key": 42, "fields": {"ref": "R-42", "title": "Printer jam"}}
				}
			}`
		case "core/create":
			return `{
				"code": 0,
				"message": "Created",
				"objects": {
					"UserRequest::43": {"code": 0, "class": "UserRequest", "key": 43, "fields": {"ref": "R-43", "title": "New ticket"}}
				}
			}`
		case "core/update":
			return `{
				"code": 0,
				"message": "Updated: 1",
				"objects": {
					"UserRequest::42": {"code": 0, "class": "UserRequest", "key": 42, "fields": {"title": "Updated title"}}
				}
			}`
		case "core/apply_stimulus":
			return `{
				"code": 0,
				"message": "Applied",
				"objects": {
					"UserRequest::42": {"code": 0, "class": "UserRequest", "key": 42, "fields": {"status": "assigned"}}
				}
			}`
		case "core/get_related":
			return `{
				"code": 0,
				"message": "Found",
				"objects": {
					"Server::9": {"code": 0, "class": "Server", "key": 9, "fields": {"name": "DB-01", "status": "production"}}
				},
				"relations": {
					"UserRequest::42": [{"key": "Server::9"}]
				}
			}`
		case "core/delete":
			return `{
				"code": 0,
				"message": "Deleted: 1",
				"objects": {
					"UserRequest::42": {"code": 0, "class": "UserRequest", "key": 42}
				}
			}`
		default:
			t.Fatalf("unexpected operation %q", op)
			return ""
		}
	})

	repo := itop.NewRepository[testTicket](client)
	var port ticketPort = repo // compile-time Hexagonal port check

	ctx := context.Background()

	list, err := port.Get(ctx, itop.ByOQL("SELECT UserRequest"))
	if err != nil || len(list) != 1 || list[0].Fields.Ref != "R-42" {
		t.Fatalf("repo.Get() = (%+v, %v)", list, err)
	}

	all, err := port.GetAll(ctx)
	if err != nil || len(all) != 1 || all[0].Fields.Ref != "R-42" {
		t.Fatalf("repo.GetAll() = (%+v, %v)", all, err)
	}

	one, err := port.GetOne(ctx, itop.ByID(42))
	if err != nil || one.Fields.Title != "Printer jam" {
		t.Fatalf("repo.GetOne() = (%+v, %v)", one, err)
	}

	created, err := port.Create(ctx, testTicket{Title: "New ticket", OrgID: 1})
	if err != nil || created.Fields.Ref != "R-43" {
		t.Fatalf("repo.Create() = (%+v, %v)", created, err)
	}

	// Go 1.27 generic method on Repository[T] with full type inference on patch type!
	updated, err := repo.Update(ctx, itop.ByID(42), testTicketPatch{Title: itop.Ptr("Updated title")})
	if err != nil || len(updated) != 1 || updated[0].Fields.Title != "Updated title" {
		t.Fatalf("repo.Update() = (%+v, %v)", updated, err)
	}

	// Go 1.27 generic method on Repository[T] for ApplyStimulus
	assigned, err := repo.ApplyStimulus(ctx, itop.ByID(42), "ev_assign", testTicketPatch{AgentID: itop.Ptr(7)})
	if err != nil || assigned.Fields.Status != "assigned" {
		t.Fatalf("repo.ApplyStimulus() = (%+v, %v)", assigned, err)
	}

	// Go 1.27 generic method on Repository[T] introducing independent Target type parameter!
	related, err := repo.GetRelated[testFunctionalCI](ctx, itop.ByID(42), "impacts")
	if err != nil || len(related.Objects) != 1 || related.Objects[0].Fields.Name != "DB-01" {
		t.Fatalf("repo.GetRelated() = (%+v, %v)", related, err)
	}

	delReport, err := port.Delete(ctx, itop.ByID(42))
	if err != nil || len(delReport) != 1 {
		t.Fatalf("repo.Delete() = (%+v, %v)", delReport, err)
	}
}
