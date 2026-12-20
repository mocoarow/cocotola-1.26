//go:build medium

package initialize_test

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"github.com/mocoarow/cocotola-1.26/cocotola-auth/api"
	"github.com/mocoarow/cocotola-1.26/cocotola-auth/config"
	"github.com/mocoarow/cocotola-1.26/cocotola-auth/controller"
	"github.com/mocoarow/cocotola-1.26/cocotola-auth/domain"
	domainuser "github.com/mocoarow/cocotola-1.26/cocotola-auth/domain/user"
	"github.com/mocoarow/cocotola-1.26/cocotola-auth/gateway"
	"github.com/mocoarow/cocotola-1.26/cocotola-auth/initialize"

	"github.com/mocoarow/cocotola-1.26/cocotola-lib/gateway/postgrestest"
)

const testAPIKey = "test-service-api-key-that-is-long-enough"

var testDB *gorm.DB

type route struct {
	method  string
	pattern string
}

type routeWithCode struct {
	route
	code string
}

type response struct {
	status int
	body   string
}

type errorResponse struct {
	status int
	code   string
}

var (
	healthRoute = route{method: http.MethodGet, pattern: "/api/v1/auth/health"}
	logoutRoute = route{method: http.MethodPost, pattern: "/api/v1/auth/logout"}
	meRoute     = route{method: http.MethodGet, pattern: "/api/v1/auth/me"}
	revokeRoute = route{method: http.MethodPost, pattern: "/api/v1/auth/revoke"}

	externalRoutes = []route{
		meRoute,
		revokeRoute,
		{method: http.MethodPut, pattern: "/api/v1/auth/user-setting/language"},
		{method: http.MethodPut, pattern: "/api/v1/auth/user-setting/daily-goal"},
		{method: http.MethodPut, pattern: "/api/v1/auth/user-setting/timezone"},
		{method: http.MethodPost, pattern: "/api/v1/auth/group"},
		{method: http.MethodPost, pattern: "/api/v1/auth/space"},
		{method: http.MethodGet, pattern: "/api/v1/auth/space"},
		{method: http.MethodPost, pattern: "/api/v1/auth/user"},
	}

	internalRoutes = []route{
		{method: http.MethodPost, pattern: "/api/v1/internal/auth/supabase/exchange"},
		{method: http.MethodGet, pattern: "/api/v1/internal/auth/organization"},
		{method: http.MethodGet, pattern: "/api/v1/internal/auth/authz/check"},
		{method: http.MethodPost, pattern: "/api/v1/internal/auth/authz/check"},
		{method: http.MethodPost, pattern: "/api/v1/internal/auth/authz/policy"},
		{method: http.MethodGet, pattern: "/api/v1/internal/auth/user-setting"},
		{method: http.MethodGet, pattern: "/api/v1/internal/auth/space/:spaceId"},
	}

	publicAuthRoutes = []routeWithCode{
		{route: route{method: http.MethodPost, pattern: "/api/v1/auth/authenticate"}, code: "invalid_authenticate_request"},
		{route: route{method: http.MethodPost, pattern: "/api/v1/auth/guest/authenticate"}, code: "invalid_guest_authenticate_request"},
		{route: route{method: http.MethodPost, pattern: "/api/v1/auth/refresh"}, code: "invalid_refresh_request"},
	}
)

func TestMain(m *testing.M) {
	cfg, err := postgrestest.ConfigFromEnv(os.Getenv)
	if err != nil {
		log.Fatalf("load test postgres config: %v", err)
	}
	db, err := postgrestest.Open(cfg, "initialize_test")
	if err != nil {
		log.Fatalf("open postgres: %v", err)
	}
	testDB = db

	exitCode := m.Run()

	sqlDB, err := db.DB()
	if err != nil {
		log.Printf("get sql.DB: %v", err)
	} else if err := sqlDB.Close(); err != nil {
		log.Printf("close sql.DB: %v", err)
	}

	os.Exit(exitCode)
}

func serveEmptyJWKS(t *testing.T) *httptest.Server {
	t.Helper()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if _, err := w.Write([]byte(`{"keys":[]}`)); err != nil {
			t.Errorf("write JWKS: %v", err)
		}
	}))
	t.Cleanup(server.Close)

	return server
}

func setupRouter(t *testing.T) *gin.Engine {
	t.Helper()

	jwks := serveEmptyJWKS(t)
	router := gin.New()
	authConfig := config.AuthConfig{
		SigningKey:            "test-signing-key-that-is-long-enough",
		AccessTokenTTLMin:     1,
		RefreshTokenTTLMin:    1,
		RefreshTokenMaxTTLMin: 1,
		SessionTokenTTLMin:    1,
		SessionMaxTTLMin:      1,
		TokenWhitelistSize:    1,
		RBACPolicyCacheTTLSec: 1,
		Cookie:                controller.CookieConfig{Name: "session", Path: "/", Secure: false, SameSite: "Lax"},
		Supabase:              config.SupabaseConfig{JWKSURL: jwks.URL},
		APIKey:                testAPIKey,
	}

	result, err := initialize.Initialize(context.Background(), router, testDB.Session(&gorm.Session{NewDB: true}), authConfig)
	require.NoError(t, err)
	t.Cleanup(result.Close)

	return router
}

func requestPath(pattern string) string {
	segments := strings.Split(pattern, "/")
	for i, segment := range segments {
		if strings.HasPrefix(segment, ":") {
			segments[i] = "param"
		}
	}
	return strings.Join(segments, "/")
}

func testedRoutes() []route {
	routes := make([]route, 0, 2+len(externalRoutes)+len(internalRoutes)+len(publicAuthRoutes))
	routes = append(routes, healthRoute, logoutRoute)
	routes = append(routes, externalRoutes...)
	routes = append(routes, internalRoutes...)
	for _, r := range publicAuthRoutes {
		routes = append(routes, r.route)
	}
	return routes
}

func routesOf(infos gin.RoutesInfo) []route {
	routes := make([]route, 0, len(infos))
	for _, info := range infos {
		routes = append(routes, route{method: info.Method, pattern: info.Path})
	}
	return routes
}

func serve(t *testing.T, router *gin.Engine, r route) *httptest.ResponseRecorder {
	t.Helper()

	req, err := http.NewRequestWithContext(context.Background(), r.method, requestPath(r.pattern), nil)
	require.NoError(t, err)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	return w
}

func errorCodeOf(t *testing.T, w *httptest.ResponseRecorder) string {
	t.Helper()

	var resp api.ErrorResponse
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))

	return resp.Code
}

func Test_Initialize_shouldReturnOK_whenHealthIsCalled(t *testing.T) {
	t.Parallel()

	// given
	router := setupRouter(t)

	// when
	w := serve(t, router, healthRoute)

	// then
	assert.Equal(t, http.StatusOK, w.Code)
}

func Test_Initialize_shouldReturnNoContent_whenLogoutIsCalledWithoutCookie(t *testing.T) {
	t.Parallel()

	// given
	router := setupRouter(t)

	// when
	w := serve(t, router, logoutRoute)

	// then
	assert.Equal(t, http.StatusNoContent, w.Code)
}

func Test_Initialize_shouldReturnUnauthorizedWithEmptyBody_whenExternalRouteIsCalledWithoutCredentials(t *testing.T) {
	t.Parallel()

	for _, tt := range externalRoutes {
		t.Run(tt.method+" "+tt.pattern, func(t *testing.T) {
			t.Parallel()

			// given
			router := setupRouter(t)

			// when
			w := serve(t, router, tt)

			// then
			assert.Equal(t, response{status: http.StatusUnauthorized, body: ""}, response{status: w.Code, body: w.Body.String()})
		})
	}
}

func Test_Initialize_shouldReturnMissingAPIKey_whenInternalRouteIsCalledWithoutAPIKey(t *testing.T) {
	t.Parallel()

	for _, tt := range internalRoutes {
		t.Run(tt.method+" "+tt.pattern, func(t *testing.T) {
			t.Parallel()

			// given
			router := setupRouter(t)

			// when
			w := serve(t, router, tt)

			// then
			assert.Equal(t, errorResponse{status: http.StatusUnauthorized, code: "missing_api_key"}, errorResponse{status: w.Code, code: errorCodeOf(t, w)})
		})
	}
}

func Test_Initialize_shouldReturnBadRequest_whenPublicAuthRouteIsCalledWithEmptyBody(t *testing.T) {
	t.Parallel()

	for _, tt := range publicAuthRoutes {
		t.Run(tt.method+" "+tt.pattern, func(t *testing.T) {
			t.Parallel()

			// given
			router := setupRouter(t)

			// when
			w := serve(t, router, tt.route)

			// then
			assert.Equal(t, errorResponse{status: http.StatusBadRequest, code: tt.code}, errorResponse{status: w.Code, code: errorCodeOf(t, w)})
		})
	}
}

func Test_Initialize_shouldRegisterOnlyTheTestedRoutes_whenInitialized(t *testing.T) {
	t.Parallel()

	// given
	router := setupRouter(t)
	expected := testedRoutes()

	// when
	registered := router.Routes()

	// then
	assert.ElementsMatch(t, expected, routesOf(registered))
}

const testPassword = "password123"

type credentials struct {
	organizationName string
	loginID          string
}

func seedUser(t *testing.T) credentials {
	t.Helper()

	ctx := context.Background()
	db := testDB.Session(&gorm.Session{NewDB: true})
	suffix := strings.ReplaceAll(uuid.NewString(), "-", "")

	orgID, err := domain.NewOrganizationIDV7()
	require.NoError(t, err)
	org := domain.ReconstructOrganization(orgID, "org"+suffix[:12], 100, 50)
	require.NoError(t, gateway.NewOrganizationRepository(db).Save(ctx, org))

	hashed, err := gateway.NewBcryptHasher().Hash(testPassword)
	require.NoError(t, err)
	userID, err := domain.NewAppUserIDV7()
	require.NoError(t, err)
	loginID := domain.LoginID("user" + suffix)
	user := domainuser.ReconstructAppUser(userID, orgID, loginID, hashed, true)
	require.NoError(t, gateway.NewAppUserRepository(db).Save(ctx, user))

	return credentials{organizationName: org.Name(), loginID: string(loginID)}
}

func login(t *testing.T, router *gin.Engine, creds credentials, tokenDelivery string) *httptest.ResponseRecorder {
	t.Helper()

	body := `{"loginId":"` + creds.loginID + `","password":"` + testPassword + `","organizationName":"` + creds.organizationName + `"}`
	req, err := http.NewRequestWithContext(context.Background(), http.MethodPost, "/api/v1/auth/authenticate", strings.NewReader(body))
	require.NoError(t, err)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Token-Delivery", tokenDelivery)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	require.Equal(t, http.StatusOK, w.Code)

	return w
}

func loginForAccessToken(t *testing.T, router *gin.Engine, creds credentials) string {
	t.Helper()

	w := login(t, router, creds, "json")
	var resp api.AuthenticateResponse
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	require.NotNil(t, resp.AccessToken)

	return *resp.AccessToken
}

func loginForSessionCookie(t *testing.T, router *gin.Engine, creds credentials) *http.Cookie {
	t.Helper()

	w := login(t, router, creds, "cookie")
	cookies := w.Result().Cookies()
	require.Len(t, cookies, 1)

	return cookies[0]
}

func serveAuthorized(t *testing.T, router *gin.Engine, r route, body string, authorize func(*http.Request)) *httptest.ResponseRecorder {
	t.Helper()

	req, err := http.NewRequestWithContext(context.Background(), r.method, r.pattern, strings.NewReader(body))
	require.NoError(t, err)
	req.Header.Set("Content-Type", "application/json")
	authorize(req)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	return w
}

func bearer(token string) func(*http.Request) {
	return func(req *http.Request) { req.Header.Set("Authorization", "Bearer "+token) }
}

func sessionCookie(cookie *http.Cookie) func(*http.Request) {
	return func(req *http.Request) { req.AddCookie(cookie) }
}

func Test_Initialize_shouldRejectAccessToken_whenAnotherInstanceRevokedIt(t *testing.T) {
	t.Parallel()

	// given
	routerA := setupRouter(t)
	routerB := setupRouter(t)
	token := loginForAccessToken(t, routerA, seedUser(t))
	require.Equal(t, http.StatusOK, serveAuthorized(t, routerB, meRoute, "", bearer(token)).Code)

	// when
	revoked := serveAuthorized(t, routerA, revokeRoute, `{"token":"`+token+`"}`, bearer(token))
	require.Equal(t, http.StatusNoContent, revoked.Code)
	w := serveAuthorized(t, routerB, meRoute, "", bearer(token))

	// then
	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func Test_Initialize_shouldRejectSessionToken_whenAnotherInstanceLoggedOut(t *testing.T) {
	t.Parallel()

	// given
	routerA := setupRouter(t)
	routerB := setupRouter(t)
	cookie := loginForSessionCookie(t, routerA, seedUser(t))
	require.Equal(t, http.StatusOK, serveAuthorized(t, routerB, meRoute, "", sessionCookie(cookie)).Code)

	// when
	loggedOut := serveAuthorized(t, routerA, logoutRoute, "", sessionCookie(cookie))
	require.Equal(t, http.StatusNoContent, loggedOut.Code)
	w := serveAuthorized(t, routerB, meRoute, "", sessionCookie(cookie))

	// then
	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func Test_Initialize_shouldRejectAccessToken_whenWhitelistSizeIsExceededByLaterLogin(t *testing.T) {
	t.Parallel()

	// given
	router := setupRouter(t)
	creds := seedUser(t)
	oldToken := loginForAccessToken(t, router, creds)
	require.Equal(t, http.StatusOK, serveAuthorized(t, router, meRoute, "", bearer(oldToken)).Code)

	// when
	loginForAccessToken(t, router, creds)
	w := serveAuthorized(t, router, meRoute, "", bearer(oldToken))

	// then
	assert.Equal(t, http.StatusUnauthorized, w.Code)
}
