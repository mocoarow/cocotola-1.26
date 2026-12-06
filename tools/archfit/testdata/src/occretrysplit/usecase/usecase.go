package usecase

import (
	"context"

	"occretrysplit/domain"
)

type Repository interface {
	FindByID(ctx context.Context) (*domain.List, error)
	Save(ctx context.Context, list *domain.List) error
}

type CreateCommand struct{ repo Repository }

func (c *CreateCommand) Create(ctx context.Context) error { // want `occretrysplit/usecase.CreateCommand.Create: find and save`
	list, err := c.load(ctx)
	if err != nil {
		return err
	}

	return c.store(ctx, list)
}

func (c *CreateCommand) load(ctx context.Context) (*domain.List, error) {
	return c.repo.FindByID(ctx)
}

func (c *CreateCommand) store(ctx context.Context, list *domain.List) error {
	return c.repo.Save(ctx, list)
}
