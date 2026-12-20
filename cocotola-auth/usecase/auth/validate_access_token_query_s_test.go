package auth_test

import (
	"context"
	"errors"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/mocoarow/cocotola-1.26/cocotola-auth/domain"
	domaintoken "github.com/mocoarow/cocotola-1.26/cocotola-auth/domain/token"
	authservice "github.com/mocoarow/cocotola-1.26/cocotola-auth/service/auth"
	authusecase "github.com/mocoarow/cocotola-1.26/cocotola-auth/usecase/auth"
)

func Test_ValidateAccessTokenQuery_ValidateAccessToken_shouldReturnUserInfo_whenTokenIsWhitelistedAndValid(t *testing.T) {
	t.Parallel()

	// given
	now := time.Date(2025, 6, 1, 12, 0, 0, 0, time.UTC)
	jti := "access-token-id"
	userID := fixtureAppUserID

	userInfo, _ := authservice.NewUserInfo(userID, "user1", "org1", now.Add(1*time.Hour))
	accessToken := domaintoken.ReconstructAccessToken(jti, "refresh-1", userID, "user1", "org1", now.Add(-30*time.Minute), now.Add(30*time.Minute), nil)

	jwtMock := NewMockJWTManager(t)
	jwtMock.On("ParseAccessToken", "jwt-string").Return(userInfo, jti, nil)

	repoMock := NewMockAccessTokenRepository(t)
	repoMock.On("FindByID", mock.Anything, jti).Return(accessToken, nil)

	whitelistRepoMock := NewMockWhitelistRepository(t)
	whitelistRepoMock.On("FindByUserID", mock.Anything, userID).Return(newTestWhitelist(t, domaintoken.WhitelistEntry{ID: jti, TouchedAt: now}), nil)

	query := authusecase.NewValidateAccessTokenQuery(repoMock, whitelistRepoMock, jwtMock, authusecase.UsecaseConfig{
		ClockFunc: func() time.Time { return now },
	})

	input := &authservice.ValidateAccessTokenInput{JWTString: "jwt-string"}

	// when
	output, err := query.ValidateAccessToken(context.Background(), input)

	// then
	require.NoError(t, err)
	assert.True(t, userID.Equal(output.UserID))
	assert.Equal(t, "user1", output.LoginID)
	assert.Equal(t, "org1", output.OrganizationName)
}

func Test_ValidateAccessTokenQuery_ValidateAccessToken_shouldReturnErrTokenRevoked_whenTokenIsRevoked(t *testing.T) {
	t.Parallel()

	// given
	now := time.Date(2025, 6, 1, 12, 0, 0, 0, time.UTC)
	revokedAt := now.Add(-10 * time.Minute)
	jti := "access-token-id"
	userID := fixtureAppUserID

	userInfo, _ := authservice.NewUserInfo(userID, "user1", "org1", now.Add(1*time.Hour))
	accessToken := domaintoken.ReconstructAccessToken(jti, "refresh-1", userID, "user1", "org1", now.Add(-30*time.Minute), now.Add(30*time.Minute), &revokedAt)

	jwtMock := NewMockJWTManager(t)
	jwtMock.On("ParseAccessToken", "jwt-string").Return(userInfo, jti, nil)

	repoMock := NewMockAccessTokenRepository(t)
	repoMock.On("FindByID", mock.Anything, jti).Return(accessToken, nil)

	whitelistRepoMock := NewMockWhitelistRepository(t)
	whitelistRepoMock.On("FindByUserID", mock.Anything, userID).Return(newTestWhitelist(t, domaintoken.WhitelistEntry{ID: jti, TouchedAt: now}), nil)

	query := authusecase.NewValidateAccessTokenQuery(repoMock, whitelistRepoMock, jwtMock, authusecase.UsecaseConfig{
		ClockFunc: func() time.Time { return now },
	})

	input := &authservice.ValidateAccessTokenInput{JWTString: "jwt-string"}

	// when
	_, err := query.ValidateAccessToken(context.Background(), input)

	// then
	require.ErrorIs(t, err, domain.ErrTokenRevoked)
}

func Test_ValidateAccessTokenQuery_ValidateAccessToken_shouldReturnErrSessionExpired_whenTokenIsExpired(t *testing.T) {
	t.Parallel()

	// given
	now := time.Date(2025, 6, 1, 12, 0, 0, 0, time.UTC)
	jti := "access-token-id"
	userID := fixtureAppUserID

	userInfo, _ := authservice.NewUserInfo(userID, "user1", "org1", now.Add(1*time.Hour))
	accessToken := domaintoken.ReconstructAccessToken(jti, "refresh-1", userID, "user1", "org1", now.Add(-2*time.Hour), now.Add(-1*time.Hour), nil)

	jwtMock := NewMockJWTManager(t)
	jwtMock.On("ParseAccessToken", "jwt-string").Return(userInfo, jti, nil)

	repoMock := NewMockAccessTokenRepository(t)
	repoMock.On("FindByID", mock.Anything, jti).Return(accessToken, nil)

	whitelistRepoMock := NewMockWhitelistRepository(t)
	whitelistRepoMock.On("FindByUserID", mock.Anything, userID).Return(newTestWhitelist(t, domaintoken.WhitelistEntry{ID: jti, TouchedAt: now}), nil)

	query := authusecase.NewValidateAccessTokenQuery(repoMock, whitelistRepoMock, jwtMock, authusecase.UsecaseConfig{
		ClockFunc: func() time.Time { return now },
	})

	input := &authservice.ValidateAccessTokenInput{JWTString: "jwt-string"}

	// when
	_, err := query.ValidateAccessToken(context.Background(), input)

	// then
	require.ErrorIs(t, err, domain.ErrSessionExpired)
}

func Test_ValidateAccessTokenQuery_ValidateAccessToken_shouldReturnErrTokenNotFound_whenWhitelistDoesNotContainToken(t *testing.T) {
	t.Parallel()

	// given
	now := time.Date(2025, 6, 1, 12, 0, 0, 0, time.UTC)
	jti := "access-token-id"
	userID := fixtureAppUserID

	userInfo, _ := authservice.NewUserInfo(userID, "user1", "org1", now.Add(1*time.Hour))
	accessToken := domaintoken.ReconstructAccessToken(jti, "refresh-1", userID, "user1", "org1", now.Add(-30*time.Minute), now.Add(30*time.Minute), nil)

	jwtMock := NewMockJWTManager(t)
	jwtMock.On("ParseAccessToken", "jwt-string").Return(userInfo, jti, nil)

	repoMock := NewMockAccessTokenRepository(t)
	repoMock.On("FindByID", mock.Anything, jti).Return(accessToken, nil)

	whitelistRepoMock := NewMockWhitelistRepository(t)
	whitelistRepoMock.On("FindByUserID", mock.Anything, userID).Return(newTestWhitelist(t, domaintoken.WhitelistEntry{ID: "other-token-id", TouchedAt: now}), nil)

	query := authusecase.NewValidateAccessTokenQuery(repoMock, whitelistRepoMock, jwtMock, authusecase.UsecaseConfig{
		ClockFunc: func() time.Time { return now },
	})

	input := &authservice.ValidateAccessTokenInput{JWTString: "jwt-string"}

	// when
	_, err := query.ValidateAccessToken(context.Background(), input)

	// then
	require.ErrorIs(t, err, domain.ErrTokenNotFound)
}

func Test_ValidateAccessTokenQuery_ValidateAccessToken_shouldReturnErrTokenNotFound_whenWhitelistDoesNotContainTokenAndTokenFindFails(t *testing.T) {
	t.Parallel()

	// given
	now := time.Date(2025, 6, 1, 12, 0, 0, 0, time.UTC)
	jti := "access-token-id"
	userID := fixtureAppUserID

	userInfo, _ := authservice.NewUserInfo(userID, "user1", "org1", now.Add(1*time.Hour))

	jwtMock := NewMockJWTManager(t)
	jwtMock.On("ParseAccessToken", "jwt-string").Return(userInfo, jti, nil)

	repoMock := NewMockAccessTokenRepository(t)
	repoMock.On("FindByID", mock.Anything, jti).Return(nil, errors.New("access token not found"))

	whitelistRepoMock := NewMockWhitelistRepository(t)
	whitelistRepoMock.On("FindByUserID", mock.Anything, userID).Return(newTestWhitelist(t, domaintoken.WhitelistEntry{ID: "other-token-id", TouchedAt: now}), nil)

	query := authusecase.NewValidateAccessTokenQuery(repoMock, whitelistRepoMock, jwtMock, authusecase.UsecaseConfig{
		ClockFunc: func() time.Time { return now },
	})

	input := &authservice.ValidateAccessTokenInput{JWTString: "jwt-string"}

	// when
	_, err := query.ValidateAccessToken(context.Background(), input)

	// then
	require.ErrorIs(t, err, domain.ErrTokenNotFound)
}

func Test_ValidateAccessTokenQuery_ValidateAccessToken_shouldReturnError_whenWhitelistFindFails(t *testing.T) {
	t.Parallel()

	// given
	now := time.Date(2025, 6, 1, 12, 0, 0, 0, time.UTC)
	jti := "access-token-id"
	userID := fixtureAppUserID

	userInfo, _ := authservice.NewUserInfo(userID, "user1", "org1", now.Add(1*time.Hour))
	accessToken := domaintoken.ReconstructAccessToken(jti, "refresh-1", userID, "user1", "org1", now.Add(-30*time.Minute), now.Add(30*time.Minute), nil)

	jwtMock := NewMockJWTManager(t)
	jwtMock.On("ParseAccessToken", "jwt-string").Return(userInfo, jti, nil)

	repoMock := NewMockAccessTokenRepository(t)
	repoMock.On("FindByID", mock.Anything, jti).Return(accessToken, nil)

	findErr := errors.New("whitelist query failed")
	whitelistRepoMock := NewMockWhitelistRepository(t)
	whitelistRepoMock.On("FindByUserID", mock.Anything, userID).Return(nil, findErr)

	query := authusecase.NewValidateAccessTokenQuery(repoMock, whitelistRepoMock, jwtMock, authusecase.UsecaseConfig{
		ClockFunc: func() time.Time { return now },
	})

	input := &authservice.ValidateAccessTokenInput{JWTString: "jwt-string"}

	// when
	_, err := query.ValidateAccessToken(context.Background(), input)

	// then
	require.ErrorIs(t, err, findErr)
}

func Test_ValidateAccessTokenQuery_ValidateAccessToken_shouldReturnError_whenTokenFindFails(t *testing.T) {
	t.Parallel()

	// given
	now := time.Date(2025, 6, 1, 12, 0, 0, 0, time.UTC)
	jti := "access-token-id"
	userID := fixtureAppUserID

	userInfo, _ := authservice.NewUserInfo(userID, "user1", "org1", now.Add(1*time.Hour))

	jwtMock := NewMockJWTManager(t)
	jwtMock.On("ParseAccessToken", "jwt-string").Return(userInfo, jti, nil)

	findErr := errors.New("token query failed")
	repoMock := NewMockAccessTokenRepository(t)
	repoMock.On("FindByID", mock.Anything, jti).Return(nil, findErr)

	whitelistRepoMock := NewMockWhitelistRepository(t)
	whitelistRepoMock.On("FindByUserID", mock.Anything, userID).Return(newTestWhitelist(t, domaintoken.WhitelistEntry{ID: jti, TouchedAt: now}), nil)

	query := authusecase.NewValidateAccessTokenQuery(repoMock, whitelistRepoMock, jwtMock, authusecase.UsecaseConfig{
		ClockFunc: func() time.Time { return now },
	})

	input := &authservice.ValidateAccessTokenInput{JWTString: "jwt-string"}

	// when
	_, err := query.ValidateAccessToken(context.Background(), input)

	// then
	require.ErrorIs(t, err, findErr)
}

func Test_ValidateAccessTokenQuery_ValidateAccessToken_shouldReturnError_whenReadPanics(t *testing.T) {
	t.Parallel()

	errPanic := errors.New("read panicked")
	panics := func(mock.Arguments) { panic(errPanic) }
	ignore := func(mock.Arguments) {}

	tests := []struct {
		name          string
		whitelistRead func(mock.Arguments)
		tokenRead     func(mock.Arguments)
	}{
		{name: "whitelist", whitelistRead: panics, tokenRead: ignore},
		{name: "token", whitelistRead: ignore, tokenRead: panics},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// given
			now := time.Date(2025, 6, 1, 12, 0, 0, 0, time.UTC)
			jti := "access-token-id"
			userID := fixtureAppUserID

			userInfo, _ := authservice.NewUserInfo(userID, "user1", "org1", now.Add(1*time.Hour))
			accessToken := domaintoken.ReconstructAccessToken(jti, "refresh-1", userID, "user1", "org1", now.Add(-30*time.Minute), now.Add(30*time.Minute), nil)

			jwtMock := NewMockJWTManager(t)
			jwtMock.On("ParseAccessToken", "jwt-string").Return(userInfo, jti, nil)

			repoMock := NewMockAccessTokenRepository(t)
			repoMock.On("FindByID", mock.Anything, jti).Run(tt.tokenRead).Return(accessToken, nil)

			whitelistRepoMock := NewMockWhitelistRepository(t)
			whitelistRepoMock.On("FindByUserID", mock.Anything, userID).Run(tt.whitelistRead).Return(newTestWhitelist(t, domaintoken.WhitelistEntry{ID: jti, TouchedAt: now}), nil)

			query := authusecase.NewValidateAccessTokenQuery(repoMock, whitelistRepoMock, jwtMock, authusecase.UsecaseConfig{
				ClockFunc: func() time.Time { return now },
			})

			// when
			_, err := query.ValidateAccessToken(context.Background(), &authservice.ValidateAccessTokenInput{JWTString: "jwt-string"})

			// then
			require.ErrorIs(t, err, errPanic)
		})
	}
}

func Test_ValidateAccessTokenQuery_ValidateAccessToken_shouldReadWhitelistAndTokenConcurrently(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		// given
		now := time.Date(2025, 6, 1, 12, 0, 0, 0, time.UTC)
		jti := "access-token-id"
		userID := fixtureAppUserID

		userInfo, _ := authservice.NewUserInfo(userID, "user1", "org1", now.Add(1*time.Hour))
		accessToken := domaintoken.ReconstructAccessToken(jti, "refresh-1", userID, "user1", "org1", now.Add(-30*time.Minute), now.Add(30*time.Minute), nil)

		jwtMock := NewMockJWTManager(t)
		jwtMock.On("ParseAccessToken", "jwt-string").Return(userInfo, jti, nil)

		var bothStarted sync.WaitGroup
		bothStarted.Add(2)
		waitForOtherRead := func(mock.Arguments) {
			bothStarted.Done()
			bothStarted.Wait()
		}

		repoMock := NewMockAccessTokenRepository(t)
		repoMock.On("FindByID", mock.Anything, jti).Run(waitForOtherRead).Return(accessToken, nil)

		whitelistRepoMock := NewMockWhitelistRepository(t)
		whitelistRepoMock.On("FindByUserID", mock.Anything, userID).Run(waitForOtherRead).Return(newTestWhitelist(t, domaintoken.WhitelistEntry{ID: jti, TouchedAt: now}), nil)

		query := authusecase.NewValidateAccessTokenQuery(repoMock, whitelistRepoMock, jwtMock, authusecase.UsecaseConfig{
			ClockFunc: func() time.Time { return now },
		})

		// when
		_, err := query.ValidateAccessToken(t.Context(), &authservice.ValidateAccessTokenInput{JWTString: "jwt-string"})

		// then
		require.NoError(t, err)
	})
}
