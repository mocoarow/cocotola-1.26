package workbook_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	libversioned "github.com/mocoarow/cocotola-1.26/cocotola-lib/domain/versioned"

	"github.com/mocoarow/cocotola-1.26/cocotola-question/domain"
	domainworkbook "github.com/mocoarow/cocotola-1.26/cocotola-question/domain/workbook"
	workbookservice "github.com/mocoarow/cocotola-1.26/cocotola-question/service/workbook"
	workbookusecase "github.com/mocoarow/cocotola-1.26/cocotola-question/usecase/workbook"
)

func newDeleteWorkbookInput(t *testing.T) *workbookservice.DeleteWorkbookInput {
	t.Helper()
	input, err := workbookservice.NewDeleteWorkbookInput(fixtureOperatorID, fixtureOrganizationID, fixtureWorkbookID)
	require.NoError(t, err)
	return input
}

func newFixtureWorkbook(ownerID string) *domainworkbook.Workbook {
	return domainworkbook.ReconstructWorkbook(fixtureWorkbookID, fixtureSpaceID, ownerID, fixtureOrganizationID, "title", "desc", domainworkbook.VisibilityPrivate(), domainworkbook.LanguageJa(), "", 1, time.Now(), time.Now())
}

func Test_DeleteWorkbookCommand_shouldDeleteWorkbook_whenOwnerDeletes(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	// given
	wbResource, err := domain.ResourceWorkbook(fixtureWorkbookID)
	require.NoError(t, err)

	authChecker := newMockauthorizationChecker(t)
	authChecker.On("IsAllowed", mock.Anything, fixtureOrganizationID, fixtureOperatorID, domain.ActionDeleteWorkbook(), wbResource).Return(true, nil)

	wbFinder := newMockworkbookFinder(t)
	wbFinder.On("FindByID", mock.Anything, fixtureWorkbookID).Return(newFixtureWorkbook(fixtureOperatorID), nil)

	wbDeleter := newMockworkbookDeleter(t)
	wbDeleter.On("Delete", mock.Anything, fixtureWorkbookID).Return(nil)

	ownedList, _ := domain.NewOwnedWorkbookList(fixtureOperatorID, []string{fixtureWorkbookID})
	listFinder := newMockownedWorkbookListFinder(t)
	listFinder.On("FindByOwnerID", mock.Anything, fixtureOperatorID).Return(ownedList, nil)

	listSaver := newMockownedWorkbookListSaver(t)
	listSaver.On("Save", mock.Anything, mock.Anything).Return(nil)

	cmd := workbookusecase.NewDeleteWorkbookCommand(wbFinder, wbDeleter, listFinder, listSaver, authChecker)
	input := newDeleteWorkbookInput(t)

	// when
	err = cmd.DeleteWorkbook(ctx, input)

	// then
	require.NoError(t, err)
}

func Test_DeleteWorkbookCommand_shouldReturnForbidden_whenNotAllowed(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	// given
	wbResource, err := domain.ResourceWorkbook(fixtureWorkbookID)
	require.NoError(t, err)

	authChecker := newMockauthorizationChecker(t)
	authChecker.On("IsAllowed", mock.Anything, fixtureOrganizationID, fixtureOperatorID, domain.ActionDeleteWorkbook(), wbResource).Return(false, nil)

	wbFinder := newMockworkbookFinder(t)
	wbFinder.On("FindByID", mock.Anything, fixtureWorkbookID).Return(newFixtureWorkbook(fixtureOperatorID), nil)

	cmd := workbookusecase.NewDeleteWorkbookCommand(wbFinder, nil, nil, nil, authChecker)
	input := newDeleteWorkbookInput(t)

	// when
	err = cmd.DeleteWorkbook(ctx, input)

	// then
	require.ErrorIs(t, err, domain.ErrForbidden)
}

func Test_DeleteWorkbookCommand_shouldReturnWorkbookNotFound_whenWorkbookDoesNotExist(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	// given
	authChecker := newMockauthorizationChecker(t)

	wbFinder := newMockworkbookFinder(t)
	wbFinder.On("FindByID", mock.Anything, fixtureWorkbookID).Return(nil, domain.ErrWorkbookNotFound)

	cmd := workbookusecase.NewDeleteWorkbookCommand(wbFinder, nil, nil, nil, authChecker)
	input := newDeleteWorkbookInput(t)

	// when
	err := cmd.DeleteWorkbook(ctx, input)

	// then
	require.ErrorIs(t, err, domain.ErrWorkbookNotFound)
}

func Test_DeleteWorkbookCommand_shouldReturnForbidden_whenNotOwner(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	// given
	wbResource, err := domain.ResourceWorkbook(fixtureWorkbookID)
	require.NoError(t, err)

	authChecker := newMockauthorizationChecker(t)
	authChecker.On("IsAllowed", mock.Anything, fixtureOrganizationID, fixtureOperatorID, domain.ActionDeleteWorkbook(), wbResource).Return(true, nil)

	wbFinder := newMockworkbookFinder(t)
	wbFinder.On("FindByID", mock.Anything, fixtureWorkbookID).Return(newFixtureWorkbook("other-user"), nil)

	cmd := workbookusecase.NewDeleteWorkbookCommand(wbFinder, nil, nil, nil, authChecker)
	input := newDeleteWorkbookInput(t)

	// when
	err = cmd.DeleteWorkbook(ctx, input)

	// then
	require.ErrorIs(t, err, domain.ErrForbidden)
}

const fixtureOtherWorkbookID = "other-workbook"

func fixtureVersionedOwnedList(t *testing.T, version int, workbookIDs ...string) *domain.OwnedWorkbookList {
	t.Helper()
	ownedList, err := domain.NewOwnedWorkbookList(fixtureOperatorID, workbookIDs)
	require.NoError(t, err)
	ownedList.SetVersion(version)
	return ownedList
}

func newDeletingCommand(t *testing.T, listFinder *mockownedWorkbookListFinder, listSaver *mockownedWorkbookListSaver) *workbookusecase.DeleteWorkbookCommand {
	t.Helper()
	wbResource, err := domain.ResourceWorkbook(fixtureWorkbookID)
	require.NoError(t, err)
	authChecker := newMockauthorizationChecker(t)
	authChecker.On("IsAllowed", mock.Anything, fixtureOrganizationID, fixtureOperatorID, domain.ActionDeleteWorkbook(), wbResource).Return(true, nil)
	wbFinder := newMockworkbookFinder(t)
	wbFinder.On("FindByID", mock.Anything, fixtureWorkbookID).Return(newFixtureWorkbook(fixtureOperatorID), nil)
	wbDeleter := newMockworkbookDeleter(t)
	wbDeleter.On("Delete", mock.Anything, fixtureWorkbookID).Return(nil).Once()
	return workbookusecase.NewDeleteWorkbookCommand(wbFinder, wbDeleter, listFinder, listSaver, authChecker)
}

func Test_DeleteWorkbookCommand_shouldDeleteWorkbook_whenOwnedListSaveConflictsOnce(t *testing.T) {
	t.Parallel()

	// given
	listFinder := newMockownedWorkbookListFinder(t)
	listFinder.On("FindByOwnerID", mock.Anything, fixtureOperatorID).Return(fixtureVersionedOwnedList(t, 1, fixtureWorkbookID), nil)
	listSaver := newMockownedWorkbookListSaver(t)
	listSaver.On("Save", mock.Anything, mock.Anything).Return(libversioned.ErrConcurrentModification).Once()
	listSaver.On("Save", mock.Anything, mock.Anything).Return(nil).Once()
	cmd := newDeletingCommand(t, listFinder, listSaver)

	// when
	err := cmd.DeleteWorkbook(context.Background(), newDeleteWorkbookInput(t))

	// then
	require.NoError(t, err)
}

func Test_DeleteWorkbookCommand_shouldSaveRereadOwnedList_whenOwnedListSaveConflicts(t *testing.T) {
	t.Parallel()

	// given
	listFinder := newMockownedWorkbookListFinder(t)
	listFinder.On("FindByOwnerID", mock.Anything, fixtureOperatorID).Return(fixtureVersionedOwnedList(t, 1, fixtureWorkbookID), nil).Once()
	listFinder.On("FindByOwnerID", mock.Anything, fixtureOperatorID).Return(fixtureVersionedOwnedList(t, 2, fixtureWorkbookID, fixtureOtherWorkbookID), nil).Once()
	listSaver := newMockownedWorkbookListSaver(t)
	listSaver.On("Save", mock.Anything, mock.Anything).Return(libversioned.ErrConcurrentModification).Once()
	listSaver.On("Save", mock.Anything, mock.MatchedBy(func(l *domain.OwnedWorkbookList) bool {
		return l.Version() == 2 && l.Size() == 1 && l.Contains(fixtureOtherWorkbookID)
	})).Return(nil).Once()
	cmd := newDeletingCommand(t, listFinder, listSaver)

	// when
	err := cmd.DeleteWorkbook(context.Background(), newDeleteWorkbookInput(t))

	// then
	require.NoError(t, err)
}

func Test_DeleteWorkbookCommand_shouldReturnConcurrentModification_whenOwnedListKeepsConflicting(t *testing.T) {
	t.Parallel()

	// given
	listFinder := newMockownedWorkbookListFinder(t)
	listFinder.On("FindByOwnerID", mock.Anything, fixtureOperatorID).Return(fixtureVersionedOwnedList(t, 1, fixtureWorkbookID), nil)
	listSaver := newMockownedWorkbookListSaver(t)
	listSaver.On("Save", mock.Anything, mock.Anything).Return(libversioned.ErrConcurrentModification)
	cmd := newDeletingCommand(t, listFinder, listSaver)

	// when
	err := cmd.DeleteWorkbook(context.Background(), newDeleteWorkbookInput(t))

	// then
	require.ErrorIs(t, err, libversioned.ErrConcurrentModification)
}

func Test_DeleteWorkbookCommand_shouldIdentifyWorkbookAndOwnerInError_whenOwnedListSaveFails(t *testing.T) {
	t.Parallel()

	// given
	listFinder := newMockownedWorkbookListFinder(t)
	listFinder.On("FindByOwnerID", mock.Anything, fixtureOperatorID).Return(fixtureVersionedOwnedList(t, 1, fixtureWorkbookID), nil)
	listSaver := newMockownedWorkbookListSaver(t)
	listSaver.On("Save", mock.Anything, mock.Anything).Return(errors.New("firestore unavailable"))
	cmd := newDeletingCommand(t, listFinder, listSaver)

	// when
	err := cmd.DeleteWorkbook(context.Background(), newDeleteWorkbookInput(t))

	// then
	require.ErrorContains(t, err, "workbook "+fixtureWorkbookID+" from owned list of "+fixtureOperatorID)
}

func Test_DeleteWorkbookCommand_shouldReturnError_whenOwnedListSaveFails(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	// given
	wbResource, err := domain.ResourceWorkbook(fixtureWorkbookID)
	require.NoError(t, err)

	authChecker := newMockauthorizationChecker(t)
	authChecker.On("IsAllowed", mock.Anything, fixtureOrganizationID, fixtureOperatorID, domain.ActionDeleteWorkbook(), wbResource).Return(true, nil)

	wbFinder := newMockworkbookFinder(t)
	wbFinder.On("FindByID", mock.Anything, fixtureWorkbookID).Return(newFixtureWorkbook(fixtureOperatorID), nil)

	wbDeleter := newMockworkbookDeleter(t)
	wbDeleter.On("Delete", mock.Anything, fixtureWorkbookID).Return(nil)

	ownedList, _ := domain.NewOwnedWorkbookList(fixtureOperatorID, []string{fixtureWorkbookID})
	listFinder := newMockownedWorkbookListFinder(t)
	listFinder.On("FindByOwnerID", mock.Anything, fixtureOperatorID).Return(ownedList, nil)

	listSaver := newMockownedWorkbookListSaver(t)
	saveErr := errors.New("firestore unavailable")
	listSaver.On("Save", mock.Anything, mock.Anything).Return(saveErr)

	cmd := workbookusecase.NewDeleteWorkbookCommand(wbFinder, wbDeleter, listFinder, listSaver, authChecker)
	input := newDeleteWorkbookInput(t)

	// when
	err = cmd.DeleteWorkbook(ctx, input)

	// then
	require.ErrorIs(t, err, saveErr)
}
