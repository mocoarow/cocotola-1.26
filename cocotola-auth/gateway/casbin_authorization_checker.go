package gateway

import (
	"context"
	"fmt"
	"sync"
	"time"

	"golang.org/x/sync/semaphore"

	"github.com/mocoarow/cocotola-1.26/cocotola-auth/domain"
	domainrbac "github.com/mocoarow/cocotola-1.26/cocotola-auth/domain/rbac"
)

// CasbinAuthorizationChecker implements domainrbac.AuthorizationChecker using Casbin via RBACRepository.
// It reloads all policies once the cache TTL has passed, or when a denied user's rules differ from the database.
type CasbinAuthorizationChecker struct {
	rbacRepo *RBACRepository
	ttl      time.Duration
	now      func() time.Time
	loadSem  *semaphore.Weighted

	mu         sync.Mutex
	loads      uint64
	lastLoaded uint64
	loadedAt   time.Time
}

var _ domainrbac.AuthorizationChecker = (*CasbinAuthorizationChecker)(nil)

// NewCasbinAuthorizationChecker creates a new CasbinAuthorizationChecker. A policyCacheTTL of 0 reloads on every check.
func NewCasbinAuthorizationChecker(rbacRepo *RBACRepository, policyCacheTTL time.Duration) *CasbinAuthorizationChecker {
	return newCasbinAuthorizationChecker(rbacRepo, policyCacheTTL, time.Now)
}

func newCasbinAuthorizationChecker(rbacRepo *RBACRepository, policyCacheTTL time.Duration, now func() time.Time) *CasbinAuthorizationChecker {
	return &CasbinAuthorizationChecker{
		rbacRepo:   rbacRepo,
		ttl:        policyCacheTTL,
		now:        now,
		loadSem:    semaphore.NewWeighted(1),
		mu:         sync.Mutex{},
		loads:      0,
		lastLoaded: 0,
		loadedAt:   time.Time{},
	}
}

// IsAllowed checks whether the operator is allowed to perform the action on the resource.
func (c *CasbinAuthorizationChecker) IsAllowed(ctx context.Context, organizationID domain.OrganizationID, operatorID domain.AppUserID, action domainrbac.Action, resource domainrbac.Resource) (bool, error) {
	if c.ttl <= 0 {
		if err := c.rbacRepo.LoadPolicy(); err != nil {
			return false, fmt.Errorf("load policy: %w", err)
		}
		return c.enforce(organizationID, operatorID, action, resource)
	}

	if !c.isFresh() {
		if err := c.reloadUnless(ctx, c.isFresh); err != nil {
			return false, err
		}
	}

	snapshot, err := c.rbacRepo.enforceWithUserRules(organizationID, operatorID, action, resource)
	if err != nil {
		return false, fmt.Errorf("enforce with user rules: %w", err)
	}
	if snapshot.allowed {
		return true, nil
	}

	return c.recheckDenied(ctx, organizationID, operatorID, action, resource, snapshot)
}

func (c *CasbinAuthorizationChecker) recheckDenied(ctx context.Context, organizationID domain.OrganizationID, operatorID domain.AppUserID, action domainrbac.Action, resource domainrbac.Resource, snapshot userRuleSnapshot) (bool, error) {
	stored, err := c.rbacRepo.countStoredUserRules(ctx, organizationID, operatorID, snapshot.subjects)
	if err != nil {
		return false, fmt.Errorf("count user rules: %w", err)
	}
	if stored == snapshot.rules {
		return false, nil
	}

	countedAfter := c.loadsStarted()
	if err := c.reloadUnless(ctx, func() bool { return c.loadedSince(countedAfter) }); err != nil {
		return false, err
	}

	return c.enforce(organizationID, operatorID, action, resource)
}

func (c *CasbinAuthorizationChecker) enforce(organizationID domain.OrganizationID, operatorID domain.AppUserID, action domainrbac.Action, resource domainrbac.Resource) (bool, error) {
	ok, err := c.rbacRepo.Enforce(organizationID, operatorID, action, resource)
	if err != nil {
		return false, fmt.Errorf("enforce: %w", err)
	}
	return ok, nil
}

// reloadUnless loads all policies one at a time, skipping when upToDate reports that a load done while waiting is enough.
func (c *CasbinAuthorizationChecker) reloadUnless(ctx context.Context, upToDate func() bool) error {
	if err := c.loadSem.Acquire(ctx, 1); err != nil {
		return fmt.Errorf("wait for policy load: %w", err)
	}
	defer c.loadSem.Release(1)

	if upToDate() {
		return nil
	}

	startedAt := c.now()
	c.mu.Lock()
	c.loads++
	seq := c.loads
	c.mu.Unlock()

	if err := c.rbacRepo.LoadPolicy(); err != nil {
		return fmt.Errorf("reload policy: %w", err)
	}

	c.mu.Lock()
	c.lastLoaded = seq
	c.loadedAt = startedAt
	c.mu.Unlock()

	return nil
}

func (c *CasbinAuthorizationChecker) isFresh() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.lastLoaded > 0 && c.now().Sub(c.loadedAt) < c.ttl
}

func (c *CasbinAuthorizationChecker) loadsStarted() uint64 {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.loads
}

func (c *CasbinAuthorizationChecker) loadedSince(seq uint64) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.lastLoaded > seq
}
