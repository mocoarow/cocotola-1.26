package workbook_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/mocoarow/cocotola-1.26/cocotola-question/domain"
	domainworkbook "github.com/mocoarow/cocotola-1.26/cocotola-question/domain/workbook"
	workbookusecase "github.com/mocoarow/cocotola-1.26/cocotola-question/usecase/workbook"
)

const fixtureOtherOrganizationID = "org-2"

func newFixturePublicWorkbookOfOtherOrganization() *domainworkbook.Workbook {
	now := time.Now()
	return domainworkbook.ReconstructWorkbook(fixtureWorkbookID, fixtureSpaceID, "other-owner", fixtureOtherOrganizationID, "title", "", domainworkbook.VisibilityPublic(), domainworkbook.LanguageJa(), "", 1, now, now)
}

func Test_GetWorkbookQuery_shouldReturnForbidden_whenPublicWorkbookBelongsToAnotherOrganization(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	// given
	wbResource, err := domain.ResourceWorkbook(fixtureWorkbookID)
	require.NoError(t, err)
	wbFinder := newMockworkbookFinder(t)
	wbFinder.On("FindByID", mock.Anything, fixtureWorkbookID).Return(newFixturePublicWorkbookOfOtherOrganization(), nil)
	authChecker := newMockauthorizationChecker(t)
	authChecker.On("IsAllowed", mock.Anything, fixtureOrganizationID, fixtureOperatorID, domain.ActionViewWorkbook(), wbResource).Return(false, nil)

	q := workbookusecase.NewGetWorkbookQuery(wbFinder, authChecker)

	// when
	_, err = q.GetWorkbook(ctx, newGetWorkbookInput(t))

	// then
	require.ErrorIs(t, err, domain.ErrForbidden)
}
