package depallow

import "fmt"

// Dependency is one dependency found in File.
type Dependency struct {
	Ecosystem string
	Name      string
	File      string
}

// Violation is one problem depallow reports.
type Violation struct {
	File      string
	Ecosystem string
	Name      string
	Message   string
}

// String formats the violation as "<file>: <ecosystem> <name> <message>".
func (v Violation) String() string {
	return fmt.Sprintf("%s: %s %s %s", v.File, v.Ecosystem, v.Name, v.Message)
}

// Check reports dependencies without an entry and entries no dependency uses.
func Check(deps []Dependency, entries []Entry, configPath string) []Violation {
	var out []Violation

	used := make([]bool, len(entries))
	reported := make(map[Dependency]struct{}, len(deps))

	for _, d := range deps {
		matched := false

		for i, e := range entries {
			if e.matches(d) {
				used[i] = true
				matched = true
			}
		}

		if _, dup := reported[d]; matched || dup {
			continue
		}

		reported[d] = struct{}{}

		out = append(out, Violation{File: d.File, Ecosystem: d.Ecosystem, Name: d.Name, Message: "is not registered in " + configPath})
	}

	for i, e := range entries {
		if !used[i] {
			out = append(out, Violation{File: configPath, Ecosystem: e.Ecosystem, Name: e.Name, Message: "is registered but not used"})
		}
	}

	return out
}
