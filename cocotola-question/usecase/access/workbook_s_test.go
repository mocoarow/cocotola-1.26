package access_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/mocoarow/cocotola-1.26/cocotola-question/domain"
	domainworkbook "github.com/mocoarow/cocotola-1.26/cocotola-question/domain/workbook"
	"github.com/mocoarow/cocotola-1.26/cocotola-question/usecase/access"
)

const (
	fixtureOrganizationID      = "org-1"
	fixtureOtherOrganizationID = "org-2"
	fixtureOperatorID          = "user-1"
	fixtureWorkbookID          = "wb-1"
)

func newWorkbook(organizationID string, visibility domainworkbook.Visibility) *domainworkbook.Workbook {
	now := time.Date(2026, 4, 25, 0, 0, 0, 0, time.UTC)
	return domainworkbook.ReconstructWorkbook(fixtureWorkbookID, "space-1", "owner-1", organizationID, "Title", "", visibility, domainworkbook.LanguageJa(), "", 1, now, now)
}

func Test_AuthorizeWorkbook_shouldNotCheckAuthorization_whenPublicInSameOrganization(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	// given
	checker := newMockauthorizationChecker(t)
	wb := newWorkbook(fixtureOrganizationID, domainworkbook.VisibilityPublic())

	// when
	err := access.AuthorizeWorkbook(ctx, checker, wb, fixtureOrganizationID, fixtureOperatorID, domain.ActionViewWorkbook())

	// then
	require.NoError(t, err)
	checker.AssertNotCalled(t, "IsAllowed", mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything)
}

func Test_AuthorizeWorkbook_shouldCheckAuthorization_whenPublicInAnotherOrganization(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	// given
	resource, err := domain.ResourceWorkbook(fixtureWorkbookID)
	require.NoError(t, err)
	checker := newMockauthorizationChecker(t)
	checker.On("IsAllowed", mock.Anything, fixtureOrganizationID, fixtureOperatorID, domain.ActionViewWorkbook(), resource).Return(true, nil)
	wb := newWorkbook(fixtureOtherOrganizationID, domainworkbook.VisibilityPublic())

	// when
	err = access.AuthorizeWorkbook(ctx, checker, wb, fixtureOrganizationID, fixtureOperatorID, domain.ActionViewWorkbook())

	// then
	require.NoError(t, err)
}

func Test_AuthorizeWorkbook_shouldReturnForbidden_whenPublicInAnotherOrganizationAndNotAllowed(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	// given
	resource, err := domain.ResourceWorkbook(fixtureWorkbookID)
	require.NoError(t, err)
	checker := newMockauthorizationChecker(t)
	checker.On("IsAllowed", mock.Anything, fixtureOrganizationID, fixtureOperatorID, domain.ActionStudyWorkbook(), resource).Return(false, nil)
	wb := newWorkbook(fixtureOtherOrganizationID, domainworkbook.VisibilityPublic())

	// when
	err = access.AuthorizeWorkbook(ctx, checker, wb, fixtureOrganizationID, fixtureOperatorID, domain.ActionStudyWorkbook())

	// then
	require.ErrorIs(t, err, domain.ErrForbidden)
}

func Test_AuthorizeWorkbook_shouldCheckAuthorization_whenPrivate(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	// given
	resource, err := domain.ResourceWorkbook(fixtureWorkbookID)
	require.NoError(t, err)
	checker := newMockauthorizationChecker(t)
	checker.On("IsAllowed", mock.Anything, fixtureOrganizationID, fixtureOperatorID, domain.ActionViewWorkbook(), resource).Return(true, nil)
	wb := newWorkbook(fixtureOrganizationID, domainworkbook.VisibilityPrivate())

	// when
	err = access.AuthorizeWorkbook(ctx, checker, wb, fixtureOrganizationID, fixtureOperatorID, domain.ActionViewWorkbook())

	// then
	require.NoError(t, err)
}

func Test_AuthorizeWorkbook_shouldReturnForbidden_whenPrivateAndNotAllowed(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	// given
	resource, err := domain.ResourceWorkbook(fixtureWorkbookID)
	require.NoError(t, err)
	checker := newMockauthorizationChecker(t)
	checker.On("IsAllowed", mock.Anything, fixtureOrganizationID, fixtureOperatorID, domain.ActionViewWorkbook(), resource).Return(false, nil)
	wb := newWorkbook(fixtureOrganizationID, domainworkbook.VisibilityPrivate())

	// when
	err = access.AuthorizeWorkbook(ctx, checker, wb, fixtureOrganizationID, fixtureOperatorID, domain.ActionViewWorkbook())

	// then
	require.ErrorIs(t, err, domain.ErrForbidden)
}

func Test_AuthorizeWorkbook_shouldReturnCheckerError_whenAuthorizationCheckFails(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	// given
	errCheck := errors.New("check failed")
	checker := newMockauthorizationChecker(t)
	checker.On("IsAllowed", mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return(false, errCheck)
	wb := newWorkbook(fixtureOrganizationID, domainworkbook.VisibilityPrivate())

	// when
	err := access.AuthorizeWorkbook(ctx, checker, wb, fixtureOrganizationID, fixtureOperatorID, domain.ActionViewWorkbook())

	// then
	require.ErrorIs(t, err, errCheck)
}
