package gateway

import (
	"context"
	"errors"
	"fmt"

	"github.com/casbin/casbin/v3"
	"github.com/casbin/casbin/v3/model"
	gormadapter "github.com/casbin/gorm-adapter/v3"
	"gorm.io/gorm"

	"github.com/mocoarow/cocotola-1.26/cocotola-auth/domain"
	domainrbac "github.com/mocoarow/cocotola-1.26/cocotola-auth/domain/rbac"
)

const rbacModelConf = `
[request_definition]
r = sub, obj, act, dom

[policy_definition]
p = sub, obj, act, eft, dom

[role_definition]
g = _, _, _
g2 = _, _, _

[policy_effect]
e = some(where (p.eft == allow)) && !some(where (p.eft == deny))

[matchers]
m = g(r.sub, p.sub, r.dom) && r.dom == p.dom && (keyMatch(r.obj, p.obj) || g2(r.obj, p.obj, r.dom)) && r.act == p.act
`

const (
	policyType         = "p"
	groupingPolicyType = "g"
)

// RBACRepository manages RBAC policies and group assignments using Casbin.
// It implements domainrbac.PolicyRepository and domainrbac.GroupFinder.
type RBACRepository struct {
	db       *gorm.DB
	enforcer *casbin.SyncedEnforcer
}

// userRuleSnapshot is a decision taken together with the in-memory rules that can change it for one user.
type userRuleSnapshot struct {
	allowed  bool
	subjects []string
	rules    int64
}

var _ domainrbac.PolicyRepository = (*RBACRepository)(nil)
var _ domainrbac.GroupFinder = (*RBACRepository)(nil)
var _ domainrbac.UserPolicyManager = (*RBACRepository)(nil)

// NewRBACRepository creates a new RBACRepository backed by the given database.
func NewRBACRepository(db *gorm.DB) (*RBACRepository, error) {
	if db == nil {
		return nil, errors.New("db is nil")
	}

	db = db.WithContext(db.Statement.Context)
	gormadapter.TurnOffAutoMigrate(db)

	a, err := gormadapter.NewAdapterByDB(db)
	if err != nil {
		return nil, fmt.Errorf("new gorm adapter: %w", err)
	}

	m, err := model.NewModelFromString(rbacModelConf)
	if err != nil {
		return nil, fmt.Errorf("new model from string: %w", err)
	}

	// Shared by all requests, so it needs the locking enforcer.
	e, err := casbin.NewSyncedEnforcer(m, a)
	if err != nil {
		return nil, fmt.Errorf("new synced enforcer: %w", err)
	}
	e.EnableAutoSave(true)

	return &RBACRepository{
		db:       db,
		enforcer: e,
	}, nil
}

func formatDomain(organizationID domain.OrganizationID) string {
	return "org:" + organizationID.String()
}

func formatSubject(userID domain.AppUserID) string {
	return "user:" + userID.String()
}

// AssignGroupToUser assigns a group to a user within an organization.
func (r *RBACRepository) AssignGroupToUser(_ context.Context, organizationID domain.OrganizationID, userID domain.AppUserID, group domainrbac.Group) error {
	dom := formatDomain(organizationID)
	sub := formatSubject(userID)

	if _, err := r.enforcer.AddNamedGroupingPolicy(groupingPolicyType, sub, group.Value(), dom); err != nil {
		return fmt.Errorf("add grouping policy: %w", err)
	}

	return nil
}

// RevokeGroupFromUser revokes a group from a user within an organization.
func (r *RBACRepository) RevokeGroupFromUser(_ context.Context, organizationID domain.OrganizationID, userID domain.AppUserID, group domainrbac.Group) error {
	dom := formatDomain(organizationID)
	sub := formatSubject(userID)

	if _, err := r.enforcer.RemoveNamedGroupingPolicy(groupingPolicyType, sub, group.Value(), dom); err != nil {
		return fmt.Errorf("remove grouping policy: %w", err)
	}

	return nil
}

// AddPolicy adds a policy rule granting or denying a group an action on a resource.
func (r *RBACRepository) AddPolicy(_ context.Context, organizationID domain.OrganizationID, group domainrbac.Group, action domainrbac.Action, resource domainrbac.Resource, effect domainrbac.Effect) error {
	dom := formatDomain(organizationID)

	if _, err := r.enforcer.AddNamedPolicy(policyType, group.Value(), resource.Value(), action.Value(), effect.Value(), dom); err != nil {
		return fmt.Errorf("add named policy: %w", err)
	}

	return nil
}

// RemovePolicy removes a policy rule.
func (r *RBACRepository) RemovePolicy(_ context.Context, organizationID domain.OrganizationID, group domainrbac.Group, action domainrbac.Action, resource domainrbac.Resource, effect domainrbac.Effect) error {
	dom := formatDomain(organizationID)

	if _, err := r.enforcer.RemoveNamedPolicy(policyType, group.Value(), resource.Value(), action.Value(), effect.Value(), dom); err != nil {
		return fmt.Errorf("remove named policy: %w", err)
	}

	return nil
}

// AddPolicyForUser adds a policy rule for a specific user (not group).
func (r *RBACRepository) AddPolicyForUser(_ context.Context, organizationID domain.OrganizationID, userID domain.AppUserID, action domainrbac.Action, resource domainrbac.Resource, effect domainrbac.Effect) error {
	dom := formatDomain(organizationID)
	sub := formatSubject(userID)

	if _, err := r.enforcer.AddNamedPolicy(policyType, sub, resource.Value(), action.Value(), effect.Value(), dom); err != nil {
		return fmt.Errorf("add user policy: %w", err)
	}

	return nil
}

// Enforce checks whether a subject is allowed to perform an action on a resource.
func (r *RBACRepository) Enforce(organizationID domain.OrganizationID, userID domain.AppUserID, action domainrbac.Action, resource domainrbac.Resource) (bool, error) {
	dom := formatDomain(organizationID)
	sub := formatSubject(userID)

	ok, err := r.enforcer.Enforce(sub, resource.Value(), action.Value(), dom)
	if err != nil {
		return false, fmt.Errorf("enforce: %w", err)
	}

	return ok, nil
}

// GetGroupsForUser retrieves groups assigned to a user within an organization.
func (r *RBACRepository) GetGroupsForUser(_ context.Context, organizationID domain.OrganizationID, userID domain.AppUserID) ([]string, error) {
	dom := formatDomain(organizationID)
	sub := formatSubject(userID)

	groups, err := r.enforcer.GetRolesForUser(sub, dom)
	if err != nil {
		return nil, fmt.Errorf("get groups for user: %w", err)
	}

	return groups, nil
}

// LoadPolicy reloads all policies from the storage.
func (r *RBACRepository) LoadPolicy() error {
	if err := r.enforcer.LoadPolicy(); err != nil {
		return fmt.Errorf("load policy: %w", err)
	}
	return nil
}

// enforceWithUserRules decides and counts the user's in-memory rules under one read lock.
// It must not call SyncedEnforcer methods: taking the read lock again deadlocks behind a waiting writer.
func (r *RBACRepository) enforceWithUserRules(organizationID domain.OrganizationID, userID domain.AppUserID, action domainrbac.Action, resource domainrbac.Resource) (userRuleSnapshot, error) {
	dom := formatDomain(organizationID)
	sub := formatSubject(userID)

	lock := r.enforcer.GetLock()
	lock.RLock()
	defer lock.RUnlock()

	allowed, err := r.enforcer.Enforcer.Enforce(sub, resource.Value(), action.Value(), dom)
	if err != nil {
		return userRuleSnapshot{}, fmt.Errorf("enforce: %w", err)
	}
	if allowed {
		return userRuleSnapshot{allowed: true, subjects: nil, rules: 0}, nil
	}

	return countUserRulesInMemory(r.enforcer.Enforcer, sub, dom)
}

func countUserRulesInMemory(e *casbin.Enforcer, sub string, dom string) (userRuleSnapshot, error) {
	grouping, err := e.GetFilteredNamedGroupingPolicy(groupingPolicyType, 0, sub, "", dom)
	if err != nil {
		return userRuleSnapshot{}, fmt.Errorf("get grouping policies of %s: %w", sub, err)
	}
	subjects := make([]string, 0, len(grouping)+1)
	subjects = append(subjects, sub)
	for _, rule := range grouping {
		subjects = append(subjects, rule[1])
	}

	rules := int64(len(grouping))
	for _, subject := range subjects {
		policies, err := e.GetFilteredNamedPolicy(policyType, 0, subject, "", "", "", dom)
		if err != nil {
			return userRuleSnapshot{}, fmt.Errorf("get policies of %s: %w", subject, err)
		}
		rules += int64(len(policies))
	}

	return userRuleSnapshot{allowed: false, subjects: subjects, rules: rules}, nil
}

// countStoredUserRules counts in the database the rules that countUserRulesInMemory counts.
// No production caller removes rules (RevokeGroupFromUser / RemovePolicy are unused), so an equal count means the same rules.
func (r *RBACRepository) countStoredUserRules(ctx context.Context, organizationID domain.OrganizationID, userID domain.AppUserID, subjects []string) (int64, error) {
	dom := formatDomain(organizationID)
	sub := formatSubject(userID)

	var rule gormadapter.CasbinRule
	var count int64
	if err := r.db.WithContext(ctx).Model(&rule).
		Where("(ptype = ? AND v0 = ? AND v2 = ?) OR (ptype = ? AND v0 IN ? AND v4 = ?)",
			groupingPolicyType, sub, dom, policyType, subjects, dom).
		Count(&count).Error; err != nil {
		return 0, fmt.Errorf("count casbin rules of %s: %w", sub, err)
	}

	return count, nil
}
