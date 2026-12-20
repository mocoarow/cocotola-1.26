package authz_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"

	libhandler "github.com/mocoarow/cocotola-1.26/cocotola-lib/controller/handler"

	authapi "github.com/mocoarow/cocotola-1.26/cocotola-auth/api"
	authzhandler "github.com/mocoarow/cocotola-1.26/cocotola-auth/controller/handler/authz"
	"github.com/mocoarow/cocotola-1.26/cocotola-auth/domain"
)

var (
	fixtureOrgID     = domain.MustParseOrganizationID("00000000-0000-7000-8000-000000000010")
	fixtureAppUserID = domain.MustParseAppUserID("00000000-0000-7000-8000-000000000020")
	fixtureOtherID   = domain.MustParseAppUserID("00000000-0000-7000-8000-000000000099")
)

func initAuthzRouter(_ context.Context, t *testing.T, authzChecker *MockAuthorizationChecker) *gin.Engine {
	t.Helper()

	router, err := libhandler.InitRootRouterGroup(context.Background(), serverConfig, domain.AppName)
	require.NoError(t, err)
	api := router.Group("api")
	v1 := api.Group("v1")
	internalAuth := v1.Group("internal/auth")

	checkHandler := authzhandler.NewCheckHandler(authzChecker)
	authzhandler.InitAuthzRouter(checkHandler, internalAuth)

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

	require.Equal(t, expectedErrorCode, resp.Code)
	require.Equal(t, expectedErrorMessage, resp.Message)
}
