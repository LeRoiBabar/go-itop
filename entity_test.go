package itop_test

import (
	"encoding/json"
	"testing"

	"github.com/LeRoiBabar/go-itop"
)

func TestID_UnmarshalJSON(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		input   string
		wantStr string
		wantInt int64
		wantErr bool
	}{
		{
			name:    "integer JSON value",
			input:   `123`,
			wantStr: "123",
			wantInt: 123,
		},
		{
			name:    "string JSON value",
			input:   `"456"`,
			wantStr: "456",
			wantInt: 456,
		},
		{
			name:    "composite or non-numeric string",
			input:   `"Person::42"`,
			wantStr: "Person::42",
			wantErr: true,
		},
		{
			name:    "empty string",
			input:   `""`,
			wantStr: "",
			wantErr: true,
		},
		{
			name:    "null JSON value",
			input:   `null`,
			wantStr: "",
			wantErr: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			var id itop.ID
			if err := json.Unmarshal([]byte(tc.input), &id); err != nil {
				t.Fatalf("unexpected unmarshal error for %s: %v", tc.input, err)
			}

			if got := id.String(); got != tc.wantStr {
				t.Errorf("String() = %q, want %q", got, tc.wantStr)
			}

			gotInt, err := id.Int64()
			if tc.wantErr {
				if err == nil {
					t.Errorf("Int64() expected error, got %d", gotInt)
				}
				return
			}
			if err != nil {
				t.Fatalf("Int64() unexpected error: %v", err)
			}
			if gotInt != tc.wantInt {
				t.Errorf("Int64() = %d, want %d", gotInt, tc.wantInt)
			}
		})
	}
}

func TestID_MarshalJSON(t *testing.T) {
	t.Parallel()

	id := itop.NewID(42)
	b, err := json.Marshal(id)
	if err != nil {
		t.Fatalf("MarshalJSON() error: %v", err)
	}
	if string(b) != `42` {
		t.Errorf("MarshalJSON() = %s, want 42", string(b))
	}

	var strID itop.ID
	if err := json.Unmarshal([]byte(`"abc"`), &strID); err != nil {
		t.Fatalf("UnmarshalJSON() error: %v", err)
	}
	b, err = json.Marshal(strID)
	if err != nil {
		t.Fatalf("MarshalJSON() error: %v", err)
	}
	if string(b) != `"abc"` {
		t.Errorf("MarshalJSON() = %s, want \"abc\"", string(b))
	}
}

func TestID_IsZero(t *testing.T) {
	t.Parallel()

	var zero itop.ID
	if !zero.IsZero() {
		t.Error("expected zero ID to report IsZero() == true")
	}

	if itop.NewID(1).IsZero() {
		t.Error("expected non-zero ID to report IsZero() == false")
	}
}

func TestNewStringID(t *testing.T) {
	t.Parallel()

	strID := itop.NewStringID("Person::42")
	if strID.IsZero() {
		t.Error("expected non-empty NewStringID to report IsZero() == false")
	}
	if strID.String() != "Person::42" {
		t.Errorf("String() = %q, want %q", strID.String(), "Person::42")
	}
	if _, err := strID.Int64(); err == nil {
		t.Error("expected Int64() to fail for non-numeric string ID")
	}
	b, err := json.Marshal(strID)
	if err != nil {
		t.Fatalf("MarshalJSON() error: %v", err)
	}
	if string(b) != `"Person::42"` {
		t.Errorf("MarshalJSON() = %s, want %q", string(b), `"Person::42"`)
	}

	numStrID := itop.NewStringID("42")
	n, err := numStrID.Int64()
	if err != nil {
		t.Fatalf("Int64() unexpected error: %v", err)
	}
	if n != 42 {
		t.Errorf("Int64() = %d, want 42", n)
	}
	b, err = json.Marshal(numStrID)
	if err != nil {
		t.Fatalf("MarshalJSON() error: %v", err)
	}
	if string(b) != `"42"` {
		t.Errorf("MarshalJSON() = %s, want %q", string(b), `"42"`)
	}

	emptyID := itop.NewStringID("")
	if !emptyID.IsZero() {
		t.Error("expected NewStringID(\"\") to report IsZero() == true")
	}
}

func TestKey_MarshalJSON(t *testing.T) {
	t.Parallel()

	type personFilter struct {
		Name      string `json:"name"`
		FirstName string `json:"first_name"`
	}

	tests := []struct {
		name     string
		key      itop.Key
		wantJSON string
		wantErr  bool
	}{
		{
			name:     "by numeric ID",
			key:      itop.ByID(15),
			wantJSON: `15`,
		},
		{
			name:     "by string ID",
			key:      itop.ByID("42"),
			wantJSON: `"42"`,
		},
		{
			name:     "by composite string ID",
			key:      itop.ByID("Person::42"),
			wantJSON: `"Person::42"`,
		},
		{
			name:     "by numeric itop.ID",
			key:      itop.ByID(itop.NewID(15)),
			wantJSON: `15`,
		},
		{
			name:     "by string itop.ID",
			key:      itop.ByID(itop.NewStringID("42")),
			wantJSON: `"42"`,
		},
		{
			name:    "empty string ID fails validation",
			key:     itop.ByID(""),
			wantErr: true,
		},
		{
			name:    "zero itop.ID fails validation",
			key:     itop.ByID(itop.ID{}),
			wantErr: true,
		},
		{
			name:     "by OQL query",
			key:      itop.ByOQL("SELECT Person WHERE status = 'active'"),
			wantJSON: `"SELECT Person WHERE status = 'active'"`,
		},
		{
			name:     "by Fields builder",
			key:      itop.ByFields(itop.NewFields().SetString("org_id", "2")),
			wantJSON: `{"org_id":"2"}`,
		},
		{
			name:     "by typed filter struct",
			key:      itop.ByFilter(personFilter{Name: "Monnet", FirstName: "Claude"}),
			wantJSON: `{"name":"Monnet","first_name":"Claude"}`,
		},
		{
			name:    "zero key fails validation",
			key:     itop.Key{},
			wantErr: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			b, err := json.Marshal(tc.key)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected marshal error, got %s", string(b))
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected marshal error: %v", err)
			}
			if string(b) != tc.wantJSON {
				t.Errorf("got JSON %s, want %s", string(b), tc.wantJSON)
			}
		})
	}
}

func TestFields_MarshalJSON(t *testing.T) {
	t.Parallel()

	fields := itop.NewFields().
		SetString("title", "").
		SetInt("org_id", 3).
		SetFloat("weight", 2.5).
		SetBool("notify", false).
		SetNull("agent_id").
		Set("tags", []string{"prod", "urgent"})

	b, err := json.Marshal(fields)
	if err != nil {
		t.Fatalf("MarshalJSON() error: %v", err)
	}

	var decoded map[string]json.RawMessage
	if err := json.Unmarshal(b, &decoded); err != nil {
		t.Fatalf("Unmarshal() error: %v", err)
	}

	expected := map[string]string{
		"title":    `""`,
		"org_id":   `3`,
		"weight":   `2.5`,
		"notify":   `false`,
		"agent_id": `null`,
		"tags":     `["prod","urgent"]`,
	}

	for k, want := range expected {
		got, ok := decoded[k]
		if !ok {
			t.Errorf("missing key %q in marshaled JSON: %s", k, string(b))
			continue
		}
		if string(got) != want {
			t.Errorf("field %q = %s, want %s", k, string(got), want)
		}
	}
}

func TestPtr(t *testing.T) {
	t.Parallel()

	s := itop.Ptr("hello")
	if s == nil || *s != "hello" {
		t.Fatalf("Ptr(\"hello\") = %v, want *\"hello\"", s)
	}
}

func TestInt_UnmarshalAndMarshalJSON(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		input   string
		want    itop.Int
		wantErr bool
	}{
		{name: "number", input: `42`, want: 42},
		{name: "numeric string", input: `"15"`, want: 15},
		{name: "zero string", input: `"0"`, want: 0},
		{name: "empty string", input: `""`, want: 0},
		{name: "null", input: `null`, want: 0},
		{name: "invalid string", input: `"abc"`, wantErr: true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			var got itop.Int
			err := json.Unmarshal([]byte(tc.input), &got)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected error for %s, got %d", tc.input, got)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error for %s: %v", tc.input, err)
			}
			if got != tc.want {
				t.Errorf("got %d, want %d", got, tc.want)
			}
		})
	}

	type sample struct {
		OrgID itop.Int `json:"org_id,omitempty"`
		Name  string   `json:"name"`
	}
	b, err := json.Marshal(sample{Name: "Alice"})
	if err != nil {
		t.Fatalf("Marshal() error: %v", err)
	}
	if string(b) != `{"name":"Alice"}` {
		t.Errorf("expected zero itop.Int to be omitted, got %s", string(b))
	}

	b, err = json.Marshal(sample{OrgID: 3, Name: "Alice"})
	if err != nil {
		t.Fatalf("Marshal() error: %v", err)
	}
	if string(b) != `{"org_id":3,"name":"Alice"}` {
		t.Errorf("Marshal() = %s, want {\"org_id\":3,\"name\":\"Alice\"}", string(b))
	}
}
