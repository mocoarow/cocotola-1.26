package usecase

import (
	"context"

	"github.com/mocoarow/cocotola-1.26/cocotola-lib/usecase/occ"

	"occretryhelperinretry/domain"
)

type Repository interface {
	Find(ctx context.Context) (*domain.List, error)
	Save(ctx context.Context, list *domain.List) error
}

type UpdateCommand struct{ repo Repository }

func (c *UpdateCommand) Update(ctx context.Context) error {
	return occ.Retry(func() error {
		return c.findMutateSave(ctx)
	})
}

func (c *UpdateCommand) findMutateSave(ctx context.Context) error {
	list, err := c.repo.Find(ctx)
	if err != nil {
		return err
	}

	return c.repo.Save(ctx, list)
}
