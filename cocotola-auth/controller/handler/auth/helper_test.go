package auth_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	libhandler "github.com/mocoarow/cocotola-1.26/cocotola-lib/controller/handler"

	authapi "github.com/mocoarow/cocotola-1.26/cocotola-auth/api"
	"github.com/mocoarow/cocotola-1.26/cocotola-auth/controller"
	authhandler "github.com/mocoarow/cocotola-1.26/cocotola-auth/controller/handler/auth"
	"github.com/mocoarow/cocotola-1.26/cocotola-auth/domain"
)

var testCookieConfig = controller.CookieConfig{
	Name:     "session_token",
	Path:     "/",
	Secure:   false,
	SameSite: "Lax",
}

// noopMiddleware is a pass-through middleware for tests that don't require authentication context.
func noopMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()
	}
}

// fakeAuthMiddleware sets the given userID and loginID into the Gin context,
// simulating what the real auth middleware does.
var fixtureAppUserID = domain.MustParseAppUserID("00000000-0000-7000-8000-000000000020")

func fakeAuthMiddleware(userID domain.AppUserID, loginID string, organizationName string) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Set(controller.ContextFieldUserID{}, userID.String())
		c.Set(controller.ContextFieldLoginID{}, loginID)
		c.Set(controller.ContextFieldOrganizationName{}, organizationName)
		c.Next()
	}
}

func initAuthRouter(ctx context.Context, t *testing.T, usecase *MockAuthUsecase) *gin.Engine {
	t.Helper()
	return initAuthRouterWithMiddleware(ctx, t, usecase, noopMiddleware())
}

func initAuthRouterWithMiddleware(ctx context.Context, t *testing.T, usecase *MockAuthUsecase, authMiddleware gin.HandlerFunc) *gin.Engine {
	t.Helper()
	return initAuthRouterWithDeps(ctx, t, usecase, authMiddleware, newMockuserSettingFinder(t))
}

func initAuthRouterWithDeps(ctx context.Context, t *testing.T, usecase *MockAuthUsecase, authMiddleware gin.HandlerFunc, settingFinder *mockuserSettingFinder) *gin.Engine {
	t.Helper()

	router, err := libhandler.InitRootRouterGroup(ctx, config, domain.AppName)
	require.NoError(t, err)
	api := router.Group("api")
	v1 := api.Group("v1")

	authenticateHandler := authhandler.NewPasswordAuthenticateHandler(usecase, testCookieConfig, 30)
	guestAuthenticateHandler := authhandler.NewGuestAuthenticateHandler(usecase)
	refreshHandler := authhandler.NewRefreshHandler(usecase)
	revokeHandler := authhandler.NewRevokeHandler(usecase, testCookieConfig)
	getMeHandler := authhandler.NewGetMeHandler(settingFinder)
	authhandler.InitAuthRouter(authenticateHandler, guestAuthenticateHandler, refreshHandler, revokeHandler, getMeHandler, v1, authMiddleware)

	// internal routes (no API key middleware in tests)
	internalV1 := api.Group("v1/internal")
	supabaseExchangeHandler := authhandler.NewSupabaseExchangeHandler(usecase)
	authhandler.InitInternalAuthRouter(supabaseExchangeHandler, internalV1)

	return router
}

func readBytes(t *testing.T, b *bytes.Buffer) []byte {
	t.Helper()
	respBytes, err := io.ReadAll(b)
	require.NoError(t, err)
	return respBytes
}

func decodeJSON(t *testing.T, data []byte, v any) {
	t.Helper()
	require.NoError(t, json.Unmarshal(data, v))
}

func validateErrorResponse(t *testing.T, respBytes []byte, expectedErrorCode string, expectedErrorMessage string) {
	t.Helper()

	var resp authapi.ErrorResponse
	decodeJSON(t, respBytes, &resp)

	assert.Equal(t, expectedErrorCode, resp.Code)
	assert.Equal(t, expectedErrorMessage, resp.Message)
}

func findCookieByName(t *testing.T, cookies []*http.Cookie, name string) *http.Cookie {
	t.Helper()
	for _, c := range cookies {
		if c.Name == name {
			return c
		}
	}
	return nil
}
