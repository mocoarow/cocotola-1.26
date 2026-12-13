package auth

import (
	"context"
	"fmt"
	"slices"

	"github.com/mocoarow/cocotola-1.26/cocotola-auth/domain"
	domainrbac "github.com/mocoarow/cocotola-1.26/cocotola-auth/domain/rbac"
	authservice "github.com/mocoarow/cocotola-1.26/cocotola-auth/service/auth"
)

// PasswordAuthenticateCommand verifies user credentials and ensures the user's private space.
type PasswordAuthenticateCommand struct {
	organizationFinder  OrganizationFinder
	appUserFinder       AppUserByLoginIDFinder
	groupFinder         GroupFinder
	hasher              PasswordHasher
	privateSpaceEnsurer privateSpaceEnsurer
}

// NewPasswordAuthenticateCommand returns a new PasswordAuthenticateCommand.
func NewPasswordAuthenticateCommand(organizationFinder OrganizationFinder, appUserFinder AppUserByLoginIDFinder, groupFinder GroupFinder, hasher PasswordHasher, privateSpaceEnsurer privateSpaceEnsurer) *PasswordAuthenticateCommand {
	return &PasswordAuthenticateCommand{
		organizationFinder:  organizationFinder,
		appUserFinder:       appUserFinder,
		groupFinder:         groupFinder,
		hasher:              hasher,
		privateSpaceEnsurer: privateSpaceEnsurer,
	}
}

// PasswordAuthenticate verifies user credentials, ensures the user's private space, and returns user info.
func (c *PasswordAuthenticateCommand) PasswordAuthenticate(ctx context.Context, input *authservice.PasswordAuthenticateInput) (*authservice.PasswordAuthenticateOutput, error) {
	org, user, err := findEnabledAppUser(ctx, c.organizationFinder, c.appUserFinder, input.OrganizationName, domain.LoginID(input.LoginID))
	if err != nil {
		return nil, fmt.Errorf("authenticate: %w", err)
	}

	if err := user.VerifyPassword(input.Password, c.hasher); err != nil {
		return nil, domain.ErrUnauthenticated
	}

	groups, err := c.groupFinder.GetGroupsForUser(ctx, org.ID(), user.ID())
	if err != nil {
		return nil, fmt.Errorf("get groups for user %s: %w", user.ID(), err)
	}
	if slices.ContainsFunc(groups, domainrbac.IsLoginDenied) {
		return nil, domain.ErrUnauthenticated
	}

	if err := c.privateSpaceEnsurer.EnsurePrivateSpace(ctx, org.ID(), user.ID(), string(user.LoginID())); err != nil {
		return nil, fmt.Errorf("ensure private space for user %s: %w", user.ID(), err)
	}

	output, err := authservice.NewPasswordAuthenticateOutput(user.ID(), string(user.LoginID()), org.Name())
	if err != nil {
		return nil, fmt.Errorf("create authenticate output: %w", err)
	}
	return output, nil
}
