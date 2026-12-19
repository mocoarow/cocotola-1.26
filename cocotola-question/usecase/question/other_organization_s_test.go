package question_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/mocoarow/cocotola-1.26/cocotola-question/domain"
	domainworkbook "github.com/mocoarow/cocotola-1.26/cocotola-question/domain/workbook"
	questionusecase "github.com/mocoarow/cocotola-1.26/cocotola-question/usecase/question"
)

const fixtureOtherOrganizationID = "org-2"

func newPublicWorkbookOfOtherOrganization() *domainworkbook.Workbook {
	now := time.Now()
	return domainworkbook.ReconstructWorkbook(fixtureWorkbookID, "space-1", "other-owner", fixtureOtherOrganizationID, "title", "", domainworkbook.VisibilityPublic(), domainworkbook.LanguageJa(), "", 1, now, now)
}

func Test_GetQuestionQuery_shouldReturnForbidden_whenPublicWorkbookBelongsToAnotherOrganization(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	// given
	wbResource, err := domain.ResourceWorkbook(fixtureWorkbookID)
	require.NoError(t, err)
	wbFinder := newMockworkbookFinder(t)
	wbFinder.On("FindByID", mock.Anything, fixtureWorkbookID).Return(newPublicWorkbookOfOtherOrganization(), nil)
	authChecker := newMockauthorizationChecker(t)
	authChecker.On("IsAllowed", mock.Anything, fixtureOrganizationID, fixtureOperatorID, domain.ActionViewWorkbook(), wbResource).Return(false, nil)

	q := questionusecase.NewGetQuestionQuery(nil, wbFinder, authChecker)

	// when
	_, err = q.GetQuestion(ctx, newGetQuestionInput(t))

	// then
	require.ErrorIs(t, err, domain.ErrForbidden)
}

func Test_ListQuestionsQuery_shouldReturnForbidden_whenPublicWorkbookBelongsToAnotherOrganization(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	// given
	wbResource, err := domain.ResourceWorkbook(fixtureWorkbookID)
	require.NoError(t, err)
	wbFinder := newMockworkbookFinder(t)
	wbFinder.On("FindByID", mock.Anything, fixtureWorkbookID).Return(newPublicWorkbookOfOtherOrganization(), nil)
	authChecker := newMockauthorizationChecker(t)
	authChecker.On("IsAllowed", mock.Anything, fixtureOrganizationID, fixtureOperatorID, domain.ActionViewWorkbook(), wbResource).Return(false, nil)

	q := questionusecase.NewListQuestionsQuery(nil, wbFinder, authChecker)

	// when
	_, err = q.ListQuestions(ctx, newListQuestionsInput(t))

	// then
	require.ErrorIs(t, err, domain.ErrForbidden)
}
