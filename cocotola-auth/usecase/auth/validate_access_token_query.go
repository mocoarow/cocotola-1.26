package auth

import (
	"context"
	"fmt"
	"runtime/debug"

	"golang.org/x/sync/errgroup"

	"github.com/mocoarow/cocotola-1.26/cocotola-auth/domain"
	domaintoken "github.com/mocoarow/cocotola-1.26/cocotola-auth/domain/token"
	authservice "github.com/mocoarow/cocotola-1.26/cocotola-auth/service/auth"
)

type validateAccessTokenRepo interface {
	FindByID(ctx context.Context, id string) (*domaintoken.AccessToken, error)
}

// ValidateAccessTokenQuery validates a JWT access token against the whitelist.
type ValidateAccessTokenQuery struct {
	repo          validateAccessTokenRepo
	whitelistRepo whitelistFinder
	jwt           jwtParser
	config        UsecaseConfig
}

// NewValidateAccessTokenQuery returns a new ValidateAccessTokenQuery.
func NewValidateAccessTokenQuery(
	repo validateAccessTokenRepo,
	whitelistRepo whitelistFinder,
	jwt jwtParser,
	config UsecaseConfig,
) *ValidateAccessTokenQuery {
	return &ValidateAccessTokenQuery{
		repo:          repo,
		whitelistRepo: whitelistRepo,
		jwt:           jwt,
		config:        config,
	}
}

// ValidateAccessToken validates a JWT access token against the whitelist.
func (q *ValidateAccessTokenQuery) ValidateAccessToken(ctx context.Context, input *authservice.ValidateAccessTokenInput) (*authservice.ValidateAccessTokenOutput, error) {
	userInfo, jti, err := q.jwt.ParseAccessToken(input.JWTString)
	if err != nil {
		return nil, fmt.Errorf("parse access token: %w", err)
	}

	now := q.config.Now()

	token, err := q.loadWhitelistedToken(ctx, userInfo.UserID, jti)
	if err != nil {
		return nil, err
	}

	if token.IsRevoked() {
		return nil, domain.ErrTokenRevoked
	}
	if token.IsExpired(now) {
		return nil, domain.ErrSessionExpired
	}

	output, err := authservice.NewValidateAccessTokenOutput(userInfo.UserID, userInfo.LoginID, userInfo.OrganizationName)
	if err != nil {
		return nil, fmt.Errorf("create validate access token output: %w", err)
	}
	return output, nil
}

// loadWhitelistedToken reads the whitelist and the token concurrently to save a round trip.
// Both results are kept apart so the outcome does not depend on which read finishes first.
func (q *ValidateAccessTokenQuery) loadWhitelistedToken(ctx context.Context, userID domain.AppUserID, jti string) (*domaintoken.AccessToken, error) {
	var (
		whitelist    *domaintoken.Whitelist
		whitelistErr error
		token        *domaintoken.AccessToken
		tokenErr     error
	)

	var g errgroup.Group
	g.Go(func() (err error) {
		defer recoverAsError(&err)
		whitelist, whitelistErr = q.whitelistRepo.FindByUserID(ctx, userID)
		return nil
	})
	g.Go(func() (err error) {
		defer recoverAsError(&err)
		token, tokenErr = q.repo.FindByID(ctx, jti)
		return nil
	})
	if err := g.Wait(); err != nil {
		return nil, fmt.Errorf("load access token: %w", err)
	}

	if whitelistErr != nil {
		return nil, fmt.Errorf("find access token whitelist: %w", whitelistErr)
	}
	if !whitelist.ContainsToken(jti) {
		return nil, domain.ErrTokenNotFound
	}
	if tokenErr != nil {
		return nil, fmt.Errorf("find access token: %w", tokenErr)
	}

	return token, nil
}

// recoverAsError must be deferred directly: gin's recovery does not cover other goroutines.
func recoverAsError(err *error) {
	switch r := recover().(type) {
	case nil:
	case error:
		*err = fmt.Errorf("recovered panic: %w\n%s", r, debug.Stack())
	default:
		*err = fmt.Errorf("recovered panic: %v\n%s", r, debug.Stack())
	}
}
