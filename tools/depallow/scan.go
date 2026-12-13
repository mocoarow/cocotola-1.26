package depallow

import (
	"encoding/json"
	"errors"
	"fmt"
	"path"
	"regexp"
	"slices"
	"strings"

	"golang.org/x/mod/modfile"
)

// ErrParse is returned when a scanned file cannot be parsed.
var ErrParse = errors.New("parse")

// ErrUnsupportedForm is returned when a dependency is written in a form depallow cannot read reliably.
var ErrUnsupportedForm = errors.New("unsupported form")

const (
	dockerPrefix = "docker://"
	npmAlias     = "npm:"
	// repoSegments is the number of path segments in owner/repo.
	repoSegments = 2
)

var (
	usesLine    = regexp.MustCompile(`^\s*(?:-\s+)?uses:\s*['"]?([^\s'"#]+)`)
	usesKey     = regexp.MustCompile(`(?:^\s*(?:-\s+)?|[{,]\s*)['"]?uses['"]?\s*:`)
	aquaPackage = regexp.MustCompile(`^\s*-\s*name:\s*['"]?([^\s'"#]+)`)
)

// ScanFile returns the dependencies declared in the file at the repository-relative slash path.
// Files that are not dependency entry points yield nothing.
func ScanFile(file string, data []byte) ([]Dependency, error) {
	eco := ecosystemOf(file)

	var (
		names []string
		err   error
	)

	switch eco {
	case EcosystemGo:
		names, err = goModNames(file, data)
	case EcosystemNPM:
		names, err = packageJSONNames(data)
	case EcosystemGitHubActions:
		names, err = usesNames(data)
	case EcosystemAqua:
		names, err = aquaNames(data)
	default:
		return nil, nil
	}

	if err != nil {
		return nil, fmt.Errorf("%w %s: %w", ErrParse, file, err)
	}

	deps := make([]Dependency, 0, len(names))
	for _, n := range names {
		deps = append(deps, Dependency{Ecosystem: eco, Name: n, File: file})
	}

	return deps, nil
}

// ecosystemOf returns the ecosystem of a dependency entry point, or "" for any other file.
func ecosystemOf(file string) string {
	switch {
	case path.Base(file) == "go.mod":
		return EcosystemGo
	case path.Base(file) == "package.json":
		return EcosystemNPM
	case isWorkflowFile(file):
		return EcosystemGitHubActions
	case file == "aqua.yaml":
		return EcosystemAqua
	default:
		return ""
	}
}

func isWorkflowFile(file string) bool {
	ext := path.Ext(file)
	if ext != ".yml" && ext != ".yaml" {
		return false
	}

	if path.Dir(file) == ".github/workflows" {
		return true
	}

	base := strings.TrimSuffix(path.Base(file), ext)

	return strings.HasPrefix(file, ".github/actions/") && base == "action"
}

func goModNames(file string, data []byte) ([]string, error) {
	f, err := modfile.Parse(file, data, nil)
	if err != nil {
		return nil, fmt.Errorf("syntax: %w", err)
	}

	var names []string

	for _, r := range f.Require {
		if !r.Indirect {
			names = append(names, r.Mod.Path)
		}
	}

	for _, t := range f.Tool {
		names = append(names, t.Path)
	}

	for _, r := range f.Replace {
		if !modfile.IsDirectoryPath(r.New.Path) {
			names = append(names, r.New.Path)
		}
	}

	return names, nil
}

func packageJSONNames(data []byte) ([]string, error) {
	var pkg struct {
		Dependencies         map[string]string `json:"dependencies"`
		DevDependencies      map[string]string `json:"devDependencies"`
		PeerDependencies     map[string]string `json:"peerDependencies"`
		OptionalDependencies map[string]string `json:"optionalDependencies"`
	}

	if err := json.Unmarshal(data, &pkg); err != nil {
		return nil, fmt.Errorf("decode: %w", err)
	}

	var names []string

	for _, section := range []map[string]string{pkg.Dependencies, pkg.DevDependencies, pkg.PeerDependencies, pkg.OptionalDependencies} {
		keys := make([]string, 0, len(section))
		for k := range section {
			keys = append(keys, k)
		}

		slices.Sort(keys)

		for _, k := range keys {
			n, err := npmPackageName(k, section[k])
			if err != nil {
				return nil, err
			}

			names = append(names, n)
		}
	}

	return names, nil
}

// npmPackageName returns the registry package a dependency resolves to, following npm: aliases.
func npmPackageName(key, spec string) (string, error) {
	if target, ok := strings.CutPrefix(spec, npmAlias); ok {
		if at := strings.LastIndex(target, "@"); at > 0 {
			target = target[:at]
		}

		return target, nil
	}

	// Value forms that point to something other than the npm registry.
	npmNonRegistry := []string{"github:", "git+", "git:", "file:", "link:", "http:", "https:", "workspace:"}
	nonRegistry := slices.ContainsFunc(npmNonRegistry, func(p string) bool { return strings.HasPrefix(spec, p) })
	if nonRegistry || strings.Contains(spec, "/") {
		return "", fmt.Errorf("dependency %s: %w", key, ErrUnsupportedForm)
	}

	return key, nil
}

func usesNames(data []byte) ([]string, error) {
	var names []string

	for line := range strings.Lines(string(data)) {
		m := usesLine.FindStringSubmatch(line)
		if m == nil {
			if usesKey.MatchString(line) {
				return nil, fmt.Errorf("uses in %q: %w", strings.TrimSpace(line), ErrUnsupportedForm)
			}

			continue
		}

		if strings.HasPrefix(m[1], "./") {
			continue
		}

		names = append(names, actionName(m[1]))
	}

	return names, nil
}

// actionName reduces a uses: reference to owner/repo, or to the image name for docker://.
func actionName(ref string) string {
	if image, ok := strings.CutPrefix(ref, dockerPrefix); ok {
		return dockerPrefix + imageName(image)
	}

	name, _, _ := strings.Cut(ref, "@")
	parts := strings.SplitN(name, "/", repoSegments+1)

	return strings.Join(parts[:min(len(parts), repoSegments)], "/")
}

func imageName(image string) string {
	name, _, _ := strings.Cut(image, "@")

	slash := strings.LastIndex(name, "/")
	if colon := strings.LastIndex(name, ":"); colon > slash {
		return name[:colon]
	}

	return name
}

type aquaScanner struct {
	inPackages bool
	itemIndent int
}

func aquaNames(data []byte) ([]string, error) {
	var names []string

	s := aquaScanner{inPackages: false, itemIndent: -1}

	for line := range strings.Lines(string(data)) {
		name, ok, err := s.scan(line)
		if err != nil {
			return nil, err
		}

		if ok {
			names = append(names, name)
		}
	}

	return names, nil
}

// scan returns the package name when the line is a top-level item of packages.
func (s *aquaScanner) scan(line string) (string, bool, error) {
	trimmed := strings.TrimSpace(line)
	if trimmed == "" || strings.HasPrefix(trimmed, "#") {
		return "", false, nil
	}

	indent := len(line) - len(strings.TrimLeft(line, " "))
	if indent == 0 && !strings.HasPrefix(line, "-") {
		s.inPackages = strings.HasPrefix(line, "packages:")
		s.itemIndent = -1

		return "", false, nil
	}

	if !s.inPackages || !strings.HasPrefix(trimmed, "-") {
		return "", false, nil
	}

	if s.itemIndent < 0 {
		s.itemIndent = indent
	}

	if indent != s.itemIndent {
		return "", false, nil
	}

	m := aquaPackage.FindStringSubmatch(line)
	if m == nil {
		return "", false, fmt.Errorf("package %q: %w", trimmed, ErrUnsupportedForm)
	}

	name, _, _ := strings.Cut(m[1], "@")

	return name, true, nil
}
