package gateway

import (
	"context"

	"versionedsavedisabled/domain"
)

type ListRepository struct{}

func (r *ListRepository) Save(ctx context.Context, list *domain.List) error { return nil }
