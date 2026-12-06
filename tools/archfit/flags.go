package archfit

import "flag"

func registerFlags(fs *flag.FlagSet, s *Settings) {
	registerRuleFlags(fs, RuleRepoMethods, &s.RepoMethods)
	registerRuleFlags(fs, RuleDomainOp, &s.DomainOp)
	registerRuleFlags(fs, RuleVersionedSave, &s.VersionedSave)
	registerRuleFlags(fs, RuleOccRetry, &s.OccRetry)
	registerRuleFlags(fs, RuleLimitErr, &s.LimitErr)
}

func registerRuleFlags(fs *flag.FlagSet, name string, r *Rule) {
	fs.BoolVar(&r.Enabled, name+".enabled", r.Enabled, "enable the "+name+" check")
}
