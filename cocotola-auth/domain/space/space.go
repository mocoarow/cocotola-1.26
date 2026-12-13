package space

import (
	"errors"
	"fmt"

	"github.com/mocoarow/cocotola-1.26/cocotola-auth/domain"
)

const (
	maxSpaceKeyNameLength = 50
	maxSpaceNameLength    = 100
)

// ErrPrivateSpaceKeyNameTooLong is returned when a login ID is too long to build a private space key name.
var ErrPrivateSpaceKeyNameTooLong = errors.New("private space key name too long")

// ErrSpaceOwnerMismatch is returned when a space is not owned by the expected user.
var ErrSpaceOwnerMismatch = errors.New("space owner mismatch")

// Space represents a space belonging to an organization.
type Space struct {
	id             domain.SpaceID
	version        int
	organizationID domain.OrganizationID
	ownerID        domain.AppUserID
	keyName        string
	name           string
	spaceType      Type
	deleted        bool
}

// NewSpace creates a validated Space.
func NewSpace(id domain.SpaceID, organizationID domain.OrganizationID, ownerID domain.AppUserID, keyName string, name string, spaceType Type, deleted bool) (*Space, error) {
	m := &Space{
		id:             id,
		version:        0,
		organizationID: organizationID,
		ownerID:        ownerID,
		keyName:        keyName,
		name:           name,
		spaceType:      spaceType,
		deleted:        deleted,
	}
	if err := m.validate(); err != nil {
		return nil, fmt.Errorf("new space: %w", err)
	}
	return m, nil
}

// ReconstructSpace reconstitutes a Space from persistence.
func ReconstructSpace(id domain.SpaceID, organizationID domain.OrganizationID, ownerID domain.AppUserID, keyName string, name string, spaceType Type, deleted bool) *Space {
	return &Space{
		id:             id,
		version:        0,
		organizationID: organizationID,
		ownerID:        ownerID,
		keyName:        keyName,
		name:           name,
		spaceType:      spaceType,
		deleted:        deleted,
	}
}

func (s *Space) validate() error {
	if s.id.IsZero() {
		return fmt.Errorf("space id must not be zero: %w", domain.ErrInvalidArgument)
	}
	if s.organizationID.IsZero() {
		return fmt.Errorf("space organization id must not be zero: %w", domain.ErrInvalidArgument)
	}
	if s.ownerID.IsZero() {
		return fmt.Errorf("space owner id must not be zero: %w", domain.ErrInvalidArgument)
	}
	if s.keyName == "" {
		return fmt.Errorf("space key name is required: %w", domain.ErrInvalidArgument)
	}
	if len(s.keyName) > maxSpaceKeyNameLength {
		return fmt.Errorf("space key name must not exceed %d characters: %w", maxSpaceKeyNameLength, domain.ErrInvalidArgument)
	}
	if s.name == "" {
		return fmt.Errorf("space name is required: %w", domain.ErrInvalidArgument)
	}
	if len(s.name) > maxSpaceNameLength {
		return fmt.Errorf("space name must not exceed %d characters: %w", maxSpaceNameLength, domain.ErrInvalidArgument)
	}
	if s.spaceType.Value() == "" {
		return fmt.Errorf("space type is required: %w", domain.ErrInvalidArgument)
	}
	return nil
}

// ID returns the space ID.
func (s *Space) ID() domain.SpaceID { return s.id }

// OrganizationID returns the organization ID.
func (s *Space) OrganizationID() domain.OrganizationID { return s.organizationID }

// OwnerID returns the owner user ID.
func (s *Space) OwnerID() domain.AppUserID { return s.ownerID }

// KeyName returns the space key name.
func (s *Space) KeyName() string { return s.keyName }

// Name returns the space name.
func (s *Space) Name() string { return s.name }

// SpaceType returns the space type.
func (s *Space) SpaceType() Type { return s.spaceType }

// Deleted returns whether the space is soft-deleted.
func (s *Space) Deleted() bool { return s.deleted }

// Delete marks the space as deleted.
func (s *Space) Delete() { s.deleted = true }

// Restore marks the space as not deleted.
func (s *Space) Restore() { s.deleted = false }

// PublicSpaceKeyName returns the key name for a public space in the given organization.
func PublicSpaceKeyName(orgName string) string {
	return "public@@" + orgName
}

// PrivateSpaceKeyName returns the key name for a private space belonging to the given user.
// It returns ErrPrivateSpaceKeyNameTooLong when the login ID is too long to fit in a key name.
func PrivateSpaceKeyName(loginID string) (string, error) {
	keyName := "private@@" + loginID
	if len(keyName) > maxSpaceKeyNameLength {
		return "", fmt.Errorf("login id of %d bytes: %w", len(loginID), ErrPrivateSpaceKeyNameTooLong)
	}
	return keyName, nil
}

// VerifyOwner returns ErrSpaceOwnerMismatch unless the space is owned by the given user.
func (s *Space) VerifyOwner(userID domain.AppUserID) error {
	if s.ownerID != userID {
		return fmt.Errorf("space %s is not owned by user %s: %w", s.id.String(), userID.String(), ErrSpaceOwnerMismatch)
	}
	return nil
}

// Version returns the persisted row version (0 = new, not yet saved).
func (s *Space) Version() int { return s.version }

// SetVersion sets the persisted row version.
// Only the gateway/repository layer should call this, after a successful load or save.
func (s *Space) SetVersion(version int) {
	s.version = version
}
