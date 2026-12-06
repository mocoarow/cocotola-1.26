package usecase

import (
	"context"

	"occretrymultipath/domain"
)

type Repository interface {
	Find(ctx context.Context) (*domain.List, error)
	Save(ctx context.Context, list *domain.List) error
}

type Command struct{ repo Repository }

func (c *Command) Run(ctx context.Context, flag bool) error { // want `occretrymultipath/usecase.Command.Run: find and save`
	list, err := c.repo.Find(ctx)
	if err != nil {
		return err
	}

	if flag {
		return c.left(ctx, list)
	}

	return c.right(ctx, list)
}

func (c *Command) left(ctx context.Context, list *domain.List) error {
	return c.store(ctx, list)
}

func (c *Command) right(ctx context.Context, list *domain.List) error {
	return c.store(ctx, list)
}

func (c *Command) store(ctx context.Context, list *domain.List) error {
	return c.repo.Save(ctx, list)
}
