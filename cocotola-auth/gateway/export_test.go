package gateway

import "time"

// Test helpers - export internal types and conversion functions for testing.

func NewCasbinAuthorizationCheckerWithClock(rbacRepo *RBACRepository, policyCacheTTL time.Duration, now func() time.Time) *CasbinAuthorizationChecker {
	return newCasbinAuthorizationChecker(rbacRepo, policyCacheTTL, now)
}

func PolicyLoadCount(c *CasbinAuthorizationChecker) uint64 {
	return c.loadsStarted()
}

type OrganizationRecordForTest = organizationRecord
type AppUserRecordForTest = appUserRecord
type GroupRecordForTest = groupRecord
type ActiveUserRecordForTest = activeUserRecord
type ActiveGroupRecordForTest = activeGroupRecord
type UserNGroupRecordForTest = userNGroupRecord
type GroupNGroupRecordForTest = groupNGroupRecord
type AppUserProviderRecordForTest = appUserProviderRecord

var ToOrganizationDomain = toOrganizationDomain
var ToAppUserDomain = toAppUserDomain
var ToGroupDomain = toGroupDomain
