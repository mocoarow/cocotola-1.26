package gateway

import (
	"context"

	"versionedsavenonagg/domain"
)

type TokenRepository struct{}

func (r *TokenRepository) Save(ctx context.Context, token *domain.Token) error { return nil } // want `versionedsavenonagg/gateway.TokenRepository.Save: Save must take an aggregate`
