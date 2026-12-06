package gateway

import (
	"context"

	_ "github.com/mocoarow/cocotola-1.26/cocotola-lib/domain/versioned"

	"versionedsavenonagg/domain"
)

type TokenRepository struct{}

func (r *TokenRepository) Save(ctx context.Context, token *domain.Token) error { return nil } // want `versionedsavenonagg/gateway.TokenRepository.Save: Save must take an aggregate`
