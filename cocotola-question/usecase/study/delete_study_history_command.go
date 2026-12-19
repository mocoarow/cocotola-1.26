package study

import (
	"context"
	"fmt"

	"github.com/mocoarow/cocotola-1.26/cocotola-question/domain"
	studyservice "github.com/mocoarow/cocotola-1.26/cocotola-question/service/study"
	"github.com/mocoarow/cocotola-1.26/cocotola-question/usecase/access"
)

// DeleteStudyHistoryCommand clears the operator's study records for a workbook;
// authorization mirrors GetStudyQuestions.
type DeleteStudyHistoryCommand struct {
	studyRecordDeleter studyRecordDeleter
	workbookRepo       workbookFinder
	authChecker        authorizationChecker
}

// NewDeleteStudyHistoryCommand returns a new DeleteStudyHistoryCommand.
func NewDeleteStudyHistoryCommand(
	studyRecordDeleter studyRecordDeleter,
	workbookRepo workbookFinder,
	authChecker authorizationChecker,
) *DeleteStudyHistoryCommand {
	return &DeleteStudyHistoryCommand{
		studyRecordDeleter: studyRecordDeleter,
		workbookRepo:       workbookRepo,
		authChecker:        authChecker,
	}
}

// DeleteStudyHistory clears all study records the operator has for the workbook.
// Idempotent: returns nil even when no records exist.
func (c *DeleteStudyHistoryCommand) DeleteStudyHistory(ctx context.Context, input *studyservice.DeleteStudyHistoryInput) error {
	wb, err := c.workbookRepo.FindByID(ctx, input.WorkbookID)
	if err != nil {
		return fmt.Errorf("find workbook: %w", err)
	}

	if err := access.AuthorizeWorkbook(ctx, c.authChecker, wb, input.OrganizationID, input.OperatorID, domain.ActionStudyWorkbook()); err != nil {
		return fmt.Errorf("authorize workbook: %w", err)
	}

	if err := c.studyRecordDeleter.DeleteByWorkbookID(ctx, input.OperatorID, input.WorkbookID); err != nil {
		return fmt.Errorf("delete study records: %w", err)
	}

	return nil
}
