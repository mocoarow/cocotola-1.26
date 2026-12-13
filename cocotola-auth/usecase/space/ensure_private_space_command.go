package space

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/mocoarow/cocotola-1.26/cocotola-auth/domain"
	domainrbac "github.com/mocoarow/cocotola-1.26/cocotola-auth/domain/rbac"
	domainspace "github.com/mocoarow/cocotola-1.26/cocotola-auth/domain/space"
	domainuser "github.com/mocoarow/cocotola-1.26/cocotola-auth/domain/user"
)

type privateSpaceRepository interface {
	FindByKeyName(ctx context.Context, organizationID domain.OrganizationID, keyName string) (*domainspace.Space, error)
	Save(ctx context.Context, space *domainspace.Space) error
}

type userPolicyAdder interface {
	AddPolicyForUser(ctx context.Context, organizationID domain.OrganizationID, userID domain.AppUserID, action domainrbac.Action, resource domainrbac.Resource, effect domainrbac.Effect) error
}

// EnsurePrivateSpaceCommand gives a user a private space and the policies on it, creating whatever is missing.
// It is idempotent, so it can run on every login to repair users whose provisioning was lost.
type EnsurePrivateSpaceCommand struct {
	spaceRepo  privateSpaceRepository
	policyRepo userPolicyAdder
	logger     *slog.Logger
}

// NewEnsurePrivateSpaceCommand returns a new EnsurePrivateSpaceCommand.
func NewEnsurePrivateSpaceCommand(spaceRepo privateSpaceRepository, policyRepo userPolicyAdder, logger *slog.Logger) *EnsurePrivateSpaceCommand {
	return &EnsurePrivateSpaceCommand{
		spaceRepo:  spaceRepo,
		policyRepo: policyRepo,
		logger:     logger,
	}
}

// EnsurePrivateSpace makes sure the user owns a private space and holds its policies.
// Guests and users whose login ID cannot form a key name are skipped.
func (c *EnsurePrivateSpaceCommand) EnsurePrivateSpace(ctx context.Context, organizationID domain.OrganizationID, userID domain.AppUserID, loginID string) error {
	if domainuser.IsGuestLoginID(loginID) {
		return nil
	}

	keyName, err := domainspace.PrivateSpaceKeyName(loginID)
	if errors.Is(err, domainspace.ErrPrivateSpaceKeyNameTooLong) {
		c.logger.WarnContext(ctx, "skip private space: login id too long for key name",
			slog.String("user_id", userID.String()))
		return nil
	}
	if err != nil {
		return fmt.Errorf("private space key name of user %s: %w", userID.String(), err)
	}

	s, err := c.findOrProvision(ctx, organizationID, userID, keyName, fmt.Sprintf("Private(%s)", loginID))
	if err != nil {
		return err
	}
	if err := s.VerifyOwner(userID); err != nil {
		return fmt.Errorf("private space of user %s: %w", userID.String(), err)
	}

	return c.grantPolicies(ctx, organizationID, userID, s.ID())
}

func (c *EnsurePrivateSpaceCommand) findOrProvision(ctx context.Context, organizationID domain.OrganizationID, userID domain.AppUserID, keyName string, name string) (*domainspace.Space, error) {
	s, err := c.spaceRepo.FindByKeyName(ctx, organizationID, keyName)
	if err == nil {
		return s, nil
	}
	if !errors.Is(err, domain.ErrSpaceNotFound) {
		return nil, fmt.Errorf("find private space of user %s: %w", userID.String(), err)
	}

	s, err = domainspace.Provision(ctx, c.spaceRepo, organizationID, userID, keyName, name, domainspace.TypePrivate())
	if errors.Is(err, domain.ErrDuplicateEntry) {
		s, err = c.spaceRepo.FindByKeyName(ctx, organizationID, keyName)
		if err != nil {
			return nil, fmt.Errorf("find private space of user %s after duplicate: %w", userID.String(), err)
		}
		return s, nil
	}
	if err != nil {
		return nil, fmt.Errorf("provision private space for user %s: %w", userID.String(), err)
	}

	c.logger.InfoContext(ctx, "private space created for user",
		slog.String("user_id", userID.String()),
		slog.String("space_id", s.ID().String()),
		slog.String("organization_id", organizationID.String()),
	)
	return s, nil
}

func (c *EnsurePrivateSpaceCommand) grantPolicies(ctx context.Context, organizationID domain.OrganizationID, userID domain.AppUserID, spaceID domain.SpaceID) error {
	spaceResource := domainrbac.ResourceSpace(spaceID)
	grants := []struct {
		action   domainrbac.Action
		resource domainrbac.Resource
	}{
		{domainrbac.ActionListSpaces(), domainrbac.ResourceAny()},
		{domainrbac.ActionViewSpace(), spaceResource},
		{domainrbac.ActionCreateWorkbook(), spaceResource},
		{domainrbac.ActionViewWorkbook(), spaceResource},
		{domainrbac.ActionUpdateWorkbook(), spaceResource},
		{domainrbac.ActionDeleteWorkbook(), spaceResource},
		{domainrbac.ActionImportWorkbook(), domainrbac.ResourceAny()},
	}
	for _, g := range grants {
		if err := c.policyRepo.AddPolicyForUser(ctx, organizationID, userID, g.action, g.resource, domainrbac.EffectAllow()); err != nil {
			return fmt.Errorf("add %s policy for user %s on space %s: %w", g.action.Value(), userID.String(), spaceID.String(), err)
		}
	}
	return nil
}
