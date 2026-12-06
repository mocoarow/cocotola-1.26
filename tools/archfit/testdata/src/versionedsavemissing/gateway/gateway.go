package gateway

import (
	"context"

	"versionedsavemissing/domain"
)

type ListRepository struct{}

func (r *ListRepository) Save(ctx context.Context, list *domain.List) error { return nil } // want `versionedsavemissing/gateway.ListRepository.Save: Save must store the aggregate`
