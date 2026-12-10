package usecase

import (
	"context"

	"github.com/mocoarow/cocotola-1.26/cocotola-lib/usecase/occ"

	"occretrysaveafterretry/domain"
)

type Repository interface {
	Find(ctx context.Context) (*domain.List, error)
	Save(ctx context.Context, list *domain.List) error
}

type UpdateCommand struct{ repo Repository }

func (c *UpdateCommand) Update(ctx context.Context) error { // want `occretrysaveafterretry/usecase.UpdateCommand.Update: find and save`
	var list *domain.List

	err := occ.Retry(func() error {
		found, err := c.repo.Find(ctx)
		list = found

		return err
	})
	if err != nil {
		return err
	}

	return c.repo.Save(ctx, list)
}
