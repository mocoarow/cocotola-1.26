package access

import (
	"context"
	"fmt"

	"github.com/mocoarow/cocotola-1.26/cocotola-question/domain"
	domainworkbook "github.com/mocoarow/cocotola-1.26/cocotola-question/domain/workbook"
)

type authorizationChecker interface {
	IsAllowed(ctx context.Context, organizationID string, operatorID string, action domain.Action, resource domain.Resource) (bool, error)
}

// AuthorizeWorkbook allows a workbook that is public in the operator's organization without a permission check.
// Any other workbook requires the operator to hold the action on it, otherwise it returns domain.ErrForbidden.
func AuthorizeWorkbook(ctx context.Context, checker authorizationChecker, wb *domainworkbook.Workbook, organizationID string, operatorID string, action domain.Action) error {
	if wb.IsPublicIn(organizationID) {
		return nil
	}

	resource, err := domain.ResourceWorkbook(wb.ID())
	if err != nil {
		return fmt.Errorf("resource workbook: %w", err)
	}

	allowed, err := checker.IsAllowed(ctx, organizationID, operatorID, action, resource)
	if err != nil {
		return fmt.Errorf("authorization check: %w", err)
	}
	if !allowed {
		return domain.ErrForbidden
	}

	return nil
}
