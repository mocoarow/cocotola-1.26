//go:build medium

package gateway_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/sync/errgroup"

	"github.com/mocoarow/cocotola-1.26/cocotola-auth/domain"
	domainrbac "github.com/mocoarow/cocotola-1.26/cocotola-auth/domain/rbac"
	"github.com/mocoarow/cocotola-1.26/cocotola-auth/gateway"
)

func randOrgID(t *testing.T) domain.OrganizationID {
	t.Helper()
	id, err := domain.NewOrganizationIDV7()
	require.NoError(t, err)
	return id
}

func randAppUserID(t *testing.T) domain.AppUserID {
	t.Helper()
	id, err := domain.NewAppUserIDV7()
	require.NoError(t, err)
	return id
}

func mustGroup(t *testing.T, name string) domainrbac.Group {
	t.Helper()
	g, err := domainrbac.NewGroup(name)
	require.NoError(t, err)
	return g
}

func mustResource(t *testing.T, name string) domainrbac.Resource {
	t.Helper()
	r, err := domainrbac.NewResource(name)
	require.NoError(t, err)
	return r
}

func Test_RBACRepository_AddPolicy_shouldEnforceDirectPolicy_whenUserHasNoGroup(t *testing.T) {
	t.Parallel()
	// given
	ctx := context.Background()
	rbacRepo, err := gateway.NewRBACRepository(testDB)
	require.NoError(t, err)

	orgID := randOrgID(t)
	aliceID := randAppUserID(t)
	bobID := randAppUserID(t)

	aliceGroup := mustGroup(t, fmt.Sprintf("org:%s,alice_group", orgID.String()))
	data1 := mustResource(t, fmt.Sprintf("org:%s,data:1", orgID.String()))
	data2 := mustResource(t, fmt.Sprintf("org:%s,data:2", orgID.String()))

	require.NoError(t, rbacRepo.AssignGroupToUser(ctx, orgID, aliceID, aliceGroup))
	require.NoError(t, rbacRepo.AddPolicy(ctx, orgID, aliceGroup, domainrbac.ActionViewUser(), data1, domainrbac.EffectAllow()))

	bobGroup := mustGroup(t, fmt.Sprintf("org:%s,bob_group", orgID.String()))
	require.NoError(t, rbacRepo.AssignGroupToUser(ctx, orgID, bobID, bobGroup))
	require.NoError(t, rbacRepo.AddPolicy(ctx, orgID, bobGroup, domainrbac.ActionCreateUser(), data2, domainrbac.EffectAllow()))

	tests := []struct {
		userID   domain.AppUserID
		action   domainrbac.Action
		resource domainrbac.Resource
		want     bool
	}{
		{userID: aliceID, action: domainrbac.ActionViewUser(), resource: data1, want: true},
		{userID: aliceID, action: domainrbac.ActionCreateUser(), resource: data1, want: false},
		{userID: aliceID, action: domainrbac.ActionViewUser(), resource: data2, want: false},
		{userID: bobID, action: domainrbac.ActionCreateUser(), resource: data2, want: true},
		{userID: bobID, action: domainrbac.ActionViewUser(), resource: data2, want: false},
		{userID: bobID, action: domainrbac.ActionCreateUser(), resource: data1, want: false},
	}
	for _, tt := range tests {
		t.Run(fmt.Sprintf("user:%s,%s,%s,want:%v", tt.userID.String(), tt.action.Value(), tt.resource.Value(), tt.want), func(t *testing.T) {
			t.Parallel()
			// when
			ok, err := rbacRepo.Enforce(orgID, tt.userID, tt.action, tt.resource)

			// then
			require.NoError(t, err)
			assert.Equal(t, tt.want, ok)
		})
	}
}

func Test_RBACRepository_AssignGroupToUser_shouldInheritPolicies_whenGroupHasPolicies(t *testing.T) {
	t.Parallel()
	// given
	ctx := context.Background()
	rbacRepo, err := gateway.NewRBACRepository(testDB)
	require.NoError(t, err)

	orgID := randOrgID(t)
	aliceID := randAppUserID(t)
	bobID := randAppUserID(t)

	readerGroup := mustGroup(t, fmt.Sprintf("org:%s,reader", orgID.String()))
	writerGroup := mustGroup(t, fmt.Sprintf("org:%s,writer", orgID.String()))
	data1 := mustResource(t, fmt.Sprintf("org:%s,data:1", orgID.String()))
	data2 := mustResource(t, fmt.Sprintf("org:%s,data:2", orgID.String()))

	require.NoError(t, rbacRepo.AddPolicy(ctx, orgID, readerGroup, domainrbac.ActionViewUser(), data1, domainrbac.EffectAllow()))
	require.NoError(t, rbacRepo.AddPolicy(ctx, orgID, writerGroup, domainrbac.ActionCreateUser(), data2, domainrbac.EffectAllow()))

	require.NoError(t, rbacRepo.AssignGroupToUser(ctx, orgID, aliceID, readerGroup))
	require.NoError(t, rbacRepo.AssignGroupToUser(ctx, orgID, bobID, writerGroup))

	tests := []struct {
		userID   domain.AppUserID
		action   domainrbac.Action
		resource domainrbac.Resource
		want     bool
	}{
		{userID: aliceID, action: domainrbac.ActionViewUser(), resource: data1, want: true},
		{userID: aliceID, action: domainrbac.ActionCreateUser(), resource: data1, want: false},
		{userID: aliceID, action: domainrbac.ActionViewUser(), resource: data2, want: false},
		{userID: bobID, action: domainrbac.ActionCreateUser(), resource: data2, want: true},
		{userID: bobID, action: domainrbac.ActionViewUser(), resource: data1, want: false},
	}
	for _, tt := range tests {
		t.Run(fmt.Sprintf("user:%s,%s,%s,want:%v", tt.userID.String(), tt.action.Value(), tt.resource.Value(), tt.want), func(t *testing.T) {
			t.Parallel()
			ok, err := rbacRepo.Enforce(orgID, tt.userID, tt.action, tt.resource)
			require.NoError(t, err)
			assert.Equal(t, tt.want, ok)
		})
	}
}

func Test_RBACRepository_AddPolicy_shouldDenyOverrideAllow_whenBothExist(t *testing.T) {
	t.Parallel()
	// given
	ctx := context.Background()
	rbacRepo, err := gateway.NewRBACRepository(testDB)
	require.NoError(t, err)

	orgID := randOrgID(t)
	aliceID := randAppUserID(t)
	readerGroup := mustGroup(t, fmt.Sprintf("org:%s,reader", orgID.String()))
	data1 := mustResource(t, fmt.Sprintf("org:%s,data:1", orgID.String()))

	require.NoError(t, rbacRepo.AssignGroupToUser(ctx, orgID, aliceID, readerGroup))
	require.NoError(t, rbacRepo.AddPolicy(ctx, orgID, readerGroup, domainrbac.ActionViewUser(), data1, domainrbac.EffectAllow()))
	require.NoError(t, rbacRepo.AddPolicy(ctx, orgID, readerGroup, domainrbac.ActionViewUser(), data1, domainrbac.EffectDeny()))

	// when
	ok, err := rbacRepo.Enforce(orgID, aliceID, domainrbac.ActionViewUser(), data1)

	// then
	require.NoError(t, err)
	assert.False(t, ok)
}

func randSpaceID(t *testing.T) domain.SpaceID {
	t.Helper()
	id, err := domain.NewSpaceIDV7()
	require.NoError(t, err)
	return id
}

func Test_RBACRepository_AddPolicyForUser_shouldDenyCreateWorkbook_whenTargetIsOtherUsersPrivateSpace(t *testing.T) {
	t.Parallel()
	// given
	ctx := context.Background()
	rbacRepo, err := gateway.NewRBACRepository(testDB)
	require.NoError(t, err)

	orgID := randOrgID(t)
	aliceID := randAppUserID(t)
	bobID := randAppUserID(t)
	aliceSpaceID := randSpaceID(t)
	bobSpaceID := randSpaceID(t)

	// Simulate PrivateSpaceHandler: each user gets create_workbook scoped to their own space
	require.NoError(t, rbacRepo.AddPolicyForUser(ctx, orgID, aliceID, domainrbac.ActionCreateWorkbook(), domainrbac.ResourceSpace(aliceSpaceID), domainrbac.EffectAllow()))
	require.NoError(t, rbacRepo.AddPolicyForUser(ctx, orgID, bobID, domainrbac.ActionCreateWorkbook(), domainrbac.ResourceSpace(bobSpaceID), domainrbac.EffectAllow()))

	tests := []struct {
		name     string
		userID   domain.AppUserID
		resource domainrbac.Resource
		want     bool
	}{
		{name: "alice_own_space", userID: aliceID, resource: domainrbac.ResourceSpace(aliceSpaceID), want: true},
		{name: "alice_bob_space", userID: aliceID, resource: domainrbac.ResourceSpace(bobSpaceID), want: false},
		{name: "bob_own_space", userID: bobID, resource: domainrbac.ResourceSpace(bobSpaceID), want: true},
		{name: "bob_alice_space", userID: bobID, resource: domainrbac.ResourceSpace(aliceSpaceID), want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			// when
			ok, err := rbacRepo.Enforce(orgID, tt.userID, domainrbac.ActionCreateWorkbook(), tt.resource)

			// then
			require.NoError(t, err)
			assert.Equal(t, tt.want, ok)
		})
	}
}

func Test_CasbinAuthorizationChecker_IsAllowed_shouldReturnTrue_whenUserHasPermission(t *testing.T) {
	t.Parallel()
	// given
	ctx := context.Background()
	rbacRepo, err := gateway.NewRBACRepository(testDB)
	require.NoError(t, err)
	checker := gateway.NewCasbinAuthorizationChecker(rbacRepo)

	orgID := randOrgID(t)
	userID := randAppUserID(t)
	adminGroup := mustGroup(t, fmt.Sprintf("org:%s,admin", orgID.String()))

	require.NoError(t, rbacRepo.AssignGroupToUser(ctx, orgID, userID, adminGroup))
	require.NoError(t, rbacRepo.AddPolicy(ctx, orgID, adminGroup, domainrbac.ActionCreateUser(), domainrbac.ResourceAny(), domainrbac.EffectAllow()))
	require.NoError(t, rbacRepo.AddPolicy(ctx, orgID, adminGroup, domainrbac.ActionViewUser(), domainrbac.ResourceAny(), domainrbac.EffectAllow()))

	// when
	ok, err := checker.IsAllowed(ctx, orgID, userID, domainrbac.ActionCreateUser(), domainrbac.ResourceAny())

	// then
	require.NoError(t, err)
	assert.True(t, ok)
}

func Test_CasbinAuthorizationChecker_IsAllowed_shouldReturnFalse_whenUserLacksPermission(t *testing.T) {
	t.Parallel()
	// given
	ctx := context.Background()
	rbacRepo, err := gateway.NewRBACRepository(testDB)
	require.NoError(t, err)
	checker := gateway.NewCasbinAuthorizationChecker(rbacRepo)

	orgID := randOrgID(t)
	userID := randAppUserID(t)

	// when (no group assigned)
	ok, err := checker.IsAllowed(ctx, orgID, userID, domainrbac.ActionCreateUser(), domainrbac.ResourceAny())

	// then
	require.NoError(t, err)
	assert.False(t, ok)
}

func Test_CasbinAuthorizationChecker_IsAllowed_shouldReturnFalse_whenUserCanViewOnlyOwnSpaceAndResourceIsAny(t *testing.T) {
	t.Parallel()
	// given
	ctx := context.Background()
	rbacRepo, err := gateway.NewRBACRepository(testDB)
	require.NoError(t, err)
	checker := gateway.NewCasbinAuthorizationChecker(rbacRepo)

	orgID := randOrgID(t)
	userID := randAppUserID(t)
	require.NoError(t, rbacRepo.AddPolicyForUser(ctx, orgID, userID, domainrbac.ActionViewSpace(), domainrbac.ResourceSpace(randSpaceID(t)), domainrbac.EffectAllow()))

	// when
	ok, err := checker.IsAllowed(ctx, orgID, userID, domainrbac.ActionViewSpace(), domainrbac.ResourceAny())

	// then
	require.NoError(t, err)
	assert.False(t, ok)
}

func Test_RBACRepository_GetGroupsForUser_shouldReturnGroups_whenUserHasGroups(t *testing.T) {
	t.Parallel()
	// given
	ctx := context.Background()
	rbacRepo, err := gateway.NewRBACRepository(testDB)
	require.NoError(t, err)

	orgID := randOrgID(t)
	userID := randAppUserID(t)

	adminGroup := mustGroup(t, fmt.Sprintf("org:%s,admin", orgID.String()))
	editorGroup := mustGroup(t, fmt.Sprintf("org:%s,editor", orgID.String()))

	require.NoError(t, rbacRepo.AssignGroupToUser(ctx, orgID, userID, adminGroup))
	require.NoError(t, rbacRepo.AssignGroupToUser(ctx, orgID, userID, editorGroup))

	// when
	groups, err := rbacRepo.GetGroupsForUser(ctx, orgID, userID)

	// then
	require.NoError(t, err)
	assert.Len(t, groups, 2)
	assert.Contains(t, groups, adminGroup.Value())
	assert.Contains(t, groups, editorGroup.Value())
}

func Test_RBACRepository_GetGroupsForUser_shouldReturnSystemOwnerGroupName_whenUserIsSystemOwner(t *testing.T) {
	t.Parallel()
	// given
	ctx := context.Background()
	rbacRepo, err := gateway.NewRBACRepository(testDB)
	require.NoError(t, err)

	orgID := randOrgID(t)
	userID := randAppUserID(t)
	require.NoError(t, rbacRepo.AssignGroupToUser(ctx, orgID, userID, domainrbac.GroupSystemOwner()))

	// when
	groups, err := rbacRepo.GetGroupsForUser(ctx, orgID, userID)

	// then
	require.NoError(t, err)
	assert.Equal(t, []string{domainrbac.GroupSystemOwner().Value()}, groups)
}

func Test_RBACRepository_GetGroupsForUser_shouldReturnEmpty_whenUserHasNoGroups(t *testing.T) {
	t.Parallel()
	// given
	ctx := context.Background()
	rbacRepo, err := gateway.NewRBACRepository(testDB)
	require.NoError(t, err)

	orgID := randOrgID(t)
	userID := randAppUserID(t)

	// when
	groups, err := rbacRepo.GetGroupsForUser(ctx, orgID, userID)

	// then
	require.NoError(t, err)
	assert.Empty(t, groups)
}

func Test_RBACRepository_AddPolicy_shouldNotAllow_whenPolicyBelongsToSameGroupInAnotherOrg(t *testing.T) {
	t.Parallel()
	// given
	ctx := context.Background()
	rbacRepo, err := gateway.NewRBACRepository(testDB)
	require.NoError(t, err)

	otherOrgID := randOrgID(t)
	orgID := randOrgID(t)
	userID := randAppUserID(t)
	group := mustGroup(t, "shared:"+otherOrgID.String())

	require.NoError(t, rbacRepo.AddPolicy(ctx, otherOrgID, group, domainrbac.ActionCreateUser(), domainrbac.ResourceAny(), domainrbac.EffectAllow()))
	require.NoError(t, rbacRepo.AssignGroupToUser(ctx, orgID, userID, group))

	// when
	ok, err := rbacRepo.Enforce(orgID, userID, domainrbac.ActionCreateUser(), domainrbac.ResourceAny())

	// then
	require.NoError(t, err)
	assert.False(t, ok)
}

func Test_RBACRepository_AddPolicy_shouldKeepAllow_whenDenyBelongsToSameGroupInAnotherOrg(t *testing.T) {
	t.Parallel()
	// given
	ctx := context.Background()
	rbacRepo, err := gateway.NewRBACRepository(testDB)
	require.NoError(t, err)

	otherOrgID := randOrgID(t)
	orgID := randOrgID(t)
	userID := randAppUserID(t)
	group := mustGroup(t, "shared:"+otherOrgID.String())

	require.NoError(t, rbacRepo.AddPolicy(ctx, otherOrgID, group, domainrbac.ActionCreateUser(), domainrbac.ResourceAny(), domainrbac.EffectDeny()))
	require.NoError(t, rbacRepo.AddPolicy(ctx, orgID, group, domainrbac.ActionCreateUser(), domainrbac.ResourceAny(), domainrbac.EffectAllow()))
	require.NoError(t, rbacRepo.AssignGroupToUser(ctx, orgID, userID, group))

	// when
	ok, err := rbacRepo.Enforce(orgID, userID, domainrbac.ActionCreateUser(), domainrbac.ResourceAny())

	// then
	require.NoError(t, err)
	assert.True(t, ok)
}

func addLoadEnforce(ctx context.Context, rbacRepo *gateway.RBACRepository, orgID domain.OrganizationID, userID domain.AppUserID, spaceID domain.SpaceID) error {
	if err := rbacRepo.AddPolicyForUser(ctx, orgID, userID, domainrbac.ActionViewSpace(), domainrbac.ResourceSpace(spaceID), domainrbac.EffectAllow()); err != nil {
		return fmt.Errorf("add policy for user %s: %w", userID.String(), err)
	}
	if err := rbacRepo.LoadPolicy(); err != nil {
		return fmt.Errorf("load policy: %w", err)
	}
	if _, err := rbacRepo.Enforce(orgID, userID, domainrbac.ActionViewSpace(), domainrbac.ResourceSpace(spaceID)); err != nil {
		return fmt.Errorf("enforce user %s: %w", userID.String(), err)
	}
	return nil
}

func Test_RBACRepository_AddPolicyForUser_shouldAllowAllAddedPolicies_whenCalledConcurrentlyWithLoadPolicyAndEnforce(t *testing.T) {
	t.Parallel()
	// given
	const workers = 8
	const iterations = 20
	ctx := context.Background()
	rbacRepo, err := gateway.NewRBACRepository(testDB)
	require.NoError(t, err)

	orgID := randOrgID(t)
	userIDs := make([]domain.AppUserID, workers*iterations)
	spaceIDs := make([]domain.SpaceID, workers*iterations)
	for i := range userIDs {
		userIDs[i] = randAppUserID(t)
		spaceIDs[i] = randSpaceID(t)
	}

	// when
	g, gctx := errgroup.WithContext(ctx)
	for w := range workers {
		g.Go(func() error {
			for i := range iterations {
				idx := w*iterations + i
				if err := addLoadEnforce(gctx, rbacRepo, orgID, userIDs[idx], spaceIDs[idx]); err != nil {
					return err
				}
			}
			return nil
		})
	}
	require.NoError(t, g.Wait())

	// then
	// A write that races with LoadPolicy can be missing from memory until the next reload (#275).
	require.NoError(t, rbacRepo.LoadPolicy())
	for i := range userIDs {
		ok, err := rbacRepo.Enforce(orgID, userIDs[i], domainrbac.ActionViewSpace(), domainrbac.ResourceSpace(spaceIDs[i]))
		require.NoError(t, err)
		assert.True(t, ok, "user %s", userIDs[i].String())
	}
}

func Test_RBACRepository_AddPolicyForUser_shouldNotAllow_whenPolicyBelongsToAnotherOrg(t *testing.T) {
	t.Parallel()
	// given
	ctx := context.Background()
	rbacRepo, err := gateway.NewRBACRepository(testDB)
	require.NoError(t, err)

	otherOrgID := randOrgID(t)
	orgID := randOrgID(t)
	userID := randAppUserID(t)

	require.NoError(t, rbacRepo.AddPolicyForUser(ctx, otherOrgID, userID, domainrbac.ActionCreateUser(), domainrbac.ResourceAny(), domainrbac.EffectAllow()))

	// when
	ok, err := rbacRepo.Enforce(orgID, userID, domainrbac.ActionCreateUser(), domainrbac.ResourceAny())

	// then
	require.NoError(t, err)
	assert.False(t, ok)
}
