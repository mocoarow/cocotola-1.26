package archfit

// Names of the rules. The flag of a rule is -<name>.enabled.
const (
	RuleRepoMethods   = "repomethods"
	RuleDomainOp      = "domainop"
	RuleVersionedSave = "versionedsave"
	RuleOccRetry      = "occretry"
	RuleLimitErr      = "limiterr"
)

// Rule switches one check.
type Rule struct {
	Enabled bool
}

// Settings holds the rules for all checks.
type Settings struct {
	RepoMethods   Rule
	DomainOp      Rule
	VersionedSave Rule
	OccRetry      Rule
	LimitErr      Rule
}

func (s Settings) ruleEnabled(name string) (enabled, known bool) {
	switch name {
	case RuleRepoMethods:
		return s.RepoMethods.Enabled, true
	case RuleDomainOp:
		return s.DomainOp.Enabled, true
	case RuleVersionedSave:
		return s.VersionedSave.Enabled, true
	case RuleOccRetry:
		return s.OccRetry.Enabled, true
	case RuleLimitErr:
		return s.LimitErr.Enabled, true
	default:
		return false, false
	}
}

// DefaultSettings returns the settings used when nothing is configured.
func DefaultSettings() Settings {
	return Settings{
		RepoMethods:   Rule{Enabled: true},
		DomainOp:      Rule{Enabled: true},
		VersionedSave: Rule{Enabled: true},
		OccRetry:      Rule{Enabled: true},
		LimitErr:      Rule{Enabled: true},
	}
}
