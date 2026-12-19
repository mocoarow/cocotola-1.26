package study

import (
	"context"
	"fmt"

	"github.com/mocoarow/cocotola-1.26/cocotola-question/domain"
	studyservice "github.com/mocoarow/cocotola-1.26/cocotola-question/service/study"
	"github.com/mocoarow/cocotola-1.26/cocotola-question/usecase/access"
)

// GetStudySummaryQuery returns the available review/new question counts for a
// workbook without loading the question payloads.
type GetStudySummaryQuery struct {
	studyRecordRepo studyRecordFinder
	activeListRepo  activeQuestionListFinder
	workbookRepo    workbookFinder
	authChecker     authorizationChecker
	config          UsecaseConfig
}

// NewGetStudySummaryQuery returns a new GetStudySummaryQuery.
func NewGetStudySummaryQuery(
	studyRecordRepo studyRecordFinder,
	activeListRepo activeQuestionListFinder,
	workbookRepo workbookFinder,
	authChecker authorizationChecker,
	config UsecaseConfig,
) *GetStudySummaryQuery {
	return &GetStudySummaryQuery{
		studyRecordRepo: studyRecordRepo,
		activeListRepo:  activeListRepo,
		workbookRepo:    workbookRepo,
		authChecker:     authChecker,
		config:          config,
	}
}

// GetStudySummary returns the count of due/new questions for the workbook.
func (q *GetStudySummaryQuery) GetStudySummary(ctx context.Context, input *studyservice.GetStudySummaryInput) (*studyservice.GetStudySummaryOutput, error) {
	wb, err := q.workbookRepo.FindByID(ctx, input.WorkbookID)
	if err != nil {
		return nil, fmt.Errorf("find workbook: %w", err)
	}

	if err := access.AuthorizeWorkbook(ctx, q.authChecker, wb, input.OrganizationID, input.OperatorID, domain.ActionStudyWorkbook()); err != nil {
		return nil, fmt.Errorf("authorize workbook: %w", err)
	}

	activeList, err := q.activeListRepo.FindByWorkbookID(ctx, input.WorkbookID)
	if err != nil {
		return nil, fmt.Errorf("find active question list: %w", err)
	}

	studyRecords, err := q.studyRecordRepo.FindByWorkbookID(ctx, input.OperatorID, input.WorkbookID)
	if err != nil {
		return nil, fmt.Errorf("find study records: %w", err)
	}

	_, _, reviewCount, newCount := classifyQuestionIDs(activeList.Entries(), studyRecords, q.config.Now(), input.Practice)

	return &studyservice.GetStudySummaryOutput{
		NewCount:               newCount,
		ReviewCount:            reviewCount,
		TotalDue:               reviewCount + newCount,
		ReviewRatioNumerator:   ReviewRatioNumerator,
		ReviewRatioDenominator: ReviewRatioDenominator,
	}, nil
}
