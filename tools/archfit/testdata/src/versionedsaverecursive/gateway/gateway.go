package gateway

import (
	"context"

	_ "github.com/mocoarow/cocotola-1.26/cocotola-lib/domain/versioned"

	"versionedsaverecursive/domain"
)

type ListRepository struct{}

func (r *ListRepository) Save(ctx context.Context, list *domain.List) error { return ping(ctx, list) } // want `versionedsaverecursive/gateway.ListRepository.Save: Save must store the aggregate`

func ping(ctx context.Context, list *domain.List) error { return pong(ctx, list) }

func pong(ctx context.Context, list *domain.List) error { return ping(ctx, list) }
