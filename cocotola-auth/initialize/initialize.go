// Package initialize provides a reusable initialization function for the cocotola-auth module.
package initialize

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"gorm.io/gorm"

	"github.com/mocoarow/cocotola-1.26/cocotola-auth/config"
	authhandler "github.com/mocoarow/cocotola-1.26/cocotola-auth/controller/handler/auth"
	authzhandler "github.com/mocoarow/cocotola-1.26/cocotola-auth/controller/handler/authz"
	grouphandler "github.com/mocoarow/cocotola-1.26/cocotola-auth/controller/handler/group"
	healthhandler "github.com/mocoarow/cocotola-1.26/cocotola-auth/controller/handler/health"
	orghandler "github.com/mocoarow/cocotola-1.26/cocotola-auth/controller/handler/organization"
	spacehandler "github.com/mocoarow/cocotola-1.26/cocotola-auth/controller/handler/space"
	userhandler "github.com/mocoarow/cocotola-1.26/cocotola-auth/controller/handler/user"
	usersettinghandler "github.com/mocoarow/cocotola-1.26/cocotola-auth/controller/handler/usersetting"
	"github.com/mocoarow/cocotola-1.26/cocotola-auth/controller/middleware"
	"github.com/mocoarow/cocotola-1.26/cocotola-auth/domain"
	"github.com/mocoarow/cocotola-1.26/cocotola-auth/gateway"
	authusecase "github.com/mocoarow/cocotola-1.26/cocotola-auth/usecase/auth"
	authzusecase "github.com/mocoarow/cocotola-1.26/cocotola-auth/usecase/authz"
	eventusecase "github.com/mocoarow/cocotola-1.26/cocotola-auth/usecase/event"
	groupusecase "github.com/mocoarow/cocotola-1.26/cocotola-auth/usecase/group"
	spaceusecase "github.com/mocoarow/cocotola-1.26/cocotola-auth/usecase/space"
	userusecase "github.com/mocoarow/cocotola-1.26/cocotola-auth/usecase/user"
	usersettingusecase "github.com/mocoarow/cocotola-1.26/cocotola-auth/usecase/usersetting"

	liblogging "github.com/mocoarow/cocotola-1.26/cocotola-lib/logging"
	libprocess "github.com/mocoarow/cocotola-1.26/cocotola-lib/process"
)

const eventBusBufferSize = 100

// InitResult holds the results of auth module initialization for use by other modules.
type InitResult struct {
	// EventBusStart is the RunProcessFunc for the event bus.
	EventBusStart libprocess.RunProcessFunc
	// V1RouterGroup is the /api/v1 router group for registering additional routes.
	V1RouterGroup gin.IRouter
	// Close releases resources held by the auth module.
	Close func()
}

// Initialize sets up the cocotola-auth module: gateway, usecase, and controller layers.
// It registers all auth-related routes under the given parent router group and returns
// an InitResult containing shared resources for use by other modules.
func Initialize(ctx context.Context, parent gin.IRouter, db *gorm.DB, authConfig config.AuthConfig) (*InitResult, error) {
	gw, err := newGateways(ctx, db, authConfig)
	if err != nil {
		return nil, fmt.Errorf("new gateways: %w", err)
	}
	privateSpaceLogger := slog.Default().With(slog.String(liblogging.LoggerNameKey, domain.AppName+"-private-space"))
	privateSpaceEnsurer := spaceusecase.NewEnsurePrivateSpaceCommand(gw.space, gw.rbac, privateSpaceLogger)
	eventBus := newEventBus(gw, privateSpaceEnsurer)
	uc := newUsecases(gw, eventBus, privateSpaceEnsurer, authConfig)
	v1 := initRoutes(parent, authConfig, gw, uc)

	return &InitResult{
		EventBusStart: eventBus.Start,
		V1RouterGroup: v1,
		Close:         gw.supabaseVerifier.Close,
	}, nil
}

type gateways struct {
	jwtManager            *gateway.JWTManager
	bcryptHasher          *gateway.BcryptHasher
	tokenCache            *gateway.TokenCache
	rbac                  *gateway.RBACRepository
	sessionToken          *gateway.SessionTokenRepository
	sessionTokenWhitelist *gateway.SessionTokenWhitelistRepository
	refreshToken          *gateway.RefreshTokenRepository
	refreshTokenWhitelist *gateway.RefreshTokenWhitelistRepository
	accessToken           *gateway.AccessTokenRepository
	accessTokenWhitelist  *gateway.AccessTokenWhitelistRepository
	activeUserList        *gateway.ActiveUserListRepository
	activeGroupList       *gateway.ActiveGroupListRepository
	organization          *gateway.OrganizationRepository
	group                 *gateway.GroupRepository
	space                 *gateway.SpaceRepository
	appUser               *gateway.AppUserRepository
	appUserProvider       *gateway.AppUserProviderRepository
	userSetting           *gateway.UserSettingRepository
	health                *gateway.HealthRepository
	authzChecker          *gateway.CasbinAuthorizationChecker
	supabaseVerifier      *gateway.SupabaseVerifier
}

func newGateways(ctx context.Context, db *gorm.DB, authConfig config.AuthConfig) (gateways, error) {
	rbacRepo, err := gateway.NewRBACRepository(db)
	if err != nil {
		return gateways{}, fmt.Errorf("new RBAC repository: %w", err)
	}
	supabaseVerifier, err := gateway.NewSupabaseVerifier(ctx, authConfig.Supabase.JWKSURL)
	if err != nil {
		return gateways{}, fmt.Errorf("new supabase verifier: %w", err)
	}

	return gateways{
		jwtManager: gateway.NewJWTManager(
			[]byte(authConfig.SigningKey),
			jwt.SigningMethodHS256,
			time.Duration(authConfig.AccessTokenTTLMin)*time.Minute,
		),
		bcryptHasher:          gateway.NewBcryptHasher(),
		tokenCache:            gateway.NewTokenCache(),
		rbac:                  rbacRepo,
		sessionToken:          gateway.NewSessionTokenRepository(db),
		sessionTokenWhitelist: gateway.NewSessionTokenWhitelistRepository(db),
		refreshToken:          gateway.NewRefreshTokenRepository(db),
		refreshTokenWhitelist: gateway.NewRefreshTokenWhitelistRepository(db),
		accessToken:           gateway.NewAccessTokenRepository(db),
		accessTokenWhitelist:  gateway.NewAccessTokenWhitelistRepository(db),
		activeUserList:        gateway.NewActiveUserListRepository(db),
		activeGroupList:       gateway.NewActiveGroupListRepository(db),
		organization:          gateway.NewOrganizationRepository(db),
		group:                 gateway.NewGroupRepository(db),
		space:                 gateway.NewSpaceRepository(db),
		appUser:               gateway.NewAppUserRepository(db),
		appUserProvider:       gateway.NewAppUserProviderRepository(db),
		userSetting:           gateway.NewUserSettingRepository(db),
		health:                gateway.NewHealthRepository(db),
		authzChecker:          gateway.NewCasbinAuthorizationChecker(rbacRepo, time.Duration(authConfig.RBACPolicyCacheTTLSec)*time.Second),
		supabaseVerifier:      supabaseVerifier,
	}, nil
}

func newEventBus(gw gateways, privateSpaceEnsurer *spaceusecase.EnsurePrivateSpaceCommand) *gateway.EventBus {
	eventBusLogger := slog.Default().With(slog.String(liblogging.LoggerNameKey, domain.AppName+"-event-bus"))
	eventBus := gateway.NewEventBus(eventBusBufferSize, eventBusLogger)

	eventHandlerLogger := slog.Default().With(slog.String(liblogging.LoggerNameKey, domain.AppName+"-event-handler"))
	activeUserListHandler := eventusecase.NewActiveUserListHandler(gw.activeUserList, gw.organization, eventHandlerLogger)
	eventBus.Subscribe(domain.EventTypeAppUserCreated, activeUserListHandler.Handle)
	activeGroupListHandler := eventusecase.NewActiveGroupListHandler(gw.activeGroupList, gw.organization, eventHandlerLogger)
	eventBus.Subscribe(domain.EventTypeGroupCreated, activeGroupListHandler.Handle)
	privateSpaceHandler := eventusecase.NewPrivateSpaceHandler(privateSpaceEnsurer)
	eventBus.Subscribe(domain.EventTypeAppUserCreated, privateSpaceHandler.Handle)

	return eventBus
}

type usecases struct {
	auth        *authusecase.Usecase
	addPolicy   *authzusecase.AddPolicyCommand
	userSetting *usersettingusecase.UpdateUserSettingCommand
	group       *groupusecase.Command
	space       *spaceusecase.Command
	user        *userusecase.Command
}

func newUsecases(gw gateways, eventBus *gateway.EventBus, privateSpaceEnsurer *spaceusecase.EnsurePrivateSpaceCommand, authConfig config.AuthConfig) usecases {
	usecaseConfig := authusecase.UsecaseConfig{
		SessionTokenTTLMin:    authConfig.SessionTokenTTLMin,
		SessionMaxTTLMin:      authConfig.SessionMaxTTLMin,
		AccessTokenTTLMin:     authConfig.AccessTokenTTLMin,
		RefreshTokenTTLMin:    authConfig.RefreshTokenTTLMin,
		RefreshTokenMaxTTLMin: authConfig.RefreshTokenMaxTTLMin,
		TokenWhitelistSize:    authConfig.TokenWhitelistSize,
		ClockFunc:             nil,
	}

	return usecases{
		auth: authusecase.NewUsecase(
			gw.rbac,
			gw.bcryptHasher,
			gw.sessionToken,
			gw.sessionTokenWhitelist,
			gw.refreshToken,
			gw.refreshTokenWhitelist,
			gw.accessToken,
			gw.accessTokenWhitelist,
			gw.jwtManager,
			gw.tokenCache,
			usecaseConfig,
			gw.supabaseVerifier,
			gw.appUserProvider,
			gw.appUserProvider,
			gw.appUser,
			gw.appUser,
			gw.appUser,
			gw.organization,
			eventBus,
			privateSpaceEnsurer,
		),
		addPolicy:   authzusecase.NewAddPolicyCommand(gw.rbac),
		userSetting: usersettingusecase.NewUpdateUserSettingCommand(gw.userSetting),
		group:       groupusecase.NewCommand(gw.group, gw.organization, eventBus, gw.authzChecker),
		space:       spaceusecase.NewCommand(gw.space, gw.space, gw.organization, eventBus, gw.authzChecker),
		user:        userusecase.NewCommand(gw.appUser, gw.organization, eventBus, gw.appUser, gw.bcryptHasher, gw.authzChecker),
	}
}

type routeGroups struct {
	v1             gin.IRouter
	external       gin.IRouter
	internal       gin.IRouter
	internalAuth   gin.IRouter
	authMiddleware gin.HandlerFunc
}

func initRoutes(parent gin.IRouter, authConfig config.AuthConfig, gw gateways, uc usecases) *gin.RouterGroup {
	api := parent.Group("api")
	v1 := api.Group("v1")
	internal := api.Group("v1/internal", middleware.NewAPIKeyMiddleware(authConfig.APIKey))
	groups := routeGroups{
		v1:             v1,
		external:       v1.Group("auth"),
		internal:       internal,
		internalAuth:   internal.Group("auth"),
		authMiddleware: middleware.NewAuthMiddleware(uc.auth, authConfig.Cookie, authConfig.SessionTokenTTLMin),
	}

	healthhandler.InitRouter(healthhandler.NewCheckHandler(gw.health), groups.v1)
	initAuthRoutes(groups, authConfig, gw, uc)
	initExternalRoutes(groups, gw, uc)
	initInternalRoutes(groups, gw, uc)

	return v1
}

func initAuthRoutes(g routeGroups, authConfig config.AuthConfig, gw gateways, uc usecases) {
	authhandler.InitAuthRouter(
		authhandler.NewPasswordAuthenticateHandler(uc.auth, authConfig.Cookie, authConfig.SessionTokenTTLMin),
		authhandler.NewGuestAuthenticateHandler(uc.auth),
		authhandler.NewRefreshHandler(uc.auth),
		authhandler.NewRevokeHandler(uc.auth, authConfig.Cookie),
		authhandler.NewGetMeHandler(gw.userSetting),
		g.v1, g.authMiddleware)
}

func initExternalRoutes(g routeGroups, gw gateways, uc usecases) {
	usersettinghandler.WireExternalUserSettingHandlers(g.external, g.authMiddleware, uc.userSetting)
	grouphandler.InitGroupRouter(grouphandler.NewCreateGroupHandler(uc.group), g.external, g.authMiddleware)
	spacehandler.InitSpaceRouter(spacehandler.NewCreateSpaceHandler(uc.space), spacehandler.NewListSpacesHandler(uc.space), g.external, g.authMiddleware)
	userhandler.InitUserRouter(userhandler.NewCreateUserHandler(uc.user), g.external, g.authMiddleware)
	orghandler.InitOrganizationRouter(orghandler.NewFindOrganizationHandler(gw.organization), g.external, g.authMiddleware)
	authzhandler.InitAuthzRouter(authzhandler.NewCheckHandler(gw.authzChecker), g.external, g.authMiddleware)
}

func initInternalRoutes(g routeGroups, gw gateways, uc usecases) {
	authhandler.InitInternalAuthRouter(authhandler.NewSupabaseExchangeHandler(uc.auth), g.internal)
	orghandler.InitOrganizationRouter(orghandler.NewFindOrganizationHandler(gw.organization), g.internalAuth)
	authzhandler.InitInternalAuthzRouter(authzhandler.NewCheckHandler(gw.authzChecker), authzhandler.NewAddPolicyHandler(uc.addPolicy), g.internalAuth)
	usersettinghandler.InitUserSettingRouter(usersettinghandler.NewFindUserSettingHandler(gw.userSetting), g.internalAuth)
	spacehandler.InitInternalSpaceRouter(spacehandler.NewFindSpaceHandler(uc.space), g.internalAuth)
}
