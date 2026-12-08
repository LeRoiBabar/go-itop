package itop

import (
	"encoding/json"
	"sort"
)

// Object represents a single object entry inside iTop's "objects" response map.
type Object[T any] struct {
	CompositeKey string `json:"-"`
	Code         int    `json:"code"`
	Message      string `json:"message"`
	Class        string `json:"class"`
	Key          ID     `json:"key"`
	Fields       T      `json:"fields"`
}

// DeletedObject represents a single affected object entry in a core/delete report.
// Note that Code uses iTop's RestDelete status codes (e.g., 0=OK, 1=ISSUE, 2=AUTO_DELETE).
type DeletedObject struct {
	CompositeKey string          `json:"-"`
	Code         int             `json:"code"`
	Message      string          `json:"message"`
	Class        string          `json:"class"`
	Key          ID              `json:"key"`
	Fields       json.RawMessage `json:"fields"`
}

// RelationLink identifies a target object key in a core/get_related graph edge.
type RelationLink struct {
	Key string `json:"key"`
}

// RelatedResult holds the objects and relation adjacency map returned by core/get_related.
type RelatedResult[T any] struct {
	Objects   []Object[T]
	Relations map[string][]RelationLink
}

// OperationInfo describes an operation returned by list_operations.
type OperationInfo struct {
	Verb        string `json:"verb"`
	Description string `json:"description"`
	Extension   string `json:"extension"`
}

type baseEnvelope struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type objectsEnvelope[T any] struct {
	Code    int                  `json:"code"`
	Message string               `json:"message"`
	Objects map[string]Object[T] `json:"objects"`
}

type deleteEnvelope struct {
	Code    int                      `json:"code"`
	Message string                   `json:"message"`
	Objects map[string]DeletedObject `json:"objects"`
}

type relatedEnvelope[T any] struct {
	Code      int                       `json:"code"`
	Message   string                    `json:"message"`
	Objects   map[string]Object[T]      `json:"objects"`
	Relations map[string][]RelationLink `json:"relations"`
}

type checkCredentialsResponse struct {
	Code       int    `json:"code"`
	Message    string `json:"message"`
	Authorized bool   `json:"authorized"`
}

type listOperationsResponse struct {
	Code       int             `json:"code"`
	Message    string          `json:"message"`
	Version    string          `json:"version"`
	Operations []OperationInfo `json:"operations"`
}

func sortCompositeKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
