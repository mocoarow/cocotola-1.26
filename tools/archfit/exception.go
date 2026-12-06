package archfit

import (
	"errors"
	"fmt"
	"go/token"
	"io"
	"maps"
	"slices"
	"strings"

	"go.yaml.in/yaml/v4"
)

// ErrInvalidExceptions is returned when the exceptions file is malformed or has an invalid entry.
var ErrInvalidExceptions = errors.New("invalid exceptions")

// Exception accepts the findings of one rule under Target.
type Exception struct {
	Rule   string `yaml:"rule"`
	Target string `yaml:"target"`
	Reason string `yaml:"reason"`
}

// LoadExceptions reads the exceptions file and returns the entries of module.
// The entries of every module are validated.
func LoadExceptions(r io.Reader, module string) ([]Exception, error) {
	var all map[string][]Exception
	if err := yaml.NewDecoder(r).Decode(&all); err != nil && !errors.Is(err, io.EOF) {
		return nil, fmt.Errorf("%w: decode: %w", ErrInvalidExceptions, err)
	}

	for _, mod := range slices.Sorted(maps.Keys(all)) {
		for _, e := range all[mod] {
			if err := validateException(e); err != nil {
				return nil, fmt.Errorf("module %s: %w", mod, err)
			}
		}
	}

	return all[module], nil
}

func validateException(e Exception) error {
	if _, known := DefaultSettings().ruleEnabled(e.Rule); !known {
		return fmt.Errorf("%w: unknown rule %q (target %q)", ErrInvalidExceptions, e.Rule, e.Target)
	}

	if !isDeclaration(e.Target) {
		return fmt.Errorf("%w: target %q is not a declaration (rule %s)", ErrInvalidExceptions, e.Target, e.Rule)
	}

	if strings.TrimSpace(e.Reason) == "" {
		return fmt.Errorf("%w: empty reason (rule %s, target %s)", ErrInvalidExceptions, e.Rule, e.Target)
	}

	return nil
}

func isDeclaration(target string) bool {
	_, last, found := cutLast(strings.TrimSpace(target), "/")

	return found && strings.Contains(last, ".")
}

func cutLast(s, sep string) (before, after string, found bool) {
	i := strings.LastIndex(s, sep)
	if i < 0 {
		return s, "", false
	}

	return s[:i], s[i+len(sep):], true
}

// Finding is one diagnostic of the analyzer.
type Finding struct {
	Rule    string
	Subject string
	Message string
	Pos     token.Position
}

// Filter drops the findings accepted by ex and returns the exceptions that matched none.
func Filter(fs []Finding, ex []Exception) ([]Finding, []Exception) {
	used := make([]bool, len(ex))
	kept := make([]Finding, 0, len(fs))

	for _, f := range fs {
		matched := false

		for i, e := range ex {
			if matches(e, f) {
				used[i] = true
				matched = true
			}
		}

		if !matched {
			kept = append(kept, f)
		}
	}

	unused := make([]Exception, 0, len(ex))

	for i, e := range ex {
		if !used[i] {
			unused = append(unused, e)
		}
	}

	return kept, unused
}

func matches(e Exception, f Finding) bool {
	return e.Rule == f.Rule && (f.Subject == e.Target || strings.HasPrefix(f.Subject, e.Target+"."))
}
