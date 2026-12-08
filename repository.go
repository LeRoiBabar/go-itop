package itop

import "context"

// Repository provides a typed entity-scoped adapter over *Client for a specific
// iTop class T. Non-generic CRUD methods can satisfy Hexagonal domain port
// interfaces, while Go 1.27 generic methods handle patches and relations.
type Repository[T Entity] struct {
	client *Client
}

// NewRepository creates a typed Repository for iTop entity T backed by client.
func NewRepository[T Entity](client *Client) *Repository[T] {
	return &Repository[T]{client: client}
}

// NewPatch creates a strongly-typed Patch builder bound to entity T.
func (r *Repository[T]) NewPatch() *Patch[T] {
	return NewPatch[T]()
}

// Get retrieves all objects of type T matching key.
func (r *Repository[T]) Get(ctx context.Context, key Key, opts ...GetOption) ([]Object[T], error) {
	return r.client.Get[T](ctx, key, opts...)
}

// GetAll retrieves all objects of type T without a filter ("SELECT <Class>").
func (r *Repository[T]) GetAll(ctx context.Context, opts ...GetOption) ([]Object[T], error) {
	return r.client.GetAll[T](ctx, opts...)
}

// GetOne retrieves the single object of type T matching key.
func (r *Repository[T]) GetOne(ctx context.Context, key Key, opts ...GetOption) (*Object[T], error) {
	return r.client.GetOne[T](ctx, key, opts...)
}

// Create inserts a new object of type T in iTop.
func (r *Repository[T]) Create(ctx context.Context, entity T, opts ...WriteOption) (*Object[T], error) {
	return r.client.Create(ctx, entity, opts...)
}

// Update modifies fields on objects of type T matching key using a typed patch P or *Fields.
func (r *Repository[T]) Update[P any](ctx context.Context, key Key, patch P, opts ...WriteOption) ([]Object[T], error) {
	return r.client.Update[T](ctx, key, patch, opts...)
}

// Delete removes objects of type T matching key and returns the deletion report.
func (r *Repository[T]) Delete(ctx context.Context, key Key, opts ...DeleteOption) ([]DeletedObject, error) {
	return r.client.Delete[T](ctx, key, opts...)
}

// ApplyStimulus triggers a lifecycle stimulus on an object of type T with optional patch fields P.
func (r *Repository[T]) ApplyStimulus[P any](ctx context.Context, key Key, stimulus string, patch P, opts ...WriteOption) (*Object[T], error) {
	return r.client.ApplyStimulus[T](ctx, key, stimulus, patch, opts...)
}

// GetRelated traverses relation from objects of type T and decodes matching objects into Target.
func (r *Repository[T]) GetRelated[Target Entity](ctx context.Context, key Key, relation string, opts ...GetRelatedOption) (*RelatedResult[Target], error) {
	return r.client.GetRelated[T, Target](ctx, key, relation, opts...)
}
