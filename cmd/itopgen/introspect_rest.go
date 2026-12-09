package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/LeRoiBabar/go-itop"
)

const defaultSampleLimit = 5

// RESTIntrospectConfig configures REST-based schema sampling via core/get.
type RESTIntrospectConfig struct {
	// SampleLimit is the maximum number of records fetched per class (defaults to 5).
	SampleLimit int
	// DiscoverSubclasses groups sampled records by their concrete Object.Class
	// (useful when querying abstract parent classes such as FunctionalCI).
	DiscoverSubclasses bool
}

// RESTIntrospector implements SchemaIntrospector by sampling objects via iTop's core/get endpoint.
type RESTIntrospector struct {
	client *itop.Client
	cfg    RESTIntrospectConfig
}

// NewRESTIntrospector constructs a RESTIntrospector backed by client.
func NewRESTIntrospector(client *itop.Client, cfg RESTIntrospectConfig) *RESTIntrospector {
	if cfg.SampleLimit <= 0 {
		cfg.SampleLimit = defaultSampleLimit
	}
	return &RESTIntrospector{
		client: client,
		cfg:    cfg,
	}
}

type rawGetRequest struct {
	Operation    string `json:"operation"`
	Class        string `json:"class"`
	Key          string `json:"key"`
	OutputFields string `json:"output_fields"`
	Limit        int    `json:"limit,omitempty"`
	Page         int    `json:"page,omitempty"`
}

type rawObjectsEnvelope struct {
	Code    int                                                 `json:"code"`
	Message string                                              `json:"message"`
	Objects map[string]itop.Object[map[string]json.RawMessage] `json:"objects"`
}

// InspectClasses queries each requested iTop class using core/get (output_fields="*+")
// and infers Go attribute definitions from the sampled objects.
func (r *RESTIntrospector) InspectClasses(ctx context.Context, classes []string) ([]ClassSchema, error) {
	if r.client == nil {
		return nil, errors.New("itopgen: REST client must not be nil")
	}
	if len(classes) == 0 {
		return nil, errors.New("itopgen: at least one iTop class name is required")
	}

	var result []ClassSchema
	seenClasses := make(map[string]struct{})

	for _, rawClass := range classes {
		cls := strings.TrimSpace(rawClass)
		if cls == "" {
			continue
		}

		outputFields := "*"
		if r.cfg.DiscoverSubclasses {
			outputFields = "*+"
		}

		req := rawGetRequest{
			Operation:    "core/get",
			Class:        cls,
			Key:          "SELECT " + cls,
			OutputFields: outputFields,
			Limit:        r.cfg.SampleLimit,
			Page:         1,
		}
		resp, err := r.client.CallRaw[rawObjectsEnvelope](ctx, "core/get", req)
		if err != nil {
			return nil, fmt.Errorf("inspect class %q: %w", cls, err)
		}
		if len(resp.Objects) == 0 {
			return nil, fmt.Errorf("itopgen: class %q returned 0 objects; at least 1 record is required for REST sampling", cls)
		}

		grouped, order, err := r.groupSampledObjects(cls, resp.Objects)
		if err != nil {
			return nil, err
		}

		for _, targetClass := range order {
			if _, exists := seenClasses[targetClass]; exists {
				continue
			}
			seenClasses[targetClass] = struct{}{}
			result = append(result, buildClassSchema(targetClass, grouped[targetClass]))
		}
	}

	if len(result) == 0 {
		return nil, errors.New("itopgen: no valid class names provided")
	}
	return result, nil
}

func (r *RESTIntrospector) groupSampledObjects(
	requestedClass string,
	objects map[string]itop.Object[map[string]json.RawMessage],
) (map[string][]map[string]json.RawMessage, []string, error) {
	keys := make([]string, 0, len(objects))
	for k := range objects {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	grouped := make(map[string][]map[string]json.RawMessage)
	var order []string

	for _, k := range keys {
		obj := objects[k]
		if obj.Code != itop.CodeOK {
			return nil, nil, &itop.ObjectError{
				Class:   obj.Class,
				Key:     obj.Key,
				Code:    obj.Code,
				Message: obj.Message,
			}
		}

		targetClass := requestedClass
		if r.cfg.DiscoverSubclasses && strings.TrimSpace(obj.Class) != "" {
			targetClass = strings.TrimSpace(obj.Class)
		}
		if _, exists := grouped[targetClass]; !exists {
			order = append(order, targetClass)
		}
		grouped[targetClass] = append(grouped[targetClass], obj.Fields)
	}

	sort.Strings(order)
	return grouped, order, nil
}

type inferredKindState struct {
	known bool
	kind  FieldKind
}

func buildClassSchema(className string, samples []map[string]json.RawMessage) ClassSchema {
	fieldStates := make(map[string]inferredKindState)
	for _, fields := range samples {
		for jsonName, rawVal := range fields {
			state := fieldStates[jsonName]
			fieldStates[jsonName] = mergeFieldSample(state, jsonName, rawVal)
		}
	}

	jsonNames := make([]string, 0, len(fieldStates))
	for name := range fieldStates {
		jsonNames = append(jsonNames, name)
	}
	sort.Strings(jsonNames)

	usedGoNames := make(map[string]int, len(jsonNames))
	attrs := make([]AttributeSchema, 0, len(jsonNames))
	for _, jsonName := range jsonNames {
		state := fieldStates[jsonName]
		kind := KindString
		if state.known {
			kind = state.kind
		}

		goName := toGoIdentifier(jsonName)
		if goName == "" {
			goName = "Attr"
		}
		if count := usedGoNames[goName]; count > 0 {
			usedGoNames[goName] = count + 1
			goName = fmt.Sprintf("%s%d", goName, count+1)
		} else {
			usedGoNames[goName] = 1
		}

		attrs = append(attrs, AttributeSchema{
			JSONName: jsonName,
			GoName:   goName,
			Kind:     kind,
		})
	}

	return ClassSchema{
		ClassName:  className,
		GoName:     toGoStructName(className),
		Attributes: attrs,
	}
}

func mergeFieldSample(prev inferredKindState, fieldName string, raw json.RawMessage) inferredKindState {
	kind, known := inferJSONKind(fieldName, raw)
	if !known {
		return prev
	}
	if !prev.known {
		return inferredKindState{known: true, kind: kind}
	}
	if prev.kind == kind {
		return prev
	}
	if prev.kind == KindRaw || kind == KindRaw {
		return inferredKindState{known: true, kind: KindRaw}
	}
	if (prev.kind == KindInt && kind == KindFloat) || (prev.kind == KindFloat && kind == KindInt) {
		return inferredKindState{known: true, kind: KindFloat}
	}
	return inferredKindState{known: true, kind: KindString}
}

func inferJSONKind(fieldName string, raw json.RawMessage) (FieldKind, bool) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return KindString, false
	}

	switch trimmed[0] {
	case '{', '[':
		return KindRaw, true
	case 't', 'f':
		return KindBool, true
	case '"':
		var s string
		if err := json.Unmarshal(trimmed, &s); err != nil {
			return KindString, true
		}
		if strings.HasSuffix(fieldName, "_id") {
			trimmedStr := strings.TrimSpace(s)
			if trimmedStr == "" {
				return KindInt, true
			}
			if _, err := strconv.ParseInt(trimmedStr, 10, 64); err == nil {
				return KindInt, true
			}
		}
		return KindString, true
	default:
		if bytes.ContainsAny(trimmed, ".eE") {
			return KindFloat, true
		}
		if _, err := strconv.ParseInt(string(trimmed), 10, 64); err == nil {
			return KindInt, true
		}
		return KindFloat, true
	}
}
