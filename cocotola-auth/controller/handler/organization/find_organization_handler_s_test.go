package organization_test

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

func Test_FindOrganizationHandler_FindOrganization_shouldReturn200_whenOrganizationExists(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	// given
	org := domain.ReconstructOrganization(fixtureOrgID, "test-org", 100, 50)
	orgFinder := NewMockFinder(t)
	orgFinder.On("FindByName", mock.Anything, "test-org").Return(org, nil)
	r := initOrgRouter(ctx, t, orgFinder, fakeAuthMiddleware(fixtureAppUserID, "user42", "test-org"))
	w := httptest.NewRecorder()

	// when
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "/api/v1/auth/organization?name=test-org", nil)
	require.NoError(t, err)
	r.ServeHTTP(w, req)
	respBytes := readBytes(t, w.Body)

	// then
	assert.Equal(t, http.StatusOK, w.Code)

	var resp authapi.FindOrganizationResponse
	decodeJSON(t, respBytes, &resp)
	assert.Equal(t, fixtureOrgID.String(), resp.ID.String())
	assert.Equal(t, "test-org", resp.Name)
}

func Test_FindOrganizationHandler_FindOrganization_shouldReturn400_whenNameMissing(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	// given
	orgFinder := NewMockFinder(t)
	r := initOrgRouter(ctx, t, orgFinder, fakeAuthMiddleware(fixtureAppUserID, "user42", "test-org"))
	w := httptest.NewRecorder()

	// when
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "/api/v1/auth/organization", nil)
	require.NoError(t, err)
	r.ServeHTTP(w, req)
	respBytes := readBytes(t, w.Body)

	// then
	assert.Equal(t, http.StatusBadRequest, w.Code)
	validateErrorResponse(t, respBytes, "bad_request", "name query parameter is required")
}

func Test_FindOrganizationHandler_FindOrganization_shouldReturn404_whenOrganizationNotFound(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	// given
	orgFinder := NewMockFinder(t)
	orgFinder.On("FindByName", mock.Anything, "nonexistent").Return(nil, domain.ErrOrganizationNotFound)
	r := initOrgRouter(ctx, t, orgFinder, fakeAuthMiddleware(fixtureAppUserID, "user42", "test-org"))
	w := httptest.NewRecorder()

	// when
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "/api/v1/auth/organization?name=nonexistent", nil)
	require.NoError(t, err)
	r.ServeHTTP(w, req)
	respBytes := readBytes(t, w.Body)

	// then
	assert.Equal(t, http.StatusNotFound, w.Code)
	validateErrorResponse(t, respBytes, "organization_not_found", "organization not found")
}
