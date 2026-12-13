package depallow_test

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/mocoarow/cocotola-1.26/tools/depallow"
)

func writeFile(t *testing.T, root, rel, content string) {
	t.Helper()

	path := filepath.Join(root, rel)
	require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o750))
	require.NoError(t, os.WriteFile(path, []byte(content), 0o600))
}

func Test_Verify_shouldReturnViolations_whenDependencyIsUnregistered(t *testing.T) {
	t.Parallel()

	// given
	root := t.TempDir()
	writeFile(t, root, "deps-allow.json", `[]`)
	writeFile(t, root, "svc/go.mod", "module m\n\ngo 1.26\n\nrequire github.com/new/lib v1.0.0\n")

	// when
	got, err := depallow.Verify(root, "deps-allow.json", []string{"svc/go.mod"})

	// then
	require.NoError(t, err)
	assert.Equal(t, []string{"svc/go.mod: go github.com/new/lib is not registered in deps-allow.json"}, lines(got))
}

func Test_Verify_shouldReturnNoViolations_whenAllRegistered(t *testing.T) {
	t.Parallel()

	// given
	root := t.TempDir()
	writeFile(t, root, "deps-allow.json", `[{"ecosystem":"go","name":"github.com/new/lib","maintainer":"individual","reason":"r"}]`)
	writeFile(t, root, "svc/go.mod", "module m\n\ngo 1.26\n\nrequire github.com/new/lib v1.0.0\n")

	// when
	got, err := depallow.Verify(root, "deps-allow.json", []string{"svc/go.mod"})

	// then
	require.NoError(t, err)
	assert.Empty(t, got)
}

func Test_Verify_shouldReturnErrEmptyReason_whenConfigEntryHasNoReason(t *testing.T) {
	t.Parallel()

	// given
	root := t.TempDir()
	writeFile(t, root, "deps-allow.json", `[{"ecosystem":"go","name":"a/b","maintainer":"org","reason":""}]`)

	// when
	_, err := depallow.Verify(root, "deps-allow.json", nil)

	// then
	require.ErrorIs(t, err, depallow.ErrEmptyReason)
}

func Test_Verify_shouldReturnError_whenConfigFileIsMissing(t *testing.T) {
	t.Parallel()

	// given
	root := t.TempDir()

	// when
	_, err := depallow.Verify(root, "deps-allow.json", nil)

	// then
	require.ErrorIs(t, err, os.ErrNotExist)
}

func Test_Run_shouldReturnExitError_whenConfigFlagIsMissing(t *testing.T) {
	t.Parallel()

	// given
	var stdout, stderr bytes.Buffer

	// when
	code := depallow.Run(nil, &stdout, &stderr)

	// then
	assert.Equal(t, depallow.ExitError, code)
}

func initRepo(t *testing.T, files map[string]string) string {
	t.Helper()

	root := t.TempDir()
	for rel, content := range files {
		writeFile(t, root, rel, content)
	}

	initCmd := exec.CommandContext(t.Context(), "git", "init", "-q")
	initCmd.Dir = root
	out, err := initCmd.CombinedOutput()
	require.NoError(t, err, string(out))

	addCmd := exec.CommandContext(t.Context(), "git", "add", "-A")
	addCmd.Dir = root
	out, err = addCmd.CombinedOutput()
	require.NoError(t, err, string(out))

	return root
}

func Test_Run_shouldReturnExitFound_whenDependencyIsUnregistered(t *testing.T) {
	t.Parallel()

	// given
	root := initRepo(t, map[string]string{
		"deps-allow.json": `[]`,
		"svc/go.mod":      "module m\n\ngo 1.26\n\nrequire github.com/new/lib v1.0.0\n",
	})

	var stdout, stderr bytes.Buffer

	// when
	code := depallow.Run([]string{"-config=deps-allow.json", "-root=" + root}, &stdout, &stderr)

	// then
	assert.Equal(t, depallow.ExitFound, code)
}

func Test_Run_shouldPrintViolationLine_whenDependencyIsUnregistered(t *testing.T) {
	t.Parallel()

	// given
	root := initRepo(t, map[string]string{
		"deps-allow.json": `[]`,
		"svc/go.mod":      "module m\n\ngo 1.26\n\nrequire github.com/new/lib v1.0.0\n",
	})

	var stdout, stderr bytes.Buffer

	// when
	depallow.Run([]string{"-config=deps-allow.json", "-root=" + root}, &stdout, &stderr)

	// then
	assert.Equal(t, "svc/go.mod: go github.com/new/lib is not registered in deps-allow.json\n", stdout.String())
}

func Test_Run_shouldReturnExitOK_whenAllDependenciesAreRegistered(t *testing.T) {
	t.Parallel()

	// given
	root := initRepo(t, map[string]string{
		"deps-allow.json": `[{"ecosystem":"go","name":"github.com/new/lib","maintainer":"individual","reason":"r"}]`,
		"svc/go.mod":      "module m\n\ngo 1.26\n\nrequire github.com/new/lib v1.0.0\n",
	})

	var stdout, stderr bytes.Buffer

	// when
	code := depallow.Run([]string{"-config=deps-allow.json", "-root=" + root}, &stdout, &stderr)

	// then
	assert.Equal(t, depallow.ExitOK, code)
}
