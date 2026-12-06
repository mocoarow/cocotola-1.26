package usecase

import (
	"context"

	"occretryrecursive/domain"
)

type Repository interface {
	Find(ctx context.Context) (*domain.List, error)
}

type Command struct{ repo Repository }

func (c *Command) Run(ctx context.Context) error {
	return c.ping(ctx)
}

func (c *Command) ping(ctx context.Context) error {
	if _, err := c.repo.Find(ctx); err != nil {
		return err
	}

	return c.pong(ctx)
}

func (c *Command) pong(ctx context.Context) error {
	return c.ping(ctx)
}
