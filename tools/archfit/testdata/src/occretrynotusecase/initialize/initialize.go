package initialize

import (
	"context"

	"occretrynotusecase/domain"
)

type Repository interface {
	Find(ctx context.Context) (*domain.List, error)
	Save(ctx context.Context, list *domain.List) error
}

type Initializer struct{ repo Repository }

func (i *Initializer) Run(ctx context.Context) error {
	list, err := i.repo.Find(ctx)
	if err != nil {
		return err
	}

	return i.repo.Save(ctx, list)
}
