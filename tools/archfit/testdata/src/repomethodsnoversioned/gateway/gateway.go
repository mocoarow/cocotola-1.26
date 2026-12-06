package gateway

import "context"

type ListRepository struct{}

func (r *ListRepository) Save(ctx context.Context, id string) error { return nil }

func (r *ListRepository) FindByID(ctx context.Context, id string) (string, error) {
	return id, nil
}
