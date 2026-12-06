package usecase

import (
	"context"

	"occretrygenericotheragg/domain"
)

type Repo[T any] interface {
	FindByID(ctx context.Context) (*T, error)
	Save(ctx context.Context, entity *T) error
}

type CreateCommand struct {
	users  Repo[domain.User]
	orders Repo[domain.Order]
}

func (c *CreateCommand) Create(ctx context.Context, name string) error {
	if _, err := c.users.FindByID(ctx); err != nil {
		return err
	}

	order, err := domain.NewOrder(name)
	if err != nil {
		return err
	}

	return c.orders.Save(ctx, order)
}
