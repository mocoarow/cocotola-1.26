package gateway_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	libversioned "github.com/mocoarow/cocotola-1.26/cocotola-lib/domain/versioned"
	"github.com/mocoarow/cocotola-1.26/cocotola-question/contentjson"
	"github.com/mocoarow/cocotola-1.26/cocotola-question/domain"
	domainquestion "github.com/mocoarow/cocotola-1.26/cocotola-question/domain/question"
	"github.com/mocoarow/cocotola-1.26/cocotola-question/gateway"
)

const fixtureWordFillContentForGateway = `{"source":{"text":"apple","lang":"en"},"target":{"text":"{{りんご}}","lang":"ja"}}`

func newQuestion(t *testing.T, workbookID string, orderIndex int) *domainquestion.Question {
	t.Helper()
	id, err := uuid.NewV7()
	require.NoError(t, err)
	now := time.Now()
	q, err := domainquestion.NewQuestion(contentjson.Parser{}, id.String(), workbookID, domainquestion.TypeWordFill(), fixtureWordFillContentForGateway, []string{"lang:en"}, orderIndex, now, now)
	require.NoError(t, err)
	return q
}

// newQuestions builds count questions whose orderIndex runs from 0.
func newQuestions(t *testing.T, workbookID string, count int) []*domainquestion.Question {
	t.Helper()
	questions := make([]*domainquestion.Question, 0, count)
	for i := range count {
		questions = append(questions, newQuestion(t, workbookID, i))
	}
	return questions
}

// saveQuestions saves every question in the given order.
func saveQuestions(ctx context.Context, t *testing.T, repo *gateway.QuestionRepository, questions ...*domainquestion.Question) {
	t.Helper()
	for _, q := range questions {
		require.NoError(t, repo.Save(ctx, q))
	}
}

// saveNewQuestionsWithOrderIndexes saves one new question per orderIndex, in the given order.
func saveNewQuestionsWithOrderIndexes(ctx context.Context, t *testing.T, repo *gateway.QuestionRepository, workbookID string, orderIndexes ...int) {
	t.Helper()
	for _, idx := range orderIndexes {
		require.NoError(t, repo.Save(ctx, newQuestion(t, workbookID, idx)))
	}
}

func questionIDs(questions []domainquestion.Question) []string {
	ids := make([]string, len(questions))
	for i := range questions {
		ids[i] = questions[i].ID()
	}
	return ids
}

func Test_QuestionRepository_Save_shouldInsertAndIncrementVersion_whenVersionIsZero(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	// given
	client := setupFirestoreClient(t)
	repo := gateway.NewQuestionRepository(client)
	workbookID := "test-wb-insert-" + t.Name()
	q := newQuestion(t, workbookID, 0)

	// when
	err := repo.Save(ctx, q)

	// then
	require.NoError(t, err)
	assert.Equal(t, 1, q.Version())
}

func Test_QuestionRepository_Save_shouldPersistAggregate_whenInsertSucceeds(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	// given
	client := setupFirestoreClient(t)
	repo := gateway.NewQuestionRepository(client)
	workbookID := "test-wb-persist-" + t.Name()
	q := newQuestion(t, workbookID, 3)
	require.NoError(t, repo.Save(ctx, q))

	// when
	loaded, err := repo.FindByID(ctx, workbookID, q.ID())

	// then
	require.NoError(t, err)
	assert.Equal(t, q.ID(), loaded.ID())
	assert.Equal(t, workbookID, loaded.WorkbookID())
	assert.Equal(t, "word_fill", loaded.QuestionType().Value())
	assert.JSONEq(t, fixtureWordFillContentForGateway, loaded.Content())
	assert.Equal(t, []string{"lang:en"}, loaded.Tags())
	assert.Equal(t, 3, loaded.OrderIndex())
	assert.Equal(t, 1, loaded.Version())
}

func Test_QuestionRepository_Save_shouldUpdateAndBumpVersion_whenVersionMatches(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	// given
	client := setupFirestoreClient(t)
	repo := gateway.NewQuestionRepository(client)
	workbookID := "test-wb-update-" + t.Name()
	q := newQuestion(t, workbookID, 0)
	require.NoError(t, repo.Save(ctx, q))

	updatedContent := `{"source":{"text":"banana","lang":"en"},"target":{"text":"{{バナナ}}","lang":"ja"}}`
	require.NoError(t, q.Edit(contentjson.Parser{}, updatedContent, []string{"lang:ja"}, 5, time.Now()))

	// when
	err := repo.Save(ctx, q)

	// then
	require.NoError(t, err)
	assert.Equal(t, 2, q.Version())

	loaded, err := repo.FindByID(ctx, workbookID, q.ID())
	require.NoError(t, err)
	assert.JSONEq(t, updatedContent, loaded.Content())
	assert.Equal(t, []string{"lang:ja"}, loaded.Tags())
	assert.Equal(t, 5, loaded.OrderIndex())
	assert.Equal(t, 2, loaded.Version())
}

func Test_QuestionRepository_Save_shouldReturnConcurrentModification_whenVersionMismatch(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	// given
	client := setupFirestoreClient(t)
	repo := gateway.NewQuestionRepository(client)
	workbookID := "test-wb-conflict-" + t.Name()
	q := newQuestion(t, workbookID, 0)
	require.NoError(t, repo.Save(ctx, q))

	stale, err := repo.FindByID(ctx, workbookID, q.ID())
	require.NoError(t, err)
	require.NoError(t, q.Edit(contentjson.Parser{}, fixtureWordFillContentForGateway, nil, 9, time.Now()))
	require.NoError(t, repo.Save(ctx, q))

	require.NoError(t, stale.Edit(contentjson.Parser{}, fixtureWordFillContentForGateway, nil, 99, time.Now()))

	// when
	err = repo.Save(ctx, stale)

	// then
	require.ErrorIs(t, err, libversioned.ErrConcurrentModification)
}

func Test_QuestionRepository_FindByWorkbookID_shouldReturnQuestionsInOrderIndexOrder(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	// given
	client := setupFirestoreClient(t)
	repo := gateway.NewQuestionRepository(client)
	workbookID := "test-wb-order-" + t.Name()
	saveNewQuestionsWithOrderIndexes(ctx, t, repo, workbookID, 2, 0, 1)

	// when
	got, err := repo.FindByWorkbookID(ctx, workbookID)

	// then
	require.NoError(t, err)
	require.Len(t, got, 3)
	assert.Equal(t, 0, got[0].OrderIndex())
	assert.Equal(t, 1, got[1].OrderIndex())
	assert.Equal(t, 2, got[2].OrderIndex())
}

func Test_QuestionRepository_FindByID_shouldReturnErrQuestionNotFound_whenMissing(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	// given
	client := setupFirestoreClient(t)
	repo := gateway.NewQuestionRepository(client)

	// when
	_, err := repo.FindByID(ctx, "missing-wb", "missing-q")

	// then
	require.ErrorIs(t, err, domain.ErrQuestionNotFound)
}

func Test_QuestionRepository_FindByIDs_shouldReturnQuestionsInRequestedOrder_whenAllIDsExist(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	// given
	client := setupFirestoreClient(t)
	repo := gateway.NewQuestionRepository(client)
	workbookID := "test-wb-findbyids-all-" + t.Name()
	q0 := newQuestion(t, workbookID, 0)
	q1 := newQuestion(t, workbookID, 1)
	q2 := newQuestion(t, workbookID, 2)
	saveQuestions(ctx, t, repo, q0, q1, q2)
	requested := []string{q2.ID(), q0.ID(), q1.ID()}

	// when
	got, err := repo.FindByIDs(ctx, workbookID, requested)

	// then
	require.NoError(t, err)
	assert.Equal(t, requested, questionIDs(got))
}

func Test_QuestionRepository_FindByIDs_shouldSkipMissingIDs_whenSomeIDsDoNotExist(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	// given
	client := setupFirestoreClient(t)
	repo := gateway.NewQuestionRepository(client)
	workbookID := "test-wb-findbyids-missing-" + t.Name()
	q0 := newQuestion(t, workbookID, 0)
	q1 := newQuestion(t, workbookID, 1)
	require.NoError(t, repo.Save(ctx, q0))
	require.NoError(t, repo.Save(ctx, q1))

	// when
	got, err := repo.FindByIDs(ctx, workbookID, []string{q0.ID(), "missing-q", q1.ID()})

	// then
	require.NoError(t, err)
	assert.Equal(t, []string{q0.ID(), q1.ID()}, questionIDs(got))
}

func Test_QuestionRepository_FindByIDs_shouldNotReturnQuestion_whenIDBelongsToAnotherWorkbook(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	// given
	client := setupFirestoreClient(t)
	repo := gateway.NewQuestionRepository(client)
	otherWorkbookID := "test-wb-findbyids-other-" + t.Name()
	q := newQuestion(t, otherWorkbookID, 0)
	require.NoError(t, repo.Save(ctx, q))

	// when
	got, err := repo.FindByIDs(ctx, "test-wb-findbyids-target-"+t.Name(), []string{q.ID()})

	// then
	require.NoError(t, err)
	assert.Empty(t, got)
}

func Test_QuestionRepository_FindByIDs_shouldReturnEmpty_whenIDsAreEmpty(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	// given
	client := setupFirestoreClient(t)
	repo := gateway.NewQuestionRepository(client)

	// when
	got, err := repo.FindByIDs(ctx, "test-wb-findbyids-empty-"+t.Name(), []string{})

	// then
	require.NoError(t, err)
	assert.Empty(t, got)
}

func Test_QuestionRepository_Save_shouldReturnErrQuestionNotFound_whenDocWasDeletedAfterLoad(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	// given: a saved question is deleted while a loaded copy is still held in memory
	client := setupFirestoreClient(t)
	repo := gateway.NewQuestionRepository(client)
	workbookID := "test-wb-deleted-then-save-" + t.Name()
	q := newQuestion(t, workbookID, 0)
	require.NoError(t, repo.Save(ctx, q))
	loaded, err := repo.FindByID(ctx, workbookID, q.ID())
	require.NoError(t, err)
	require.NoError(t, repo.Delete(ctx, workbookID, q.ID()))

	// when: the stale loaded aggregate tries to save
	require.NoError(t, loaded.Edit(contentjson.Parser{}, fixtureWordFillContentForGateway, nil, 7, time.Now()))
	err = repo.Save(ctx, loaded)

	// then: callers see a domain not-found, not a generic error
	require.ErrorIs(t, err, domain.ErrQuestionNotFound)
	assert.NotErrorIs(t, err, libversioned.ErrConcurrentModification,
		"deleted document must surface as not-found, not as concurrent modification")
}

func Test_QuestionRepository_Delete_shouldRemoveDocument(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	// given
	client := setupFirestoreClient(t)
	repo := gateway.NewQuestionRepository(client)
	workbookID := "test-wb-delete-" + t.Name()
	q := newQuestion(t, workbookID, 0)
	require.NoError(t, repo.Save(ctx, q))

	// when
	err := repo.Delete(ctx, workbookID, q.ID())

	// then
	require.NoError(t, err)
	_, err = repo.FindByID(ctx, workbookID, q.ID())
	require.ErrorIs(t, err, domain.ErrQuestionNotFound)
}
