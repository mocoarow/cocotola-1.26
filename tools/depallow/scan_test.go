package depallow_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/mocoarow/cocotola-1.26/tools/depallow"
)

func names(deps []depallow.Dependency) []string {
	out := make([]string, 0, len(deps))
	for _, d := range deps {
		out = append(out, d.Ecosystem+" "+d.Name)
	}

	return out
}

const goModDirect = `module example.com/m

go 1.26

require (
	github.com/direct/one v1.0.0
	github.com/indirect/two v1.0.0 // indirect
)

require github.com/direct/three v1.0.0
`

func Test_ScanFile_shouldReturnDirectRequires_whenGoModHasIndirectRequires(t *testing.T) {
	t.Parallel()

	// given
	data := []byte(goModDirect)

	// when
	got, err := depallow.ScanFile("svc/go.mod", data)

	// then
	require.NoError(t, err)
	assert.Equal(t, []string{"go github.com/direct/one", "go github.com/direct/three"}, names(got))
}

func Test_ScanFile_shouldReturnToolPaths_whenGoModHasToolDirective(t *testing.T) {
	t.Parallel()

	// given
	data := []byte("module m\n\ngo 1.26\n\ntool github.com/tool/cmd/x\n")

	// when
	got, err := depallow.ScanFile("go.mod", data)

	// then
	require.NoError(t, err)
	assert.Equal(t, []string{"go github.com/tool/cmd/x"}, names(got))
}

func Test_ScanFile_shouldReturnReplaceTarget_whenReplaceTargetIsRemote(t *testing.T) {
	t.Parallel()

	// given
	data := []byte("module m\n\ngo 1.26\n\nreplace github.com/a/b => github.com/fork/b v1.2.3\n")

	// when
	got, err := depallow.ScanFile("go.mod", data)

	// then
	require.NoError(t, err)
	assert.Equal(t, []string{"go github.com/fork/b"}, names(got))
}

func Test_ScanFile_shouldIgnoreReplaceTarget_whenReplaceTargetIsLocalPath(t *testing.T) {
	t.Parallel()

	// given
	data := []byte("module m\n\ngo 1.26\n\nreplace github.com/a/b => ../b\n")

	// when
	got, err := depallow.ScanFile("go.mod", data)

	// then
	require.NoError(t, err)
	assert.Empty(t, got)
}

func Test_ScanFile_shouldReturnErrParse_whenGoModIsBroken(t *testing.T) {
	t.Parallel()

	// given
	data := []byte("require (\n")

	// when
	_, err := depallow.ScanFile("go.mod", data)

	// then
	require.ErrorIs(t, err, depallow.ErrParse)
}

func Test_ScanFile_shouldReturnNames_whenPackageJSONHasSection(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		section string
	}{
		{name: "dependencies", section: "dependencies"},
		{name: "devDependencies", section: "devDependencies"},
		{name: "peerDependencies", section: "peerDependencies"},
		{name: "optionalDependencies", section: "optionalDependencies"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// given
			data := []byte(`{"` + tt.section + `":{"left-pad":"1.0.0"}}`)

			// when
			got, err := depallow.ScanFile("web/package.json", data)

			// then
			require.NoError(t, err)
			assert.Equal(t, []string{"npm left-pad"}, names(got))
		})
	}
}

func Test_ScanFile_shouldReturnErrParse_whenPackageJSONIsBroken(t *testing.T) {
	t.Parallel()

	// given
	data := []byte(`{`)

	// when
	_, err := depallow.ScanFile("package.json", data)

	// then
	require.ErrorIs(t, err, depallow.ErrParse)
}

func Test_ScanFile_shouldReturnName_whenWorkflowUsesForm(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		line string
		want string
	}{
		{name: "sha with trailing comment", line: "      - uses: actions/checkout@3d3c42e5 # v7", want: "github-actions actions/checkout"},
		{name: "quoted value", line: `      - uses: "actions/setup-go@d8cb"`, want: "github-actions actions/setup-go"},
		{name: "subpath action", line: "      - uses: actions/cache/restore@55cc", want: "github-actions actions/cache"},
		{name: "docker image with tag", line: "      - uses: docker://ghcr.io/org/image:1.2", want: "github-actions docker://ghcr.io/org/image"},
		{name: "docker image with registry port", line: "      - uses: docker://localhost:5000/org/image:1.2", want: "github-actions docker://localhost:5000/org/image"},
		{name: "job level uses", line: "    uses: org/repo/.github/workflows/x.yml@abc", want: "github-actions org/repo"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// given
			data := []byte(tt.line + "\n")

			// when
			got, err := depallow.ScanFile(".github/workflows/ci.yml", data)

			// then
			require.NoError(t, err)
			assert.Equal(t, []string{tt.want}, names(got))
		})
	}
}

func Test_ScanFile_shouldIgnoreLine_whenWorkflowLineIsNotARemoteUses(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		line string
	}{
		{name: "local action", line: "      - uses: ./.github/actions/local"},
		{name: "local reusable workflow", line: "    uses: ./.github/workflows/reusable.yml"},
		{name: "uses text inside a run string", line: `      - run: echo "uses: not/a-step@v1"`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// given
			data := []byte(tt.line + "\n")

			// when
			got, err := depallow.ScanFile(".github/workflows/ci.yml", data)

			// then
			require.NoError(t, err)
			assert.Empty(t, got)
		})
	}
}

func Test_ScanFile_shouldReturnErrUnsupportedForm_whenUsesKeyHasNoReadableValue(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		line string
	}{
		{name: "flow mapping", line: "      - {uses: x/y@sha}"},
		{name: "flow mapping after another key", line: "      - {name: n, uses: x/y@sha}"},
		{name: "quoted key", line: `      - "uses": x/y@sha`},
		{name: "empty value", line: "      - uses:"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// given
			data := []byte(tt.line + "\n")

			// when
			_, err := depallow.ScanFile(".github/workflows/ci.yml", data)

			// then
			require.ErrorIs(t, err, depallow.ErrUnsupportedForm)
		})
	}
}

func Test_ScanFile_shouldReturnRealPackage_whenNpmAliasIsUsed(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		spec string
		want string
	}{
		{name: "unscoped alias", spec: "npm:real-pkg@^1.0.0", want: "npm real-pkg"},
		{name: "scoped alias", spec: "npm:@scope/real@1.2.3", want: "npm @scope/real"},
		{name: "alias without version", spec: "npm:real-pkg", want: "npm real-pkg"},
		{name: "scoped alias without version", spec: "npm:@scope/real", want: "npm @scope/real"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// given
			data := []byte(`{"dependencies":{"alias":"` + tt.spec + `"}}`)

			// when
			got, err := depallow.ScanFile("package.json", data)

			// then
			require.NoError(t, err)
			assert.Equal(t, []string{tt.want}, names(got))
		})
	}
}

func Test_ScanFile_shouldReturnErrUnsupportedForm_whenNpmSpecIsNotRegistry(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		spec string
	}{
		{name: "github", spec: "github:owner/repo"},
		{name: "git+https", spec: "git+https://example.com/o/r.git"},
		{name: "git", spec: "git://example.com/o/r.git"},
		{name: "file", spec: "file:../local"},
		{name: "link", spec: "link:../local"},
		{name: "http", spec: "http://example.com/x.tgz"},
		{name: "https", spec: "https://example.com/x.tgz"},
		{name: "workspace", spec: "workspace:*"},
		{name: "owner/repo shorthand", spec: "owner/repo#main"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// given
			data := []byte(`{"dependencies":{"dep":"` + tt.spec + `"}}`)

			// when
			_, err := depallow.ScanFile("package.json", data)

			// then
			require.ErrorIs(t, err, depallow.ErrUnsupportedForm)
		})
	}
}

func Test_ScanFile_shouldReturnErrUnsupportedForm_whenAquaItemDoesNotStartWithName(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		item string
	}{
		{name: "import", item: "  - import: aqua-policy.yaml"},
		{name: "version before name", item: "  - version: v1\n    name: a/b"},
		{name: "flow mapping", item: "  - {name: a/b}"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// given
			data := []byte("packages:\n" + tt.item + "\n")

			// when
			_, err := depallow.ScanFile("aqua.yaml", data)

			// then
			require.ErrorIs(t, err, depallow.ErrUnsupportedForm)
		})
	}
}

func Test_ScanFile_shouldNotReturnRegistryNames_whenAquaRegistriesHaveNameItems(t *testing.T) {
	t.Parallel()

	// given
	data := []byte("registries:\n  - name: custom\n    type: local\n  - import: x\npackages:\n  - name: a/b\n    files:\n      - name: tool\n")

	// when
	got, err := depallow.ScanFile("aqua.yaml", data)

	// then
	require.NoError(t, err)
	assert.Equal(t, []string{"aqua a/b"}, names(got))
}

func Test_ScanFile_shouldReturnUses_whenCompositeActionFile(t *testing.T) {
	t.Parallel()

	// given
	data := []byte("runs:\n  steps:\n    - uses: actions/cache@abc\n")

	// when
	got, err := depallow.ScanFile(".github/actions/x/y/action.yaml", data)

	// then
	require.NoError(t, err)
	assert.Equal(t, []string{"github-actions actions/cache"}, names(got))
}

func Test_ScanFile_shouldReturnPackageNames_whenAquaYAMLHasPackages(t *testing.T) {
	t.Parallel()

	// given
	data := []byte(`registries:
  - type: standard
    ref: v4.0.0
packages:
  - name: suzuki-shunsuke/pinact
    version: v3.9.0
  - name: biomejs/biome@2.4.10
`)

	// when
	got, err := depallow.ScanFile("aqua.yaml", data)

	// then
	require.NoError(t, err)
	assert.Equal(t, []string{"aqua suzuki-shunsuke/pinact", "aqua biomejs/biome"}, names(got))
}

func Test_ScanFile_shouldReturnNothing_whenFileIsNotAnEntryPoint(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		path string
	}{
		{name: "workflow in nested dir", path: ".github/workflows/sub/x.yml"},
		{name: "non action yaml under actions", path: ".github/actions/x/other.yml"},
		{name: "nested aqua", path: "sub/aqua.yaml"},
		{name: "readme", path: "README.md"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// given
			data := []byte("- uses: actions/checkout@v1\n")

			// when
			got, err := depallow.ScanFile(tt.path, data)

			// then
			require.NoError(t, err)
			assert.Empty(t, got)
		})
	}
}
