package question

import (
	"context"
	"fmt"

	"github.com/mocoarow/cocotola-1.26/cocotola-question/domain"
	questionservice "github.com/mocoarow/cocotola-1.26/cocotola-question/service/question"
	"github.com/mocoarow/cocotola-1.26/cocotola-question/usecase/access"
)

// GetQuestionQuery handles question retrieval.
type GetQuestionQuery struct {
	questionRepo questionFinder
	workbookRepo workbookFinder
	authChecker  authorizationChecker
}

// NewGetQuestionQuery returns a new GetQuestionQuery.
func NewGetQuestionQuery(questionRepo questionFinder, workbookRepo workbookFinder, authChecker authorizationChecker) *GetQuestionQuery {
	return &GetQuestionQuery{
		questionRepo: questionRepo,
		workbookRepo: workbookRepo,
		authChecker:  authChecker,
	}
}

// GetQuestion retrieves a question by ID.
func (q *GetQuestionQuery) GetQuestion(ctx context.Context, input *questionservice.GetQuestionInput) (*questionservice.GetQuestionOutput, error) {
	wb, err := q.workbookRepo.FindByID(ctx, input.WorkbookID)
	if err != nil {
		return nil, fmt.Errorf("find workbook: %w", err)
	}

	if err := access.AuthorizeWorkbook(ctx, q.authChecker, wb, input.OrganizationID, input.OperatorID, domain.ActionViewWorkbook()); err != nil {
		return nil, fmt.Errorf("authorize workbook: %w", err)
	}

	question, err := q.questionRepo.FindByID(ctx, input.WorkbookID, input.QuestionID)
	if err != nil {
		return nil, fmt.Errorf("find question: %w", err)
	}

	return &questionservice.GetQuestionOutput{Item: toServiceItem(question)}, nil
}
