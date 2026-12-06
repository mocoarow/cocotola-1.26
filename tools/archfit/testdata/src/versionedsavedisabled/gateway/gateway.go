package gateway

import (
	"context"

	_ "github.com/mocoarow/cocotola-1.26/cocotola-lib/domain/versioned"

	"versionedsavedisabled/domain"
)

type ListRepository struct{}

func (r *ListRepository) Save(ctx context.Context, list *domain.List) error { return nil }
