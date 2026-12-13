package auth

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/mocoarow/cocotola-1.26/cocotola-auth/domain"
	domaintoken "github.com/mocoarow/cocotola-1.26/cocotola-auth/domain/token"
	authservice "github.com/mocoarow/cocotola-1.26/cocotola-auth/service/auth"
	"github.com/mocoarow/cocotola-1.26/cocotola-lib/usecase/occ"
)

// RefreshAccessTokenCommand uses a raw refresh token to issue a new JWT access token.
type RefreshAccessTokenCommand struct {
	refreshRepo          RefreshTokenRepository
	accessRepo           accessTokenSaver
	refreshWhitelistRepo WhitelistRepository
	accessWhitelistRepo  WhitelistRepository
	jwt                  jwtCreator
	cache                accessTokenCacheSetter
	organizationFinder   OrganizationFinder
	privateSpaceEnsurer  privateSpaceEnsurer
	config               UsecaseConfig
}

// NewRefreshAccessTokenCommand returns a new RefreshAccessTokenCommand.
func NewRefreshAccessTokenCommand(
	refreshRepo RefreshTokenRepository,
	accessRepo accessTokenSaver,
	refreshWhitelistRepo WhitelistRepository,
	accessWhitelistRepo WhitelistRepository,
	jwt jwtCreator,
	cache accessTokenCacheSetter,
	organizationFinder OrganizationFinder,
	privateSpaceEnsurer privateSpaceEnsurer,
	config UsecaseConfig,
) *RefreshAccessTokenCommand {
	return &RefreshAccessTokenCommand{
		refreshRepo:          refreshRepo,
		accessRepo:           accessRepo,
		refreshWhitelistRepo: refreshWhitelistRepo,
		accessWhitelistRepo:  accessWhitelistRepo,
		jwt:                  jwt,
		cache:                cache,
		organizationFinder:   organizationFinder,
		privateSpaceEnsurer:  privateSpaceEnsurer,
		config:               config,
	}
}

// RefreshAccessToken extends the refresh token's expiry (sliding window) and issues a new JWT access token.
func (c *RefreshAccessTokenCommand) RefreshAccessToken(ctx context.Context, input *authservice.RefreshAccessTokenInput) (*authservice.RefreshAccessTokenOutput, error) {
	hash := string(domaintoken.HashToken(input.RawRefreshToken))
	now := c.config.Now()

	// TX1: Extend refresh token
	refreshToken, err := c.extendRefreshToken(ctx, hash, now)
	if err != nil {
		return nil, err
	}

	// TX2: Touch refresh token whitelist entry
	if err := c.touchRefreshToken(ctx, refreshToken, now); err != nil {
		return nil, err
	}

	if err := c.ensurePrivateSpace(ctx, refreshToken); err != nil {
		return nil, err
	}

	accessExpiresAt := now.Add(time.Duration(c.config.AccessTokenTTLMin) * time.Minute)
	accessID := uuid.New().String()

	jwtString, err := c.jwt.CreateAccessToken(string(refreshToken.LoginID()), refreshToken.UserID(), refreshToken.OrganizationName(), accessID)
	if err != nil {
		return nil, fmt.Errorf("create jwt: %w", err)
	}

	accessToken, err := domaintoken.NewAccessToken(accessID, refreshToken.ID(), refreshToken.UserID(), refreshToken.LoginID(), refreshToken.OrganizationName(), now, accessExpiresAt)
	if err != nil {
		return nil, fmt.Errorf("new access token: %w", err)
	}

	// TX3: Save access token
	if err := c.accessRepo.Save(ctx, accessToken); err != nil {
		return nil, fmt.Errorf("save access token: %w", err)
	}

	c.cache.SetAccessToken(accessID, accessToken)

	// TX4: Update access token whitelist
	entry := domaintoken.WhitelistEntry{ID: accessID, TouchedAt: now}
	if err := updateWhitelist(ctx, c.accessWhitelistRepo, refreshToken.UserID(), func(w *domaintoken.Whitelist) error {
		return w.Add(entry, c.config.TokenWhitelistSize)
	}); err != nil {
		return nil, fmt.Errorf("add access token to whitelist: %w", err)
	}

	output, err := authservice.NewRefreshAccessTokenOutput(jwtString)
	if err != nil {
		return nil, fmt.Errorf("create refresh access token output: %w", err)
	}
	return output, nil
}

func (c *RefreshAccessTokenCommand) ensurePrivateSpace(ctx context.Context, refreshToken *domaintoken.RefreshToken) error {
	org, err := c.organizationFinder.FindByName(ctx, refreshToken.OrganizationName())
	if err != nil {
		return fmt.Errorf("find organization of user %s: %w", refreshToken.UserID().String(), err)
	}
	if err := c.privateSpaceEnsurer.EnsurePrivateSpace(ctx, org.ID(), refreshToken.UserID(), string(refreshToken.LoginID())); err != nil {
		return fmt.Errorf("ensure private space for user %s: %w", refreshToken.UserID().String(), err)
	}
	return nil
}

func (c *RefreshAccessTokenCommand) extendRefreshToken(ctx context.Context, hash string, now time.Time) (*domaintoken.RefreshToken, error) {
	slidingTTL := time.Duration(c.config.RefreshTokenTTLMin) * time.Minute
	maxTTL := time.Duration(c.config.RefreshTokenMaxTTLMin) * time.Minute

	var refreshToken *domaintoken.RefreshToken
	if err := occ.Retry(func() error {
		found, err := c.findWhitelistedRefreshToken(ctx, hash)
		if err != nil {
			return err
		}
		if err := checkRefreshTokenUsable(found, now, maxTTL); err != nil {
			return err
		}
		found.ExtendExpiry(now, slidingTTL, maxTTL)
		if err := c.refreshRepo.Save(ctx, found); err != nil {
			return fmt.Errorf("save refresh token: %w", err)
		}
		refreshToken = found
		return nil
	}); err != nil {
		return nil, fmt.Errorf("extend refresh token: %w", err)
	}
	return refreshToken, nil
}

func (c *RefreshAccessTokenCommand) touchRefreshToken(ctx context.Context, refreshToken *domaintoken.RefreshToken, now time.Time) error {
	if err := updateWhitelist(ctx, c.refreshWhitelistRepo, refreshToken.UserID(), func(w *domaintoken.Whitelist) error {
		return w.Touch(refreshToken.ID(), now)
	}); err != nil {
		return fmt.Errorf("touch refresh token in whitelist: %w", err)
	}
	return nil
}

func (c *RefreshAccessTokenCommand) findWhitelistedRefreshToken(ctx context.Context, hash string) (*domaintoken.RefreshToken, error) {
	token, err := c.refreshRepo.FindByTokenHash(ctx, hash)
	if err != nil {
		return nil, fmt.Errorf("find refresh token: %w", err)
	}

	whitelist, err := c.refreshWhitelistRepo.FindByUserID(ctx, token.UserID())
	if err != nil {
		return nil, fmt.Errorf("find refresh token whitelist: %w", err)
	}
	if !whitelist.ContainsToken(token.ID()) {
		return nil, domain.ErrTokenNotFound
	}

	return token, nil
}

func checkRefreshTokenUsable(token *domaintoken.RefreshToken, now time.Time, maxTTL time.Duration) error {
	if token.IsRevoked() {
		return domain.ErrTokenRevoked
	}
	if token.IsExpired(now) || token.IsAbsoluteExpired(now, maxTTL) {
		return domain.ErrSessionExpired
	}
	return nil
}
