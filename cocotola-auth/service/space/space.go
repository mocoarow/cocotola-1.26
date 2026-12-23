// Package space provides service-layer types for space management input/output validation.
package space

import (
	"fmt"

	"github.com/mocoarow/cocotola-1.26/cocotola-auth/domain"

	libdomain "github.com/mocoarow/cocotola-1.26/cocotola-lib/domain"
)

// --- CreateSpace ---

// CreateSpaceInput holds the parameters for creating a space.
type CreateSpaceInput struct {
	OperatorID       domain.AppUserID
	OrganizationName string `validate:"required"`
	Name             string `validate:"required,max=100"`
	SpaceType        string `validate:"required,oneof=public private"`
}

// NewCreateSpaceInput creates a validated CreateSpaceInput.
func NewCreateSpaceInput(operatorID domain.AppUserID, organizationName string, name string, spaceType string) (*CreateSpaceInput, error) {
	if operatorID.IsZero() {
		return nil, fmt.Errorf("create space input operator id must not be zero: %w", domain.ErrInvalidArgument)
	}
	m := &CreateSpaceInput{
		OperatorID:       operatorID,
		OrganizationName: organizationName,
		Name:             name,
		SpaceType:        spaceType,
	}
	if err := libdomain.ValidateStruct(m); err != nil {
		return nil, fmt.Errorf("validate create space input: %w", err)
	}
	return m, nil
}

// CreateSpaceOutput holds the result of creating a space.
type CreateSpaceOutput struct {
	SpaceID        domain.SpaceID
	OrganizationID domain.OrganizationID
	OwnerID        domain.AppUserID
	KeyName        string `validate:"required"`
	Name           string `validate:"required"`
	SpaceType      string `validate:"required"`
	Deleted        bool
}

// NewCreateSpaceOutput creates a validated CreateSpaceOutput.
func NewCreateSpaceOutput(spaceID domain.SpaceID, organizationID domain.OrganizationID, ownerID domain.AppUserID, keyName string, name string, spaceType string, deleted bool) (*CreateSpaceOutput, error) {
	if spaceID.IsZero() {
		return nil, fmt.Errorf("create space output space id must not be zero: %w", domain.ErrInvalidArgument)
	}
	if organizationID.IsZero() {
		return nil, fmt.Errorf("create space output organization id must not be zero: %w", domain.ErrInvalidArgument)
	}
	if ownerID.IsZero() {
		return nil, fmt.Errorf("create space output owner id must not be zero: %w", domain.ErrInvalidArgument)
	}
	m := &CreateSpaceOutput{
		SpaceID:        spaceID,
		OrganizationID: organizationID,
		OwnerID:        ownerID,
		KeyName:        keyName,
		Name:           name,
		SpaceType:      spaceType,
		Deleted:        deleted,
	}
	if err := libdomain.ValidateStruct(m); err != nil {
		return nil, fmt.Errorf("validate create space output: %w", err)
	}
	return m, nil
}

// --- ListSpaces ---

// ListSpacesInput holds the parameters for listing spaces.
type ListSpacesInput struct {
	OperatorID       domain.AppUserID
	OrganizationName string `validate:"required"`
}

// NewListSpacesInput creates a validated ListSpacesInput.
func NewListSpacesInput(operatorID domain.AppUserID, organizationName string) (*ListSpacesInput, error) {
	if operatorID.IsZero() {
		return nil, fmt.Errorf("list spaces input operator id must not be zero: %w", domain.ErrInvalidArgument)
	}
	m := &ListSpacesInput{
		OperatorID:       operatorID,
		OrganizationName: organizationName,
	}
	if err := libdomain.ValidateStruct(m); err != nil {
		return nil, fmt.Errorf("validate list spaces input: %w", err)
	}
	return m, nil
}

// Item represents a single space in a list.
type Item struct {
	SpaceID        domain.SpaceID
	OrganizationID domain.OrganizationID
	OwnerID        domain.AppUserID
	KeyName        string
	Name           string
	SpaceType      string
	Deleted        bool
}

// ListSpacesOutput holds the result of listing spaces.
type ListSpacesOutput struct {
	Spaces []Item
}

// --- FindSpace (internal API) ---

// FindSpaceInput holds the parameters for looking up a single space by ID via the
// internal service-to-service API. No operator is required because the caller is
// authenticated via the X-Service-Api-Key middleware.
type FindSpaceInput struct {
	SpaceID domain.SpaceID
}

// NewFindSpaceInput creates a validated FindSpaceInput.
func NewFindSpaceInput(spaceID domain.SpaceID) (*FindSpaceInput, error) {
	if spaceID.IsZero() {
		return nil, fmt.Errorf("find space input space id must not be zero: %w", domain.ErrInvalidArgument)
	}
	return &FindSpaceInput{SpaceID: spaceID}, nil
}

// FindSpaceOutput is the resolved space record.
type FindSpaceOutput struct {
	Item Item
}
