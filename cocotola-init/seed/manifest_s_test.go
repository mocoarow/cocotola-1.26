//go:build small

package seed_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/mocoarow/cocotola-1.26/cocotola-init/seed"
)

func assertEntriesAreUniqueAndComplete(t *testing.T, entries []seed.CSVWorkbookEntry) {
	t.Helper()

	keys := make(map[string]bool, len(entries))
	for _, e := range entries {
		assert.NotEmptyf(t, e.SeedKey, "seedKey must be non-empty for %q", e.Title)
		assert.NotEmptyf(t, e.Title, "title must be non-empty for %q", e.SeedKey)
		assert.NotEmptyf(t, e.Format, "format must be non-empty for %q", e.SeedKey)
		assert.NotEmptyf(t, e.GCSObject, "gcsObject must be non-empty for %q", e.SeedKey)
		assert.NotEqualf(t, e.SourceLang, e.TargetLang, "sourceLang and targetLang must differ for %q", e.SeedKey)
		assert.Falsef(t, keys[e.SeedKey], "duplicate seedKey %q", e.SeedKey)
		keys[e.SeedKey] = true
	}
}

// sharedSeedKeys returns the seedKeys that appear in both the YAML seeds and the CSV entries.
func sharedSeedKeys(seeds []seed.PublicWorkbookSeed, entries []seed.CSVWorkbookEntry) []string {
	yamlKeys := make(map[string]bool, len(seeds))
	for _, s := range seeds {
		yamlKeys[s.SeedKey] = true
	}
	var shared []string
	for _, e := range entries {
		if yamlKeys[e.SeedKey] {
			shared = append(shared, e.SeedKey)
		}
	}
	return shared
}

func entriesBySeedKey(entries []seed.CSVWorkbookEntry) map[string]seed.CSVWorkbookEntry {
	bySeedKey := make(map[string]seed.CSVWorkbookEntry, len(entries))
	for _, e := range entries {
		bySeedKey[e.SeedKey] = e
	}
	return bySeedKey
}

func Test_DefaultCSVManifest_shouldReturnUniqueAndCompleteEntries(t *testing.T) {
	t.Parallel()

	// given, when
	manifest, err := seed.DefaultCSVManifest()

	// then
	require.NoError(t, err)
	assertEntriesAreUniqueAndComplete(t, manifest.Workbooks)
}

func Test_CSVWorkbookManifest_validate_shouldReturnNil_whenLanguagesAreISO6391(t *testing.T) {
	t.Parallel()

	// given
	manifest := wordFillManifest()

	// when
	err := seed.ValidateCSVManifest(manifest)

	// then
	require.NoError(t, err)
}

func Test_CSVWorkbookManifest_validate_shouldReturnErrInvalidManifest_whenLanguageCodeIsNotISO6391(t *testing.T) {
	t.Parallel()

	withLanguage := func(v string) seed.CSVWorkbookEntry {
		e := wordFillManifest().Workbooks[0]
		e.Language = v
		return e
	}
	withSourceLang := func(v string) seed.CSVWorkbookEntry {
		e := wordFillManifest().Workbooks[0]
		e.SourceLang = v
		return e
	}
	withTargetLang := func(v string) seed.CSVWorkbookEntry {
		e := wordFillManifest().Workbooks[0]
		e.TargetLang = v
		return e
	}

	tests := []struct {
		name  string
		entry seed.CSVWorkbookEntry
	}{
		{name: "language empty", entry: withLanguage("")},
		{name: "language uppercase", entry: withLanguage("JA")},
		{name: "language three letters", entry: withLanguage("jpn")},
		{name: "sourceLang empty", entry: withSourceLang("")},
		{name: "sourceLang whitespace", entry: withSourceLang("  ")},
		{name: "sourceLang uppercase", entry: withSourceLang("JA")},
		{name: "sourceLang region subtag", entry: withSourceLang("ja-JP")},
		{name: "targetLang empty", entry: withTargetLang("")},
		{name: "targetLang uppercase", entry: withTargetLang("EN")},
		{name: "targetLang three letters", entry: withTargetLang("eng")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// given
			manifest := seed.CSVWorkbookManifest{Workbooks: []seed.CSVWorkbookEntry{tt.entry}}

			// when
			err := seed.ValidateCSVManifest(manifest)

			// then
			require.ErrorIs(t, err, seed.ErrInvalidManifest)
		})
	}
}

func Test_CSVWorkbookManifest_validate_shouldReturnErrInvalidManifest_whenSeedKeyDuplicated(t *testing.T) {
	t.Parallel()

	// given: two entries share a seedKey
	first := wordFillEntry()
	second := wordFillEntry()
	second.GCSObject = "other.csv"
	manifest := seed.CSVWorkbookManifest{Workbooks: []seed.CSVWorkbookEntry{first, second}}

	// when
	err := seed.ValidateCSVManifest(manifest)

	// then
	require.ErrorIs(t, err, seed.ErrInvalidManifest)
}

func Test_CSVWorkbookManifest_validate_shouldReturnErrInvalidManifest_whenSeedKeyOutsideTagPattern(t *testing.T) {
	t.Parallel()

	// given: the seedKey becomes part of every question tag
	entry := wordFillEntry()
	entry.SeedKey = "cefr.b1"
	manifest := seed.CSVWorkbookManifest{Workbooks: []seed.CSVWorkbookEntry{entry}}

	// when
	err := seed.ValidateCSVManifest(manifest)

	// then
	require.ErrorIs(t, err, seed.ErrInvalidManifest)
}

func Test_DefaultCSVManifest_shouldNotShareSeedKeyWithDefaultSeeds_whenBothEmbedded(t *testing.T) {
	t.Parallel()

	// given: both kinds of workbooks live in the same public space, keyed by seedKey
	seeds, err := seed.DefaultSeeds()
	require.NoError(t, err)

	// when
	manifest, err := seed.DefaultCSVManifest()

	// then
	require.NoError(t, err)
	assert.Empty(t, sharedSeedKeys(seeds, manifest.Workbooks))
}

func Test_DefaultCSVManifest_shouldMapCEFRB1WorkbookToGeneratedCSV(t *testing.T) {
	t.Parallel()

	// given, when
	manifest, err := seed.DefaultCSVManifest()

	// then
	require.NoError(t, err)
	assert.Equal(t, "cefr_b1_questions.csv", entriesBySeedKey(manifest.Workbooks)["cefr-b1-wordfill-v1"].GCSObject)
}

func Test_DefaultCSVManifest_shouldMapCEFRB1OrderingWorkbookToGeneratedCSV(t *testing.T) {
	t.Parallel()

	// given, when
	manifest, err := seed.DefaultCSVManifest()

	// then
	require.NoError(t, err)
	assert.Equal(t, seed.CSVWorkbookEntry{
		SeedKey:     "cefr-b1-ordering-v1",
		Title:       "並べ替え問題: CEFR B1 構文",
		Description: "CEFR B1 レベルの文法構文ごとに、日本語の意味に合うよう英語の語句を並べ替える問題集です。",
		Language:    "ja",
		Format:      "generated-ordering",
		SourceLang:  "ja",
		TargetLang:  "en",
		GCSObject:   "ordering_b1_questions.csv",
	}, entriesBySeedKey(manifest.Workbooks)["cefr-b1-ordering-v1"])
}

func Test_DefaultCSVManifest_shouldMapWordFillWorkbookToGeneratedCSV(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		want seed.CSVWorkbookEntry
	}{
		{
			name: "a1",
			want: seed.CSVWorkbookEntry{
				SeedKey:     "cefr-a1-wordfill-v1",
				Title:       "穴埋め問題: CEFR A1 単語",
				Description: "CEFR A1 レベルの語彙を学ぶ英文穴埋め問題集です。日本語の意味から英文の空欄を埋めます。",
				Language:    "ja",
				Format:      "tatoeba-wordfill",
				SourceLang:  "ja",
				TargetLang:  "en",
				GCSObject:   "cefr_a1_questions.csv",
			},
		},
		{
			name: "a2",
			want: seed.CSVWorkbookEntry{
				SeedKey:     "cefr-a2-wordfill-v1",
				Title:       "穴埋め問題: CEFR A2 単語",
				Description: "CEFR A2 レベルの語彙を学ぶ英文穴埋め問題集です。日本語の意味から英文の空欄を埋めます。",
				Language:    "ja",
				Format:      "tatoeba-wordfill",
				SourceLang:  "ja",
				TargetLang:  "en",
				GCSObject:   "cefr_a2_questions.csv",
			},
		},
		{
			name: "b2",
			want: seed.CSVWorkbookEntry{
				SeedKey:     "cefr-b2-wordfill-v1",
				Title:       "穴埋め問題: CEFR B2 単語",
				Description: "CEFR B2 レベルの語彙を学ぶ英文穴埋め問題集です。日本語の意味から英文の空欄を埋めます。",
				Language:    "ja",
				Format:      "tatoeba-wordfill",
				SourceLang:  "ja",
				TargetLang:  "en",
				GCSObject:   "cefr_b2_questions.csv",
			},
		},
		{
			name: "c1",
			want: seed.CSVWorkbookEntry{
				SeedKey:     "cefr-c1-wordfill-v1",
				Title:       "穴埋め問題: CEFR C1 単語",
				Description: "CEFR C1 レベルの語彙を学ぶ英文穴埋め問題集です。日本語の意味から英文の空欄を埋めます。",
				Language:    "ja",
				Format:      "tatoeba-wordfill",
				SourceLang:  "ja",
				TargetLang:  "en",
				GCSObject:   "cefr_c1_questions.csv",
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// given, when
			manifest, err := seed.DefaultCSVManifest()

			// then
			require.NoError(t, err)
			assert.Equal(t, tt.want, entriesBySeedKey(manifest.Workbooks)[tt.want.SeedKey])
		})
	}
}
