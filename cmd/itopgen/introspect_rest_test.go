package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/LeRoiBabar/go-itop"
)

func newMockITopServer(t *testing.T, handler func(req map[string]any) any) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Helper()
		if err := r.ParseForm(); err != nil {
			t.Fatalf("ParseForm() error: %v", err)
		}
		rawJSON := r.FormValue("json_data")
		var req map[string]any
		if err := json.Unmarshal([]byte(rawJSON), &req); err != nil {
			t.Fatalf("Unmarshal json_data error: %v", err)
		}
		resp := handler(req)
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(resp); err != nil {
			t.Fatalf("Encode response error: %v", err)
		}
	}))
}

func TestRESTIntrospector_InfersFieldTypesAndMergesSamples(t *testing.T) {
	t.Parallel()

	srv := newMockITopServer(t, func(req map[string]any) any {
		if req["operation"] != "core/get" {
			t.Fatalf("unexpected operation: %v", req["operation"])
		}
		if req["output_fields"] != "*" {
			t.Fatalf("expected output_fields=*, got %v", req["output_fields"])
		}
		return map[string]any{
			"code":    0,
			"message": "Found: 2",
			"objects": map[string]any{
				"CustomRack::1": map[string]any{
					"code":    0,
					"message": "",
					"class":   "CustomRack",
					"key":     1,
					"fields": map[string]any{
						"name":          "Rack A",
						"org_id":        "3",
						"nb_u":          42,
						"power_kw":      4,
						"active":        true,
						"priority":      "1",
						"notes":         nil,
						"contacts_list": []any{},
						"datasheet": map[string]any{
							"data":     "AQID",
							"filename": "spec.pdf",
							"mimetype": "application/pdf",
						},
					},
				},
				"CustomRack::2": map[string]any{
					"code":    0,
					"message": "",
					"class":   "CustomRack",
					"key":     2,
					"fields": map[string]any{
						"name":          "Rack B",
						"org_id":        "",
						"nb_u":          48,
						"power_kw":      4.5,
						"active":        false,
						"priority":      "2",
						"notes":         "Top of row",
						"contacts_list": []any{map[string]any{"contact_id": 10}},
					},
				},
			},
		}
	})
	defer srv.Close()

	client, err := itop.NewClient(srv.URL, itop.WithToken("test-token"))
	if err != nil {
		t.Fatalf("NewClient() error: %v", err)
	}

	introspector := NewRESTIntrospector(client, RESTIntrospectConfig{SampleLimit: 5})
	schemas, err := introspector.InspectClasses(context.Background(), []string{"CustomRack"})
	if err != nil {
		t.Fatalf("InspectClasses() error: %v", err)
	}
	if len(schemas) != 1 {
		t.Fatalf("expected 1 schema, got %d", len(schemas))
	}

	cls := schemas[0]
	if cls.ClassName != "CustomRack" || cls.GoName != "CustomRack" {
		t.Fatalf("unexpected class metadata: %+v", cls)
	}

	gotByJSON := make(map[string]AttributeSchema, len(cls.Attributes))
	for _, attr := range cls.Attributes {
		gotByJSON[attr.JSONName] = attr
	}

	want := map[string]struct {
		goName string
		kind   FieldKind
	}{
		"name":          {"Name", KindString},
		"org_id":        {"OrgID", KindInt},
		"nb_u":          {"NbU", KindInt},
		"power_kw":      {"PowerKW", KindFloat},
		"active":        {"Active", KindBool},
		"priority":      {"Priority", KindString},
		"notes":         {"Notes", KindString},
		"contacts_list": {"ContactsList", KindRaw},
		"datasheet":     {"Datasheet", KindRaw},
	}

	for jsonName, expected := range want {
		attr, ok := gotByJSON[jsonName]
		if !ok {
			t.Errorf("missing attribute %q", jsonName)
			continue
		}
		if attr.GoName != expected.goName {
			t.Errorf("attribute %q GoName = %q, want %q", jsonName, attr.GoName, expected.goName)
		}
		if attr.Kind != expected.kind {
			t.Errorf("attribute %q Kind = %v, want %v", jsonName, attr.Kind, expected.kind)
		}
	}
}

func TestRESTIntrospector_DiscoverSubclasses(t *testing.T) {
	t.Parallel()

	srv := newMockITopServer(t, func(req map[string]any) any {
		return map[string]any{
			"code":    0,
			"message": "Found: 2",
			"objects": map[string]any{
				"Server::1": map[string]any{
					"code":    0,
					"message": "",
					"class":   "Server",
					"key":     1,
					"fields": map[string]any{
						"name": "web-01",
						"cpu":  "8",
					},
				},
				"VirtualMachine::2": map[string]any{
					"code":    0,
					"message": "",
					"class":   "VirtualMachine",
					"key":     2,
					"fields": map[string]any{
						"name":           "vm-01",
						"virtualhost_id": "1",
					},
				},
			},
		}
	})
	defer srv.Close()

	client, err := itop.NewClient(srv.URL, itop.WithToken("test-token"))
	if err != nil {
		t.Fatalf("NewClient() error: %v", err)
	}

	introspector := NewRESTIntrospector(client, RESTIntrospectConfig{
		SampleLimit:        5,
		DiscoverSubclasses: true,
	})
	schemas, err := introspector.InspectClasses(context.Background(), []string{"FunctionalCI"})
	if err != nil {
		t.Fatalf("InspectClasses() error: %v", err)
	}
	if len(schemas) != 2 {
		t.Fatalf("expected 2 discovered schemas, got %d", len(schemas))
	}
	if schemas[0].ClassName != "Server" || schemas[1].ClassName != "VirtualMachine" {
		t.Fatalf("unexpected discovered classes: %+v", schemas)
	}
}

func TestRESTIntrospector_EmptyClassReturnsError(t *testing.T) {
	t.Parallel()

	srv := newMockITopServer(t, func(req map[string]any) any {
		return map[string]any{
			"code":    0,
			"message": "Found: 0",
			"objects": nil,
		}
	})
	defer srv.Close()

	client, err := itop.NewClient(srv.URL, itop.WithToken("test-token"))
	if err != nil {
		t.Fatalf("NewClient() error: %v", err)
	}

	introspector := NewRESTIntrospector(client, RESTIntrospectConfig{})
	if _, err := introspector.InspectClasses(context.Background(), []string{"EmptyClass"}); err == nil {
		t.Fatal("expected error when class returns 0 objects")
	}
}

func TestGenerateRemoteFiles_WritesEntitiesAndDescriptors(t *testing.T) {
	t.Parallel()

	srv := newMockITopServer(t, func(req map[string]any) any {
		return map[string]any{
			"code":    0,
			"message": "Found: 1",
			"objects": map[string]any{
				"lnkContactToFunctionalCI::10": map[string]any{
					"code":    0,
					"message": "",
					"class":   "lnkContactToFunctionalCI",
					"key":     10,
					"fields": map[string]any{
						"functionalci_id": "5",
						"contact_id":      "9",
						"role_name":       "Owner",
					},
				},
			},
		}
	})
	defer srv.Close()

	client, err := itop.NewClient(srv.URL, itop.WithToken("test-token"))
	if err != nil {
		t.Fatalf("NewClient() error: %v", err)
	}

	dir := t.TempDir()
	outPath := filepath.Join(dir, "links.go")

	err = generateRemote(context.Background(), remoteGenerateConfig{
		dir:          dir,
		outPath:      outPath,
		pkgName:      "cmdb",
		classes:      []string{"lnkContactToFunctionalCI"},
		introspector: NewRESTIntrospector(client, RESTIntrospectConfig{}),
	})
	if err != nil {
		t.Fatalf("generateRemote() error: %v", err)
	}

	entityBytes, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatalf("ReadFile(%s) error: %v", outPath, err)
	}
	entitySrc := string(entityBytes)
	for _, want := range []string{
		"package cmdb",
		`"github.com/LeRoiBabar/go-itop"`,
		"//go:generate go run github.com/LeRoiBabar/go-itop/cmd/itopgen",
		"type LnkContactToFunctionalCI struct {",
		`FunctionalciID itop.Int` + " `json:\"functionalci_id,omitempty\"`",
		`ContactID` + "      itop.Int" + " `json:\"contact_id,omitempty\"`",
		`RoleName` + "       string" + "   `json:\"role_name,omitempty\"`",
		`func (LnkContactToFunctionalCI) ClassName() string { return "lnkContactToFunctionalCI" }`,
	} {
		if !strings.Contains(strings.Join(strings.Fields(entitySrc), " "), strings.Join(strings.Fields(want), " ")) {
			t.Errorf("entity file missing %q\n--- got ---\n%s", want, entitySrc)
		}
	}

	genPath := filepath.Join(dir, "links_itop_gen.go")
	genBytes, err := os.ReadFile(genPath)
	if err != nil {
		t.Fatalf("ReadFile(%s) error: %v", genPath, err)
	}
	genSrc := string(genBytes)
	for _, want := range []string{
		"type LnkContactToFunctionalCIPatch struct {",
		"var LnkContactToFunctionalCIFields = struct {",
		`ContactID: itop.NewField[LnkContactToFunctionalCI, itop.Int]("contact_id"),`,
	} {
		if !strings.Contains(strings.Join(strings.Fields(genSrc), " "), strings.Join(strings.Fields(want), " ")) {
			t.Errorf("generated descriptor file missing %q\n--- got ---\n%s", want, genSrc)
		}
	}
}

func TestRunCLI_RemoteGenerationWithRawAndFloatFields(t *testing.T) {
	t.Parallel()

	srv := newMockITopServer(t, func(req map[string]any) any {
		return map[string]any{
			"code":    0,
			"message": "Found: 1",
			"objects": map[string]any{
				"Server::1": map[string]any{
					"code":    0,
					"message": "",
					"class":   "Server",
					"key":     1,
					"fields": map[string]any{
						"name":          "app-01",
						"org_id":        "1",
						"rack_units":    2,
						"power_draw":    350.5,
						"monitored":     true,
						"contacts_list": []any{},
					},
				},
			},
		}
	})
	defer srv.Close()

	dir := filepath.Join(t.TempDir(), "custommodels")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatalf("MkdirAll() error: %v", err)
	}

	var errBuf strings.Builder
	err := run([]string{
		"-url", srv.URL,
		"-token", "secret",
		"-classes", "Server",
		"-dir", dir,
		"-out", "servers.go",
	}, &errBuf)
	if err != nil {
		t.Fatalf("run() error: %v (stderr: %s)", err, errBuf.String())
	}

	entityBytes, err := os.ReadFile(filepath.Join(dir, "servers.go"))
	if err != nil {
		t.Fatalf("ReadFile(servers.go) error: %v", err)
	}
	entitySrc := string(entityBytes)
	for _, want := range []string{
		"package custommodels",
		`"encoding/json"`,
		`"github.com/LeRoiBabar/go-itop"`,
		"ContactsList json.RawMessage",
		"PowerDraw float64",
		"Monitored bool",
		"RackUnits itop.Int",
	} {
		if !strings.Contains(strings.Join(strings.Fields(entitySrc), " "), strings.Join(strings.Fields(want), " ")) {
			t.Errorf("servers.go missing %q\n--- got ---\n%s", want, entitySrc)
		}
	}

	genBytes, err := os.ReadFile(filepath.Join(dir, "servers_itop_gen.go"))
	if err != nil {
		t.Fatalf("ReadFile(servers_itop_gen.go) error: %v", err)
	}
	genSrc := string(genBytes)
	for _, want := range []string{
		`"encoding/json"`,
		"ContactsList *json.RawMessage",
		`ContactsList: itop.NewField[Server, json.RawMessage]("contacts_list"),`,
	} {
		if !strings.Contains(strings.Join(strings.Fields(genSrc), " "), strings.Join(strings.Fields(want), " ")) {
			t.Errorf("servers_itop_gen.go missing %q\n--- got ---\n%s", want, genSrc)
		}
	}
}

func TestRunCLI_RemoteValidationErrors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		args []string
	}{
		{
			name: "missing classes",
			args: []string{"-url", "https://itop.example.com", "-token", "tok"},
		},
		{
			name: "missing auth",
			args: []string{"-url", "https://itop.example.com", "-classes", "Server"},
		},
		{
			name: "invalid sample limit",
			args: []string{"-url", "https://itop.example.com", "-token", "tok", "-classes", "Server", "-sample-limit", "0"},
		},
		{
			name: "invalid timeout",
			args: []string{"-url", "https://itop.example.com", "-token", "tok", "-classes", "Server", "-timeout", "0s"},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			var errBuf strings.Builder
			if err := run(tc.args, &errBuf); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}
}

func TestRunCLI_DefaultsToAPIVersion14AndFallsBackTo13(t *testing.T) {
	t.Parallel()

	var seenVersions []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Fatalf("ParseForm() error: %v", err)
		}
		ver := r.URL.Query().Get("version")
		if ver == "" {
			ver = r.FormValue("version")
		}
		seenVersions = append(seenVersions, ver)

		w.Header().Set("Content-Type", "application/json")
		if ver == "1.4" {
			_ = json.NewEncoder(w).Encode(map[string]any{
				"code":    itop.CodeUnsupported,
				"message": "Error: Unsupported version '1.4'",
			})
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"code":    0,
			"message": "Found: 1",
			"objects": map[string]any{
				"UserRequest::1": map[string]any{
					"code":    0,
					"message": "",
					"class":   "UserRequest",
					"key":     1,
					"fields": map[string]any{
						"ref":   "R-000001",
						"title": "VPN issue",
					},
				},
			},
		})
	}))
	defer srv.Close()

	dir := t.TempDir()
	var errBuf strings.Builder
	err := run([]string{
		"-url", srv.URL,
		"-token", "secret",
		"-classes", "UserRequest",
		"-dir", dir,
		"-out", "tickets.go",
		"-timeout", "5s",
	}, &errBuf)
	if err != nil {
		t.Fatalf("run() error: %v (stderr: %s)", err, errBuf.String())
	}

	if len(seenVersions) != 2 || seenVersions[0] != "1.4" || seenVersions[1] != "1.3" {
		t.Fatalf("expected version probe [1.4 1.3], got %v", seenVersions)
	}
}

func TestRunCLI_RemoteGenerationExternalPackageNamedItop(t *testing.T) {
	t.Parallel()

	srv := newMockITopServer(t, func(req map[string]any) any {
		return map[string]any{
			"code":    0,
			"message": "Found: 1",
			"objects": map[string]any{
				"Server::1": map[string]any{
					"code":    0,
					"message": "",
					"class":   "Server",
					"key":     1,
					"fields": map[string]any{
						"name":   "app-01",
						"org_id": "1",
					},
				},
			},
		}
	})
	defer srv.Close()

	dir := filepath.Join(t.TempDir(), "itop")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatalf("MkdirAll() error: %v", err)
	}

	var errBuf strings.Builder
	err := run([]string{
		"-url", srv.URL,
		"-token", "secret",
		"-classes", "Server",
		"-dir", dir,
		"-out", "servers.go",
	}, &errBuf)
	if err != nil {
		t.Fatalf("run() error: %v (stderr: %s)", err, errBuf.String())
	}

	entityBytes, err := os.ReadFile(filepath.Join(dir, "servers.go"))
	if err != nil {
		t.Fatalf("ReadFile(servers.go) error: %v", err)
	}
	entitySrc := string(entityBytes)
	for _, want := range []string{
		"package itop",
		`"github.com/LeRoiBabar/go-itop"`,
		"OrgID itop.Int",
	} {
		if !strings.Contains(strings.Join(strings.Fields(entitySrc), " "), strings.Join(strings.Fields(want), " ")) {
			t.Errorf("servers.go missing %q\n--- got ---\n%s", want, entitySrc)
		}
	}

	genBytes, err := os.ReadFile(filepath.Join(dir, "servers_itop_gen.go"))
	if err != nil {
		t.Fatalf("ReadFile(servers_itop_gen.go) error: %v", err)
	}
	genSrc := string(genBytes)
	for _, want := range []string{
		"package itop",
		`"github.com/LeRoiBabar/go-itop"`,
		"OrgID *itop.Int",
		"Name itop.Field[Server, string]",
		`OrgID: itop.NewField[Server, itop.Int]("org_id"),`,
	} {
		if !strings.Contains(strings.Join(strings.Fields(genSrc), " "), strings.Join(strings.Fields(want), " ")) {
			t.Errorf("servers_itop_gen.go missing %q\n--- got ---\n%s", want, genSrc)
		}
	}
}

func TestRunCLI_RemoteReplaceDefaultsTrue(t *testing.T) {
	t.Parallel()

	srv := newMockITopServer(t, func(req map[string]any) any {
		return map[string]any{
			"code":    0,
			"message": "Found: 1",
			"objects": map[string]any{
				"Server::1": map[string]any{
					"code":    0,
					"message": "",
					"class":   "Server",
					"key":     1,
					"fields": map[string]any{
						"name": "app-01",
					},
				},
			},
		}
	})
	defer srv.Close()

	dir := filepath.Join(t.TempDir(), "custommodels")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatalf("MkdirAll() error: %v", err)
	}

	existingPath := filepath.Join(dir, "entities.go")
	existingSrc := `package custommodels

type Organization struct {
	Name string ` + "`json:\"name,omitempty\"`" + `
}

func (Organization) ClassName() string { return "Organization" }
`
	if err := os.WriteFile(existingPath, []byte(existingSrc), 0o600); err != nil {
		t.Fatalf("WriteFile() error: %v", err)
	}

	var errBuf strings.Builder
	err := run([]string{
		"-url", srv.URL,
		"-token", "secret",
		"-classes", "Server",
		"-dir", dir,
		"-out", "entities.go",
	}, &errBuf)
	if err != nil {
		t.Fatalf("run() error: %v (stderr: %s)", err, errBuf.String())
	}

	gotBytes, err := os.ReadFile(existingPath)
	if err != nil {
		t.Fatalf("ReadFile() error: %v", err)
	}
	got := string(gotBytes)
	if strings.Contains(got, "Organization") {
		t.Fatalf("expected -replace default (true) to overwrite Organization:\n%s", got)
	}
	if !strings.Contains(got, "type Server struct") {
		t.Fatalf("expected Server struct in output:\n%s", got)
	}
}

func TestRunCLI_RemoteReplaceFalseMergesEntities(t *testing.T) {
	t.Parallel()

	srv := newMockITopServer(t, func(req map[string]any) any {
		className, _ := req["class"].(string)
		switch className {
		case "Server":
			return map[string]any{
				"code":    0,
				"message": "Found: 1",
				"objects": map[string]any{
					"Server::1": map[string]any{
						"code":    0,
						"message": "",
						"class":   "Server",
						"key":     1,
						"fields": map[string]any{
							"name":          "app-01",
							"org_id":        "1",
							"priority":      "2",
							"contacts_list": []any{},
						},
					},
				},
			}
		case "VirtualMachine":
			return map[string]any{
				"code":    0,
				"message": "Found: 1",
				"objects": map[string]any{
					"VirtualMachine::10": map[string]any{
						"code":    0,
						"message": "",
						"class":   "VirtualMachine",
						"key":     10,
						"fields": map[string]any{
							"name":           "vm-01",
							"virtualhost_id": "1",
						},
					},
				},
			}
		default:
			t.Fatalf("unexpected class requested: %v", className)
			return nil
		}
	})
	defer srv.Close()

	dir := filepath.Join(t.TempDir(), "custommodels")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatalf("MkdirAll() error: %v", err)
	}

	existingPath := filepath.Join(dir, "entities.go")
	existingSrc := `package custommodels

` + "//go:generate go run github.com/LeRoiBabar/go-itop/cmd/itopgen" + `

// Organization is kept during merge.
type Organization struct {
	Name string ` + "`json:\"name,omitempty\"`" + `
}

func (Organization) ClassName() string { return "Organization" }

// Server keeps manual field customizations.
type Server struct {
	Name      string ` + "`json:\"name,omitempty\"`" + `
	Priority  int    ` + "`json:\"priority,omitempty\"`" + `
	LocalNote string ` + "`json:\"-\"`" + `
}

func (Server) ClassName() string { return "Server" }

func HelperLabel() string { return "custom" }
`
	if err := os.WriteFile(existingPath, []byte(existingSrc), 0o600); err != nil {
		t.Fatalf("WriteFile() error: %v", err)
	}

	var errBuf strings.Builder
	err := run([]string{
		"-url", srv.URL,
		"-token", "secret",
		"-classes", "Server,VirtualMachine",
		"-dir", dir,
		"-out", "entities.go",
		"-replace=false",
	}, &errBuf)
	if err != nil {
		t.Fatalf("run() error: %v (stderr: %s)", err, errBuf.String())
	}

	gotBytes, err := os.ReadFile(existingPath)
	if err != nil {
		t.Fatalf("ReadFile(entities.go) error: %v", err)
	}
	got := string(gotBytes)
	normalized := strings.Join(strings.Fields(got), " ")

	for _, want := range []string{
		"package custommodels",
		`"encoding/json"`,
		`"github.com/LeRoiBabar/go-itop"`,
		"type Organization struct",
		"func HelperLabel() string",
		"Priority int `json:\"priority,omitempty\"`",
		"LocalNote string `json:\"-\"`",
		"OrgID itop.Int `json:\"org_id,omitempty\"`",
		"ContactsList json.RawMessage `json:\"contacts_list,omitempty\"`",
		"type VirtualMachine struct",
		"VirtualhostID itop.Int `json:\"virtualhost_id,omitempty\"`",
		`func (VirtualMachine) ClassName() string { return "VirtualMachine" }`,
	} {
		if !strings.Contains(normalized, strings.Join(strings.Fields(want), " ")) {
			t.Errorf("merged entities.go missing %q\n--- got ---\n%s", want, got)
		}
	}

	if strings.Count(got, "//go:generate") != 1 {
		t.Errorf("expected exactly 1 //go:generate directive\n--- got ---\n%s", got)
	}

	genBytes, err := os.ReadFile(filepath.Join(dir, "entities_itop_gen.go"))
	if err != nil {
		t.Fatalf("ReadFile(entities_itop_gen.go) error: %v", err)
	}
	genNorm := strings.Join(strings.Fields(string(genBytes)), " ")
	for _, want := range []string{
		"type OrganizationPatch struct",
		"type ServerPatch struct",
		"Priority *int `json:\"priority,omitempty\"`",
		"OrgID *itop.Int `json:\"org_id,omitempty\"`",
		"type VirtualMachinePatch struct",
		"var VirtualMachineFields = struct",
	} {
		if !strings.Contains(genNorm, strings.Join(strings.Fields(want), " ")) {
			t.Errorf("entities_itop_gen.go missing %q\n--- got ---\n%s", want, string(genBytes))
		}
	}
}
