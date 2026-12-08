package standard_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/LeRoiBabar/go-itop"
	"github.com/LeRoiBabar/go-itop/standard"
)

func jsonTagsOf[T any]() map[string]struct{} {
	tags := make(map[string]struct{})
	t := reflect.TypeFor[T]()
	for i := range t.NumField() {
		f := t.Field(i)
		tag := f.Tag.Get("json")
		if tag == "" || tag == "-" {
			continue
		}
		name, _, _ := strings.Cut(tag, ",")
		if name != "" {
			tags[name] = struct{}{}
		}
	}
	return tags
}

func assertFieldsMatchStruct[T any](t *testing.T, fieldsStruct any) {
	t.Helper()

	allowed := jsonTagsOf[T]()
	v := reflect.ValueOf(fieldsStruct)
	for i := range v.NumField() {
		fieldVal := v.Field(i)
		nameMethod := fieldVal.MethodByName("Name")
		if !nameMethod.IsValid() {
			t.Fatalf("field %s does not expose Name()", v.Type().Field(i).Name)
		}
		res := nameMethod.Call(nil)
		jsonName := res[0].String()
		if _, ok := allowed[jsonName]; !ok {
			t.Errorf("%s.%s has field name %q, which is missing from %s json tags",
				v.Type().Name(), v.Type().Field(i).Name, jsonName, reflect.TypeFor[T]().Name())
		}
	}
}

func TestStandardFieldsMatchEntityStructs(t *testing.T) {
	t.Parallel()

	assertFieldsMatchStruct[standard.Organization](t, standard.OrganizationFields)
	assertFieldsMatchStruct[standard.Person](t, standard.PersonFields)
	assertFieldsMatchStruct[standard.Team](t, standard.TeamFields)
	assertFieldsMatchStruct[standard.Location](t, standard.LocationFields)
	assertFieldsMatchStruct[standard.UserRequest](t, standard.UserRequestFields)
	assertFieldsMatchStruct[standard.Incident](t, standard.IncidentFields)
	assertFieldsMatchStruct[standard.Change](t, standard.ChangeFields)
	assertFieldsMatchStruct[standard.FunctionalCI](t, standard.FunctionalCIFields)
	assertFieldsMatchStruct[standard.Server](t, standard.ServerFields)
	assertFieldsMatchStruct[standard.VirtualMachine](t, standard.VirtualMachineFields)
	assertFieldsMatchStruct[standard.NetworkDevice](t, standard.NetworkDeviceFields)
	assertFieldsMatchStruct[standard.ApplicationSolution](t, standard.ApplicationSolutionFields)
	assertFieldsMatchStruct[standard.Service](t, standard.ServiceFields)
	assertFieldsMatchStruct[standard.ServiceSubcategory](t, standard.ServiceSubcategoryFields)
}

func TestRepositories_StandardClassNamesAndWorkflow(t *testing.T) {
	t.Parallel()

	entities := []struct {
		entity itop.Entity
		want   string
	}{
		{standard.Organization{}, "Organization"},
		{standard.Person{}, "Person"},
		{standard.Team{}, "Team"},
		{standard.Location{}, "Location"},
		{standard.UserRequest{}, "UserRequest"},
		{standard.Incident{}, "Incident"},
		{standard.Change{}, "Change"},
		{standard.FunctionalCI{}, "FunctionalCI"},
		{standard.Server{}, "Server"},
		{standard.VirtualMachine{}, "VirtualMachine"},
		{standard.NetworkDevice{}, "NetworkDevice"},
		{standard.ApplicationSolution{}, "ApplicationSolution"},
		{standard.Service{}, "Service"},
		{standard.ServiceSubcategory{}, "ServiceSubcategory"},
	}

	for _, tc := range entities {
		if got := tc.entity.ClassName(); got != tc.want {
			t.Errorf("ClassName() = %q, want %q", got, tc.want)
		}
	}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Fatalf("ParseForm() error: %v", err)
		}
		var payload map[string]json.RawMessage
		if err := json.Unmarshal([]byte(r.PostForm.Get("json_data")), &payload); err != nil {
			t.Fatalf("unmarshal json_data: %v", err)
		}

		var op string
		_ = json.Unmarshal(payload["operation"], &op)
		w.Header().Set("Content-Type", "application/json")

		switch op {
		case "core/get":
			var outputFields string
			_ = json.Unmarshal(payload["output_fields"], &outputFields)
			if outputFields != "ref, title, status" {
				t.Errorf("output_fields = %q, want \"ref, title, status\"", outputFields)
			}
			_, _ = w.Write([]byte(`{
				"code": 0,
				"message": "Found: 1",
				"objects": {
					"UserRequest::15": {
						"code": 0,
						"class": "UserRequest",
						"key": 15,
						"fields": {"ref": "R-000015", "title": "VPN issue", "status": "new"}
					}
				}
			}`))
		case "core/apply_stimulus":
			_, _ = w.Write([]byte(`{
				"code": 0,
				"message": "Applied",
				"objects": {
					"UserRequest::15": {
						"code": 0,
						"class": "UserRequest",
						"key": 15,
						"fields": {"ref": "R-000015", "status": "assigned"}
					}
				}
			}`))
		default:
			t.Fatalf("unexpected operation %q", op)
		}
	}))
	defer srv.Close()

	client, err := itop.NewClient(srv.URL, itop.WithToken("tok"))
	if err != nil {
		t.Fatalf("NewClient() error: %v", err)
	}

	std := standard.New(client)
	if std.Organizations == nil || std.Persons == nil || std.Teams == nil || std.Locations == nil ||
		std.UserRequests == nil || std.Incidents == nil || std.Changes == nil ||
		std.FunctionalCIs == nil || std.Servers == nil || std.VirtualMachines == nil ||
		std.NetworkDevices == nil || std.ApplicationSolutions == nil ||
		std.Services == nil || std.ServiceSubcategories == nil {
		t.Fatal("expected all standard repositories to be initialized")
	}

	ctx := context.Background()
	tickets, err := std.UserRequests.Get(
		ctx,
		itop.ByOQL("SELECT UserRequest WHERE status = 'new'"),
		itop.WithSelectedFields(
			standard.UserRequestFields.Ref,
			standard.UserRequestFields.Title,
			standard.UserRequestFields.Status,
		),
	)
	if err != nil {
		t.Fatalf("UserRequests.Get() error: %v", err)
	}
	if len(tickets) != 1 || tickets[0].Fields.Status != "new" {
		t.Fatalf("unexpected tickets: %+v", tickets)
	}

	patch := std.UserRequests.NewPatch().Set(standard.UserRequestFields.AgentID, 42)
	assigned, err := std.UserRequests.ApplyStimulus(
		ctx,
		itop.ByID(15),
		standard.StimulusAssign,
		patch,
		itop.WithStructFields(),
	)
	if err != nil {
		t.Fatalf("UserRequests.ApplyStimulus() error: %v", err)
	}
	if assigned.Fields.Status != "assigned" {
		t.Errorf("Status = %q, want assigned", assigned.Fields.Status)
	}
}

func TestPersons_DecodesStringForeignKeys(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"code": 0,
			"message": "Found: 1",
			"objects": {
				"Person::15": {
					"code": 0,
					"message": "",
					"class": "Person",
					"key": "15",
					"fields": {
						"name": "Doe",
						"first_name": "Jane",
						"org_id": "3",
						"org_name": "Demo",
						"location_id": "0",
						"manager_id": ""
					}
				}
			}
		}`))
	}))
	defer srv.Close()

	client, err := itop.NewClient(srv.URL, itop.WithToken("tok"))
	if err != nil {
		t.Fatalf("NewClient() error: %v", err)
	}

	std := standard.New(client)
	people, err := std.Persons.Get(context.Background(), itop.ByOQL("SELECT Person"))
	if err != nil {
		t.Fatalf("Persons.Get() error: %v", err)
	}
	if len(people) != 1 {
		t.Fatalf("len(people) = %d, want 1", len(people))
	}
	if people[0].Fields.OrgID != 3 || people[0].Fields.LocationID != 0 || people[0].Fields.ManagerID != 0 {
		t.Errorf("unexpected foreign key values: %+v", people[0].Fields)
	}
}
