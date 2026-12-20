package auth_test

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/mocoarow/cocotola-1.26/cocotola-auth/domain"
	domainuser "github.com/mocoarow/cocotola-1.26/cocotola-auth/domain/user"
	authservice "github.com/mocoarow/cocotola-1.26/cocotola-auth/service/auth"
	authusecase "github.com/mocoarow/cocotola-1.26/cocotola-auth/usecase/auth"
)

var (
	fixtureSupaUserID1 = domain.MustParseAppUserID("00000000-0000-7000-8000-000000000051")
	fixtureSupaUserID2 = domain.MustParseAppUserID("00000000-0000-7000-8000-000000000052")
	fixtureSupaUserID3 = domain.MustParseAppUserID("00000000-0000-7000-8000-000000000053")
)

func Test_SupabaseExchangeCommand_SupabaseExchange_shouldReturnExistingUser_whenProviderLinkExists(t *testing.T) {
	t.Parallel()

	// given
	verifierMock := NewMockSupabaseVerifier(t)
	verifierMock.On("Verify", mock.Anything, "supabase-jwt").Return("sub-123", "user@example.com", nil)

	providerLink := domainuser.ReconstructAppUserProvider(
		domain.MustParseAppUserProviderID("00000000-0000-7000-8000-000000000060"),
		fixtureSupaUserID1, fixtureOrgID, "supabase", "sub-123",
	)
	providerFinderMock := NewMockAppUserProviderFinder(t)
	providerFinderMock.On("FindByProviderID", mock.Anything, fixtureOrgID, "supabase", "sub-123").Return(providerLink, nil)

	providerSaverMock := NewMockAppUserProviderSaver(t)

	appUser := domainuser.ReconstructAppUser(fixtureSupaUserID1, fixtureOrgID, "user@example.com", "", true)
	appUserByIDFinderMock := NewMockAppUserByIDFinder(t)
	appUserByIDFinderMock.On("FindByID", mock.Anything, fixtureSupaUserID1).Return(appUser, nil)

	loginIDFinderMock := NewMockAppUserByLoginIDFinder(t)
	saverMock := NewMockAppUserSaver(t)

	orgFinderMock := NewMockOrganizationFinder(t)
	org := domain.ReconstructOrganization(fixtureOrgID, "test-org", 100, 50)
	orgFinderMock.On("FindByName", mock.Anything, "test-org").Return(org, nil)

	publisherMock := newMockeventPublisher(t)
	cmd := authusecase.NewSupabaseExchangeCommand(verifierMock, providerFinderMock, providerSaverMock, appUserByIDFinderMock, loginIDFinderMock, saverMock, orgFinderMock, publisherMock, newAcceptingPrivateSpaceEnsurer(t))
	input, err := authservice.NewSupabaseExchangeInput("supabase-jwt", "test-org")
	require.NoError(t, err)

	// when
	output, err := cmd.SupabaseExchange(context.Background(), input)

	// then
	require.NoError(t, err)
	assert.True(t, fixtureSupaUserID1.Equal(output.UserID))
	assert.Equal(t, "user@example.com", output.LoginID)
	assert.Equal(t, "test-org", output.OrganizationName)
	publisherMock.AssertNotCalled(t, "Publish")
}

func Test_SupabaseExchangeCommand_SupabaseExchange_shouldCreateUserAndLink_whenUserDoesNotExist(t *testing.T) {
	t.Parallel()

	// given
	verifierMock := NewMockSupabaseVerifier(t)
	verifierMock.On("Verify", mock.Anything, "supabase-jwt").Return("sub-456", "new@example.com", nil)

	providerFinderMock := NewMockAppUserProviderFinder(t)
	providerFinderMock.On("FindByProviderID", mock.Anything, fixtureOrgID, "supabase", "sub-456").
		Return(nil, domain.ErrAppUserProviderNotFound)

	providerSaverMock := NewMockAppUserProviderSaver(t)
	providerSaverMock.On("Save", mock.Anything, mock.MatchedBy(func(p *domainuser.AppUserProvider) bool {
		return p.Provider() == "supabase" && p.ProviderID() == "sub-456"
	})).Return(nil)

	appUserByIDFinderMock := NewMockAppUserByIDFinder(t)
	loginIDFinderMock := NewMockAppUserByLoginIDFinder(t)

	saverMock := NewMockAppUserSaver(t)
	saverMock.On("Save", mock.Anything, mock.MatchedBy(func(u *domainuser.AppUser) bool {
		return !u.ID().IsZero() && string(u.LoginID()) == "new@example.com"
	})).Return(nil)

	orgFinderMock := NewMockOrganizationFinder(t)
	org := domain.ReconstructOrganization(fixtureOrgID, "test-org", 100, 50)
	orgFinderMock.On("FindByName", mock.Anything, "test-org").Return(org, nil)

	publisherMock := newMockeventPublisher(t)
	publisherMock.On("Publish", mock.Anything, mock.Anything).Return()
	cmd := authusecase.NewSupabaseExchangeCommand(verifierMock, providerFinderMock, providerSaverMock, appUserByIDFinderMock, loginIDFinderMock, saverMock, orgFinderMock, publisherMock, newAcceptingPrivateSpaceEnsurer(t))
	input, err := authservice.NewSupabaseExchangeInput("supabase-jwt", "test-org")
	require.NoError(t, err)

	// when
	output, err := cmd.SupabaseExchange(context.Background(), input)

	// then
	require.NoError(t, err)
	assert.False(t, output.UserID.IsZero())
	assert.Equal(t, "new@example.com", output.LoginID)
	assert.Equal(t, "test-org", output.OrganizationName)
	publisherMock.AssertCalled(t, "Publish", mock.Anything, mock.Anything)
}

func Test_SupabaseExchangeCommand_SupabaseExchange_shouldReturnError_whenTokenIsInvalid(t *testing.T) {
	t.Parallel()

	// given
	verifierMock := NewMockSupabaseVerifier(t)
	verifierMock.On("Verify", mock.Anything, "bad-jwt").Return("", "", fmt.Errorf("invalid token: %w", domain.ErrUnauthenticated))

	providerFinderMock := NewMockAppUserProviderFinder(t)
	providerSaverMock := NewMockAppUserProviderSaver(t)
	appUserByIDFinderMock := NewMockAppUserByIDFinder(t)
	loginIDFinderMock := NewMockAppUserByLoginIDFinder(t)
	saverMock := NewMockAppUserSaver(t)
	orgFinderMock := NewMockOrganizationFinder(t)

	publisherMock := newMockeventPublisher(t)
	cmd := authusecase.NewSupabaseExchangeCommand(verifierMock, providerFinderMock, providerSaverMock, appUserByIDFinderMock, loginIDFinderMock, saverMock, orgFinderMock, publisherMock, newMockprivateSpaceEnsurer(t))
	input, err := authservice.NewSupabaseExchangeInput("bad-jwt", "test-org")
	require.NoError(t, err)

	// when
	output, err := cmd.SupabaseExchange(context.Background(), input)

	// then
	require.ErrorIs(t, err, domain.ErrUnauthenticated)
	require.Nil(t, output)
	publisherMock.AssertNotCalled(t, "Publish")
}

func Test_SupabaseExchangeCommand_SupabaseExchange_shouldReturnError_whenOrganizationNotFound(t *testing.T) {
	t.Parallel()

	// given
	verifierMock := NewMockSupabaseVerifier(t)
	verifierMock.On("Verify", mock.Anything, "supabase-jwt").Return("sub-123", "user@example.com", nil)

	providerFinderMock := NewMockAppUserProviderFinder(t)
	providerSaverMock := NewMockAppUserProviderSaver(t)
	appUserByIDFinderMock := NewMockAppUserByIDFinder(t)
	loginIDFinderMock := NewMockAppUserByLoginIDFinder(t)
	saverMock := NewMockAppUserSaver(t)

	orgFinderMock := NewMockOrganizationFinder(t)
	orgFinderMock.On("FindByName", mock.Anything, "unknown-org").Return(nil, domain.ErrOrganizationNotFound)

	publisherMock := newMockeventPublisher(t)
	cmd := authusecase.NewSupabaseExchangeCommand(verifierMock, providerFinderMock, providerSaverMock, appUserByIDFinderMock, loginIDFinderMock, saverMock, orgFinderMock, publisherMock, newMockprivateSpaceEnsurer(t))
	input, err := authservice.NewSupabaseExchangeInput("supabase-jwt", "unknown-org")
	require.NoError(t, err)

	// when
	output, err := cmd.SupabaseExchange(context.Background(), input)

	// then
	require.ErrorIs(t, err, domain.ErrOrganizationNotFound)
	require.Nil(t, output)
	publisherMock.AssertNotCalled(t, "Publish")
}

func Test_SupabaseExchangeCommand_SupabaseExchange_shouldRetryFind_whenCreateRaceCondition(t *testing.T) {
	t.Parallel()

	// given
	verifierMock := NewMockSupabaseVerifier(t)
	verifierMock.On("Verify", mock.Anything, "supabase-jwt").Return("sub-789", "race@example.com", nil)

	providerLink := domainuser.ReconstructAppUserProvider(
		domain.MustParseAppUserProviderID("00000000-0000-7000-8000-000000000061"),
		fixtureSupaUserID2, fixtureOrgID, "supabase", "sub-789",
	)
	providerFinderMock := NewMockAppUserProviderFinder(t)
	providerFinderMock.On("FindByProviderID", mock.Anything, fixtureOrgID, "supabase", "sub-789").
		Return(nil, domain.ErrAppUserProviderNotFound).Once()
	providerFinderMock.On("FindByProviderID", mock.Anything, fixtureOrgID, "supabase", "sub-789").
		Return(providerLink, nil).Once()

	providerSaverMock := NewMockAppUserProviderSaver(t)

	appUser := domainuser.ReconstructAppUser(fixtureSupaUserID2, fixtureOrgID, "race@example.com", "", true)
	appUserByIDFinderMock := NewMockAppUserByIDFinder(t)
	appUserByIDFinderMock.On("FindByID", mock.Anything, fixtureSupaUserID2).Return(appUser, nil)

	loginIDFinderMock := NewMockAppUserByLoginIDFinder(t)

	saverMock := NewMockAppUserSaver(t)
	saverMock.On("Save", mock.Anything, mock.Anything).Return(domain.ErrDuplicateEntry)

	orgFinderMock := NewMockOrganizationFinder(t)
	org := domain.ReconstructOrganization(fixtureOrgID, "test-org", 100, 50)
	orgFinderMock.On("FindByName", mock.Anything, "test-org").Return(org, nil)

	publisherMock := newMockeventPublisher(t)
	cmd := authusecase.NewSupabaseExchangeCommand(verifierMock, providerFinderMock, providerSaverMock, appUserByIDFinderMock, loginIDFinderMock, saverMock, orgFinderMock, publisherMock, newAcceptingPrivateSpaceEnsurer(t))
	input, err := authservice.NewSupabaseExchangeInput("supabase-jwt", "test-org")
	require.NoError(t, err)

	// when
	output, err := cmd.SupabaseExchange(context.Background(), input)

	// then
	require.NoError(t, err)
	assert.True(t, fixtureSupaUserID2.Equal(output.UserID))
	assert.Equal(t, "race@example.com", output.LoginID)
	publisherMock.AssertNotCalled(t, "Publish")
}

func Test_SupabaseExchangeCommand_SupabaseExchange_shouldLinkProvider_whenUserExistsByLoginIDWithoutPassword(t *testing.T) {
	t.Parallel()

	// given
	verifierMock := NewMockSupabaseVerifier(t)
	verifierMock.On("Verify", mock.Anything, "supabase-jwt").Return("sub-999", "existing@example.com", nil)

	providerFinderMock := NewMockAppUserProviderFinder(t)
	providerFinderMock.On("FindByProviderID", mock.Anything, fixtureOrgID, "supabase", "sub-999").
		Return(nil, domain.ErrAppUserProviderNotFound).Once()
	providerFinderMock.On("FindByProviderID", mock.Anything, fixtureOrgID, "supabase", "sub-999").
		Return(nil, domain.ErrAppUserProviderNotFound).Once()

	providerSaverMock := NewMockAppUserProviderSaver(t)
	providerSaverMock.On("Save", mock.Anything, mock.MatchedBy(func(p *domainuser.AppUserProvider) bool {
		return p.AppUserID().Equal(fixtureSupaUserID3) && p.Provider() == "supabase" && p.ProviderID() == "sub-999"
	})).Return(nil)

	appUserByIDFinderMock := NewMockAppUserByIDFinder(t)

	existingUser := domainuser.ReconstructAppUser(fixtureSupaUserID3, fixtureOrgID, "existing@example.com", "", true)
	loginIDFinderMock := NewMockAppUserByLoginIDFinder(t)
	loginIDFinderMock.On("FindByLoginID", mock.Anything, fixtureOrgID, domain.LoginID("existing@example.com")).Return(existingUser, nil)

	saverMock := NewMockAppUserSaver(t)
	// First Save attempt for the new aggregate fails (duplicate login_id).
	saverMock.On("Save", mock.Anything, mock.Anything).Return(domain.ErrDuplicateEntry).Once()

	orgFinderMock := NewMockOrganizationFinder(t)
	org := domain.ReconstructOrganization(fixtureOrgID, "test-org", 100, 50)
	orgFinderMock.On("FindByName", mock.Anything, "test-org").Return(org, nil)

	publisherMock := newMockeventPublisher(t)
	cmd := authusecase.NewSupabaseExchangeCommand(verifierMock, providerFinderMock, providerSaverMock, appUserByIDFinderMock, loginIDFinderMock, saverMock, orgFinderMock, publisherMock, newAcceptingPrivateSpaceEnsurer(t))
	input, err := authservice.NewSupabaseExchangeInput("supabase-jwt", "test-org")
	require.NoError(t, err)

	// when
	output, err := cmd.SupabaseExchange(context.Background(), input)

	// then
	require.NoError(t, err)
	assert.True(t, fixtureSupaUserID3.Equal(output.UserID))
	assert.Equal(t, "existing@example.com", output.LoginID)
	assert.Equal(t, "test-org", output.OrganizationName)
	publisherMock.AssertNotCalled(t, "Publish")
}

func Test_SupabaseExchangeCommand_SupabaseExchange_shouldReturnLinkedUser_whenLinkingExistingUserLosesRace(t *testing.T) {
	t.Parallel()

	// given
	verifierMock := NewMockSupabaseVerifier(t)
	verifierMock.On("Verify", mock.Anything, "supabase-jwt").Return("sub-race", "existing@example.com", nil)

	providerLink := domainuser.ReconstructAppUserProvider(
		domain.MustParseAppUserProviderID("00000000-0000-7000-8000-000000000061"),
		fixtureSupaUserID3, fixtureOrgID, "supabase", "sub-race",
	)
	providerFinderMock := NewMockAppUserProviderFinder(t)
	providerFinderMock.On("FindByProviderID", mock.Anything, fixtureOrgID, "supabase", "sub-race").
		Return(nil, domain.ErrAppUserProviderNotFound).Twice()
	providerFinderMock.On("FindByProviderID", mock.Anything, fixtureOrgID, "supabase", "sub-race").
		Return(providerLink, nil).Once()

	providerSaverMock := NewMockAppUserProviderSaver(t)
	providerSaverMock.On("Save", mock.Anything, mock.Anything).Return(fmt.Errorf("save app user provider: %w", domain.ErrDuplicateEntry))

	existingUser := domainuser.ReconstructAppUser(fixtureSupaUserID3, fixtureOrgID, "existing@example.com", "", true)
	appUserByIDFinderMock := NewMockAppUserByIDFinder(t)
	appUserByIDFinderMock.On("FindByID", mock.Anything, fixtureSupaUserID3).Return(existingUser, nil)
	loginIDFinderMock := NewMockAppUserByLoginIDFinder(t)
	loginIDFinderMock.On("FindByLoginID", mock.Anything, fixtureOrgID, domain.LoginID("existing@example.com")).Return(existingUser, nil)

	saverMock := NewMockAppUserSaver(t)
	saverMock.On("Save", mock.Anything, mock.Anything).Return(domain.ErrDuplicateEntry).Once()

	orgFinderMock := NewMockOrganizationFinder(t)
	orgFinderMock.On("FindByName", mock.Anything, "test-org").Return(domain.ReconstructOrganization(fixtureOrgID, "test-org", 100, 50), nil)

	publisherMock := newMockeventPublisher(t)
	cmd := authusecase.NewSupabaseExchangeCommand(verifierMock, providerFinderMock, providerSaverMock, appUserByIDFinderMock, loginIDFinderMock, saverMock, orgFinderMock, publisherMock, newAcceptingPrivateSpaceEnsurer(t))
	input, err := authservice.NewSupabaseExchangeInput("supabase-jwt", "test-org")
	require.NoError(t, err)

	// when
	output, err := cmd.SupabaseExchange(context.Background(), input)

	// then
	require.NoError(t, err)
	assert.True(t, fixtureSupaUserID3.Equal(output.UserID))
}

// newUserLinkRaceCommand builds a command where the new user is saved but another request linked the sub to fixtureSupaUserID2 first.
func newUserLinkRaceCommand(t *testing.T, publisherMock *mockeventPublisher) (*authusecase.SupabaseExchangeCommand, *authservice.SupabaseExchangeInput) {
	t.Helper()
	verifierMock := NewMockSupabaseVerifier(t)
	verifierMock.On("Verify", mock.Anything, "supabase-jwt").Return("sub-new-race", "new-race@example.com", nil)

	providerLink := domainuser.ReconstructAppUserProvider(
		domain.MustParseAppUserProviderID("00000000-0000-7000-8000-000000000062"),
		fixtureSupaUserID2, fixtureOrgID, "supabase", "sub-new-race",
	)
	providerFinderMock := NewMockAppUserProviderFinder(t)
	providerFinderMock.On("FindByProviderID", mock.Anything, fixtureOrgID, "supabase", "sub-new-race").
		Return(nil, domain.ErrAppUserProviderNotFound).Once()
	providerFinderMock.On("FindByProviderID", mock.Anything, fixtureOrgID, "supabase", "sub-new-race").
		Return(providerLink, nil).Once()

	providerSaverMock := NewMockAppUserProviderSaver(t)
	providerSaverMock.On("Save", mock.Anything, mock.Anything).Return(fmt.Errorf("save app user provider: %w", domain.ErrDuplicateEntry))

	appUserByIDFinderMock := NewMockAppUserByIDFinder(t)
	appUserByIDFinderMock.On("FindByID", mock.Anything, fixtureSupaUserID2).
		Return(domainuser.ReconstructAppUser(fixtureSupaUserID2, fixtureOrgID, "new-race@example.com", "", true), nil)
	loginIDFinderMock := NewMockAppUserByLoginIDFinder(t)

	saverMock := NewMockAppUserSaver(t)
	saverMock.On("Save", mock.Anything, mock.Anything).Return(nil)

	orgFinderMock := NewMockOrganizationFinder(t)
	orgFinderMock.On("FindByName", mock.Anything, "test-org").Return(domain.ReconstructOrganization(fixtureOrgID, "test-org", 100, 50), nil)

	cmd := authusecase.NewSupabaseExchangeCommand(verifierMock, providerFinderMock, providerSaverMock, appUserByIDFinderMock, loginIDFinderMock, saverMock, orgFinderMock, publisherMock, newAcceptingPrivateSpaceEnsurer(t))
	input, err := authservice.NewSupabaseExchangeInput("supabase-jwt", "test-org")
	require.NoError(t, err)
	return cmd, input
}

func Test_SupabaseExchangeCommand_SupabaseExchange_shouldPublishAppUserCreatedForNewUser_whenNewUserLinkLosesRace(t *testing.T) {
	t.Parallel()

	// given
	ctx := t.Context()
	publisherMock := newMockeventPublisher(t)
	publisherMock.On("Publish", ctx, mock.MatchedBy(func(e domain.AppUserCreated) bool {
		return e.LoginID() == "new-race@example.com" && !e.AppUserID().Equal(fixtureSupaUserID2)
	})).Return().Once()
	cmd, input := newUserLinkRaceCommand(t, publisherMock)

	// when
	_, err := cmd.SupabaseExchange(ctx, input)

	// then
	require.NoError(t, err)
}

func Test_SupabaseExchangeCommand_SupabaseExchange_shouldReturnLinkedUser_whenNewUserLinkLosesRace(t *testing.T) {
	t.Parallel()

	// given
	publisherMock := newMockeventPublisher(t)
	publisherMock.On("Publish", mock.Anything, mock.Anything).Return()
	cmd, input := newUserLinkRaceCommand(t, publisherMock)

	// when
	output, err := cmd.SupabaseExchange(context.Background(), input)

	// then
	require.NoError(t, err)
	assert.True(t, fixtureSupaUserID2.Equal(output.UserID))
}

func newRejectLinkCommand(t *testing.T) (*authusecase.SupabaseExchangeCommand, *MockAppUserSaver, *mockeventPublisher) {
	t.Helper()

	verifierMock := NewMockSupabaseVerifier(t)
	verifierMock.On("Verify", mock.Anything, "supabase-jwt").Return("sub-new", "human@example.com", nil)

	providerFinderMock := NewMockAppUserProviderFinder(t)
	providerFinderMock.On("FindByProviderID", mock.Anything, fixtureOrgID, "supabase", "sub-new").
		Return(nil, domain.ErrAppUserProviderNotFound).Once()
	providerFinderMock.On("FindByProviderID", mock.Anything, fixtureOrgID, "supabase", "sub-new").
		Return(nil, domain.ErrAppUserProviderNotFound).Once()

	providerSaverMock := NewMockAppUserProviderSaver(t)
	appUserByIDFinderMock := NewMockAppUserByIDFinder(t)

	passwordAccount := domainuser.ReconstructAppUser(fixtureSupaUserID1, fixtureOrgID, "human@example.com", "$2a$10$hash", true)
	loginIDFinderMock := NewMockAppUserByLoginIDFinder(t)
	loginIDFinderMock.On("FindByLoginID", mock.Anything, fixtureOrgID, domain.LoginID("human@example.com")).Return(passwordAccount, nil)

	saverMock := NewMockAppUserSaver(t)
	saverMock.On("Save", mock.Anything, mock.Anything).Return(domain.ErrDuplicateEntry).Once()

	orgFinderMock := NewMockOrganizationFinder(t)
	org := domain.ReconstructOrganization(fixtureOrgID, "test-org", 100, 50)
	orgFinderMock.On("FindByName", mock.Anything, "test-org").Return(org, nil)

	publisherMock := newMockeventPublisher(t)
	cmd := authusecase.NewSupabaseExchangeCommand(verifierMock, providerFinderMock, providerSaverMock, appUserByIDFinderMock, loginIDFinderMock, saverMock, orgFinderMock, publisherMock, newMockprivateSpaceEnsurer(t))

	return cmd, saverMock, publisherMock
}

func Test_SupabaseExchangeCommand_SupabaseExchange_shouldRejectLink_whenExistingAccountHasPassword(t *testing.T) {
	t.Parallel()

	// given
	cmd, saverMock, publisherMock := newRejectLinkCommand(t)
	input, err := authservice.NewSupabaseExchangeInput("supabase-jwt", "test-org")
	require.NoError(t, err)

	// when
	output, err := cmd.SupabaseExchange(context.Background(), input)

	// then
	require.ErrorIs(t, err, domain.ErrAppUserAutoLinkRejected)
	require.Nil(t, output)
	saverMock.AssertNumberOfCalls(t, "Save", 1)
	publisherMock.AssertNotCalled(t, "Publish")
}

func Test_SupabaseExchangeCommand_SupabaseExchange_shouldNotIncludeEmailInError_whenExistingAccountHasPassword(t *testing.T) {
	t.Parallel()

	// given
	cmd, _, _ := newRejectLinkCommand(t)
	input, err := authservice.NewSupabaseExchangeInput("supabase-jwt", "test-org")
	require.NoError(t, err)

	// when
	_, err = cmd.SupabaseExchange(context.Background(), input)

	// then
	require.ErrorIs(t, err, domain.ErrAppUserAutoLinkRejected)
	assert.NotContains(t, err.Error(), "human@example.com")
}

func Test_SupabaseExchangeCommand_SupabaseExchange_shouldPropagateSaveError_whenCreateFailsWithNonDuplicateError(t *testing.T) {
	t.Parallel()

	// given
	verifierMock := NewMockSupabaseVerifier(t)
	verifierMock.On("Verify", mock.Anything, "supabase-jwt").Return("sub-oops", "oops@example.com", nil)

	providerFinderMock := NewMockAppUserProviderFinder(t)
	providerFinderMock.On("FindByProviderID", mock.Anything, fixtureOrgID, "supabase", "sub-oops").
		Return(nil, domain.ErrAppUserProviderNotFound).Once()
	providerFinderMock.On("FindByProviderID", mock.Anything, fixtureOrgID, "supabase", "sub-oops").
		Return(nil, domain.ErrAppUserProviderNotFound).Once()

	providerSaverMock := NewMockAppUserProviderSaver(t)
	appUserByIDFinderMock := NewMockAppUserByIDFinder(t)
	loginIDFinderMock := NewMockAppUserByLoginIDFinder(t)

	saverMock := NewMockAppUserSaver(t)
	saverMock.On("Save", mock.Anything, mock.Anything).Return(errors.New("db unavailable")).Once()

	orgFinderMock := NewMockOrganizationFinder(t)
	org := domain.ReconstructOrganization(fixtureOrgID, "test-org", 100, 50)
	orgFinderMock.On("FindByName", mock.Anything, "test-org").Return(org, nil)

	publisherMock := newMockeventPublisher(t)
	cmd := authusecase.NewSupabaseExchangeCommand(verifierMock, providerFinderMock, providerSaverMock, appUserByIDFinderMock, loginIDFinderMock, saverMock, orgFinderMock, publisherMock, newMockprivateSpaceEnsurer(t))
	input, err := authservice.NewSupabaseExchangeInput("supabase-jwt", "test-org")
	require.NoError(t, err)

	// when
	output, err := cmd.SupabaseExchange(context.Background(), input)

	// then
	require.ErrorIs(t, err, domain.ErrInternal)
	require.Nil(t, output)
	loginIDFinderMock.AssertNotCalled(t, "FindByLoginID")
	publisherMock.AssertNotCalled(t, "Publish")
}

var (
	errTestRetryFindProvider = errors.New("retry find provider failed")
	errTestSaveAppUser       = errors.New("save app user failed")
)

func newSupabaseExchangeCommandWithRetryFailure(t *testing.T, saveErr error, retryErr error) *authusecase.SupabaseExchangeCommand {
	t.Helper()

	verifierMock := NewMockSupabaseVerifier(t)
	verifierMock.On("Verify", mock.Anything, "supabase-jwt").Return("sub-retry", "retry@example.com", nil)

	providerFinderMock := NewMockAppUserProviderFinder(t)
	providerFinderMock.On("FindByProviderID", mock.Anything, fixtureOrgID, "supabase", "sub-retry").
		Return(nil, domain.ErrAppUserProviderNotFound).Once()
	providerFinderMock.On("FindByProviderID", mock.Anything, fixtureOrgID, "supabase", "sub-retry").
		Return(nil, retryErr).Once()

	saverMock := NewMockAppUserSaver(t)
	saverMock.On("Save", mock.Anything, mock.Anything).Return(saveErr)

	orgFinderMock := NewMockOrganizationFinder(t)
	org := domain.ReconstructOrganization(fixtureOrgID, "test-org", 100, 50)
	orgFinderMock.On("FindByName", mock.Anything, "test-org").Return(org, nil)

	return authusecase.NewSupabaseExchangeCommand(verifierMock, providerFinderMock, NewMockAppUserProviderSaver(t), NewMockAppUserByIDFinder(t), NewMockAppUserByLoginIDFinder(t), saverMock, orgFinderMock, newMockeventPublisher(t), newMockprivateSpaceEnsurer(t))
}

func Test_SupabaseExchangeCommand_SupabaseExchange_shouldReturnRetryError_whenRetryFindFailsAfterSaveFailure(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		saveErr error
	}{
		{name: "duplicate entry", saveErr: domain.ErrDuplicateEntry},
		{name: "other save error", saveErr: errTestSaveAppUser},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// given
			cmd := newSupabaseExchangeCommandWithRetryFailure(t, tt.saveErr, errTestRetryFindProvider)
			input, err := authservice.NewSupabaseExchangeInput("supabase-jwt", "test-org")
			require.NoError(t, err)

			// when
			_, err = cmd.SupabaseExchange(context.Background(), input)

			// then
			require.ErrorIs(t, err, errTestRetryFindProvider)
		})
	}
}

func Test_SupabaseExchangeCommand_SupabaseExchange_shouldKeepSaveError_whenRetryFindFailsAfterSaveFailure(t *testing.T) {
	t.Parallel()

	// given
	cmd := newSupabaseExchangeCommandWithRetryFailure(t, errTestSaveAppUser, errTestRetryFindProvider)
	input, err := authservice.NewSupabaseExchangeInput("supabase-jwt", "test-org")
	require.NoError(t, err)

	// when
	_, err = cmd.SupabaseExchange(context.Background(), input)

	// then
	require.ErrorIs(t, err, errTestSaveAppUser)
}

func Test_SupabaseExchangeCommand_SupabaseExchange_shouldReturnInternalError_whenRetryFindFailsAfterSaveFailure(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		saveErr error
	}{
		{name: "duplicate entry", saveErr: domain.ErrDuplicateEntry},
		{name: "other save error", saveErr: errTestSaveAppUser},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// given
			cmd := newSupabaseExchangeCommandWithRetryFailure(t, tt.saveErr, errTestRetryFindProvider)
			input, err := authservice.NewSupabaseExchangeInput("supabase-jwt", "test-org")
			require.NoError(t, err)

			// when
			_, err = cmd.SupabaseExchange(context.Background(), input)

			// then
			require.ErrorIs(t, err, domain.ErrInternal)
		})
	}
}

func newAcceptingPrivateSpaceEnsurer(t *testing.T) *mockprivateSpaceEnsurer {
	t.Helper()
	ensurerMock := newMockprivateSpaceEnsurer(t)
	ensurerMock.On("EnsurePrivateSpace", mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return(nil)
	return ensurerMock
}

// newExistingLinkCommand builds a command for a user whose Supabase email changed after the provider link was created.
func newExistingLinkCommand(t *testing.T, ensurer *mockprivateSpaceEnsurer) *authusecase.SupabaseExchangeCommand {
	t.Helper()
	verifierMock := NewMockSupabaseVerifier(t)
	verifierMock.On("Verify", mock.Anything, "supabase-jwt").Return("sub-123", "changed@example.com", nil)

	providerLink := domainuser.ReconstructAppUserProvider(
		domain.MustParseAppUserProviderID("00000000-0000-7000-8000-000000000063"),
		fixtureSupaUserID1, fixtureOrgID, "supabase", "sub-123",
	)
	providerFinderMock := NewMockAppUserProviderFinder(t)
	providerFinderMock.On("FindByProviderID", mock.Anything, fixtureOrgID, "supabase", "sub-123").Return(providerLink, nil)

	appUserByIDFinderMock := NewMockAppUserByIDFinder(t)
	appUserByIDFinderMock.On("FindByID", mock.Anything, fixtureSupaUserID1).
		Return(domainuser.ReconstructAppUser(fixtureSupaUserID1, fixtureOrgID, "user@example.com", "", true), nil)

	orgFinderMock := NewMockOrganizationFinder(t)
	orgFinderMock.On("FindByName", mock.Anything, "test-org").Return(domain.ReconstructOrganization(fixtureOrgID, "test-org", 100, 50), nil)

	return authusecase.NewSupabaseExchangeCommand(verifierMock, providerFinderMock, NewMockAppUserProviderSaver(t), appUserByIDFinderMock, NewMockAppUserByLoginIDFinder(t), NewMockAppUserSaver(t), orgFinderMock, newMockeventPublisher(t), ensurer)
}

// newExistingAccountLinkCommand builds a command that links the Supabase identity to an existing account without a password.
// A retried first login after a failed provider link takes this path.
func newExistingAccountLinkCommand(t *testing.T, ensurer *mockprivateSpaceEnsurer) *authusecase.SupabaseExchangeCommand {
	t.Helper()
	verifierMock := NewMockSupabaseVerifier(t)
	verifierMock.On("Verify", mock.Anything, "supabase-jwt").Return("sub-999", "existing@example.com", nil)

	providerFinderMock := NewMockAppUserProviderFinder(t)
	providerFinderMock.On("FindByProviderID", mock.Anything, fixtureOrgID, "supabase", "sub-999").Return(nil, domain.ErrAppUserProviderNotFound)

	providerSaverMock := NewMockAppUserProviderSaver(t)
	providerSaverMock.On("Save", mock.Anything, mock.Anything).Return(nil)

	loginIDFinderMock := NewMockAppUserByLoginIDFinder(t)
	loginIDFinderMock.On("FindByLoginID", mock.Anything, fixtureOrgID, domain.LoginID("existing@example.com")).
		Return(domainuser.ReconstructAppUser(fixtureSupaUserID3, fixtureOrgID, "existing@example.com", "", true), nil)

	saverMock := NewMockAppUserSaver(t)
	saverMock.On("Save", mock.Anything, mock.Anything).Return(domain.ErrDuplicateEntry)

	orgFinderMock := NewMockOrganizationFinder(t)
	orgFinderMock.On("FindByName", mock.Anything, "test-org").Return(domain.ReconstructOrganization(fixtureOrgID, "test-org", 100, 50), nil)

	return authusecase.NewSupabaseExchangeCommand(verifierMock, providerFinderMock, providerSaverMock, NewMockAppUserByIDFinder(t), loginIDFinderMock, saverMock, orgFinderMock, newMockeventPublisher(t), ensurer)
}

func Test_SupabaseExchangeCommand_SupabaseExchange_shouldEnsurePrivateSpaceWithStoredLoginID_whenProviderLinkExists(t *testing.T) {
	t.Parallel()

	// given
	ensurerMock := newMockprivateSpaceEnsurer(t)
	ensurerMock.On("EnsurePrivateSpace", mock.Anything, fixtureOrgID, fixtureSupaUserID1, "user@example.com").Return(nil).Once()
	cmd := newExistingLinkCommand(t, ensurerMock)
	input, err := authservice.NewSupabaseExchangeInput("supabase-jwt", "test-org")
	require.NoError(t, err)

	// when
	_, err = cmd.SupabaseExchange(context.Background(), input)

	// then
	require.NoError(t, err)
}

func Test_SupabaseExchangeCommand_SupabaseExchange_shouldEnsurePrivateSpaceOfNewUser_whenUserDoesNotExist(t *testing.T) {
	t.Parallel()

	// given
	var savedUserID domain.AppUserID
	verifierMock := NewMockSupabaseVerifier(t)
	verifierMock.On("Verify", mock.Anything, "supabase-jwt").Return("sub-456", "new@example.com", nil)
	providerFinderMock := NewMockAppUserProviderFinder(t)
	providerFinderMock.On("FindByProviderID", mock.Anything, fixtureOrgID, "supabase", "sub-456").Return(nil, domain.ErrAppUserProviderNotFound)
	providerSaverMock := NewMockAppUserProviderSaver(t)
	providerSaverMock.On("Save", mock.Anything, mock.Anything).Return(nil)
	saverMock := NewMockAppUserSaver(t)
	saverMock.On("Save", mock.Anything, mock.Anything).Run(func(args mock.Arguments) {
		u, ok := args.Get(1).(*domainuser.AppUser)
		require.True(t, ok)
		savedUserID = u.ID()
	}).Return(nil)
	orgFinderMock := NewMockOrganizationFinder(t)
	orgFinderMock.On("FindByName", mock.Anything, "test-org").Return(domain.ReconstructOrganization(fixtureOrgID, "test-org", 100, 50), nil)
	publisherMock := newMockeventPublisher(t)
	publisherMock.On("Publish", mock.Anything, mock.Anything).Return()
	ensurerMock := newMockprivateSpaceEnsurer(t)
	ensurerMock.On("EnsurePrivateSpace", mock.Anything, fixtureOrgID, mock.MatchedBy(func(id domain.AppUserID) bool {
		return id.Equal(savedUserID)
	}), "new@example.com").Return(nil).Once()
	cmd := authusecase.NewSupabaseExchangeCommand(verifierMock, providerFinderMock, providerSaverMock, NewMockAppUserByIDFinder(t), NewMockAppUserByLoginIDFinder(t), saverMock, orgFinderMock, publisherMock, ensurerMock)
	input, err := authservice.NewSupabaseExchangeInput("supabase-jwt", "test-org")
	require.NoError(t, err)

	// when
	_, err = cmd.SupabaseExchange(context.Background(), input)

	// then
	require.NoError(t, err)
}

func Test_SupabaseExchangeCommand_SupabaseExchange_shouldEnsurePrivateSpaceOfExistingAccount_whenLinkingExistingAccount(t *testing.T) {
	t.Parallel()

	// given
	ensurerMock := newMockprivateSpaceEnsurer(t)
	ensurerMock.On("EnsurePrivateSpace", mock.Anything, fixtureOrgID, fixtureSupaUserID3, "existing@example.com").Return(nil).Once()
	cmd := newExistingAccountLinkCommand(t, ensurerMock)
	input, err := authservice.NewSupabaseExchangeInput("supabase-jwt", "test-org")
	require.NoError(t, err)

	// when
	_, err = cmd.SupabaseExchange(context.Background(), input)

	// then
	require.NoError(t, err)
}

func Test_SupabaseExchangeCommand_SupabaseExchange_shouldReturnError_whenEnsurePrivateSpaceFails(t *testing.T) {
	t.Parallel()

	// given
	ensureErr := errors.New("ensure failed")
	ensurerMock := newMockprivateSpaceEnsurer(t)
	ensurerMock.On("EnsurePrivateSpace", mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return(ensureErr)
	cmd := newExistingAccountLinkCommand(t, ensurerMock)
	input, err := authservice.NewSupabaseExchangeInput("supabase-jwt", "test-org")
	require.NoError(t, err)

	// when
	output, err := cmd.SupabaseExchange(context.Background(), input)

	// then
	require.ErrorIs(t, err, ensureErr)
	assert.Nil(t, output)
}
