package middleware_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/mocoarow/cocotola-1.26/cocotola-auth/controller"
	"github.com/mocoarow/cocotola-1.26/cocotola-auth/controller/middleware"
	"github.com/mocoarow/cocotola-1.26/cocotola-auth/domain"
	authservice "github.com/mocoarow/cocotola-1.26/cocotola-auth/service/auth"
)

var fixtureAppUserID = domain.MustParseAppUserID("00000000-0000-7000-8000-000000000020")

func TestMain(m *testing.M) {
	gin.SetMode(gin.TestMode)
	os.Exit(m.Run())
}

var testCookieConfig = controller.CookieConfig{
	Name:     "session_token",
	Path:     "/",
	Secure:   false,
	SameSite: "Lax",
}

func setupRouter(t *testing.T, authUsecase middleware.AuthUsecase) *gin.Engine {
	t.Helper()
	r := gin.New()
	r.Use(middleware.NewAuthMiddleware(authUsecase, testCookieConfig, 30))
	r.GET("/protected", func(c *gin.Context) {
		userID := c.GetString(controller.ContextFieldUserID{})
		c.JSON(http.StatusOK, gin.H{"userId": userID})
	})
	return r
}

// newTestCookie returns a request cookie with secure attributes set so static
// analysis (gosec G124) is satisfied. Inbound requests only use Name and Value,
// so the other fields have no behavioral effect on the test.
func newTestCookie(name, value string) *http.Cookie {
	return &http.Cookie{
		Name:     name,
		Value:    value,
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteLaxMode,
	}
}

// findCookie returns the first cookie with the given name, or nil when absent.
func findCookie(cookies []*http.Cookie, name string) *http.Cookie {
	for _, c := range cookies {
		if c.Name == name {
			return c
		}
	}
	return nil
}

func cookieNamesOf(cookies []*http.Cookie) []string {
	names := make([]string, 0, len(cookies))
	for _, c := range cookies {
		names = append(names, c.Name)
	}
	return names
}

func Test_AuthMiddleware_shouldReturn200AndSetUserID_whenValidBearerToken(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	// given
	output, err := authservice.NewValidateAccessTokenOutput(fixtureAppUserID, "user42", "org1")
	require.NoError(t, err)

	mockUsecase := NewMockAuthUsecase(t)
	mockUsecase.On("ValidateAccessToken", mock.Anything, mock.Anything).Return(output, nil).Once()
	r := setupRouter(t, mockUsecase)
	w := httptest.NewRecorder()

	// when
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "/protected", nil)
	require.NoError(t, err)
	req.Header.Set("Authorization", "Bearer valid-token")
	r.ServeHTTP(w, req)

	// then
	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), fixtureAppUserID.String())
}

func Test_AuthMiddleware_shouldReturn401_whenNoTokenProvided(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	// given
	mockUsecase := NewMockAuthUsecase(t)
	r := setupRouter(t, mockUsecase)
	w := httptest.NewRecorder()

	// when
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "/protected", nil)
	require.NoError(t, err)
	r.ServeHTTP(w, req)

	// then
	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func Test_AuthMiddleware_shouldReturn401_whenAuthorizationHeaderIsNotBearer(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	// given
	mockUsecase := NewMockAuthUsecase(t)
	r := setupRouter(t, mockUsecase)
	w := httptest.NewRecorder()

	// when
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "/protected", nil)
	require.NoError(t, err)
	req.Header.Set("Authorization", "Basic dXNlcjpwYXNz")
	r.ServeHTTP(w, req)

	// then
	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

var rejectedTokenErrors = []struct {
	name string
	err  error
}{
	{name: "unauthenticated", err: fmt.Errorf("parse access token: %w", domain.ErrUnauthenticated)},
	{name: "token not found", err: fmt.Errorf("find token: %w", domain.ErrTokenNotFound)},
	{name: "token revoked", err: domain.ErrTokenRevoked},
	{name: "session expired", err: domain.ErrSessionExpired},
}

func Test_AuthMiddleware_shouldReturn401_whenValidateAccessTokenRejectsToken(t *testing.T) {
	t.Parallel()

	for _, tt := range rejectedTokenErrors {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ctx := context.Background()

			// given
			mockUsecase := NewMockAuthUsecase(t)
			mockUsecase.On("ValidateAccessToken", mock.Anything, mock.Anything).Return(nil, tt.err).Once()
			r := setupRouter(t, mockUsecase)
			w := httptest.NewRecorder()

			// when
			req, err := http.NewRequestWithContext(ctx, http.MethodGet, "/protected", nil)
			require.NoError(t, err)
			req.Header.Set("Authorization", "Bearer invalid-token")
			r.ServeHTTP(w, req)

			// then
			assert.Equal(t, http.StatusUnauthorized, w.Code)
		})
	}
}

func Test_AuthMiddleware_shouldReturn500_whenValidateAccessTokenFailsInternally(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	// given
	mockUsecase := NewMockAuthUsecase(t)
	mockUsecase.On("ValidateAccessToken", mock.Anything, mock.Anything).Return(nil, errors.New("find access token whitelist: connection refused")).Once()
	r := setupRouter(t, mockUsecase)
	w := httptest.NewRecorder()

	// when
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "/protected", nil)
	require.NoError(t, err)
	req.Header.Set("Authorization", "Bearer valid-token")
	r.ServeHTTP(w, req)

	// then
	assert.Equal(t, http.StatusInternalServerError, w.Code)
}

func Test_AuthMiddleware_shouldReturn200_whenValidSessionCookie(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	// given
	output, err := authservice.NewValidateSessionTokenOutput(fixtureAppUserID, "user42", "org1")
	require.NoError(t, err)

	mockUsecase := NewMockAuthUsecase(t)
	mockUsecase.On("ValidateSessionToken", mock.Anything, mock.Anything).Return(output, nil).Once()
	mockUsecase.On("ExtendSessionToken", mock.Anything, mock.Anything).Return(nil).Once()
	r := setupRouter(t, mockUsecase)
	w := httptest.NewRecorder()

	// when
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "/protected", nil)
	require.NoError(t, err)
	req.AddCookie(newTestCookie("session_token", "valid-session-token"))
	r.ServeHTTP(w, req)

	// then
	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), fixtureAppUserID.String())
}

func Test_AuthMiddleware_shouldSetNewCookie_whenSessionTokenExtended(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	// given
	output, err := authservice.NewValidateSessionTokenOutput(fixtureAppUserID, "user42", "org1")
	require.NoError(t, err)

	mockUsecase := NewMockAuthUsecase(t)
	mockUsecase.On("ValidateSessionToken", mock.Anything, mock.Anything).Return(output, nil).Once()
	mockUsecase.On("ExtendSessionToken", mock.Anything, mock.Anything).Return(nil).Once()
	r := setupRouter(t, mockUsecase)
	w := httptest.NewRecorder()

	// when
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "/protected", nil)
	require.NoError(t, err)
	req.AddCookie(newTestCookie("session_token", "session-token-value"))
	r.ServeHTTP(w, req)

	// then
	assert.Equal(t, http.StatusOK, w.Code)

	// verify cookie is refreshed with sliding window
	sessionCookie := findCookie(w.Result().Cookies(), "session_token")
	require.NotNil(t, sessionCookie, "session_token cookie should be set with extended expiry")
	assert.Equal(t, "session-token-value", sessionCookie.Value)
	assert.True(t, sessionCookie.HttpOnly)
	assert.Equal(t, 1800, sessionCookie.MaxAge)
}

func Test_AuthMiddleware_shouldPreferBearerOverCookie(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	// given
	output, err := authservice.NewValidateAccessTokenOutput(fixtureAppUserID, "user42", "org1")
	require.NoError(t, err)

	mockUsecase := NewMockAuthUsecase(t)
	mockUsecase.On("ValidateAccessToken", mock.Anything, mock.Anything).Return(output, nil).Once()
	r := setupRouter(t, mockUsecase)
	w := httptest.NewRecorder()

	// when
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "/protected", nil)
	require.NoError(t, err)
	req.Header.Set("Authorization", "Bearer bearer-token")
	req.AddCookie(newTestCookie("session_token", "cookie-token"))
	r.ServeHTTP(w, req)

	// then
	assert.Equal(t, http.StatusOK, w.Code)

	assert.NotContains(t, cookieNamesOf(w.Result().Cookies()), "session_token")
}

func Test_AuthMiddleware_shouldReturn401_whenValidateSessionTokenRejectsToken(t *testing.T) {
	t.Parallel()

	for _, tt := range rejectedTokenErrors {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ctx := context.Background()

			// given
			mockUsecase := NewMockAuthUsecase(t)
			mockUsecase.On("ValidateSessionToken", mock.Anything, mock.Anything).Return(nil, tt.err).Once()
			r := setupRouter(t, mockUsecase)
			w := httptest.NewRecorder()

			// when
			req, err := http.NewRequestWithContext(ctx, http.MethodGet, "/protected", nil)
			require.NoError(t, err)
			req.AddCookie(newTestCookie("session_token", "invalid-session"))
			r.ServeHTTP(w, req)

			// then
			assert.Equal(t, http.StatusUnauthorized, w.Code)
		})
	}
}

func Test_AuthMiddleware_shouldReturn500_whenValidateSessionTokenFailsInternally(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	// given
	mockUsecase := NewMockAuthUsecase(t)
	mockUsecase.On("ValidateSessionToken", mock.Anything, mock.Anything).Return(nil, errors.New("find session token: connection refused")).Once()
	r := setupRouter(t, mockUsecase)
	w := httptest.NewRecorder()

	// when
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "/protected", nil)
	require.NoError(t, err)
	req.AddCookie(newTestCookie("session_token", "valid-session"))
	r.ServeHTTP(w, req)

	// then
	assert.Equal(t, http.StatusInternalServerError, w.Code)
}
