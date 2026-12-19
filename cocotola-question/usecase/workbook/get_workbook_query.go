package workbook

import (
	"context"
	"fmt"

	"github.com/mocoarow/cocotola-1.26/cocotola-question/domain"
	workbookservice "github.com/mocoarow/cocotola-1.26/cocotola-question/service/workbook"
	"github.com/mocoarow/cocotola-1.26/cocotola-question/usecase/access"
)

// GetWorkbookQuery handles workbook retrieval.
type GetWorkbookQuery struct {
	workbookRepo workbookFinder
	authChecker  authorizationChecker
}

// NewGetWorkbookQuery returns a new GetWorkbookQuery.
func NewGetWorkbookQuery(workbookRepo workbookFinder, authChecker authorizationChecker) *GetWorkbookQuery {
	return &GetWorkbookQuery{
		workbookRepo: workbookRepo,
		authChecker:  authChecker,
	}
}

// GetWorkbook retrieves a workbook by ID.
func (q *GetWorkbookQuery) GetWorkbook(ctx context.Context, input *workbookservice.GetWorkbookInput) (*workbookservice.GetWorkbookOutput, error) {
	wb, err := q.workbookRepo.FindByID(ctx, input.WorkbookID)
	if err != nil {
		return nil, fmt.Errorf("find workbook: %w", err)
	}

	if err := access.AuthorizeWorkbook(ctx, q.authChecker, wb, input.OrganizationID, input.OperatorID, domain.ActionViewWorkbook()); err != nil {
		return nil, fmt.Errorf("authorize workbook: %w", err)
	}

	return &workbookservice.GetWorkbookOutput{
		Item: workbookservice.Item{
			WorkbookID:     wb.ID(),
			SpaceID:        wb.SpaceID(),
			OwnerID:        wb.OwnerID(),
			OrganizationID: wb.OrganizationID(),
			Title:          wb.Title(),
			Description:    wb.Description(),
			Visibility:     wb.Visibility().Value(),
			Language:       wb.Language().Value(),
			SeedKey:        wb.SeedKey(),
			CreatedAt:      wb.CreatedAt(),
			UpdatedAt:      wb.UpdatedAt(),
		},
	}, nil
}
