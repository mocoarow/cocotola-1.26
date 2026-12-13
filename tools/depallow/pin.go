package depallow

import (
	"regexp"
	"strings"
)

const notPinnedMessage = "is not pinned to a full commit SHA"

var fullSHA = regexp.MustCompile(`^[0-9a-f]{40}$`)

// CheckPins reports uses: references that are not pinned to a full commit SHA.
// Local actions and docker:// images are out of scope.
func CheckPins(file string, data []byte) []Violation {
	var out []Violation

	for line := range strings.Lines(string(data)) {
		m := usesLine.FindStringSubmatch(line)
		if m == nil || strings.HasPrefix(m[1], "./") || strings.HasPrefix(m[1], dockerPrefix) {
			continue
		}

		if _, ref, found := strings.Cut(m[1], "@"); found && fullSHA.MatchString(ref) {
			continue
		}

		out = append(out, Violation{File: file, Ecosystem: EcosystemGitHubActions, Name: m[1], Message: notPinnedMessage})
	}

	return out
}
