package event

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/mocoarow/cocotola-1.26/cocotola-auth/domain"
	domainrbac "github.com/mocoarow/cocotola-1.26/cocotola-auth/domain/rbac"
	domainspace "github.com/mocoarow/cocotola-1.26/cocotola-auth/domain/space"
)

type privateSpaceRepository interface {
	FindByKeyName(ctx context.Context, organizationID domain.OrganizationID, keyName string) (*domainspace.Space, error)
	Save(ctx context.Context, space *domainspace.Space) error
}

type userPolicyAdder interface {
	AddPolicyForUser(ctx context.Context, organizationID domain.OrganizationID, userID domain.AppUserID, action domainrbac.Action, resource domainrbac.Resource, effect domainrbac.Effect) error
}

// PrivateSpaceHandler ensures the user's private space.
type PrivateSpaceHandler struct {
	spaceRepo  privateSpaceRepository
	policyRepo userPolicyAdder
	logger     *slog.Logger
}

// NewPrivateSpaceHandler returns a new PrivateSpaceHandler.
func NewPrivateSpaceHandler(
	spaceRepo privateSpaceRepository,
	policyRepo userPolicyAdder,
	logger *slog.Logger,
) *PrivateSpaceHandler {
	return &PrivateSpaceHandler{
		spaceRepo:  spaceRepo,
		policyRepo: policyRepo,
		logger:     logger,
	}
}

// Handle processes an AppUserCreated event by ensuring the user's private space.
func (h *PrivateSpaceHandler) Handle(ctx context.Context, event domain.Event) error {
	e, ok := event.(domain.AppUserCreated)
	if !ok {
		return fmt.Errorf("unexpected event type %T: %w", event, domain.ErrInvalidArgument)
	}

	return h.EnsurePrivateSpace(ctx, e.OrganizationID(), e.AppUserID(), e.LoginID())
}
