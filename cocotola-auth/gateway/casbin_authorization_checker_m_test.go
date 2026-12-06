//go:build medium

package gateway_test

import (
	"context"
	"errors"
	"fmt"
	"os"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/sync/errgroup"
	"gorm.io/gorm"

	"github.com/mocoarow/cocotola-1.26/cocotola-auth/domain"
	domainrbac "github.com/mocoarow/cocotola-1.26/cocotola-auth/domain/rbac"
	"github.com/mocoarow/cocotola-1.26/cocotola-auth/gateway"
	"github.com/mocoarow/cocotola-1.26/cocotola-lib/gateway/postgrestest"
)

const testPolicyCacheTTL = time.Minute

var errNotAllowedAfterGrant = errors.New("not allowed right after grant")

type testClock struct {
	nanos atomic.Int64
}

func newTestClock() *testClock {
	c := &testClock{}
	c.nanos.Store(time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC).UnixNano())
	return c
}

func (c *testClock) now() time.Time {
	return time.Unix(0, c.nanos.Load()).UTC()
}

func (c *testClock) advance(d time.Duration) {
	c.nanos.Add(int64(d))
}

type checkerFixture struct {
	checker  *gateway.CasbinAuthorizationChecker
	writer   *gateway.RBACRepository
	clock    *testClock
	orgID    domain.OrganizationID
	userID   domain.AppUserID
	action   domainrbac.Action
	resource domainrbac.Resource
}

func newCheckerFixture(t *testing.T, db *gorm.DB) checkerFixture {
	t.Helper()
	reader, err := gateway.NewRBACRepository(db)
	require.NoError(t, err)
	writer, err := gateway.NewRBACRepository(testDB)
	require.NoError(t, err)
	clock := newTestClock()
	return checkerFixture{
		checker:  gateway.NewCasbinAuthorizationCheckerWithClock(reader, testPolicyCacheTTL, clock.now),
		writer:   writer,
		clock:    clock,
		orgID:    randOrgID(t),
		userID:   randAppUserID(t),
		action:   domainrbac.ActionViewSpace(),
		resource: domainrbac.ResourceSpace(randSpaceID(t)),
	}
}

func (f checkerFixture) isAllowed(ctx context.Context, userID domain.AppUserID) (bool, error) {
	ok, err := f.checker.IsAllowed(ctx, f.orgID, userID, f.action, f.resource)
	if err != nil {
		return false, fmt.Errorf("is allowed user %s: %w", userID.String(), err)
	}
	return ok, nil
}

func (f checkerFixture) isAllowedConcurrently(ctx context.Context, requests int) error {
	g, gctx := errgroup.WithContext(ctx)
	for range requests {
		g.Go(func() error {
			if _, err := f.isAllowed(gctx, f.userID); err != nil {
				return fmt.Errorf("is allowed: %w", err)
			}
			return nil
		})
	}
	if err := g.Wait(); err != nil {
		return fmt.Errorf("wait concurrent checks: %w", err)
	}
	return nil
}

func (f checkerFixture) addUserPolicy(t *testing.T, userID domain.AppUserID, effect domainrbac.Effect) {
	t.Helper()
	require.NoError(t, f.writer.AddPolicyForUser(context.Background(), f.orgID, userID, f.action, f.resource, effect))
}

func (f checkerFixture) requireFirstCheck(t *testing.T, userID domain.AppUserID, want bool) {
	t.Helper()
	ok, err := f.isAllowed(context.Background(), userID)
	require.NoError(t, err)
	require.Equal(t, want, ok)
}

func openIsolatedDB(t *testing.T) *gorm.DB {
	t.Helper()
	cfg, err := postgrestest.ConfigFromEnv(os.Getenv)
	require.NoError(t, err)
	db, err := postgrestest.Open(cfg, "gateway_test_isolated")
	require.NoError(t, err)
	t.Cleanup(func() { closeDB(t, db) })
	return db
}

func closeDB(t *testing.T, db *gorm.DB) {
	t.Helper()
	sqlDB, err := db.DB()
	require.NoError(t, err)
	require.NoError(t, sqlDB.Close())
}

func Test_CasbinAuthorizationChecker_IsAllowed_shouldKeepAllow_whenAnotherWriterAddsDenyWithinTTL(t *testing.T) {
	t.Parallel()
	// given
	f := newCheckerFixture(t, testDB)
	f.addUserPolicy(t, f.userID, domainrbac.EffectAllow())
	f.requireFirstCheck(t, f.userID, true)
	f.addUserPolicy(t, f.userID, domainrbac.EffectDeny())
	f.clock.advance(testPolicyCacheTTL - time.Second)

	// when
	ok, err := f.isAllowed(context.Background(), f.userID)

	// then
	require.NoError(t, err)
	assert.True(t, ok)
}

func Test_CasbinAuthorizationChecker_IsAllowed_shouldReturnFalse_whenTTLHasPassedAfterAnotherWriterAddsDeny(t *testing.T) {
	t.Parallel()
	// given
	f := newCheckerFixture(t, testDB)
	f.addUserPolicy(t, f.userID, domainrbac.EffectAllow())
	f.requireFirstCheck(t, f.userID, true)
	f.addUserPolicy(t, f.userID, domainrbac.EffectDeny())
	f.clock.advance(testPolicyCacheTTL)

	// when
	ok, err := f.isAllowed(context.Background(), f.userID)

	// then
	require.NoError(t, err)
	assert.False(t, ok)
}

func Test_CasbinAuthorizationChecker_IsAllowed_shouldReturnTrue_whenAnotherWriterAddsUserPolicyWithinTTL(t *testing.T) {
	t.Parallel()
	// given
	f := newCheckerFixture(t, testDB)
	f.requireFirstCheck(t, f.userID, false)
	f.addUserPolicy(t, f.userID, domainrbac.EffectAllow())

	// when
	ok, err := f.isAllowed(context.Background(), f.userID)

	// then
	require.NoError(t, err)
	assert.True(t, ok)
}

func Test_CasbinAuthorizationChecker_IsAllowed_shouldReturnTrue_whenAnotherWriterAssignsGroupWithinTTL(t *testing.T) {
	t.Parallel()
	// given
	ctx := context.Background()
	f := newCheckerFixture(t, testDB)
	group := mustGroup(t, fmt.Sprintf("org:%s,viewer", f.orgID.String()))
	require.NoError(t, f.writer.AddPolicy(ctx, f.orgID, group, f.action, f.resource, domainrbac.EffectAllow()))
	f.requireFirstCheck(t, f.userID, false)
	require.NoError(t, f.writer.AssignGroupToUser(ctx, f.orgID, f.userID, group))

	// when
	ok, err := f.isAllowed(ctx, f.userID)

	// then
	require.NoError(t, err)
	assert.True(t, ok)
}

func Test_CasbinAuthorizationChecker_IsAllowed_shouldReturnTrue_whenAnotherWriterAddsPolicyToUsersGroupWithinTTL(t *testing.T) {
	t.Parallel()
	// given
	ctx := context.Background()
	f := newCheckerFixture(t, testDB)
	group := mustGroup(t, fmt.Sprintf("org:%s,viewer", f.orgID.String()))
	require.NoError(t, f.writer.AssignGroupToUser(ctx, f.orgID, f.userID, group))
	f.requireFirstCheck(t, f.userID, false)
	require.NoError(t, f.writer.AddPolicy(ctx, f.orgID, group, f.action, f.resource, domainrbac.EffectAllow()))

	// when
	ok, err := f.isAllowed(ctx, f.userID)

	// then
	require.NoError(t, err)
	assert.True(t, ok)
}

func Test_CasbinAuthorizationChecker_IsAllowed_shouldKeepAllow_whenUnrelatedUserIsDeniedWithinTTL(t *testing.T) {
	t.Parallel()
	// given
	ctx := context.Background()
	f := newCheckerFixture(t, testDB)
	otherUserID := randAppUserID(t)
	f.addUserPolicy(t, f.userID, domainrbac.EffectAllow())
	f.requireFirstCheck(t, f.userID, true)
	f.addUserPolicy(t, f.userID, domainrbac.EffectDeny())
	f.requireFirstCheck(t, otherUserID, false)

	// when
	ok, err := f.isAllowed(ctx, f.userID)

	// then
	require.NoError(t, err)
	assert.True(t, ok)
}

func Test_CasbinAuthorizationChecker_IsAllowed_shouldLoadPolicyOnce_whenRequestsArriveConcurrentlyAfterTTL(t *testing.T) {
	t.Parallel()
	// given
	const requests = 16
	f := newCheckerFixture(t, testDB)
	f.addUserPolicy(t, f.userID, domainrbac.EffectAllow())
	f.requireFirstCheck(t, f.userID, true)
	f.clock.advance(testPolicyCacheTTL)
	before := gateway.PolicyLoadCount(f.checker)

	// when
	require.NoError(t, f.isAllowedConcurrently(context.Background(), requests))

	// then
	assert.Equal(t, before+1, gateway.PolicyLoadCount(f.checker))
}

func Test_CasbinAuthorizationChecker_IsAllowed_shouldReturnFalse_whenTTLIsZeroAndAnotherWriterAddsDeny(t *testing.T) {
	t.Parallel()
	// given
	ctx := context.Background()
	reader, err := gateway.NewRBACRepository(testDB)
	require.NoError(t, err)
	writer, err := gateway.NewRBACRepository(testDB)
	require.NoError(t, err)
	checker := gateway.NewCasbinAuthorizationChecker(reader, 0)
	orgID := randOrgID(t)
	userID := randAppUserID(t)
	resource := domainrbac.ResourceSpace(randSpaceID(t))
	require.NoError(t, writer.AddPolicyForUser(ctx, orgID, userID, domainrbac.ActionViewSpace(), resource, domainrbac.EffectAllow()))
	first, err := checker.IsAllowed(ctx, orgID, userID, domainrbac.ActionViewSpace(), resource)
	require.NoError(t, err)
	require.True(t, first)
	require.NoError(t, writer.AddPolicyForUser(ctx, orgID, userID, domainrbac.ActionViewSpace(), resource, domainrbac.EffectDeny()))

	// when
	ok, err := checker.IsAllowed(ctx, orgID, userID, domainrbac.ActionViewSpace(), resource)

	// then
	require.NoError(t, err)
	assert.False(t, ok)
}

func Test_CasbinAuthorizationChecker_IsAllowed_shouldReturnError_whenReloadFails(t *testing.T) {
	t.Parallel()
	// given
	db := openIsolatedDB(t)
	f := newCheckerFixture(t, db)
	f.requireFirstCheck(t, f.userID, false)
	closeDB(t, db)
	f.clock.advance(testPolicyCacheTTL)

	// when
	_, err := f.isAllowed(context.Background(), f.userID)

	// then
	require.ErrorContains(t, err, "reload policy")
}

func Test_CasbinAuthorizationChecker_IsAllowed_shouldReturnError_whenCountingStoredRulesFailsAfterDeny(t *testing.T) {
	t.Parallel()
	// given
	db := openIsolatedDB(t)
	f := newCheckerFixture(t, db)
	f.requireFirstCheck(t, f.userID, false)
	closeDB(t, db)

	// when
	_, err := f.isAllowed(context.Background(), f.userID)

	// then
	require.ErrorContains(t, err, "count user rules")
}

func Test_CasbinAuthorizationChecker_IsAllowed_shouldReturnCanceled_whenReloadIsNeededAndContextIsCanceled(t *testing.T) {
	t.Parallel()
	// given
	f := newCheckerFixture(t, testDB)
	f.addUserPolicy(t, f.userID, domainrbac.EffectAllow())
	f.requireFirstCheck(t, f.userID, true)
	f.clock.advance(testPolicyCacheTTL)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	// when
	_, err := f.isAllowed(ctx, f.userID)

	// then
	require.ErrorIs(t, err, context.Canceled)
}

func grantAndCheck(ctx context.Context, writer *gateway.RBACRepository, checker *gateway.CasbinAuthorizationChecker, orgID domain.OrganizationID, userID domain.AppUserID, spaceID domain.SpaceID) error {
	resource := domainrbac.ResourceSpace(spaceID)
	if err := writer.AddPolicyForUser(ctx, orgID, userID, domainrbac.ActionViewSpace(), resource, domainrbac.EffectAllow()); err != nil {
		return fmt.Errorf("add policy for user %s: %w", userID.String(), err)
	}
	ok, err := checker.IsAllowed(ctx, orgID, userID, domainrbac.ActionViewSpace(), resource)
	if err != nil {
		return fmt.Errorf("is allowed user %s: %w", userID.String(), err)
	}
	if !ok {
		return fmt.Errorf("user %s: %w", userID.String(), errNotAllowedAfterGrant)
	}
	return nil
}

func randUserAndSpaceIDs(t *testing.T, n int) ([]domain.AppUserID, []domain.SpaceID) {
	t.Helper()

	userIDs := make([]domain.AppUserID, n)
	spaceIDs := make([]domain.SpaceID, n)
	for i := range userIDs {
		userIDs[i] = randAppUserID(t)
		spaceIDs[i] = randSpaceID(t)
	}
	return userIDs, spaceIDs
}

// grantConcurrently splits the users evenly across workers; worker w writes through writers[w%len(writers)].
func grantConcurrently(ctx context.Context, writers []*gateway.RBACRepository, checker *gateway.CasbinAuthorizationChecker, orgID domain.OrganizationID, userIDs []domain.AppUserID, spaceIDs []domain.SpaceID, workers int) error {
	iterations := len(userIDs) / workers
	g, gctx := errgroup.WithContext(ctx)
	for w := range workers {
		writer := writers[w%len(writers)]
		g.Go(func() error {
			for i := range iterations {
				idx := w*iterations + i
				if err := grantAndCheck(gctx, writer, checker, orgID, userIDs[idx], spaceIDs[idx]); err != nil {
					return err
				}
			}
			return nil
		})
	}
	if err := g.Wait(); err != nil {
		return fmt.Errorf("wait concurrent grants: %w", err)
	}
	return nil
}

func Test_CasbinAuthorizationChecker_IsAllowed_shouldAllowRightAfterGrant_whenGrantsRaceWithReloads(t *testing.T) {
	t.Parallel()
	// given
	const workers = 8
	const iterations = 20
	ctx := context.Background()
	reader, err := gateway.NewRBACRepository(testDB)
	require.NoError(t, err)
	otherWriter, err := gateway.NewRBACRepository(testDB)
	require.NoError(t, err)
	checker := gateway.NewCasbinAuthorizationChecker(reader, time.Millisecond)
	orgID := randOrgID(t)
	userIDs, spaceIDs := randUserAndSpaceIDs(t, workers*iterations)

	// when
	err = grantConcurrently(ctx, []*gateway.RBACRepository{reader, otherWriter}, checker, orgID, userIDs, spaceIDs, workers)

	// then
	assert.NoError(t, err)
}
