package auth_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/mocoarow/cocotola-1.26/cocotola-auth/domain"
	domaintoken "github.com/mocoarow/cocotola-1.26/cocotola-auth/domain/token"
	authservice "github.com/mocoarow/cocotola-1.26/cocotola-auth/service/auth"
	authusecase "github.com/mocoarow/cocotola-1.26/cocotola-auth/usecase/auth"
	libversioned "github.com/mocoarow/cocotola-1.26/cocotola-lib/domain/versioned"
	"github.com/mocoarow/cocotola-1.26/cocotola-lib/usecase/occ"
)

const (
	refreshFixtureOpaqueInput = "raw-refresh-value"
	refreshFixtureTokenID     = "refresh-token-id"
	refreshFixtureTTL         = 7 * 24 * time.Hour
	refreshFixtureMaxTTL      = 90 * 24 * time.Hour
)

var refreshFixtureNow = time.Date(2025, 6, 1, 12, 0, 0, 0, time.UTC)

type refreshAccessTokenMocks struct {
	refreshRepo      *MockRefreshTokenRepository
	refreshWhitelist *MockWhitelistRepository
	accessRepo       *MockAccessTokenRepository
	accessWhitelist  *MockWhitelistRepository
	jwt              *MockJWTManager
	cache            *MockTokenCache
	orgFinder        *MockOrganizationFinder
	ensurer          *mockprivateSpaceEnsurer
}

// newRefreshAccessTokenMocks returns mocks that accept the private space step, for tests about the tokens.
func newRefreshAccessTokenMocks(t *testing.T) refreshAccessTokenMocks {
	t.Helper()
	m := newRefreshAccessTokenMocksWithoutPrivateSpace(t)
	m.orgFinder.On("FindByName", mock.Anything, fixtureOrgName).
		Return(domain.ReconstructOrganization(fixtureOrgID, fixtureOrgName, 100, 50), nil).Maybe()
	m.ensurer.On("EnsurePrivateSpace", mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return(nil).Maybe()
	return m
}

func newRefreshAccessTokenMocksWithoutPrivateSpace(t *testing.T) refreshAccessTokenMocks {
	t.Helper()
	return refreshAccessTokenMocks{
		refreshRepo:      NewMockRefreshTokenRepository(t),
		refreshWhitelist: NewMockWhitelistRepository(t),
		accessRepo:       NewMockAccessTokenRepository(t),
		accessWhitelist:  NewMockWhitelistRepository(t),
		jwt:              NewMockJWTManager(t),
		cache:            NewMockTokenCache(t),
		orgFinder:        NewMockOrganizationFinder(t),
		ensurer:          newMockprivateSpaceEnsurer(t),
	}
}

func newRefreshFixtureToken(createdAt time.Time, expiresAt time.Time, revokedAt *time.Time) *domaintoken.RefreshToken {
	return domaintoken.ReconstructRefreshToken(refreshFixtureTokenID, fixtureAppUserID, domain.LoginID(fixtureLoginID), fixtureOrgName,
		domaintoken.HashToken(refreshFixtureOpaqueInput), createdAt, expiresAt, revokedAt)
}

func newActiveRefreshFixtureToken() *domaintoken.RefreshToken {
	return newRefreshFixtureToken(refreshFixtureNow.Add(-time.Hour), refreshFixtureNow.Add(time.Hour), nil)
}

func newRevokedRefreshFixtureToken() *domaintoken.RefreshToken {
	revokedAt := refreshFixtureNow.Add(-time.Minute)
	return newRefreshFixtureToken(refreshFixtureNow.Add(-time.Hour), refreshFixtureNow.Add(time.Hour), &revokedAt)
}

func (m refreshAccessTokenMocks) givenRefreshTokenFound(newToken func() *domaintoken.RefreshToken) *mock.Call {
	return m.refreshRepo.On("FindByTokenHash", mock.Anything, string(domaintoken.HashToken(refreshFixtureOpaqueInput))).
		Return(func(context.Context, string) *domaintoken.RefreshToken { return newToken() }, nil)
}

func (m refreshAccessTokenMocks) givenRefreshTokenWhitelisted(t *testing.T) {
	t.Helper()
	m.refreshWhitelist.On("FindByUserID", mock.Anything, fixtureAppUserID).Return(newRefreshFixtureWhitelist(t), nil)
}

func newRefreshFixtureWhitelist(t *testing.T) *domaintoken.Whitelist {
	t.Helper()
	return newTestWhitelist(t, domaintoken.WhitelistEntry{ID: refreshFixtureTokenID, TouchedAt: refreshFixtureNow.Add(-time.Hour)})
}

func (m refreshAccessTokenMocks) givenRefreshTokenWhitelistTouched() {
	m.refreshWhitelist.On("Save", mock.Anything, mock.AnythingOfType("*token.Whitelist")).Return(nil)
}

func (m refreshAccessTokenMocks) givenUsableRefreshTokenExtended(t *testing.T) {
	t.Helper()
	m.givenRefreshTokenFound(newActiveRefreshFixtureToken)
	m.givenRefreshTokenWhitelisted(t)
	m.refreshRepo.On("Save", mock.Anything, mock.AnythingOfType("*token.RefreshToken")).Return(nil)
	m.givenRefreshTokenWhitelistTouched()
}

func (m refreshAccessTokenMocks) givenRefreshTokenEvictedBeforeTouch(t *testing.T) {
	t.Helper()
	m.givenRefreshTokenFound(newActiveRefreshFixtureToken)
	m.refreshWhitelist.On("FindByUserID", mock.Anything, fixtureAppUserID).Return(newRefreshFixtureWhitelist(t), nil).Once()
	m.refreshWhitelist.On("FindByUserID", mock.Anything, fixtureAppUserID).Return(newTestWhitelist(t), nil)
	m.refreshRepo.On("Save", mock.Anything, mock.AnythingOfType("*token.RefreshToken")).Return(nil)
}

func (m refreshAccessTokenMocks) captureSavedRefreshWhitelist(t *testing.T) *domaintoken.Whitelist {
	t.Helper()
	saved := new(domaintoken.Whitelist)
	m.refreshWhitelist.On("Save", mock.Anything, mock.AnythingOfType("*token.Whitelist")).
		Run(func(args mock.Arguments) {
			w, ok := args.Get(1).(*domaintoken.Whitelist)
			require.True(t, ok, "second arg must be *Whitelist")
			*saved = *w
		}).
		Return(nil)
	return saved
}

func (m refreshAccessTokenMocks) givenAccessTokenIssued(t *testing.T) {
	t.Helper()
	expectJWTCreated(t, m.jwt)
	m.accessRepo.On("Save", mock.Anything, mock.AnythingOfType("*token.AccessToken")).Return(nil)
	m.cache.On("SetAccessToken", mock.AnythingOfType("string"), mock.AnythingOfType("*token.AccessToken")).Return()
	m.accessWhitelist.On("FindByUserID", mock.Anything, fixtureAppUserID).Return(newTestWhitelist(t), nil)
	m.accessWhitelist.On("Save", mock.Anything, mock.AnythingOfType("*token.Whitelist")).Return(nil)
}

func (m refreshAccessTokenMocks) captureSavedRefreshToken(t *testing.T) *domaintoken.RefreshToken {
	t.Helper()
	saved := new(domaintoken.RefreshToken)
	m.refreshRepo.On("Save", mock.Anything, mock.AnythingOfType("*token.RefreshToken")).
		Run(func(args mock.Arguments) {
			tk, ok := args.Get(1).(*domaintoken.RefreshToken)
			require.True(t, ok, "second arg must be *RefreshToken")
			*saved = *tk
		}).
		Return(nil)
	return saved
}

func (m refreshAccessTokenMocks) captureSavedAccessToken(t *testing.T) *domaintoken.AccessToken {
	t.Helper()
	saved := new(domaintoken.AccessToken)
	m.accessRepo.On("Save", mock.Anything, mock.AnythingOfType("*token.AccessToken")).
		Run(func(args mock.Arguments) {
			tk, ok := args.Get(1).(*domaintoken.AccessToken)
			require.True(t, ok, "second arg must be *AccessToken")
			*saved = *tk
		}).
		Return(nil)
	return saved
}

func (m refreshAccessTokenMocks) captureSavedAccessWhitelist(t *testing.T) *domaintoken.Whitelist {
	t.Helper()
	saved := new(domaintoken.Whitelist)
	m.accessWhitelist.On("Save", mock.Anything, mock.AnythingOfType("*token.Whitelist")).
		Run(func(args mock.Arguments) {
			w, ok := args.Get(1).(*domaintoken.Whitelist)
			require.True(t, ok, "second arg must be *Whitelist")
			*saved = *w
		}).
		Return(nil)
	return saved
}

func (m refreshAccessTokenMocks) newCommand() *authusecase.RefreshAccessTokenCommand {
	return authusecase.NewRefreshAccessTokenCommand(m.refreshRepo, m.accessRepo, m.refreshWhitelist, m.accessWhitelist, m.jwt, m.cache, m.orgFinder, m.ensurer, authusecase.UsecaseConfig{
		AccessTokenTTLMin:     15,
		RefreshTokenTTLMin:    int(refreshFixtureTTL / time.Minute),
		RefreshTokenMaxTTLMin: int(refreshFixtureMaxTTL / time.Minute),
		TokenWhitelistSize:    fixtureWhitelistSize,
		ClockFunc:             func() time.Time { return refreshFixtureNow },
	})
}

func newRefreshAccessTokenInput(t *testing.T) *authservice.RefreshAccessTokenInput {
	t.Helper()
	input, err := authservice.NewRefreshAccessTokenInput(refreshFixtureOpaqueInput)
	require.NoError(t, err)
	return input
}

func Test_RefreshAccessTokenCommand_RefreshAccessToken_shouldSaveWhitelistContainingIssuedAccessToken_whenRefreshTokenIsValid(t *testing.T) {
	t.Parallel()

	// given
	m := newRefreshAccessTokenMocks(t)
	m.givenUsableRefreshTokenExtended(t)
	expectJWTCreated(t, m.jwt)
	m.cache.On("SetAccessToken", mock.AnythingOfType("string"), mock.AnythingOfType("*token.AccessToken")).Return()
	m.accessWhitelist.On("FindByUserID", mock.Anything, fixtureAppUserID).Return(newTestWhitelist(t), nil)
	savedAccess := m.captureSavedAccessToken(t)
	saved := m.captureSavedAccessWhitelist(t)

	// when
	_, err := m.newCommand().RefreshAccessToken(context.Background(), newRefreshAccessTokenInput(t))

	// then
	require.NoError(t, err)
	assert.Equal(t, []domaintoken.WhitelistEntry{{ID: savedAccess.ID(), TouchedAt: refreshFixtureNow}}, saved.Entries())
}

func Test_RefreshAccessTokenCommand_RefreshAccessToken_shouldEvictOldestEntry_whenAccessTokenWhitelistIsFull(t *testing.T) {
	t.Parallel()

	// given
	m := newRefreshAccessTokenMocks(t)
	m.givenUsableRefreshTokenExtended(t)
	expectJWTCreated(t, m.jwt)
	m.cache.On("SetAccessToken", mock.AnythingOfType("string"), mock.AnythingOfType("*token.AccessToken")).Return()
	m.accessWhitelist.On("FindByUserID", mock.Anything, fixtureAppUserID).Return(fullTestWhitelist(t, refreshFixtureNow), nil)
	savedAccess := m.captureSavedAccessToken(t)
	saved := m.captureSavedAccessWhitelist(t)

	// when
	_, err := m.newCommand().RefreshAccessToken(context.Background(), newRefreshAccessTokenInput(t))

	// then
	require.NoError(t, err)
	assert.Equal(t, []string{"newer", savedAccess.ID()}, whitelistEntryIDs(saved))
}

func Test_RefreshAccessTokenCommand_RefreshAccessToken_shouldReturnError_whenAccessTokenWhitelistSaveFails(t *testing.T) {
	t.Parallel()

	// given
	m := newRefreshAccessTokenMocks(t)
	m.givenUsableRefreshTokenExtended(t)
	expectJWTCreated(t, m.jwt)
	m.cache.On("SetAccessToken", mock.AnythingOfType("string"), mock.AnythingOfType("*token.AccessToken")).Return()
	m.accessWhitelist.On("FindByUserID", mock.Anything, fixtureAppUserID).Return(newTestWhitelist(t), nil)
	saveErr := errors.New("whitelist save failed")
	m.accessRepo.On("Save", mock.Anything, mock.AnythingOfType("*token.AccessToken")).Return(nil)
	m.accessWhitelist.On("Save", mock.Anything, mock.AnythingOfType("*token.Whitelist")).Return(saveErr)

	// when
	_, err := m.newCommand().RefreshAccessToken(context.Background(), newRefreshAccessTokenInput(t))

	// then
	require.ErrorIs(t, err, saveErr)
}

func Test_RefreshAccessTokenCommand_RefreshAccessToken_shouldExtendRefreshTokenExpiry_whenRefreshTokenIsValid(t *testing.T) {
	t.Parallel()

	// given
	m := newRefreshAccessTokenMocks(t)
	m.givenRefreshTokenFound(newActiveRefreshFixtureToken)
	m.givenRefreshTokenWhitelisted(t)
	saved := m.captureSavedRefreshToken(t)
	m.givenRefreshTokenWhitelistTouched()
	m.givenAccessTokenIssued(t)

	// when
	_, err := m.newCommand().RefreshAccessToken(context.Background(), newRefreshAccessTokenInput(t))

	// then
	require.NoError(t, err)
	assert.Equal(t, refreshFixtureNow.Add(refreshFixtureTTL), saved.ExpiresAt())
}

func Test_RefreshAccessTokenCommand_RefreshAccessToken_shouldCapRefreshTokenExpiryAtAbsoluteMax_whenSlidingExceedsMax(t *testing.T) {
	t.Parallel()

	// given
	m := newRefreshAccessTokenMocks(t)
	createdAt := refreshFixtureNow.Add(-refreshFixtureMaxTTL + 24*time.Hour)
	m.givenRefreshTokenFound(func() *domaintoken.RefreshToken {
		return newRefreshFixtureToken(createdAt, refreshFixtureNow.Add(time.Hour), nil)
	})
	m.givenRefreshTokenWhitelisted(t)
	saved := m.captureSavedRefreshToken(t)
	m.givenRefreshTokenWhitelistTouched()
	m.givenAccessTokenIssued(t)

	// when
	_, err := m.newCommand().RefreshAccessToken(context.Background(), newRefreshAccessTokenInput(t))

	// then
	require.NoError(t, err)
	assert.Equal(t, createdAt.Add(refreshFixtureMaxTTL), saved.ExpiresAt())
}

func Test_RefreshAccessTokenCommand_RefreshAccessToken_shouldReturnErrSessionExpired_whenRefreshTokenIsAbsoluteExpired(t *testing.T) {
	t.Parallel()

	// given
	m := newRefreshAccessTokenMocks(t)
	m.givenRefreshTokenFound(func() *domaintoken.RefreshToken {
		return newRefreshFixtureToken(refreshFixtureNow.Add(-refreshFixtureMaxTTL-time.Second), refreshFixtureNow.Add(time.Hour), nil)
	})
	m.givenRefreshTokenWhitelisted(t)

	// when
	_, err := m.newCommand().RefreshAccessToken(context.Background(), newRefreshAccessTokenInput(t))

	// then
	require.ErrorIs(t, err, domain.ErrSessionExpired)
}

func Test_RefreshAccessTokenCommand_RefreshAccessToken_shouldReturnErrSessionExpired_whenRefreshTokenIsExpired(t *testing.T) {
	t.Parallel()

	// given
	m := newRefreshAccessTokenMocks(t)
	m.givenRefreshTokenFound(func() *domaintoken.RefreshToken {
		return newRefreshFixtureToken(refreshFixtureNow.Add(-time.Hour), refreshFixtureNow.Add(-time.Second), nil)
	})
	m.givenRefreshTokenWhitelisted(t)

	// when
	_, err := m.newCommand().RefreshAccessToken(context.Background(), newRefreshAccessTokenInput(t))

	// then
	require.ErrorIs(t, err, domain.ErrSessionExpired)
}

func Test_RefreshAccessTokenCommand_RefreshAccessToken_shouldReturnErrTokenRevoked_whenRefreshTokenIsRevoked(t *testing.T) {
	t.Parallel()

	// given
	m := newRefreshAccessTokenMocks(t)
	m.givenRefreshTokenFound(newRevokedRefreshFixtureToken)
	m.givenRefreshTokenWhitelisted(t)

	// when
	_, err := m.newCommand().RefreshAccessToken(context.Background(), newRefreshAccessTokenInput(t))

	// then
	require.ErrorIs(t, err, domain.ErrTokenRevoked)
}

func Test_RefreshAccessTokenCommand_RefreshAccessToken_shouldReturnErrTokenNotFound_whenRefreshTokenIsNotWhitelisted(t *testing.T) {
	t.Parallel()

	// given
	m := newRefreshAccessTokenMocks(t)
	m.givenRefreshTokenFound(newActiveRefreshFixtureToken)
	m.refreshWhitelist.On("FindByUserID", mock.Anything, fixtureAppUserID).Return(newTestWhitelist(t), nil)

	// when
	_, err := m.newCommand().RefreshAccessToken(context.Background(), newRefreshAccessTokenInput(t))

	// then
	require.ErrorIs(t, err, domain.ErrTokenNotFound)
}

func Test_RefreshAccessTokenCommand_RefreshAccessToken_shouldNotExtendRefreshToken_whenRefreshTokenIsNotWhitelisted(t *testing.T) {
	t.Parallel()

	// given
	m := newRefreshAccessTokenMocks(t)
	m.givenRefreshTokenFound(newActiveRefreshFixtureToken)
	m.refreshWhitelist.On("FindByUserID", mock.Anything, fixtureAppUserID).Return(newTestWhitelist(t), nil)

	// when
	_, _ = m.newCommand().RefreshAccessToken(context.Background(), newRefreshAccessTokenInput(t))

	// then
	m.refreshRepo.AssertNotCalled(t, "Save", mock.Anything, mock.Anything)
}

func Test_RefreshAccessTokenCommand_RefreshAccessToken_shouldNotIssueAccessToken_whenRefreshTokenIsNotWhitelisted(t *testing.T) {
	t.Parallel()

	// given
	m := newRefreshAccessTokenMocks(t)
	m.givenRefreshTokenFound(newActiveRefreshFixtureToken)
	m.refreshWhitelist.On("FindByUserID", mock.Anything, fixtureAppUserID).Return(newTestWhitelist(t), nil)

	// when
	_, _ = m.newCommand().RefreshAccessToken(context.Background(), newRefreshAccessTokenInput(t))

	// then
	m.accessRepo.AssertNotCalled(t, "Save", mock.Anything, mock.Anything)
}

func Test_RefreshAccessTokenCommand_RefreshAccessToken_shouldRereadRefreshToken_whenRefreshTokenSaveConflicts(t *testing.T) {
	t.Parallel()

	// given
	m := newRefreshAccessTokenMocks(t)
	m.givenRefreshTokenFound(newActiveRefreshFixtureToken)
	m.givenRefreshTokenWhitelisted(t)
	m.refreshRepo.On("Save", mock.Anything, mock.AnythingOfType("*token.RefreshToken")).Return(libversioned.ErrConcurrentModification).Once()
	m.refreshRepo.On("Save", mock.Anything, mock.AnythingOfType("*token.RefreshToken")).Return(nil)
	m.givenRefreshTokenWhitelistTouched()
	m.givenAccessTokenIssued(t)

	// when
	_, _ = m.newCommand().RefreshAccessToken(context.Background(), newRefreshAccessTokenInput(t))

	// then
	m.refreshRepo.AssertNumberOfCalls(t, "FindByTokenHash", 2)
}

func Test_RefreshAccessTokenCommand_RefreshAccessToken_shouldReturnOutput_whenRefreshTokenSaveConflictsOnce(t *testing.T) {
	t.Parallel()

	// given
	m := newRefreshAccessTokenMocks(t)
	m.givenRefreshTokenFound(newActiveRefreshFixtureToken)
	m.givenRefreshTokenWhitelisted(t)
	m.refreshRepo.On("Save", mock.Anything, mock.AnythingOfType("*token.RefreshToken")).Return(libversioned.ErrConcurrentModification).Once()
	m.refreshRepo.On("Save", mock.Anything, mock.AnythingOfType("*token.RefreshToken")).Return(nil)
	m.givenRefreshTokenWhitelistTouched()
	m.givenAccessTokenIssued(t)

	// when
	output, err := m.newCommand().RefreshAccessToken(context.Background(), newRefreshAccessTokenInput(t))

	// then
	require.NoError(t, err)
	assert.Equal(t, fixtureJWT, output.AccessToken)
}

func Test_RefreshAccessTokenCommand_RefreshAccessToken_shouldReturnErrConcurrentModification_whenRefreshTokenSaveAlwaysConflicts(t *testing.T) {
	t.Parallel()

	// given
	m := newRefreshAccessTokenMocks(t)
	m.givenRefreshTokenFound(newActiveRefreshFixtureToken)
	m.givenRefreshTokenWhitelisted(t)
	m.refreshRepo.On("Save", mock.Anything, mock.AnythingOfType("*token.RefreshToken")).Return(libversioned.ErrConcurrentModification)

	// when
	_, err := m.newCommand().RefreshAccessToken(context.Background(), newRefreshAccessTokenInput(t))

	// then
	require.ErrorIs(t, err, libversioned.ErrConcurrentModification)
}

func Test_RefreshAccessTokenCommand_RefreshAccessToken_shouldStopRetrying_whenRefreshTokenSaveAttemptsAreExhausted(t *testing.T) {
	t.Parallel()

	// given
	m := newRefreshAccessTokenMocks(t)
	m.givenRefreshTokenFound(newActiveRefreshFixtureToken)
	m.givenRefreshTokenWhitelisted(t)
	m.refreshRepo.On("Save", mock.Anything, mock.AnythingOfType("*token.RefreshToken")).Return(libversioned.ErrConcurrentModification)

	// when
	_, _ = m.newCommand().RefreshAccessToken(context.Background(), newRefreshAccessTokenInput(t))

	// then
	m.refreshRepo.AssertNumberOfCalls(t, "Save", occ.MaxAttempts)
}

func (m refreshAccessTokenMocks) givenRefreshTokenRevokedConcurrently(t *testing.T) {
	t.Helper()
	m.givenRefreshTokenFound(newActiveRefreshFixtureToken).Once()
	m.givenRefreshTokenFound(newRevokedRefreshFixtureToken)
	m.givenRefreshTokenWhitelisted(t)
	m.refreshRepo.On("Save", mock.Anything, mock.AnythingOfType("*token.RefreshToken")).Return(libversioned.ErrConcurrentModification).Once()
}

func Test_RefreshAccessTokenCommand_RefreshAccessToken_shouldReturnErrTokenRevoked_whenRereadRefreshTokenIsRevoked(t *testing.T) {
	t.Parallel()

	// given
	m := newRefreshAccessTokenMocks(t)
	m.givenRefreshTokenRevokedConcurrently(t)

	// when
	_, err := m.newCommand().RefreshAccessToken(context.Background(), newRefreshAccessTokenInput(t))

	// then
	require.ErrorIs(t, err, domain.ErrTokenRevoked)
}

func Test_RefreshAccessTokenCommand_RefreshAccessToken_shouldNotIssueAccessToken_whenRereadRefreshTokenIsRevoked(t *testing.T) {
	t.Parallel()

	// given
	m := newRefreshAccessTokenMocks(t)
	m.givenRefreshTokenRevokedConcurrently(t)

	// when
	_, _ = m.newCommand().RefreshAccessToken(context.Background(), newRefreshAccessTokenInput(t))

	// then
	m.accessRepo.AssertNotCalled(t, "Save", mock.Anything, mock.Anything)
}

func Test_RefreshAccessTokenCommand_RefreshAccessToken_shouldReturnError_whenRefreshTokenSaveFails(t *testing.T) {
	t.Parallel()

	// given
	m := newRefreshAccessTokenMocks(t)
	m.givenRefreshTokenFound(newActiveRefreshFixtureToken)
	m.givenRefreshTokenWhitelisted(t)
	m.refreshRepo.On("Save", mock.Anything, mock.AnythingOfType("*token.RefreshToken")).Return(errAuthStorage)

	// when
	_, err := m.newCommand().RefreshAccessToken(context.Background(), newRefreshAccessTokenInput(t))

	// then
	require.ErrorIs(t, err, errAuthStorage)
}

func Test_RefreshAccessTokenCommand_RefreshAccessToken_shouldNotSaveAccessToken_whenRefreshTokenSaveFails(t *testing.T) {
	t.Parallel()

	// given
	m := newRefreshAccessTokenMocks(t)
	m.givenRefreshTokenFound(newActiveRefreshFixtureToken)
	m.givenRefreshTokenWhitelisted(t)
	m.refreshRepo.On("Save", mock.Anything, mock.AnythingOfType("*token.RefreshToken")).Return(errAuthStorage)

	// when
	_, _ = m.newCommand().RefreshAccessToken(context.Background(), newRefreshAccessTokenInput(t))

	// then
	m.accessRepo.AssertNotCalled(t, "Save", mock.Anything, mock.Anything)
}

func Test_RefreshAccessTokenCommand_RefreshAccessToken_shouldNotTouchRefreshTokenWhitelist_whenRefreshTokenSaveFails(t *testing.T) {
	t.Parallel()

	// given
	m := newRefreshAccessTokenMocks(t)
	m.givenRefreshTokenFound(newActiveRefreshFixtureToken)
	m.givenRefreshTokenWhitelisted(t)
	m.refreshRepo.On("Save", mock.Anything, mock.AnythingOfType("*token.RefreshToken")).Return(errAuthStorage)

	// when
	_, _ = m.newCommand().RefreshAccessToken(context.Background(), newRefreshAccessTokenInput(t))

	// then
	m.refreshWhitelist.AssertNotCalled(t, "Save", mock.Anything, mock.Anything)
}

func Test_RefreshAccessTokenCommand_RefreshAccessToken_shouldReturnError_whenRefreshTokenWhitelistFindFailsBeforeExtend(t *testing.T) {
	t.Parallel()

	// given
	m := newRefreshAccessTokenMocks(t)
	m.givenRefreshTokenFound(newActiveRefreshFixtureToken)
	m.refreshWhitelist.On("FindByUserID", mock.Anything, fixtureAppUserID).Return(nil, errAuthStorage)

	// when
	_, err := m.newCommand().RefreshAccessToken(context.Background(), newRefreshAccessTokenInput(t))

	// then
	require.ErrorIs(t, err, errAuthStorage)
}

func (m refreshAccessTokenMocks) givenRefreshTokenWhitelistFindFailsOnTouch(t *testing.T) {
	t.Helper()
	m.givenRefreshTokenFound(newActiveRefreshFixtureToken)
	m.refreshWhitelist.On("FindByUserID", mock.Anything, fixtureAppUserID).Return(newRefreshFixtureWhitelist(t), nil).Once()
	m.refreshWhitelist.On("FindByUserID", mock.Anything, fixtureAppUserID).Return(nil, errAuthStorage)
	m.refreshRepo.On("Save", mock.Anything, mock.AnythingOfType("*token.RefreshToken")).Return(nil)
}

func Test_RefreshAccessTokenCommand_RefreshAccessToken_shouldReturnError_whenRefreshTokenWhitelistFindFailsOnTouch(t *testing.T) {
	t.Parallel()

	// given
	m := newRefreshAccessTokenMocks(t)
	m.givenRefreshTokenWhitelistFindFailsOnTouch(t)

	// when
	_, err := m.newCommand().RefreshAccessToken(context.Background(), newRefreshAccessTokenInput(t))

	// then
	require.ErrorIs(t, err, errAuthStorage)
}

func Test_RefreshAccessTokenCommand_RefreshAccessToken_shouldNotSaveAccessToken_whenRefreshTokenWhitelistFindFailsOnTouch(t *testing.T) {
	t.Parallel()

	// given
	m := newRefreshAccessTokenMocks(t)
	m.givenRefreshTokenWhitelistFindFailsOnTouch(t)

	// when
	_, _ = m.newCommand().RefreshAccessToken(context.Background(), newRefreshAccessTokenInput(t))

	// then
	m.accessRepo.AssertNotCalled(t, "Save", mock.Anything, mock.Anything)
}

func Test_RefreshAccessTokenCommand_RefreshAccessToken_shouldTouchRefreshTokenWhitelistEntryAtNow_whenRefreshTokenIsExtended(t *testing.T) {
	t.Parallel()

	// given
	m := newRefreshAccessTokenMocks(t)
	m.givenRefreshTokenFound(newActiveRefreshFixtureToken)
	m.givenRefreshTokenWhitelisted(t)
	m.refreshRepo.On("Save", mock.Anything, mock.AnythingOfType("*token.RefreshToken")).Return(nil)
	saved := m.captureSavedRefreshWhitelist(t)
	m.givenAccessTokenIssued(t)

	// when
	_, err := m.newCommand().RefreshAccessToken(context.Background(), newRefreshAccessTokenInput(t))

	// then
	require.NoError(t, err)
	assert.Equal(t, []domaintoken.WhitelistEntry{{ID: refreshFixtureTokenID, TouchedAt: refreshFixtureNow}}, saved.Entries())
}

func Test_RefreshAccessTokenCommand_RefreshAccessToken_shouldReturnErrTokenNotFound_whenRefreshTokenIsEvictedBeforeTouch(t *testing.T) {
	t.Parallel()

	// given
	m := newRefreshAccessTokenMocks(t)
	m.givenRefreshTokenEvictedBeforeTouch(t)

	// when
	_, err := m.newCommand().RefreshAccessToken(context.Background(), newRefreshAccessTokenInput(t))

	// then
	require.ErrorIs(t, err, domain.ErrTokenNotFound)
}

func Test_RefreshAccessTokenCommand_RefreshAccessToken_shouldNotSaveAccessToken_whenRefreshTokenIsEvictedBeforeTouch(t *testing.T) {
	t.Parallel()

	// given
	m := newRefreshAccessTokenMocks(t)
	m.givenRefreshTokenEvictedBeforeTouch(t)

	// when
	_, _ = m.newCommand().RefreshAccessToken(context.Background(), newRefreshAccessTokenInput(t))

	// then
	m.accessRepo.AssertNotCalled(t, "Save", mock.Anything, mock.Anything)
}

func (m refreshAccessTokenMocks) givenRefreshTokenWhitelistSaveFails(t *testing.T) {
	t.Helper()
	m.givenRefreshTokenFound(newActiveRefreshFixtureToken)
	m.givenRefreshTokenWhitelisted(t)
	m.refreshRepo.On("Save", mock.Anything, mock.AnythingOfType("*token.RefreshToken")).Return(nil)
	m.refreshWhitelist.On("Save", mock.Anything, mock.AnythingOfType("*token.Whitelist")).Return(errAuthStorage)
}

func Test_RefreshAccessTokenCommand_RefreshAccessToken_shouldReturnError_whenRefreshTokenWhitelistSaveFails(t *testing.T) {
	t.Parallel()

	// given
	m := newRefreshAccessTokenMocks(t)
	m.givenRefreshTokenWhitelistSaveFails(t)

	// when
	_, err := m.newCommand().RefreshAccessToken(context.Background(), newRefreshAccessTokenInput(t))

	// then
	require.ErrorIs(t, err, errAuthStorage)
}

func Test_RefreshAccessTokenCommand_RefreshAccessToken_shouldNotSaveAccessToken_whenRefreshTokenWhitelistSaveFails(t *testing.T) {
	t.Parallel()

	// given
	m := newRefreshAccessTokenMocks(t)
	m.givenRefreshTokenWhitelistSaveFails(t)

	// when
	_, _ = m.newCommand().RefreshAccessToken(context.Background(), newRefreshAccessTokenInput(t))

	// then
	m.accessRepo.AssertNotCalled(t, "Save", mock.Anything, mock.Anything)
}

func Test_RefreshAccessTokenCommand_RefreshAccessToken_shouldEnsurePrivateSpaceOfTokenUser_whenRefreshTokenIsValid(t *testing.T) {
	t.Parallel()

	// given
	m := newRefreshAccessTokenMocksWithoutPrivateSpace(t)
	m.givenUsableRefreshTokenExtended(t)
	m.givenAccessTokenIssued(t)
	m.orgFinder.On("FindByName", mock.Anything, fixtureOrgName).Return(domain.ReconstructOrganization(fixtureOrgID, fixtureOrgName, 100, 50), nil)
	m.ensurer.On("EnsurePrivateSpace", mock.Anything, fixtureOrgID, fixtureAppUserID, fixtureLoginID).Return(nil).Once()

	// when
	_, err := m.newCommand().RefreshAccessToken(context.Background(), newRefreshAccessTokenInput(t))

	// then
	require.NoError(t, err)
}

func Test_RefreshAccessTokenCommand_RefreshAccessToken_shouldReturnError_whenOrganizationLookupFails(t *testing.T) {
	t.Parallel()

	// given
	m := newRefreshAccessTokenMocksWithoutPrivateSpace(t)
	m.givenUsableRefreshTokenExtended(t)
	m.orgFinder.On("FindByName", mock.Anything, fixtureOrgName).Return(nil, errAuthStorage)

	// when
	_, err := m.newCommand().RefreshAccessToken(context.Background(), newRefreshAccessTokenInput(t))

	// then
	require.ErrorIs(t, err, errAuthStorage)
}

func Test_RefreshAccessTokenCommand_RefreshAccessToken_shouldNotIssueAccessToken_whenEnsurePrivateSpaceFails(t *testing.T) {
	t.Parallel()

	// given
	m := newRefreshAccessTokenMocksWithoutPrivateSpace(t)
	m.givenUsableRefreshTokenExtended(t)
	m.orgFinder.On("FindByName", mock.Anything, fixtureOrgName).Return(domain.ReconstructOrganization(fixtureOrgID, fixtureOrgName, 100, 50), nil)
	m.ensurer.On("EnsurePrivateSpace", mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return(errAuthStorage)

	// when
	output, err := m.newCommand().RefreshAccessToken(context.Background(), newRefreshAccessTokenInput(t))

	// then
	require.ErrorIs(t, err, errAuthStorage)
	assert.Nil(t, output)
}
