package main

import (
	"go/parser"
	"go/token"
	"strings"
	"testing"
)

func TestMergeEntitiesSource_ImportInsertionVariants(t *testing.T) {
	t.Parallel()

	classes := []ClassSchema{
		{
			ClassName: "Server",
			GoName:    "Server",
			Attributes: []AttributeSchema{
				{JSONName: "name", GoName: "Name", Kind: KindString},
				{JSONName: "org_id", GoName: "OrgID", Kind: KindInt},
				{JSONName: "contacts_list", GoName: "ContactsList", Kind: KindRaw},
			},
		},
	}

	tests := []struct {
		name     string
		existing string
		wants    []string
	}{
		{
			name: "no existing imports",
			existing: `package custom

type Existing struct {
	ID string ` + "`json:\"id,omitempty\"`" + `
}
`,
			wants: []string{
				`"encoding/json"`,
				`"github.com/LeRoiBabar/go-itop"`,
				"OrgID itop.Int",
				"ContactsList json.RawMessage",
			},
		},
		{
			name: "single existing import",
			existing: `package custom

import "time"

type Existing struct {
	CreatedAt time.Time ` + "`json:\"created_at,omitempty\"`" + `
}
`,
			wants: []string{
				`"encoding/json"`,
				`"github.com/LeRoiBabar/go-itop"`,
				`"time"`,
				"OrgID itop.Int",
			},
		},
		{
			name: "grouped existing imports",
			existing: `package custom

import (
	"fmt"
)

func debugName() string { return fmt.Sprint("ok") }
`,
			wants: []string{
				`"encoding/json"`,
				`"fmt"`,
				`"github.com/LeRoiBabar/go-itop"`,
			},
		},
		{
			name: "aliased go-itop import",
			existing: `package custom

import myitop "github.com/LeRoiBabar/go-itop"

type Existing struct {
	OrgID myitop.Int ` + "`json:\"org_id,omitempty\"`" + `
}
`,
			wants: []string{
				`myitop "github.com/LeRoiBabar/go-itop"`,
				"OrgID myitop.Int",
			},
		},
		{
			name: "colliding itop package identifier",
			existing: `package custom

import "example.com/itop"

type Existing struct {
	Ref itop.Ref
}
`,
			wants: []string{
				`"example.com/itop"`,
				`goitop "github.com/LeRoiBabar/go-itop"`,
				"OrgID goitop.Int",
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			gotBytes, err := mergeEntitiesSource([]byte(tc.existing), "entities.go", "custom", false, false, classes, nil)
			if err != nil {
				t.Fatalf("mergeEntitiesSource() error: %v", err)
			}
			got := string(gotBytes)
			fset := token.NewFileSet()
			if _, err := parser.ParseFile(fset, "entities.go", gotBytes, parser.AllErrors); err != nil {
				t.Fatalf("merged output is not valid Go: %v\n--- got ---\n%s", err, got)
			}

			normalized := strings.Join(strings.Fields(got), " ")
			for _, want := range tc.wants {
				if !strings.Contains(normalized, strings.Join(strings.Fields(want), " ")) {
					t.Errorf("merged output missing %q\n--- got ---\n%s", want, got)
				}
			}
		})
	}
}

func TestMergeEntitiesSource_MatchesByClassNameAndAvoidsGoFieldCollision(t *testing.T) {
	t.Parallel()

	existing := `package custom

type MyServer struct {
	CPU string ` + "`json:\"legacy_cpu,omitempty\"`" + `
}

func (MyServer) ClassName() string { return "Server" }
`
	classes := []ClassSchema{
		{
			ClassName: "Server",
			GoName:    "Server",
			Attributes: []AttributeSchema{
				{JSONName: "legacy_cpu", GoName: "LegacyCPU", Kind: KindString},
				{JSONName: "cpu", GoName: "CPU", Kind: KindString},
			},
		},
	}

	gotBytes, err := mergeEntitiesSource([]byte(existing), "entities.go", "custom", false, false, classes, nil)
	if err != nil {
		t.Fatalf("mergeEntitiesSource() error: %v", err)
	}
	got := string(gotBytes)
	fset := token.NewFileSet()
	if _, err := parser.ParseFile(fset, "entities.go", gotBytes, parser.AllErrors); err != nil {
		t.Fatalf("merged output is not valid Go: %v\n--- got ---\n%s", err, got)
	}

	if strings.Contains(got, "type Server struct") {
		t.Fatalf("expected merge into MyServer rather than creating duplicate Server struct:\n%s", got)
	}
	if strings.Count(got, "ClassName() string") != 1 {
		t.Fatalf("expected exactly 1 ClassName() method:\n%s", got)
	}
	normalized := strings.Join(strings.Fields(got), " ")
	if !strings.Contains(normalized, "CPU string `json:\"legacy_cpu,omitempty\"`") {
		t.Errorf("expected existing field CPU to remain untouched:\n%s", got)
	}
	if !strings.Contains(normalized, "CPU2 string `json:\"cpu,omitempty\"`") {
		t.Errorf("expected disambiguated CPU2 field for new json:\"cpu\" attribute:\n%s", got)
	}
}

func TestMergeEntitiesSource_IdempotentAndPreservesComments(t *testing.T) {
	t.Parallel()

	existing := `package custom

import "github.com/LeRoiBabar/go-itop"

` + "//go:generate go run github.com/LeRoiBabar/go-itop/cmd/itopgen" + `

// Server represents a server.
type Server struct {
	Name  string   ` + "`json:\"name,omitempty\"`" + ` // host name
	OrgID itop.Int ` + "`json:\"org_id,omitempty\"`" + `
}

func (Server) ClassName() string { return "Server" }
`
	classes := []ClassSchema{
		{
			ClassName: "Server",
			GoName:    "Server",
			Attributes: []AttributeSchema{
				{JSONName: "name", GoName: "Name", Kind: KindString},
				{JSONName: "org_id", GoName: "OrgID", Kind: KindInt},
			},
		},
	}

	gotBytes, err := mergeEntitiesSource([]byte(existing), "entities.go", "custom", false, false, classes, nil)
	if err != nil {
		t.Fatalf("mergeEntitiesSource() error: %v", err)
	}
	if string(gotBytes) != existing {
		t.Fatalf("expected idempotent merge output\n--- want ---\n%s\n--- got ---\n%s", existing, string(gotBytes))
	}
}

func TestMergeEntitiesSource_ErrorsAndEmptyFile(t *testing.T) {
	t.Parallel()

	classes := []ClassSchema{
		{
			ClassName: "Server",
			GoName:    "Server",
			Attributes: []AttributeSchema{
				{JSONName: "name", GoName: "Name", Kind: KindString},
			},
		},
	}

	t.Run("explicit package mismatch", func(t *testing.T) {
		t.Parallel()
		_, err := mergeEntitiesSource([]byte("package other\n"), "entities.go", "custom", true, false, classes, nil)
		if err == nil {
			t.Fatal("expected error for package mismatch")
		}
	})

	t.Run("non-struct colliding type", func(t *testing.T) {
		t.Parallel()
		_, err := mergeEntitiesSource([]byte("package custom\n\ntype Server int\n"), "entities.go", "custom", false, false, classes, nil)
		if err == nil {
			t.Fatal("expected error when existing symbol is not a struct")
		}
	})

	t.Run("empty file renders fresh entities", func(t *testing.T) {
		t.Parallel()
		gotBytes, err := mergeEntitiesSource([]byte("   \n"), "entities.go", "custom", false, false, classes, nil)
		if err != nil {
			t.Fatalf("mergeEntitiesSource() error: %v", err)
		}
		got := string(gotBytes)
		if !strings.Contains(got, "package custom") || !strings.Contains(got, "type Server struct") {
			t.Fatalf("unexpected output for empty file:\n%s", got)
		}
	})
}
