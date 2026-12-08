package itop

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
)

func classNameOf[T Entity]() (string, error) {
	var zero T
	cls := zero.ClassName()
	if cls == "" {
		return "", errors.New("itop: entity ClassName() must not be empty")
	}
	return cls, nil
}

func buildWriteConfig(opts []WriteOption) writeConfig {
	var cfg writeConfig
	for _, opt := range opts {
		if opt != nil {
			opt.applyWrite(&cfg)
		}
	}
	return cfg
}

func decodeObjects[T any](operation string, rawResp []byte) ([]Object[T], error) {
	var env objectsEnvelope[T]
	if err := json.Unmarshal(rawResp, &env); err != nil {
		return nil, fmt.Errorf("itop: decode %s objects: %w", operation, err)
	}
	return normalizeObjectsMap(env.Objects)
}

func normalizeObjectsMap[T any](m map[string]Object[T]) ([]Object[T], error) {
	if len(m) == 0 {
		return []Object[T]{}, nil
	}

	keys := sortCompositeKeys(m)
	out := make([]Object[T], 0, len(keys))
	for _, k := range keys {
		obj := m[k]
		if obj.Code != CodeOK {
			return nil, &ObjectError{
				Class:   obj.Class,
				Key:     obj.Key,
				Code:    obj.Code,
				Message: obj.Message,
			}
		}
		obj.CompositeKey = k
		out = append(out, obj)
	}
	return out, nil
}

func singleObject[T any](objs []Object[T]) (*Object[T], error) {
	switch len(objs) {
	case 0:
		return nil, ErrNotFound
	case 1:
		return &objs[0], nil
	default:
		return nil, fmt.Errorf("%w: got %d", ErrMultipleObjects, len(objs))
	}
}

func marshalOptionalFields[P any](patch P) (json.RawMessage, error) {
	b, err := json.Marshal(patch)
	if err != nil {
		return nil, fmt.Errorf("itop: marshal fields: %w", err)
	}
	trimmed := bytes.TrimSpace(b)
	if bytes.Equal(trimmed, []byte("null")) || bytes.Equal(trimmed, []byte("{}")) {
		return nil, nil
	}
	return json.RawMessage(trimmed), nil
}

func resolveOutputFields[T Entity](explicit string, useStruct bool) string {
	if useStruct {
		return structOutputFields[T]()
	}
	return explicit
}

func validateNonGetKey(key Key) error {
	if key.IsZero() {
		return errors.New("itop: key must not be empty")
	}
	if key.isAll {
		return errors.New("itop: All() key is only supported on Get; use ByOQL for bulk writes or deletes")
	}
	return nil
}

// Get executes core/get to retrieve iTop objects of type T matching key.
// Use All() or GetAll to retrieve all objects of type T without filtering.
func (c *Client) Get[T Entity](ctx context.Context, key Key, opts ...GetOption) ([]Object[T], error) {
	cls, err := classNameOf[T]()
	if err != nil {
		return nil, err
	}
	if key.IsZero() {
		return nil, errors.New("itop: key must not be empty")
	}
	if key.isAll {
		key = ByOQL("SELECT " + cls)
	}

	var cfg getConfig
	for _, opt := range opts {
		if opt != nil {
			opt.applyGet(&cfg)
		}
		if cfg.err != nil {
			return nil, cfg.err
		}
	}

	req := struct {
		Operation    string `json:"operation"`
		Class        string `json:"class"`
		Key          Key    `json:"key"`
		OutputFields string `json:"output_fields,omitempty"`
		Limit        int    `json:"limit,omitempty"`
		Page         int    `json:"page,omitempty"`
	}{
		Operation:    "core/get",
		Class:        cls,
		Key:          key,
		OutputFields: resolveOutputFields[T](cfg.outputFields, cfg.useStructFields),
		Limit:        cfg.limit,
		Page:         cfg.page,
	}

	rawResp, err := c.execute(ctx, "core/get", req)
	if err != nil {
		return nil, err
	}
	return decodeObjects[T]("core/get", rawResp)
}

// GetAll executes core/get without a filter ("SELECT <Class>") to retrieve all
// objects of type T (subject to optional pagination via WithPagination).
func (c *Client) GetAll[T Entity](ctx context.Context, opts ...GetOption) ([]Object[T], error) {
	return c.Get[T](ctx, All(), opts...)
}

// GetOne executes core/get and returns the single matching object of type T.
// It returns ErrNotFound if no objects match, or ErrMultipleObjects if more than one matches.
func (c *Client) GetOne[T Entity](ctx context.Context, key Key, opts ...GetOption) (*Object[T], error) {
	objs, err := c.Get[T](ctx, key, opts...)
	if err != nil {
		return nil, err
	}
	return singleObject(objs)
}

// Create executes core/create to insert a new iTop object of type T.
func (c *Client) Create[T Entity](ctx context.Context, entity T, opts ...WriteOption) (*Object[T], error) {
	cls, err := classNameOf[T]()
	if err != nil {
		return nil, err
	}

	cfg := buildWriteConfig(opts)
	req := struct {
		Operation    string `json:"operation"`
		Comment      string `json:"comment,omitempty"`
		Class        string `json:"class"`
		OutputFields string `json:"output_fields,omitempty"`
		Fields       T      `json:"fields"`
	}{
		Operation:    "core/create",
		Comment:      cfg.comment,
		Class:        cls,
		OutputFields: resolveOutputFields[T](cfg.outputFields, cfg.useStructFields),
		Fields:       entity,
	}

	rawResp, err := c.execute(ctx, "core/create", req)
	if err != nil {
		return nil, err
	}
	objs, err := decodeObjects[T]("core/create", rawResp)
	if err != nil {
		return nil, err
	}
	return singleObject(objs)
}

// Update executes core/update to modify fields on iTop objects of type T matching key.
// The patch parameter P may be a typed patch struct with pointer fields, *itop.Patch[T], or *itop.Fields.
func (c *Client) Update[T Entity, P any](ctx context.Context, key Key, patch P, opts ...WriteOption) ([]Object[T], error) {
	cls, err := classNameOf[T]()
	if err != nil {
		return nil, err
	}
	if err := validateNonGetKey(key); err != nil {
		return nil, err
	}

	rawFields, err := marshalOptionalFields(patch)
	if err != nil {
		return nil, err
	}
	if len(rawFields) == 0 {
		return nil, errors.New("itop: update fields must not be empty")
	}

	cfg := buildWriteConfig(opts)
	req := struct {
		Operation    string          `json:"operation"`
		Comment      string          `json:"comment,omitempty"`
		Class        string          `json:"class"`
		Key          Key             `json:"key"`
		OutputFields string          `json:"output_fields,omitempty"`
		Fields       json.RawMessage `json:"fields"`
	}{
		Operation:    "core/update",
		Comment:      cfg.comment,
		Class:        cls,
		Key:          key,
		OutputFields: resolveOutputFields[T](cfg.outputFields, cfg.useStructFields),
		Fields:       rawFields,
	}

	rawResp, err := c.execute(ctx, "core/update", req)
	if err != nil {
		return nil, err
	}
	return decodeObjects[T]("core/update", rawResp)
}

// Delete executes core/delete on iTop objects of type T matching key and returns
// the per-object deletion report (including cascade/simulation codes).
func (c *Client) Delete[T Entity](ctx context.Context, key Key, opts ...DeleteOption) ([]DeletedObject, error) {
	cls, err := classNameOf[T]()
	if err != nil {
		return nil, err
	}
	if err := validateNonGetKey(key); err != nil {
		return nil, err
	}

	var cfg deleteConfig
	for _, opt := range opts {
		if opt != nil {
			opt.applyDelete(&cfg)
		}
	}

	req := struct {
		Operation string `json:"operation"`
		Comment   string `json:"comment,omitempty"`
		Class     string `json:"class"`
		Key       Key    `json:"key"`
		Simulate  bool   `json:"simulate,omitempty"`
	}{
		Operation: "core/delete",
		Comment:   cfg.comment,
		Class:     cls,
		Key:       key,
		Simulate:  cfg.simulate,
	}

	rawResp, err := c.execute(ctx, "core/delete", req)
	if err != nil {
		return nil, err
	}

	var env deleteEnvelope
	if err := json.Unmarshal(rawResp, &env); err != nil {
		return nil, fmt.Errorf("itop: decode core/delete objects: %w", err)
	}
	if len(env.Objects) == 0 {
		return []DeletedObject{}, nil
	}

	keys := sortCompositeKeys(env.Objects)
	out := make([]DeletedObject, 0, len(keys))
	for _, k := range keys {
		entry := env.Objects[k]
		entry.CompositeKey = k
		out = append(out, entry)
	}
	return out, nil
}

// ApplyStimulus executes core/apply_stimulus to trigger a lifecycle transition on an iTop
// object of type T. Pass NoFields() if no fields need to be updated alongside the stimulus.
func (c *Client) ApplyStimulus[T Entity, P any](ctx context.Context, key Key, stimulus string, patch P, opts ...WriteOption) (*Object[T], error) {
	cls, err := classNameOf[T]()
	if err != nil {
		return nil, err
	}
	if err := validateNonGetKey(key); err != nil {
		return nil, err
	}
	if stimulus == "" {
		return nil, errors.New("itop: stimulus must not be empty")
	}

	rawFields, err := marshalOptionalFields(patch)
	if err != nil {
		return nil, err
	}

	cfg := buildWriteConfig(opts)
	req := struct {
		Operation    string          `json:"operation"`
		Comment      string          `json:"comment,omitempty"`
		Class        string          `json:"class"`
		Key          Key             `json:"key"`
		Stimulus     string          `json:"stimulus"`
		OutputFields string          `json:"output_fields,omitempty"`
		Fields       json.RawMessage `json:"fields,omitempty"`
	}{
		Operation:    "core/apply_stimulus",
		Comment:      cfg.comment,
		Class:        cls,
		Key:          key,
		Stimulus:     stimulus,
		OutputFields: resolveOutputFields[T](cfg.outputFields, cfg.useStructFields),
		Fields:       rawFields,
	}

	rawResp, err := c.execute(ctx, "core/apply_stimulus", req)
	if err != nil {
		return nil, err
	}
	objs, err := decodeObjects[T]("core/apply_stimulus", rawResp)
	if err != nil {
		return nil, err
	}
	return singleObject(objs)
}

// GetRelated executes core/get_related from source entity Source along the given relation
// (e.g., "impacts") and decodes matching objects into Target.
func (c *Client) GetRelated[Source Entity, Target Entity](ctx context.Context, key Key, relation string, opts ...GetRelatedOption) (*RelatedResult[Target], error) {
	cls, err := classNameOf[Source]()
	if err != nil {
		return nil, err
	}
	if err := validateNonGetKey(key); err != nil {
		return nil, err
	}
	if relation == "" {
		return nil, errors.New("itop: relation must not be empty")
	}

	var cfg relatedConfig
	for _, opt := range opts {
		if opt != nil {
			opt.applyRelated(&cfg)
		}
		if cfg.err != nil {
			return nil, cfg.err
		}
	}

	req := struct {
		Operation    string `json:"operation"`
		Class        string `json:"class"`
		Key          Key    `json:"key"`
		Relation     string `json:"relation"`
		Depth        int    `json:"depth,omitempty"`
		Direction    string `json:"direction,omitempty"`
		Redundancy   *bool  `json:"redundancy,omitempty"`
		OutputFields string `json:"output_fields,omitempty"`
	}{
		Operation:    "core/get_related",
		Class:        cls,
		Key:          key,
		Relation:     relation,
		Depth:        cfg.depth,
		Direction:    cfg.direction,
		Redundancy:   cfg.redundancy,
		OutputFields: resolveOutputFields[Target](cfg.outputFields, cfg.useStructFields),
	}

	rawResp, err := c.execute(ctx, "core/get_related", req)
	if err != nil {
		return nil, err
	}

	var env relatedEnvelope[Target]
	if err := json.Unmarshal(rawResp, &env); err != nil {
		return nil, fmt.Errorf("itop: decode core/get_related response: %w", err)
	}

	objs, err := normalizeObjectsMap(env.Objects)
	if err != nil {
		return nil, err
	}

	relations := env.Relations
	if relations == nil {
		relations = map[string][]RelationLink{}
	}

	return &RelatedResult[Target]{
		Objects:   objs,
		Relations: relations,
	}, nil
}
