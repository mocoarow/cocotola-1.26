package workbook_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/mocoarow/cocotola-1.26/cocotola-question/domain/workbook"
)

func newWorkbookForPublicIn(visibility workbook.Visibility) *workbook.Workbook {
	now := time.Now()
	return workbook.ReconstructWorkbook("wb-1", "space-1", "user-1", "org-1", "Title", "", visibility, workbook.LanguageJa(), "", 1, now, now)
}

func Test_Workbook_IsPublicIn_shouldReturnTrue_whenPublicAndSameOrganization(t *testing.T) {
	t.Parallel()

	// given
	wb := newWorkbookForPublicIn(workbook.VisibilityPublic())

	// when
	got := wb.IsPublicIn("org-1")

	// then
	assert.True(t, got)
}

func Test_Workbook_IsPublicIn_shouldReturnFalse_whenPublicAndOtherOrganization(t *testing.T) {
	t.Parallel()

	// given
	wb := newWorkbookForPublicIn(workbook.VisibilityPublic())

	// when
	got := wb.IsPublicIn("org-2")

	// then
	assert.False(t, got)
}

func Test_Workbook_IsPublicIn_shouldReturnFalse_whenPrivateAndSameOrganization(t *testing.T) {
	t.Parallel()

	// given
	wb := newWorkbookForPublicIn(workbook.VisibilityPrivate())

	// when
	got := wb.IsPublicIn("org-1")

	// then
	assert.False(t, got)
}
