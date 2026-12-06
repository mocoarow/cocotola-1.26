package gateway_test

import (
	"context"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/mocoarow/cocotola-1.26/cocotola-question/contentjson"
	domainquestion "github.com/mocoarow/cocotola-1.26/cocotola-question/domain/question"
	"github.com/mocoarow/cocotola-1.26/cocotola-question/gateway"
)

const (
	fixtureAudioInputHashA = "a1b2c3d4e5f60718293a4b5c6d7e8f9001020304050607080910111213141516"
	fixtureAudioInputHashB = "b2c3d4e5f60718293a4b5c6d7e8f9001020304050607080910111213141516a1"
)

func newQuestionWithAudio(t *testing.T, repo *gateway.QuestionRepository, workbookID string, status domainquestion.AudioGenerationStatus, inputHash string, audioUpdatedAt time.Time) *domainquestion.Question {
	t.Helper()
	return newQuestionWithAudioAttempts(t, repo, workbookID, status, inputHash, 0, audioUpdatedAt)
}

func newQuestionWithAudioAttempts(t *testing.T, repo *gateway.QuestionRepository, workbookID string, status domainquestion.AudioGenerationStatus, inputHash string, failedAttempts int, audioUpdatedAt time.Time) *domainquestion.Question {
	t.Helper()
	ctx := context.Background()

	id, err := uuid.NewV7()
	require.NoError(t, err)
	now := time.Now()
	q, err := domainquestion.NewQuestion(contentjson.Parser{}, id.String(), workbookID, domainquestion.TypeWordFill(), fixtureWordFillContentForGateway, []string{"lang:en"}, 0, now, now)
	require.NoError(t, err)

	ag, err := domainquestion.NewAudioGeneration(status, inputHash, nil, audioUpdatedAt, failedAttempts, "")
	require.NoError(t, err)
	q.SetAudioGeneration(ag)

	require.NoError(t, repo.Save(ctx, q))
	return q
}

// newPendingQuestionsWithAudio saves count pending questions whose audio updatedAt rises by one second each.
func newPendingQuestionsWithAudio(t *testing.T, repo *gateway.QuestionRepository, workbookID string, count int, base time.Time) {
	t.Helper()

	for i := range count {
		_ = newQuestionWithAudio(t, repo, workbookID, domainquestion.AudioGenerationStatusPending(), fixtureAudioInputHashA, base.Add(time.Duration(i)*time.Second))
	}
}

// questionsInWorkbook keeps only the questions of workbookID; the collection-group queries return every workbook.
func questionsInWorkbook(questions []domainquestion.Question, workbookID string) []domainquestion.Question {
	var inWorkbook []domainquestion.Question
	for _, q := range questions {
		if q.WorkbookID() == workbookID {
			inWorkbook = append(inWorkbook, q)
		}
	}

	return inWorkbook
}

// workbookIDsByQuestionID maps each question ID to its workbook ID.
func workbookIDsByQuestionID(questions []domainquestion.Question) map[string]string {
	ids := make(map[string]string, len(questions))
	for _, q := range questions {
		ids[q.ID()] = q.WorkbookID()
	}

	return ids
}

func Test_QuestionRepository_FindPendingAudio_shouldReturnOnlyPendingItems(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	// given
	client := setupFirestoreClient(t)
	repo := gateway.NewQuestionRepository(client)
	now := time.Now()
	workbookID := "test-wb-pending-" + uuid.NewString()
	pending := newQuestionWithAudio(t, repo, workbookID, domainquestion.AudioGenerationStatusPending(), fixtureAudioInputHashA, now)
	_ = newQuestionWithAudio(t, repo, workbookID, domainquestion.AudioGenerationStatusGenerating(), fixtureAudioInputHashB, now)
	_ = newQuestionWithAudio(t, repo, workbookID, domainquestion.AudioGenerationStatusReady(), fixtureAudioInputHashA, now)
	_ = newQuestionWithAudio(t, repo, workbookID, domainquestion.AudioGenerationStatusFailed(), fixtureAudioInputHashB, now)

	// when
	got, err := repo.FindPendingAudio(ctx, 50)

	// then
	require.NoError(t, err)

	inWorkbook := questionsInWorkbook(got, workbookID)
	require.Len(t, inWorkbook, 1)
	assert.Equal(t, pending.ID(), inWorkbook[0].ID())
	assert.Equal(t, workbookID, inWorkbook[0].WorkbookID())
	require.NotNil(t, inWorkbook[0].AudioGeneration())
	assert.Equal(t, "pending", inWorkbook[0].AudioGeneration().Status().Value())
}

func Test_QuestionRepository_FindPendingAudio_shouldOrderByUpdatedAtAscending(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	// given: three pending items at different audio updatedAt timestamps
	client := setupFirestoreClient(t)
	repo := gateway.NewQuestionRepository(client)
	workbookID := "test-wb-pending-order-" + uuid.NewString()
	now := time.Now()
	oldest := newQuestionWithAudio(t, repo, workbookID, domainquestion.AudioGenerationStatusPending(), fixtureAudioInputHashA, now.Add(-3*time.Hour))
	middle := newQuestionWithAudio(t, repo, workbookID, domainquestion.AudioGenerationStatusPending(), fixtureAudioInputHashA, now.Add(-2*time.Hour))
	newest := newQuestionWithAudio(t, repo, workbookID, domainquestion.AudioGenerationStatusPending(), fixtureAudioInputHashA, now.Add(-time.Hour))

	// when
	got, err := repo.FindPendingAudio(ctx, 50)

	// then
	require.NoError(t, err)
	ids := questionIDs(got)
	iOld := slices.Index(ids, oldest.ID())
	iMid := slices.Index(ids, middle.ID())
	iNew := slices.Index(ids, newest.ID())
	require.NotEqual(t, -1, iOld)
	require.NotEqual(t, -1, iMid)
	require.NotEqual(t, -1, iNew)
	assert.Less(t, iOld, iMid, "oldest entry must precede middle")
	assert.Less(t, iMid, iNew, "middle entry must precede newest")
}

func Test_QuestionRepository_FindPendingAudio_shouldRespectLimit(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	// given: 3 pending items
	client := setupFirestoreClient(t)
	repo := gateway.NewQuestionRepository(client)
	workbookID := "test-wb-pending-limit-" + uuid.NewString()
	newPendingQuestionsWithAudio(t, repo, workbookID, 3, time.Now())

	// when
	got, err := repo.FindPendingAudio(ctx, 2)

	// then
	require.NoError(t, err)
	assert.LessOrEqual(t, len(got), 2)
}

func Test_QuestionRepository_FindPendingAudio_shouldReturnNil_whenLimitIsZero(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	// given
	client := setupFirestoreClient(t)
	repo := gateway.NewQuestionRepository(client)

	// when
	got, err := repo.FindPendingAudio(ctx, 0)

	// then
	require.NoError(t, err)
	assert.Nil(t, got)
}

func Test_QuestionRepository_FindPendingAudio_shouldSpanMultipleWorkbooks(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	// given: pending items in two different workbooks
	client := setupFirestoreClient(t)
	repo := gateway.NewQuestionRepository(client)
	now := time.Now()
	workbookA := "test-wb-pending-cross-a-" + uuid.NewString()
	workbookB := "test-wb-pending-cross-b-" + uuid.NewString()
	qa := newQuestionWithAudio(t, repo, workbookA, domainquestion.AudioGenerationStatusPending(), fixtureAudioInputHashA, now.Add(-2*time.Hour))
	qb := newQuestionWithAudio(t, repo, workbookB, domainquestion.AudioGenerationStatusPending(), fixtureAudioInputHashB, now.Add(-time.Hour))

	// when
	got, err := repo.FindPendingAudio(ctx, 50)

	// then
	require.NoError(t, err)
	workbookIDByQuestionID := workbookIDsByQuestionID(got)
	require.Contains(t, workbookIDByQuestionID, qa.ID(), "expected pending question from workbook A in result")
	require.Contains(t, workbookIDByQuestionID, qb.ID(), "expected pending question from workbook B in result")
	assert.Equal(t, workbookA, workbookIDByQuestionID[qa.ID()], "workbookID must be reconstructed from parent path")
	assert.Equal(t, workbookB, workbookIDByQuestionID[qb.ID()], "workbookID must be reconstructed from parent path")
}

func Test_QuestionRepository_FindStaleGenerating_shouldReturnOnlyGeneratingItemsOlderThanStaleBefore(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	// given
	client := setupFirestoreClient(t)
	repo := gateway.NewQuestionRepository(client)
	now := time.Now()
	staleBefore := now.Add(-30 * time.Minute)
	workbookID := "test-wb-stale-" + uuid.NewString()
	stale := newQuestionWithAudio(t, repo, workbookID, domainquestion.AudioGenerationStatusGenerating(), fixtureAudioInputHashA, now.Add(-2*time.Hour))
	_ = newQuestionWithAudio(t, repo, workbookID, domainquestion.AudioGenerationStatusGenerating(), fixtureAudioInputHashB, now.Add(-5*time.Minute))
	_ = newQuestionWithAudio(t, repo, workbookID, domainquestion.AudioGenerationStatusPending(), fixtureAudioInputHashA, now.Add(-3*time.Hour))
	_ = newQuestionWithAudio(t, repo, workbookID, domainquestion.AudioGenerationStatusReady(), fixtureAudioInputHashA, now.Add(-3*time.Hour))

	// when
	got, err := repo.FindStaleGenerating(ctx, staleBefore, 50)

	// then
	require.NoError(t, err)
	inWorkbook := questionsInWorkbook(got, workbookID)
	require.Len(t, inWorkbook, 1)
	assert.Equal(t, stale.ID(), inWorkbook[0].ID())
}

func Test_QuestionRepository_FindStaleGenerating_shouldReturnNil_whenLimitIsZero(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	// given
	client := setupFirestoreClient(t)
	repo := gateway.NewQuestionRepository(client)

	// when
	got, err := repo.FindStaleGenerating(ctx, time.Now(), 0)

	// then
	require.NoError(t, err)
	assert.Nil(t, got)
}

func Test_QuestionRepository_FindByID_shouldReturnTruncatedLastError_whenFailedWithLongMultibyteReason(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	// given
	client := setupFirestoreClient(t)
	repo := gateway.NewQuestionRepository(client)
	workbookID := "test-wb-fail-" + uuid.NewString()
	q := newQuestionWithAudio(t, repo, workbookID, domainquestion.AudioGenerationStatusGenerating(), fixtureAudioInputHashA, time.Now())
	require.NoError(t, q.FailAudio(fixtureAudioInputHashA, strings.Repeat("あ", 600), time.Now()))
	require.NoError(t, repo.Save(ctx, q))

	// when
	loaded, err := repo.FindByID(ctx, workbookID, q.ID())

	// then
	require.NoError(t, err)
	assert.Equal(t, strings.Repeat("あ", 500), loaded.AudioGeneration().LastError())
}

func Test_QuestionRepository_Save_shouldRemoveAudioGeneration_whenAudioIsDiscarded(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	// given: a stored question whose audio is ready
	client := setupFirestoreClient(t)
	repo := gateway.NewQuestionRepository(client)
	workbookID := "test-wb-discard-" + uuid.NewString()
	q := newQuestionWithAudio(t, repo, workbookID, domainquestion.AudioGenerationStatusReady(), fixtureAudioInputHashA, time.Now())
	q.SyncWordFillAudio(domainquestion.WordFillContent{
		Source: domainquestion.TextWithLang{Text: "pomme", Lang: "fr"},
		Target: domainquestion.TextWithLang{Text: "{{apple}}", Lang: "en"},
	}, time.Now())
	require.NoError(t, repo.Save(ctx, q))

	// when
	loaded, err := repo.FindByID(ctx, workbookID, q.ID())

	// then
	require.NoError(t, err)
	assert.Nil(t, loaded.AudioGeneration())
}

func Test_QuestionRepository_FindFailedAudio_shouldReturnOnlyDueItems_whenMixedStatusesAndAttemptsExist(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	// given
	client := setupFirestoreClient(t)
	repo := gateway.NewQuestionRepository(client)
	now := time.Now()
	failedBefore := now.Add(-30 * time.Minute)
	workbookID := "test-wb-failed-" + uuid.NewString()
	failed := domainquestion.AudioGenerationStatusFailed()
	due := newQuestionWithAudioAttempts(t, repo, workbookID, failed, fixtureAudioInputHashA, 2, now.Add(-2*time.Hour))
	_ = newQuestionWithAudioAttempts(t, repo, workbookID, failed, fixtureAudioInputHashA, 2, now.Add(-5*time.Minute))
	_ = newQuestionWithAudioAttempts(t, repo, workbookID, failed, fixtureAudioInputHashA, 3, now.Add(-2*time.Hour))
	_ = newQuestionWithAudioAttempts(t, repo, workbookID, domainquestion.AudioGenerationStatusGenerating(), fixtureAudioInputHashA, 2, now.Add(-2*time.Hour))
	_ = newQuestionWithAudioAttempts(t, repo, workbookID, domainquestion.AudioGenerationStatusPending(), fixtureAudioInputHashA, 2, now.Add(-2*time.Hour))

	// when
	got, err := repo.FindFailedAudio(ctx, 2, failedBefore, 50)

	// then
	require.NoError(t, err)
	inWorkbook := questionsInWorkbook(got, workbookID)
	require.Len(t, inWorkbook, 1)
	assert.Equal(t, due.ID(), inWorkbook[0].ID())
}

func Test_QuestionRepository_FindFailedAudio_shouldReturnNil_whenLimitIsZero(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	// given
	client := setupFirestoreClient(t)
	repo := gateway.NewQuestionRepository(client)

	// when
	got, err := repo.FindFailedAudio(ctx, 1, time.Now(), 0)

	// then
	require.NoError(t, err)
	assert.Nil(t, got)
}
