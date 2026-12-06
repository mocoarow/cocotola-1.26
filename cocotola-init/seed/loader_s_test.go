//go:build small

package seed_test

import (
	"encoding/json"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/mocoarow/cocotola-1.26/cocotola-init/seed"
)

func assertQuestionContentsAreValidJSON(t *testing.T, seeds []seed.PublicWorkbookSeed) {
	t.Helper()

	for _, s := range seeds {
		for _, q := range s.Questions {
			assert.Truef(t, json.Valid([]byte(q.Content)), "workbook %q question %q content must be valid JSON", s.SeedKey, q.SeedKey)
		}
	}
}

func assertSeedsAreUniqueAndComplete(t *testing.T, seeds []seed.PublicWorkbookSeed) {
	t.Helper()

	keys := make(map[string]bool, len(seeds))
	for _, s := range seeds {
		assert.NotEmptyf(t, s.SeedKey, "seedKey must be non-empty for %q", s.Title)
		assert.NotEmptyf(t, s.Title, "title must be non-empty for %q", s.SeedKey)
		assert.Falsef(t, keys[s.SeedKey], "duplicate seedKey %q", s.SeedKey)
		keys[s.SeedKey] = true
	}
}

func questionTypesOf(questions []seed.QuestionSeed) []string {
	types := make([]string, 0, len(questions))
	for _, q := range questions {
		types = append(types, q.QuestionType)
	}
	return types
}

func Test_DefaultSeeds_shouldHaveValidJSONContent_whenLoaded(t *testing.T) {
	t.Parallel()

	// given, when
	seeds, err := seed.DefaultSeeds()

	// then
	require.NoError(t, err)
	assertQuestionContentsAreValidJSON(t, seeds)
}

func Test_DefaultSeeds_shouldReturnNonEmpty(t *testing.T) {
	t.Parallel()

	// given, when
	seeds, err := seed.DefaultSeeds()

	// then
	require.NoError(t, err)
	assert.NotEmpty(t, seeds, "default seeds must not be empty")
}

func Test_DefaultSeeds_shouldReturnUniqueAndCompleteSeeds(t *testing.T) {
	t.Parallel()

	// given, when
	seeds, err := seed.DefaultSeeds()

	// then
	require.NoError(t, err)
	assertSeedsAreUniqueAndComplete(t, seeds)
}

const orderingWorkbookSeedKey = "ordering-en-jp-v1"

func findDefaultSeed(t *testing.T, seedKey string) seed.PublicWorkbookSeed {
	t.Helper()

	seeds, err := seed.DefaultSeeds()
	require.NoError(t, err)
	for _, s := range seeds {
		if s.SeedKey == seedKey {
			return s
		}
	}
	require.FailNowf(t, "seed not found", "seedKey %q", seedKey)
	return seed.PublicWorkbookSeed{}
}

func Test_DefaultSeeds_shouldContain30Questions_whenOrderingWorkbookIsLoaded(t *testing.T) {
	t.Parallel()

	// given, when
	wb := findDefaultSeed(t, orderingWorkbookSeedKey)

	// then
	assert.Len(t, wb.Questions, 30)
}

func Test_DefaultSeeds_shouldHaveOrderingQuestionType_whenOrderingWorkbookIsLoaded(t *testing.T) {
	t.Parallel()

	// given, when
	wb := findDefaultSeed(t, orderingWorkbookSeedKey)

	// then
	assert.Equal(t, slices.Repeat([]string{"ordering"}, len(wb.Questions)), questionTypesOf(wb.Questions))
}

func Test_validateSeeds_shouldReturnNil_whenLanguageIsISO6391(t *testing.T) {
	t.Parallel()

	// given
	workbooks := []seed.PublicWorkbookSeed{{SeedKey: "wb-1", Language: "ja"}}

	// when
	err := seed.ValidateSeeds(workbooks)

	// then
	require.NoError(t, err)
}

func Test_validateSeeds_shouldReturnErrInvalidSeed_whenLanguageIsNotISO6391(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		language string
	}{
		{name: "empty", language: ""},
		{name: "uppercase", language: "EN"},
		{name: "english name", language: "Japanese"},
		{name: "region subtag", language: "ja-JP"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// given
			workbooks := []seed.PublicWorkbookSeed{{SeedKey: "wb-1", Language: tt.language}}

			// when
			err := seed.ValidateSeeds(workbooks)

			// then
			require.ErrorIs(t, err, seed.ErrInvalidSeed)
		})
	}
}
