package auth_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	authapi "github.com/mocoarow/cocotola-1.26/cocotola-auth/api"
	"github.com/mocoarow/cocotola-1.26/cocotola-auth/domain"
)

func Test_GetMeHandler_GetMe_shouldReturn200_whenAuthenticated(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	// given
	authUsecase := NewMockAuthUsecase(t)
	settingFinder := newMockuserSettingFinder(t)
	setting, err := domain.NewUserSetting(fixtureAppUserID, 5, "ja", 25, "America/Los_Angeles")
	require.NoError(t, err)
	settingFinder.On("FindByAppUserID", mock.Anything, fixtureAppUserID).Return(setting, nil)
	r := initAuthRouterWithDeps(ctx, t, authUsecase, fakeAuthMiddleware(fixtureAppUserID, "user42", "org1"), settingFinder)
	w := httptest.NewRecorder()

	// when
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "/api/v1/auth/me", nil)
	require.NoError(t, err)
	r.ServeHTTP(w, req)
	respBytes := readBytes(t, w.Body)

	// then
	assert.Equal(t, http.StatusOK, w.Code)

	var resp authapi.GetMeResponse
	decodeJSON(t, respBytes, &resp)
	assert.Equal(t, fixtureAppUserID.String(), resp.UserID.String())
	assert.Equal(t, "user42", resp.LoginID)
	assert.Equal(t, "org1", resp.OrganizationName)
	assert.Equal(t, "ja", resp.Language)

	// Persisted UserSetting overrides defaults — verify the non-default
	// values flow through to the response so a regression in the
	// preferences mapping cannot hide behind a default-equal value.
	assert.Equal(t, 25, resp.DailyGoal)
	assert.Equal(t, "America/Los_Angeles", resp.Timezone)
}

func Test_GetMeHandler_GetMe_shouldReturnDefaults_whenSettingNotFound(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	// given
	authUsecase := NewMockAuthUsecase(t)
	settingFinder := newMockuserSettingFinder(t)
	settingFinder.On("FindByAppUserID", mock.Anything, fixtureAppUserID).Return(nil, domain.ErrUserSettingNotFound)
	r := initAuthRouterWithDeps(ctx, t, authUsecase, fakeAuthMiddleware(fixtureAppUserID, "user42", "org1"), settingFinder)
	w := httptest.NewRecorder()

	// when
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "/api/v1/auth/me", nil)
	require.NoError(t, err)
	r.ServeHTTP(w, req)
	respBytes := readBytes(t, w.Body)

	// then
	assert.Equal(t, http.StatusOK, w.Code)

	var resp authapi.GetMeResponse
	decodeJSON(t, respBytes, &resp)
	assert.Equal(t, domain.DefaultLanguage(), resp.Language)
	assert.Equal(t, domain.DefaultDailyGoal(), resp.DailyGoal)
	assert.Equal(t, domain.DefaultTimezone(), resp.Timezone)
}

func Test_GetMeHandler_GetMe_shouldReturn401_whenUserIDMissing(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	// given
	authUsecase := NewMockAuthUsecase(t)
	r := initAuthRouterWithMiddleware(ctx, t, authUsecase, noopMiddleware())
	w := httptest.NewRecorder()

	// when
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "/api/v1/auth/me", nil)
	require.NoError(t, err)
	r.ServeHTTP(w, req)
	respBytes := readBytes(t, w.Body)

	// then
	assert.Equal(t, http.StatusUnauthorized, w.Code)
	validateErrorResponse(t, respBytes, "unauthorized", "Unauthorized")
}
