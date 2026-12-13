package itop

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// Entity must be implemented by Go structs representing iTop CMDB or ITSM classes.
type Entity interface {
	ClassName() string
}

// Ptr returns a pointer to the given value. Useful when populating patch structs
// for partial updates (core/update or core/apply_stimulus).
func Ptr[T any](v T) *T {
	return &v
}

// Int is an integer type that decodes from either JSON numbers or numeric JSON strings
// (such as "15" or "0" returned by Combodo iTop's PHP backend for foreign keys).
type Int int64

// Int64 returns the underlying int64 value.
func (n Int) Int64() int64 {
	return int64(n)
}

// UnmarshalJSON decodes an Int from a JSON number, numeric string, empty string, or null.
func (n *Int) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if bytes.Equal(trimmed, []byte("null")) {
		*n = 0
		return nil
	}
	if len(trimmed) > 0 && trimmed[0] == '"' {
		var s string
		if err := json.Unmarshal(trimmed, &s); err != nil {
			return fmt.Errorf("itop: invalid string int: %w", err)
		}
		s = strings.TrimSpace(s)
		if s == "" {
			*n = 0
			return nil
		}
		v, err := strconv.ParseInt(s, 10, 64)
		if err != nil {
			return fmt.Errorf("itop: invalid integer string %q: %w", s, err)
		}
		*n = Int(v)
		return nil
	}
	var v int64
	if err := json.Unmarshal(trimmed, &v); err != nil {
		return fmt.Errorf("itop: invalid integer: %w", err)
	}
	*n = Int(v)
	return nil
}

// ID represents an iTop object identifier. Depending on the iTop version and
// operation, iTop serializes keys as either JSON integers or JSON strings.
type ID struct {
	raw   string
	isNum bool
}

// NewID constructs a numeric iTop ID.
func NewID(id int64) ID {
	return ID{
		raw:   strconv.FormatInt(id, 10),
		isNum: true,
	}
}

// NewStringID constructs a string-backed iTop ID (such as "42" or "Person::42").
func NewStringID(id string) ID {
	return ID{
		raw:   id,
		isNum: false,
	}
}

// String returns the string representation of the ID.
func (id ID) String() string {
	return id.raw
}

// Int64 parses the ID as a 64-bit integer.
func (id ID) Int64() (int64, error) {
	if id.raw == "" {
		return 0, errors.New("itop: empty id")
	}
	v, err := strconv.ParseInt(id.raw, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("itop: id %q is not an integer: %w", id.raw, err)
	}
	return v, nil
}

// IsZero reports whether the ID is unset.
func (id ID) IsZero() bool {
	return id.raw == ""
}

// UnmarshalJSON decodes an iTop ID from either a JSON number, JSON string, or null.
func (id *ID) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if bytes.Equal(trimmed, []byte("null")) {
		id.raw = ""
		id.isNum = false
		return nil
	}

	if len(trimmed) > 0 && trimmed[0] == '"' {
		var s string
		if err := json.Unmarshal(trimmed, &s); err != nil {
			return fmt.Errorf("itop: invalid string id: %w", err)
		}
		id.raw = s
		id.isNum = false
		return nil
	}

	var num json.Number
	dec := json.NewDecoder(bytes.NewReader(trimmed))
	dec.UseNumber()
	if err := dec.Decode(&num); err != nil {
		return fmt.Errorf("itop: invalid numeric id: %w", err)
	}
	id.raw = num.String()
	id.isNum = true
	return nil
}

// MarshalJSON encodes the ID as a JSON number if numeric, or a JSON string otherwise.
func (id ID) MarshalJSON() ([]byte, error) {
	if id.raw == "" {
		return []byte("null"), nil
	}
	if id.isNum {
		if _, err := strconv.ParseInt(id.raw, 10, 64); err == nil {
			return []byte(id.raw), nil
		}
	}
	return json.Marshal(id.raw)
}

// Key identifies one or more iTop objects for core/get, core/update, core/delete,
// core/apply_stimulus, and core/get_related.
type Key struct {
	raw   json.RawMessage
	err   error
	isAll bool
}

// All selects all objects of the target entity class (equivalent to "SELECT <Class>").
// For safety, All is only supported on Get operations.
func All() Key {
	return Key{isAll: true}
}

// ByID selects a single iTop object by its primary key (numeric ID, string key, or [ID]).
func ByID[I ~int | ~int64 | ~string | ID](id I) Key {
	if idVal, ok := any(id).(ID); ok {
		if idVal.IsZero() {
			return Key{err: errors.New("itop: id must not be empty")}
		}
		b, err := json.Marshal(idVal)
		return Key{raw: b, err: err}
	}
	b, err := json.Marshal(id)
	if err == nil && bytes.Equal(b, []byte(`""`)) {
		return Key{err: errors.New("itop: id must not be empty")}
	}
	return Key{raw: b, err: err}
}

// ByOQL selects iTop objects using an Object Query Language (OQL) expression.
func ByOQL(query string) Key {
	if query == "" {
		return Key{err: errors.New("itop: OQL query must not be empty")}
	}
	b, err := json.Marshal(query)
	return Key{raw: b, err: err}
}

// ByFields selects iTop objects matching all key-value pairs in fields.
func ByFields(fields *Fields) Key {
	if fields == nil || fields.Len() == 0 {
		return Key{err: errors.New("itop: key fields must not be empty")}
	}
	b, err := json.Marshal(fields)
	return Key{raw: b, err: err}
}

// ByFilter selects iTop objects matching the fields of a typed filter struct.
func ByFilter[P any](filter P) Key {
	b, err := json.Marshal(filter)
	if err != nil {
		return Key{err: fmt.Errorf("itop: marshal filter key: %w", err)}
	}
	if bytes.Equal(bytes.TrimSpace(b), []byte("null")) || bytes.Equal(bytes.TrimSpace(b), []byte("{}")) {
		return Key{err: errors.New("itop: filter key must not be empty")}
	}
	return Key{raw: b}
}

// IsZero reports whether the Key has not been initialized.
func (k Key) IsZero() bool {
	return len(k.raw) == 0 && k.err == nil && !k.isAll
}

// MarshalJSON validates and encodes the Key into its iTop JSON representation.
func (k Key) MarshalJSON() ([]byte, error) {
	if k.err != nil {
		return nil, k.err
	}
	if k.isAll {
		return nil, errors.New("itop: All() key must be resolved via Get or GetAll")
	}
	if len(k.raw) == 0 {
		return nil, errors.New("itop: key must not be empty")
	}
	return k.raw, nil
}

// Fields is a strongly-typed builder for explicit iTop field payloads, including
// empty strings and JSON null values that struct omitempty tags would drop.
type Fields struct {
	values map[string]json.RawMessage
	err    error
}

// NewFields creates an empty Fields builder.
func NewFields() *Fields {
	return &Fields{
		values: make(map[string]json.RawMessage),
	}
}

// NoFields returns an empty Fields builder, useful when an operation such as
// core/apply_stimulus does not require updating any fields.
func NoFields() *Fields {
	return nil
}

// Len returns the number of fields currently set.
func (f *Fields) Len() int {
	if f == nil {
		return 0
	}
	return len(f.values)
}

func (f *Fields) setRawValue(name string, v any) *Fields {
	if f.err != nil {
		return f
	}
	if name == "" {
		f.err = errors.New("itop: field name must not be empty")
		return f
	}
	b, err := json.Marshal(v)
	if err != nil {
		f.err = fmt.Errorf("itop: marshal field %q: %w", name, err)
		return f
	}
	if f.values == nil {
		f.values = make(map[string]json.RawMessage)
	}
	f.values[name] = b
	return f
}

// SetString assigns a string value (including empty string "") to a field.
func (f *Fields) SetString(name, value string) *Fields {
	return f.setRawValue(name, value)
}

// SetInt assigns an integer value to a field.
func (f *Fields) SetInt(name string, value int64) *Fields {
	return f.setRawValue(name, value)
}

// SetFloat assigns a floating-point value to a field.
func (f *Fields) SetFloat(name string, value float64) *Fields {
	return f.setRawValue(name, value)
}

// SetBool assigns a boolean value to a field.
func (f *Fields) SetBool(name string, value bool) *Fields {
	return f.setRawValue(name, value)
}

// SetNull explicitly assigns JSON null to a field to clear it in iTop.
func (f *Fields) SetNull(name string) *Fields {
	if f.err != nil {
		return f
	}
	if name == "" {
		f.err = errors.New("itop: field name must not be empty")
		return f
	}
	if f.values == nil {
		f.values = make(map[string]json.RawMessage)
	}
	f.values[name] = json.RawMessage("null")
	return f
}

// Set assigns a typed value to a field using Go 1.27 generic method inference.
func (f *Fields) Set[V any](name string, value V) *Fields {
	return f.setRawValue(name, value)
}

// MarshalJSON encodes the Fields map as a JSON object.
func (f *Fields) MarshalJSON() ([]byte, error) {
	if f == nil || len(f.values) == 0 {
		return []byte("{}"), nil
	}
	if f.err != nil {
		return nil, f.err
	}
	return json.Marshal(f.values)
}
