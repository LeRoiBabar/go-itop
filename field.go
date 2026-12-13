package itop

import (
	"reflect"
	"strings"
)

// EntityField is satisfied by typed [Field] descriptors belonging to entity T,
// enabling compile-time checked field selection in [WithSelectedFields].
type EntityField[T Entity] interface {
	Name() string
	entityMarker(T)
}

// Field binds an iTop attribute name to its owning [Entity] T and Go value type V.
// Defining Field descriptors on models eliminates string typos at compile time.
type Field[T Entity, V any] struct {
	name string
}

// NewField constructs a compile-time typed field descriptor for entity T.
func NewField[T Entity, V any](name string) Field[T, V] {
	return Field[T, V]{name: name}
}

// Name returns the underlying iTop JSON attribute name.
func (f Field[T, V]) Name() string {
	return f.name
}

func (f Field[T, V]) entityMarker(T) {}

// structOutputFields extracts comma-separated iTop field names from T's json struct tags.
func structOutputFields[T Entity]() string {
	t := reflect.TypeFor[T]()
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	if t.Kind() != reflect.Struct {
		return ""
	}

	seen := make(map[string]struct{})
	names := make([]string, 0, t.NumField())
	collectJSONFieldNames(t, seen, &names)
	return strings.Join(names, ", ")
}

func collectJSONFieldNames(t reflect.Type, seen map[string]struct{}, out *[]string) {
	for i := range t.NumField() {
		f := t.Field(i)
		tag := f.Tag.Get("json")
		if tag == "-" {
			continue
		}

		name, _, _ := strings.Cut(tag, ",")
		if f.Anonymous && name == "" {
			ft := f.Type
			for ft.Kind() == reflect.Pointer {
				ft = ft.Elem()
			}
			if ft.Kind() == reflect.Struct {
				collectJSONFieldNames(ft, seen, out)
				continue
			}
		}

		if !f.IsExported() {
			continue
		}

		if name == "" {
			name = f.Name
		}
		if _, exists := seen[name]; !exists {
			seen[name] = struct{}{}
			*out = append(*out, name)
		}
	}
}
