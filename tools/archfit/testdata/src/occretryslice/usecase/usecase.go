package usecase

import (
	"context"

	"occretryslice/domain"
)

type Repository interface {
	FindAll(ctx context.Context) ([]domain.List, error)
	FindAllPtr(ctx context.Context) ([]*domain.List, error)
	Save(ctx context.Context, list *domain.List) error
}

type Command struct{ repo Repository }

func (c *Command) ByValue(ctx context.Context) error { // want `occretryslice/usecase.Command.ByValue: find and save`
	lists, err := c.repo.FindAll(ctx)
	if err != nil {
		return err
	}

	return c.repo.Save(ctx, &lists[0])
}

func (c *Command) ByPointer(ctx context.Context) error { // want `occretryslice/usecase.Command.ByPointer: find and save`
	lists, err := c.repo.FindAllPtr(ctx)
	if err != nil {
		return err
	}

	return c.repo.Save(ctx, lists[0])
}
