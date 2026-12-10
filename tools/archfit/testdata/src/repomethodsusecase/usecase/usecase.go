package usecase

import "context"

type ListRepository struct{}

func (r *ListRepository) AddEntry(ctx context.Context, id string) error {
	return nil
}
