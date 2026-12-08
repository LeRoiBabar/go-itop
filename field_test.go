package itop_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/LeRoiBabar/go-itop"
)

type embeddedAudit struct {
	FriendlyName string `json:"friendlyname,omitempty"`
	Skipped      string `json:"-"`
}

type structFieldsTicket struct {
	embeddedAudit
	Ref      string `json:"ref,omitempty"`
	Title    string `json:"title,omitempty"`
	Status   string `json:"status,omitempty"`
	Internal string `json:"-"`
	unexp    string //nolint:unused // intentionally unexported to verify skipping
}

func (structFieldsTicket) ClassName() string { return "UserRequest" }

var structFieldsTicketMeta = struct {
	Ref    itop.Field[structFieldsTicket, string]
	Title  itop.Field[structFieldsTicket, string]
	Status itop.Field[structFieldsTicket, string]
	OrgID  itop.Field[structFieldsTicket, int]
}{
	Ref:    itop.NewField[structFieldsTicket, string]("ref"),
	Title:  itop.NewField[structFieldsTicket, string]("title"),
	Status: itop.NewField[structFieldsTicket, string]("status"),
	OrgID:  itop.NewField[structFieldsTicket, int]("org_id"),
}

func TestWithStructFields_DerivesOutputFieldsFromJSONTags(t *testing.T) {
	t.Parallel()

	client := newTestServerClient(t, func(t *testing.T, payload map[string]json.RawMessage) string {
		assertJSONFieldString(t, payload, "output_fields", "friendlyname, ref, title, status")
		return `{"code":0,"message":"Found: 0","objects":{}}`
	})

	repo := itop.NewRepository[structFieldsTicket](client)
	if _, err := repo.Get(context.Background(), itop.ByOQL("SELECT UserRequest"), itop.WithStructFields()); err != nil {
		t.Fatalf("Get() error: %v", err)
	}
}

func TestWithSelectedFields_CompileTimeCheckedSelection(t *testing.T) {
	t.Parallel()

	client := newTestServerClient(t, func(t *testing.T, payload map[string]json.RawMessage) string {
		assertJSONFieldString(t, payload, "output_fields", "ref, title, status")
		return `{"code":0,"message":"Found: 0","objects":{}}`
	})

	repo := itop.NewRepository[structFieldsTicket](client)
	_, err := repo.Get(
		context.Background(),
		itop.ByOQL("SELECT UserRequest"),
		itop.WithSelectedFields(
			structFieldsTicketMeta.Ref,
			structFieldsTicketMeta.Title,
			structFieldsTicketMeta.Status,
		),
	)
	if err != nil {
		t.Fatalf("Get() error: %v", err)
	}
}

func TestRepository_UpdateWithFieldsNull(t *testing.T) {
	t.Parallel()

	client := newTestServerClient(t, func(t *testing.T, payload map[string]json.RawMessage) string {
		var rawFields map[string]json.RawMessage
		if err := json.Unmarshal(payload["fields"], &rawFields); err != nil {
			t.Fatalf("unmarshal fields: %v", err)
		}
		if string(rawFields["title"]) != `"New title"` {
			t.Errorf("title = %s, want \"New title\"", string(rawFields["title"]))
		}
		if string(rawFields["org_id"]) != `null` {
			t.Errorf("org_id = %s, want null", string(rawFields["org_id"]))
		}
		return `{
			"code":0,
			"message":"Updated: 1",
			"objects":{
				"UserRequest::1":{"code":0,"class":"UserRequest","key":1,"fields":{"title":"New title"}}
			}
		}`
	})

	repo := itop.NewRepository[structFieldsTicket](client)
	fields := itop.NewFields().
		SetString(structFieldsTicketMeta.Title.Name(), "New title").
		SetNull(structFieldsTicketMeta.OrgID.Name())

	updated, err := repo.Update(context.Background(), itop.ByID(1), fields)
	if err != nil {
		t.Fatalf("Update() error: %v", err)
	}
	if len(updated) != 1 || updated[0].Fields.Title != "New title" {
		t.Fatalf("unexpected updated result: %+v", updated)
	}
}
