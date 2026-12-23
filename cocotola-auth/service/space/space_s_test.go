package space_test

import (
	"strings"
	"testing"

	"github.com/go-playground/validator/v10"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/mocoarow/cocotola-1.26/cocotola-auth/domain"
	"github.com/mocoarow/cocotola-1.26/cocotola-auth/service/space"
)

const (
	fixtureOrgName   = "fixture-org-name"
	fixtureKeyName   = "fixture-key-name"
	fixtureSpaceName = "fixture-space-name"
	fixtureSpaceType = "private"
)

var (
	fixtureUserID  = domain.MustParseAppUserID("00000000-0000-7000-8000-000000000541")
	fixtureOrgID   = domain.MustParseOrganizationID("00000000-0000-7000-8000-000000000542")
	fixtureSpaceID = domain.MustParseSpaceID("00000000-0000-7000-8000-000000000543")
)

type outcome struct {
	value any
	err   error
}

func result[T any](v *T, err error) outcome {
	return outcome{value: v, err: err}
}

func Test_constructors_shouldReturnValueWithGivenArguments_whenArgumentsAreValid(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		got      outcome
		expected any
	}{
		{"CreateSpaceInput", result(space.NewCreateSpaceInput(fixtureUserID, fixtureOrgName, fixtureSpaceName, fixtureSpaceType)),
			&space.CreateSpaceInput{OperatorID: fixtureUserID, OrganizationName: fixtureOrgName, Name: fixtureSpaceName, SpaceType: fixtureSpaceType}},
		{"CreateSpaceOutput", result(space.NewCreateSpaceOutput(fixtureSpaceID, fixtureOrgID, fixtureUserID, fixtureKeyName, fixtureSpaceName, fixtureSpaceType, true)),
			&space.CreateSpaceOutput{SpaceID: fixtureSpaceID, OrganizationID: fixtureOrgID, OwnerID: fixtureUserID, KeyName: fixtureKeyName, Name: fixtureSpaceName, SpaceType: fixtureSpaceType, Deleted: true}},
		{"ListSpacesInput", result(space.NewListSpacesInput(fixtureUserID, fixtureOrgName)),
			&space.ListSpacesInput{OperatorID: fixtureUserID, OrganizationName: fixtureOrgName}},
		{"FindSpaceInput", result(space.NewFindSpaceInput(fixtureSpaceID)),
			&space.FindSpaceInput{SpaceID: fixtureSpaceID}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// given / when: tt.got is built from valid fixtures

			// then
			require.NoError(t, tt.got.err)
			assert.Equal(t, tt.expected, tt.got.value)
		})
	}
}

func Test_constructors_shouldReturnErrInvalidArgument_whenIDIsZero(t *testing.T) {
	t.Parallel()

	var (
		zeroUserID  domain.AppUserID
		zeroOrgID   domain.OrganizationID
		zeroSpaceID domain.SpaceID
	)

	tests := []struct {
		name string
		got  outcome
	}{
		{"CreateSpaceInput.OperatorID", result(space.NewCreateSpaceInput(zeroUserID, fixtureOrgName, fixtureSpaceName, fixtureSpaceType))},
		{"CreateSpaceOutput.SpaceID", result(space.NewCreateSpaceOutput(zeroSpaceID, fixtureOrgID, fixtureUserID, fixtureKeyName, fixtureSpaceName, fixtureSpaceType, true))},
		{"CreateSpaceOutput.OrganizationID", result(space.NewCreateSpaceOutput(fixtureSpaceID, zeroOrgID, fixtureUserID, fixtureKeyName, fixtureSpaceName, fixtureSpaceType, true))},
		{"CreateSpaceOutput.OwnerID", result(space.NewCreateSpaceOutput(fixtureSpaceID, fixtureOrgID, zeroUserID, fixtureKeyName, fixtureSpaceName, fixtureSpaceType, true))},
		{"ListSpacesInput.OperatorID", result(space.NewListSpacesInput(zeroUserID, fixtureOrgName))},
		{"FindSpaceInput.SpaceID", result(space.NewFindSpaceInput(zeroSpaceID))},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// given / when: tt.got is built with one zero ID

			// then
			require.ErrorIs(t, tt.got.err, domain.ErrInvalidArgument)
		})
	}
}

func Test_constructors_shouldReturnValidationErrors_whenRequiredFieldIsEmpty(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		got  outcome
	}{
		{"CreateSpaceInput.OrganizationName", result(space.NewCreateSpaceInput(fixtureUserID, "", fixtureSpaceName, fixtureSpaceType))},
		{"CreateSpaceInput.Name", result(space.NewCreateSpaceInput(fixtureUserID, fixtureOrgName, "", fixtureSpaceType))},
		{"CreateSpaceInput.SpaceType", result(space.NewCreateSpaceInput(fixtureUserID, fixtureOrgName, fixtureSpaceName, ""))},
		{"CreateSpaceOutput.KeyName", result(space.NewCreateSpaceOutput(fixtureSpaceID, fixtureOrgID, fixtureUserID, "", fixtureSpaceName, fixtureSpaceType, true))},
		{"CreateSpaceOutput.Name", result(space.NewCreateSpaceOutput(fixtureSpaceID, fixtureOrgID, fixtureUserID, fixtureKeyName, "", fixtureSpaceType, true))},
		{"CreateSpaceOutput.SpaceType", result(space.NewCreateSpaceOutput(fixtureSpaceID, fixtureOrgID, fixtureUserID, fixtureKeyName, fixtureSpaceName, "", true))},
		{"ListSpacesInput.OrganizationName", result(space.NewListSpacesInput(fixtureUserID, ""))},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// given / when: tt.got is built with one required field left empty

			// then
			var verrs validator.ValidationErrors
			require.ErrorAs(t, tt.got.err, &verrs)
		})
	}
}

func Test_NewCreateSpaceInput_shouldAcceptName_whenLengthIsMaxCharacters(t *testing.T) {
	t.Parallel()

	// given
	name := strings.Repeat("あ", 100)

	// when
	_, err := space.NewCreateSpaceInput(fixtureUserID, fixtureOrgName, name, fixtureSpaceType)

	// then
	require.NoError(t, err)
}

func Test_NewCreateSpaceInput_shouldReturnValidationErrors_whenNameExceedsMaxCharacters(t *testing.T) {
	t.Parallel()

	// given
	name := strings.Repeat("あ", 101)

	// when
	_, err := space.NewCreateSpaceInput(fixtureUserID, fixtureOrgName, name, fixtureSpaceType)

	// then
	var verrs validator.ValidationErrors
	require.ErrorAs(t, err, &verrs)
}

func Test_NewCreateSpaceInput_shouldAcceptSpaceType_whenSpaceTypeIsKnown(t *testing.T) {
	t.Parallel()

	for _, spaceType := range []string{"public", "private"} {
		t.Run(spaceType, func(t *testing.T) {
			t.Parallel()

			// given / when
			_, err := space.NewCreateSpaceInput(fixtureUserID, fixtureOrgName, fixtureSpaceName, spaceType)

			// then
			require.NoError(t, err)
		})
	}
}

func Test_NewCreateSpaceInput_shouldReturnValidationErrors_whenSpaceTypeIsUnknown(t *testing.T) {
	t.Parallel()

	// given
	const spaceType = "shared"

	// when
	_, err := space.NewCreateSpaceInput(fixtureUserID, fixtureOrgName, fixtureSpaceName, spaceType)

	// then
	var verrs validator.ValidationErrors
	require.ErrorAs(t, err, &verrs)
}
