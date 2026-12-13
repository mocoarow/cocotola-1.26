package usersetting_test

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
	"github.com/mocoarow/cocotola-1.26/cocotola-auth/controller"
	usersettinghandler "github.com/mocoarow/cocotola-1.26/cocotola-auth/controller/handler/usersetting"
	"github.com/mocoarow/cocotola-1.26/cocotola-auth/domain"
)

var (
	fixtureAppUserID = domain.MustParseAppUserID("00000000-0000-7000-8000-000000000020")
)

func initUserSettingRouter(_ context.Context, t *testing.T, settingFinder *mockuserSettingFinder) *gin.Engine {
	t.Helper()

	router, err := libhandler.InitRootRouterGroup(context.Background(), serverConfig, domain.AppName)
	require.NoError(t, err)
	api := router.Group("api")
	v1 := api.Group("v1")
	internalV1 := v1.Group("internal/auth")

	findHandler := usersettinghandler.NewFindUserSettingHandler(settingFinder)
	usersettinghandler.InitUserSettingRouter(findHandler, internalV1)

	return router
}

func fakeAuthMiddleware(userID domain.AppUserID) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Set(controller.ContextFieldUserID{}, userID.String())
		c.Next()
	}
}

func initExternalUserSettingRouter(_ context.Context, t *testing.T, updater *mockuserSettingUpdater, authMiddleware gin.HandlerFunc) *gin.Engine {
	t.Helper()

	router, err := libhandler.InitRootRouterGroup(context.Background(), serverConfig, domain.AppName)
	require.NoError(t, err)
	api := router.Group("api")
	v1 := api.Group("v1")
	authV1 := v1.Group("auth")

	usersettinghandler.WireExternalUserSettingHandlers(authV1, authMiddleware, updater)

	return router
}

func readBytes(t *testing.T, b *bytes.Buffer) []byte {
	t.Helper()
	respBytes, err := io.ReadAll(b)
	require.NoError(t, err)
	return respBytes
}

// userSettingResponse mirrors the unexported response type of the find-user-setting handler.
type userSettingResponse struct {
	MaxWorkbooks int    `json:"maxWorkbooks"`
	Language     string `json:"language"`
	DailyGoal    int    `json:"dailyGoal"`
	Timezone     string `json:"timezone"`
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
