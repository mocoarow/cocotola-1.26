package question

import (
	"context"
	"fmt"

	"github.com/mocoarow/cocotola-1.26/cocotola-question/domain"
	questionservice "github.com/mocoarow/cocotola-1.26/cocotola-question/service/question"
	"github.com/mocoarow/cocotola-1.26/cocotola-question/usecase/access"
)

// ListQuestionsQuery handles listing questions in a workbook.
type ListQuestionsQuery struct {
	questionRepo questionFinder
	workbookRepo workbookFinder
	authChecker  authorizationChecker
}

// NewListQuestionsQuery returns a new ListQuestionsQuery.
func NewListQuestionsQuery(questionRepo questionFinder, workbookRepo workbookFinder, authChecker authorizationChecker) *ListQuestionsQuery {
	return &ListQuestionsQuery{
		questionRepo: questionRepo,
		workbookRepo: workbookRepo,
		authChecker:  authChecker,
	}
}

// ListQuestions returns all questions in a workbook.
func (q *ListQuestionsQuery) ListQuestions(ctx context.Context, input *questionservice.ListQuestionsInput) (*questionservice.ListQuestionsOutput, error) {
	wb, err := q.workbookRepo.FindByID(ctx, input.WorkbookID)
	if err != nil {
		return nil, fmt.Errorf("find workbook: %w", err)
	}

	if err := access.AuthorizeWorkbook(ctx, q.authChecker, wb, input.OrganizationID, input.OperatorID, domain.ActionViewWorkbook()); err != nil {
		return nil, fmt.Errorf("authorize workbook: %w", err)
	}

	questions, err := q.questionRepo.FindByWorkbookID(ctx, input.WorkbookID)
	if err != nil {
		return nil, fmt.Errorf("find questions: %w", err)
	}

	items := make([]questionservice.Item, len(questions))
	for i := range questions {
		items[i] = toServiceItem(&questions[i])
	}

	return &questionservice.ListQuestionsOutput{Questions: items}, nil
}
