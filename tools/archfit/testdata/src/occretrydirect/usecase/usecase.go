package usecase

import (
	"context"

	"occretrydirect/domain"
)

type Repository interface {
	Find(ctx context.Context) (*domain.List, error)
	Save(ctx context.Context, list *domain.List) error
}

type UpdateCommand struct{ repo Repository }

func (c *UpdateCommand) Update(ctx context.Context) error { // want `occretrydirect/usecase.UpdateCommand.Update: find and save`
	list, err := c.repo.Find(ctx)
	if err != nil {
		return err
	}

	return c.repo.Save(ctx, list)
}
