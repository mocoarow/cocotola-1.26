package depallow

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
)

// Ecosystems that depallow scans.
const (
	EcosystemGo            = "go"
	EcosystemNPM           = "npm"
	EcosystemGitHubActions = "github-actions"
	EcosystemAqua          = "aqua"
)

// Maintainers an entry can declare.
const (
	MaintainerOrg        = "org"
	MaintainerIndividual = "individual"
)

// Errors reported for an invalid allowlist.
var (
	ErrInvalidJSON       = errors.New("invalid json")
	ErrEmptyName         = errors.New("empty name")
	ErrEmptyReason       = errors.New("empty reason")
	ErrInvalidEcosystem  = errors.New("invalid ecosystem")
	ErrInvalidMaintainer = errors.New("invalid maintainer")
	ErrDuplicateEntry    = errors.New("duplicate entry")
	ErrTooBroadPrefix    = errors.New("too broad prefix")
)

// Entry is one registered dependency. A Name ending in "/" matches by prefix, otherwise exactly.
type Entry struct {
	Ecosystem  string `json:"ecosystem"`
	Name       string `json:"name"`
	Maintainer string `json:"maintainer"`
	Reason     string `json:"reason"`
}

// ParseConfig decodes the allowlist and validates every entry.
func ParseConfig(data []byte) ([]Entry, error) {
	var entries []Entry
	if err := json.Unmarshal(data, &entries); err != nil {
		return nil, fmt.Errorf("%w: %w", ErrInvalidJSON, err)
	}

	seen := make(map[string]struct{}, len(entries))

	for _, e := range entries {
		if err := e.validate(); err != nil {
			return nil, fmt.Errorf("entry %s %s: %w", e.Ecosystem, e.Name, err)
		}

		key := e.Ecosystem + " " + e.Name
		if _, dup := seen[key]; dup {
			return nil, fmt.Errorf("entry %s: %w", key, ErrDuplicateEntry)
		}

		seen[key] = struct{}{}
	}

	return entries, nil
}

func (e Entry) validate() error {
	switch e.Ecosystem {
	case EcosystemGo, EcosystemNPM, EcosystemGitHubActions, EcosystemAqua:
	default:
		return ErrInvalidEcosystem
	}

	if e.Name == "" {
		return ErrEmptyName
	}

	if e.Maintainer != MaintainerOrg && e.Maintainer != MaintainerIndividual {
		return ErrInvalidMaintainer
	}

	if strings.TrimSpace(e.Reason) == "" {
		return ErrEmptyReason
	}

	return e.validatePrefix()
}

func (e Entry) validatePrefix() error {
	if !strings.HasSuffix(e.Name, "/") {
		return nil
	}

	owner := strings.TrimSuffix(e.Name, "/")

	var ok bool

	// These hosts serve code of many unrelated owners, so a prefix on the host alone covers strangers.
	sharedCodeHosts := []string{"github.com", "gitlab.com", "bitbucket.org"}

	switch e.Ecosystem {
	case EcosystemGo:
		ok = strings.Contains(owner, "/") || (strings.Contains(owner, ".") && !slices.Contains(sharedCodeHosts, owner))
	case EcosystemNPM:
		ok = strings.HasPrefix(owner, "@") && len(owner) > 1 && !strings.Contains(owner, "/")
	default:
		ok = owner != "" && !strings.Contains(owner, "/")
	}

	if !ok {
		return ErrTooBroadPrefix
	}

	return nil
}

func (e Entry) matches(d Dependency) bool {
	if e.Ecosystem != d.Ecosystem {
		return false
	}

	if strings.HasSuffix(e.Name, "/") {
		return strings.HasPrefix(d.Name, e.Name)
	}

	return e.Name == d.Name
}
