package gateway

import (
	"context"

	"github.com/mocoarow/cocotola-1.26/cocotola-lib/domain/versioned"
	"github.com/mocoarow/cocotola-1.26/cocotola-lib/gateway/gormsave"

	"versionedsavehelper/domain"
)

type record struct{}

func (record) GetVersion() int { return 0 }

type ListRepository struct{}

func (r *ListRepository) Save(ctx context.Context, list *domain.List) error {
	return saveOuter[record](ctx, list, record{})
}

func saveOuter[R versioned.Record](ctx context.Context, list *domain.List, rec R) error {
	return func() error { return saveInner[R, *domain.List](ctx, list, rec) }()
}

func saveInner[R versioned.Record, E versioned.Entity](ctx context.Context, list E, rec R) error {
	return gormsave.SaveVersioned(ctx, gormsave.SaveArgs[R]{Entity: list, Record: rec})
}
