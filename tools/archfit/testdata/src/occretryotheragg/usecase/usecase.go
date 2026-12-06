package usecase

import (
	"context"

	"occretryotheragg/domain"
)

type Repository interface {
	Find(ctx context.Context) (*domain.List, error)
	Save(ctx context.Context, other *domain.Other) error
}

type CreateCommand struct{ repo Repository }

func (c *CreateCommand) Create(ctx context.Context, name string) error {
	if _, err := c.repo.Find(ctx); err != nil {
		return err
	}

	other, err := domain.NewOther(name)
	if err != nil {
		return err
	}

	return c.repo.Save(ctx, other)
}
