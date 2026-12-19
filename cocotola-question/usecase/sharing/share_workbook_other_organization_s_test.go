package sharing_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/mocoarow/cocotola-1.26/cocotola-question/domain"
	domainworkbook "github.com/mocoarow/cocotola-1.26/cocotola-question/domain/workbook"
	sharingusecase "github.com/mocoarow/cocotola-1.26/cocotola-question/usecase/sharing"
)

const fixtureOtherOrganizationID = "org-2"

func Test_ShareWorkbookCommand_shouldReturnForbidden_whenPublicWorkbookBelongsToAnotherOrganization(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	// given
	authChecker := newMockauthorizationChecker(t)
	authChecker.On("IsAllowed", mock.Anything, fixtureOrganizationID, fixtureOperatorID, domain.ActionImportWorkbook(), domain.ResourceAny()).Return(true, nil)

	now := time.Date(2026, 4, 27, 0, 0, 0, 0, time.UTC)
	otherOrgWB, err := domainworkbook.NewWorkbook(fixtureWorkbookID, "public-space", "system-owner", fixtureOtherOrganizationID, "Title", "Desc", domainworkbook.VisibilityPublic(), domainworkbook.LanguageJa(), now, now)
	require.NoError(t, err)
	wbFinder := newMockworkbookFinder(t)
	wbFinder.On("FindByID", mock.Anything, fixtureWorkbookID).Return(otherOrgWB, nil)

	cmd := sharingusecase.NewShareWorkbookCommand(newMockreferenceSaver(t), wbFinder, authChecker)

	// when
	_, err = cmd.ShareWorkbook(ctx, newShareWorkbookInput(t))

	// then
	require.ErrorIs(t, err, domain.ErrForbidden)
}
