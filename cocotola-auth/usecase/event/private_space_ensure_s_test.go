package event_test

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/mocoarow/cocotola-1.26/cocotola-auth/domain"
	domainrbac "github.com/mocoarow/cocotola-1.26/cocotola-auth/domain/rbac"
	domainspace "github.com/mocoarow/cocotola-1.26/cocotola-auth/domain/space"
	domainuser "github.com/mocoarow/cocotola-1.26/cocotola-auth/domain/user"
	eventusecase "github.com/mocoarow/cocotola-1.26/cocotola-auth/usecase/event"
)

const fixturePrivateLoginID = "user@example.com"

var (
	fixturePrivateKeyName   = "private@@" + fixturePrivateLoginID
	fixturePrivateSpaceID   = domain.MustParseSpaceID("00000000-0000-7000-8000-000000000040")
	errEnsurePrivateSpaceDB = errors.New("db error")
)

type ensurePrivateSpaceMocks struct {
	spaceRepo  *mockprivateSpaceRepository
	policyRepo *mockuserPolicyAdder
}

func newEnsurePrivateSpaceMocks(t *testing.T) ensurePrivateSpaceMocks {
	t.Helper()
	return ensurePrivateSpaceMocks{
		spaceRepo:  newMockprivateSpaceRepository(t),
		policyRepo: newMockuserPolicyAdder(t),
	}
}

func (m ensurePrivateSpaceMocks) handler() *eventusecase.PrivateSpaceHandler {
	return eventusecase.NewPrivateSpaceHandler(m.spaceRepo, m.policyRepo, slog.Default())
}

func (m ensurePrivateSpaceMocks) givenSpaceMissing() {
	m.spaceRepo.On("FindByKeyName", mock.Anything, fixtureOrgID, fixturePrivateKeyName).Return(nil, domain.ErrSpaceNotFound).Once()
}

func (m ensurePrivateSpaceMocks) givenSpaceExists(ownerID domain.AppUserID) {
	s := domainspace.ReconstructSpace(fixturePrivateSpaceID, fixtureOrgID, ownerID, fixturePrivateKeyName, "Private(user@example.com)", domainspace.TypePrivate(), false)
	m.spaceRepo.On("FindByKeyName", mock.Anything, fixtureOrgID, fixturePrivateKeyName).Return(s, nil).Once()
}

// capturePrivateSpaceSave records the space passed to Save and returns saveErr.
func (m ensurePrivateSpaceMocks) capturePrivateSpaceSave(t *testing.T, saveErr error) *domainspace.Space {
	t.Helper()
	saved := new(domainspace.Space)
	m.spaceRepo.On("Save", mock.Anything, mock.AnythingOfType("*space.Space")).Run(func(args mock.Arguments) {
		s, ok := args.Get(1).(*domainspace.Space)
		require.True(t, ok)
		*saved = *s
	}).Return(saveErr).Once()
	return saved
}

func (m ensurePrivateSpaceMocks) acceptPolicies() {
	m.policyRepo.On("AddPolicyForUser", mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return(nil)
}

// expectPrivateSpacePolicies expects exactly the policies a private space owner holds.
func (m ensurePrivateSpaceMocks) expectPrivateSpacePolicies(spaceID func() domain.SpaceID) {
	onSpace := func(r domainrbac.Resource) bool { return r == domainrbac.ResourceSpace(spaceID()) }
	expect := func(action domainrbac.Action, resource any) {
		m.policyRepo.On("AddPolicyForUser", mock.Anything, fixtureOrgID, fixtureAppUserID, action, resource, domainrbac.EffectAllow()).Return(nil).Once()
	}
	expect(domainrbac.ActionListSpaces(), domainrbac.ResourceAny())
	expect(domainrbac.ActionViewSpace(), mock.MatchedBy(onSpace))
	expect(domainrbac.ActionCreateWorkbook(), mock.MatchedBy(onSpace))
	expect(domainrbac.ActionViewWorkbook(), mock.MatchedBy(onSpace))
	expect(domainrbac.ActionUpdateWorkbook(), mock.MatchedBy(onSpace))
	expect(domainrbac.ActionDeleteWorkbook(), mock.MatchedBy(onSpace))
	expect(domainrbac.ActionImportWorkbook(), domainrbac.ResourceAny())
}

func Test_PrivateSpaceHandler_EnsurePrivateSpace_shouldSavePrivateSpaceOfUser_whenSpaceIsMissing(t *testing.T) {
	t.Parallel()

	// given
	m := newEnsurePrivateSpaceMocks(t)
	m.givenSpaceMissing()
	saved := m.capturePrivateSpaceSave(t, nil)
	m.acceptPolicies()

	// when
	err := m.handler().EnsurePrivateSpace(context.Background(), fixtureOrgID, fixtureAppUserID, fixturePrivateLoginID)

	// then
	require.NoError(t, err)
	assert.Equal(t,
		[]any{fixtureOrgID, fixtureAppUserID, fixturePrivateKeyName, "Private(user@example.com)", domainspace.TypePrivate()},
		[]any{saved.OrganizationID(), saved.OwnerID(), saved.KeyName(), saved.Name(), saved.SpaceType()})
}

func Test_PrivateSpaceHandler_EnsurePrivateSpace_shouldGrantPoliciesOnCreatedSpace_whenSpaceIsMissing(t *testing.T) {
	t.Parallel()

	// given
	m := newEnsurePrivateSpaceMocks(t)
	m.givenSpaceMissing()
	saved := m.capturePrivateSpaceSave(t, nil)
	m.expectPrivateSpacePolicies(func() domain.SpaceID { return saved.ID() })

	// when
	err := m.handler().EnsurePrivateSpace(context.Background(), fixtureOrgID, fixtureAppUserID, fixturePrivateLoginID)

	// then
	require.NoError(t, err)
}

func Test_PrivateSpaceHandler_EnsurePrivateSpace_shouldGrantPoliciesOnExistingSpace_whenSpaceExists(t *testing.T) {
	t.Parallel()

	// given
	m := newEnsurePrivateSpaceMocks(t)
	m.givenSpaceExists(fixtureAppUserID)
	m.expectPrivateSpacePolicies(func() domain.SpaceID { return fixturePrivateSpaceID })

	// when
	err := m.handler().EnsurePrivateSpace(context.Background(), fixtureOrgID, fixtureAppUserID, fixturePrivateLoginID)

	// then
	require.NoError(t, err)
	m.spaceRepo.AssertNotCalled(t, "Save", mock.Anything, mock.Anything)
}

func Test_PrivateSpaceHandler_EnsurePrivateSpace_shouldGrantPoliciesOnRereadSpace_whenSaveIsDuplicate(t *testing.T) {
	t.Parallel()

	// given
	m := newEnsurePrivateSpaceMocks(t)
	m.givenSpaceMissing()
	m.capturePrivateSpaceSave(t, domain.ErrDuplicateEntry)
	m.givenSpaceExists(fixtureAppUserID)
	m.expectPrivateSpacePolicies(func() domain.SpaceID { return fixturePrivateSpaceID })

	// when
	err := m.handler().EnsurePrivateSpace(context.Background(), fixtureOrgID, fixtureAppUserID, fixturePrivateLoginID)

	// then
	require.NoError(t, err)
}

func Test_PrivateSpaceHandler_EnsurePrivateSpace_shouldReturnError_whenRereadAfterDuplicateFails(t *testing.T) {
	t.Parallel()

	// given
	m := newEnsurePrivateSpaceMocks(t)
	m.givenSpaceMissing()
	m.capturePrivateSpaceSave(t, domain.ErrDuplicateEntry)
	m.spaceRepo.On("FindByKeyName", mock.Anything, fixtureOrgID, fixturePrivateKeyName).Return(nil, errEnsurePrivateSpaceDB).Once()

	// when
	err := m.handler().EnsurePrivateSpace(context.Background(), fixtureOrgID, fixtureAppUserID, fixturePrivateLoginID)

	// then
	require.ErrorIs(t, err, errEnsurePrivateSpaceDB)
}

func Test_PrivateSpaceHandler_EnsurePrivateSpace_shouldReturnErrSpaceOwnerMismatch_whenSpaceIsOwnedByAnotherUser(t *testing.T) {
	t.Parallel()

	// given
	m := newEnsurePrivateSpaceMocks(t)
	m.givenSpaceExists(fixtureUser1)

	// when
	err := m.handler().EnsurePrivateSpace(context.Background(), fixtureOrgID, fixtureAppUserID, fixturePrivateLoginID)

	// then
	require.ErrorIs(t, err, domainspace.ErrSpaceOwnerMismatch)
}

func Test_PrivateSpaceHandler_EnsurePrivateSpace_shouldReturnError_whenFindFails(t *testing.T) {
	t.Parallel()

	// given
	m := newEnsurePrivateSpaceMocks(t)
	m.spaceRepo.On("FindByKeyName", mock.Anything, fixtureOrgID, fixturePrivateKeyName).Return(nil, errEnsurePrivateSpaceDB)

	// when
	err := m.handler().EnsurePrivateSpace(context.Background(), fixtureOrgID, fixtureAppUserID, fixturePrivateLoginID)

	// then
	require.ErrorIs(t, err, errEnsurePrivateSpaceDB)
}

func Test_PrivateSpaceHandler_EnsurePrivateSpace_shouldReturnError_whenSaveFails(t *testing.T) {
	t.Parallel()

	// given
	m := newEnsurePrivateSpaceMocks(t)
	m.givenSpaceMissing()
	m.capturePrivateSpaceSave(t, errEnsurePrivateSpaceDB)

	// when
	err := m.handler().EnsurePrivateSpace(context.Background(), fixtureOrgID, fixtureAppUserID, fixturePrivateLoginID)

	// then
	require.ErrorIs(t, err, errEnsurePrivateSpaceDB)
}

func Test_PrivateSpaceHandler_EnsurePrivateSpace_shouldReturnError_whenAddPolicyFails(t *testing.T) {
	t.Parallel()

	// given
	m := newEnsurePrivateSpaceMocks(t)
	m.givenSpaceExists(fixtureAppUserID)
	m.policyRepo.On("AddPolicyForUser", mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return(errEnsurePrivateSpaceDB)

	// when
	err := m.handler().EnsurePrivateSpace(context.Background(), fixtureOrgID, fixtureAppUserID, fixturePrivateLoginID)

	// then
	require.ErrorIs(t, err, errEnsurePrivateSpaceDB)
}

func Test_PrivateSpaceHandler_EnsurePrivateSpace_shouldSkip_whenLoginIDIsTooLongForKeyName(t *testing.T) {
	t.Parallel()

	// given
	m := newEnsurePrivateSpaceMocks(t)
	loginID := strings.Repeat("a", 42)

	// when
	err := m.handler().EnsurePrivateSpace(context.Background(), fixtureOrgID, fixtureAppUserID, loginID)

	// then
	require.NoError(t, err)
}

func Test_PrivateSpaceHandler_EnsurePrivateSpace_shouldSkip_whenUserIsGuest(t *testing.T) {
	t.Parallel()

	// given
	m := newEnsurePrivateSpaceMocks(t)
	loginID := domainuser.NewGuestLoginID("acme")

	// when
	err := m.handler().EnsurePrivateSpace(context.Background(), fixtureOrgID, fixtureAppUserID, loginID)

	// then
	require.NoError(t, err)
}
