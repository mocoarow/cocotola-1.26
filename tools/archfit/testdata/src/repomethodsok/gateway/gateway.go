package gateway

import "context"

type ListRepository struct{}

func (r *ListRepository) Save(ctx context.Context, id string) error { return nil }

func (r *ListRepository) FindByID(ctx context.Context, id string) (string, error) {
	return r.load(id), nil
}

func (r *ListRepository) FindByOwnerID(ctx context.Context, id string) ([]string, error) {
	return nil, nil
}

func (r *ListRepository) Delete(ctx context.Context, id string) error { return nil }

func (r *ListRepository) load(id string) string { return id }
