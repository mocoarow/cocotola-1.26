package usecase

import (
	"context"

	"occretrygeneric/domain"
)

type Repository[T any] interface {
	Find(ctx context.Context) (*T, error)
	Save(ctx context.Context, entity *T) error
}

func touch[T any](ctx context.Context, repo Repository[T]) error {
	entity, err := repo.Find(ctx)
	if err != nil {
		return err
	}

	return repo.Save(ctx, entity)
}

type Handler struct{ repo Repository[domain.List] }

func (h *Handler) Handle(ctx context.Context) error { // want `occretrygeneric/usecase.Handler.Handle: find and save`
	return touch(ctx, h.repo)
}
