package study_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/mocoarow/cocotola-1.26/cocotola-question/contentjson"
	"github.com/mocoarow/cocotola-1.26/cocotola-question/domain"
	domainworkbook "github.com/mocoarow/cocotola-1.26/cocotola-question/domain/workbook"
	studyusecase "github.com/mocoarow/cocotola-1.26/cocotola-question/usecase/study"
)

const fixtureOtherOrganizationID = "org-2"

func fixturePublicWorkbookOfOtherOrganization() *domainworkbook.Workbook {
	now := time.Date(2026, 4, 25, 0, 0, 0, 0, time.UTC)
	return domainworkbook.ReconstructWorkbook(fixtureWorkbookID, "public-space-2", "system-owner", fixtureOtherOrganizationID, "Public WB", "desc", domainworkbook.VisibilityPublic(), domainworkbook.LanguageJa(), "", 1, now, now)
}

func newForbiddingStudyAuthChecker(t *testing.T) *mockauthorizationChecker {
	t.Helper()
	wbResource, err := domain.ResourceWorkbook(fixtureWorkbookID)
	require.NoError(t, err)
	authChecker := newMockauthorizationChecker(t)
	authChecker.On("IsAllowed", mock.Anything, fixtureOrganizationID, fixtureOperatorID, domain.ActionStudyWorkbook(), wbResource).Return(false, nil)
	return authChecker
}

func newWorkbookFinderOfOtherOrganization(t *testing.T) *mockworkbookFinder {
	t.Helper()
	workbookRepo := newMockworkbookFinder(t)
	workbookRepo.On("FindByID", mock.Anything, fixtureWorkbookID).Return(fixturePublicWorkbookOfOtherOrganization(), nil)
	return workbookRepo
}

func Test_GetStudyQuestionsQuery_shouldReturnForbidden_whenPublicWorkbookBelongsToAnotherOrganization(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	// given
	query := studyusecase.NewGetStudyQuestionsQuery(nil, nil, nil, newWorkbookFinderOfOtherOrganization(t), newForbiddingStudyAuthChecker(t), testConfig)

	// when
	_, err := query.GetStudyQuestions(ctx, newGetStudyQuestionsInput(t, 10))

	// then
	require.ErrorIs(t, err, domain.ErrForbidden)
}

func Test_GetStudySummaryQuery_shouldReturnForbidden_whenPublicWorkbookBelongsToAnotherOrganization(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	// given
	query := studyusecase.NewGetStudySummaryQuery(nil, nil, newWorkbookFinderOfOtherOrganization(t), newForbiddingStudyAuthChecker(t), testConfig)

	// when
	_, err := query.GetStudySummary(ctx, newGetStudySummaryInput(t))

	// then
	require.ErrorIs(t, err, domain.ErrForbidden)
}

func Test_ListStudyRecordsQuery_shouldReturnForbidden_whenPublicWorkbookBelongsToAnotherOrganization(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	// given
	q := studyusecase.NewListStudyRecordsQuery(nil, newWorkbookFinderOfOtherOrganization(t), newForbiddingStudyAuthChecker(t))

	// when
	_, err := q.ListStudyRecords(ctx, newListStudyRecordsInput(t))

	// then
	require.ErrorIs(t, err, domain.ErrForbidden)
}

func Test_DeleteStudyHistoryCommand_shouldReturnForbidden_whenPublicWorkbookBelongsToAnotherOrganization(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	// given
	cmd := studyusecase.NewDeleteStudyHistoryCommand(nil, newWorkbookFinderOfOtherOrganization(t), newForbiddingStudyAuthChecker(t))

	// when
	err := cmd.DeleteStudyHistory(ctx, newDeleteStudyHistoryInput(t))

	// then
	require.ErrorIs(t, err, domain.ErrForbidden)
}

func Test_RecordAnswerCommand_shouldReturnForbidden_whenPublicWorkbookBelongsToAnotherOrganization(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	// given
	cmd := studyusecase.NewRecordAnswerCommand(nil, nil, nil, nil, newWorkbookFinderOfOtherOrganization(t), newForbiddingStudyAuthChecker(t), nil, contentjson.Parser{}, testConfig)

	// when
	_, err := cmd.RecordAnswer(ctx, newRecordAnswerInputForWordFill(t, true))

	// then
	require.ErrorIs(t, err, domain.ErrForbidden)
}
