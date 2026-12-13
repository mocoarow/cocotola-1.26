package event

import (
	"context"
	"fmt"

	"github.com/mocoarow/cocotola-1.26/cocotola-auth/domain"
)

type privateSpaceEnsurer interface {
	EnsurePrivateSpace(ctx context.Context, organizationID domain.OrganizationID, userID domain.AppUserID, loginID string) error
}

// PrivateSpaceHandler ensures the user's private space when a new app user is created.
type PrivateSpaceHandler struct {
	ensurer privateSpaceEnsurer
}

// NewPrivateSpaceHandler returns a new PrivateSpaceHandler.
func NewPrivateSpaceHandler(ensurer privateSpaceEnsurer) *PrivateSpaceHandler {
	return &PrivateSpaceHandler{
		ensurer: ensurer,
	}
}

// Handle processes an AppUserCreated event by ensuring the user's private space.
func (h *PrivateSpaceHandler) Handle(ctx context.Context, event domain.Event) error {
	e, ok := event.(domain.AppUserCreated)
	if !ok {
		return fmt.Errorf("unexpected event type %T: %w", event, domain.ErrInvalidArgument)
	}

	if err := h.ensurer.EnsurePrivateSpace(ctx, e.OrganizationID(), e.AppUserID(), e.LoginID()); err != nil {
		return fmt.Errorf("ensure private space for user %s: %w", e.AppUserID().String(), err)
	}
	return nil
}
