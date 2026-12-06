package gateway

import (
	"context"

	"github.com/mocoarow/cocotola-1.26/cocotola-lib/gateway/firestoresave"
	"github.com/mocoarow/cocotola-1.26/cocotola-lib/gateway/gormsave"

	"versionedsavedirect/domain"
)

type record struct{}

func (record) GetVersion() int { return 0 }

type GormRepository struct{}

func (r *GormRepository) Save(ctx context.Context, list *domain.List) error {
	return gormsave.SaveVersioned(ctx, gormsave.SaveArgs[record]{Entity: list, Record: record{}})
}

type FirestoreRepository struct{}

func (r *FirestoreRepository) Save(ctx context.Context, list *domain.List) error {
	return firestoresave.SaveVersioned(ctx, firestoresave.SaveArgs[record]{Entity: list, NewRecord: record{}})
}
