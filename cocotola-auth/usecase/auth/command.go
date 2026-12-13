package auth

import "github.com/mocoarow/cocotola-1.26/cocotola-auth/domain"

// Command composes all authentication Command structs.
type Command struct {
	*PasswordAuthenticateCommand
	*CreateSessionTokenCommand
	*CreateTokenPairCommand
	*ExtendSessionTokenCommand
	*RevokeSessionTokenCommand
	*RefreshAccessTokenCommand
	*RevokeTokenCommand
	*SupabaseExchangeCommand
}

// NewCommand returns a new Command with the given dependencies.
func NewCommand(
	groupFinder GroupFinder,
	passwordHasher PasswordHasher,
	sessionTokenRepo SessionTokenRepository,
	sessionTokenWhitelistRepo WhitelistRepository,
	refreshTokenRepo RefreshTokenRepository,
	refreshTokenWhitelistRepo WhitelistRepository,
	accessTokenRepo AccessTokenRepository,
	accessTokenWhitelistRepo WhitelistRepository,
	jwtManager JWTManager,
	tokenCache TokenCache,
	config UsecaseConfig,
	supabaseVerifier SupabaseVerifier,
	providerFinder AppUserProviderFinder,
	providerSaver AppUserProviderSaver,
	appUserByIDFinder AppUserByIDFinder,
	appUserByLoginIDFinder AppUserByLoginIDFinder,
	appUserSaver AppUserSaver,
	organizationFinder OrganizationFinder,
	publisher domain.EventPublisher,
	privateSpaceEnsurer privateSpaceEnsurer,
) *Command {
	return &Command{
		PasswordAuthenticateCommand: NewPasswordAuthenticateCommand(organizationFinder, appUserByLoginIDFinder, groupFinder, passwordHasher, privateSpaceEnsurer),
		CreateSessionTokenCommand:   NewCreateSessionTokenCommand(sessionTokenRepo, sessionTokenWhitelistRepo, tokenCache, config),
		CreateTokenPairCommand:      NewCreateTokenPairCommand(refreshTokenRepo, accessTokenRepo, refreshTokenWhitelistRepo, accessTokenWhitelistRepo, jwtManager, tokenCache, config),
		ExtendSessionTokenCommand:   NewExtendSessionTokenCommand(sessionTokenRepo, sessionTokenWhitelistRepo, tokenCache, config),
		RevokeSessionTokenCommand:   NewRevokeSessionTokenCommand(sessionTokenRepo, sessionTokenWhitelistRepo, tokenCache, config),
		RefreshAccessTokenCommand:   NewRefreshAccessTokenCommand(refreshTokenRepo, accessTokenRepo, refreshTokenWhitelistRepo, accessTokenWhitelistRepo, jwtManager, tokenCache, organizationFinder, privateSpaceEnsurer, config),
		RevokeTokenCommand:          NewRevokeTokenCommand(refreshTokenRepo, accessTokenRepo, refreshTokenWhitelistRepo, accessTokenWhitelistRepo, jwtManager, tokenCache, config),
		SupabaseExchangeCommand:     NewSupabaseExchangeCommand(supabaseVerifier, providerFinder, providerSaver, appUserByIDFinder, appUserByLoginIDFinder, appUserSaver, organizationFinder, publisher, privateSpaceEnsurer),
	}
}

// Usecase composes all authentication Command and Query structs.
// Each embedded struct provides a single focused operation with only
// the dependencies it needs.
type Usecase struct {
	*Query
	*Command
}

// NewUsecase returns a new Usecase with the given dependencies.
func NewUsecase(
	groupFinder GroupFinder,
	passwordHasher PasswordHasher,
	sessionTokenRepo SessionTokenRepository,
	sessionTokenWhitelistRepo WhitelistRepository,
	refreshTokenRepo RefreshTokenRepository,
	refreshTokenWhitelistRepo WhitelistRepository,
	accessTokenRepo AccessTokenRepository,
	accessTokenWhitelistRepo WhitelistRepository,
	jwtManager JWTManager,
	tokenCache TokenCache,
	config UsecaseConfig,
	supabaseVerifier SupabaseVerifier,
	providerFinder AppUserProviderFinder,
	providerSaver AppUserProviderSaver,
	appUserByIDFinder AppUserByIDFinder,
	appUserByLoginIDFinder AppUserByLoginIDFinder,
	appUserSaver AppUserSaver,
	organizationFinder OrganizationFinder,
	publisher domain.EventPublisher,
	privateSpaceEnsurer privateSpaceEnsurer,
) *Usecase {
	return &Usecase{
		Query:   NewQuery(organizationFinder, appUserByLoginIDFinder, sessionTokenRepo, sessionTokenWhitelistRepo, accessTokenRepo, accessTokenWhitelistRepo, jwtManager, tokenCache, config),
		Command: NewCommand(groupFinder, passwordHasher, sessionTokenRepo, sessionTokenWhitelistRepo, refreshTokenRepo, refreshTokenWhitelistRepo, accessTokenRepo, accessTokenWhitelistRepo, jwtManager, tokenCache, config, supabaseVerifier, providerFinder, providerSaver, appUserByIDFinder, appUserByLoginIDFinder, appUserSaver, organizationFinder, publisher, privateSpaceEnsurer),
	}
}
