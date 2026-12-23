package group_test

import (
	"strings"
	"testing"

	"github.com/go-playground/validator/v10"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/mocoarow/cocotola-1.26/cocotola-auth/domain"
	"github.com/mocoarow/cocotola-1.26/cocotola-auth/service/group"
)

const (
	fixtureOrgName   = "fixture-org-name"
	fixtureGroupName = "fixture-group-name"
)

var (
	fixtureUserID  = domain.MustParseAppUserID("00000000-0000-7000-8000-000000000541")
	fixtureOrgID   = domain.MustParseOrganizationID("00000000-0000-7000-8000-000000000542")
	fixtureGroupID = domain.MustParseGroupID("00000000-0000-7000-8000-000000000543")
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
		{"CreateGroupInput", result(group.NewCreateGroupInput(fixtureUserID, fixtureOrgName, fixtureGroupName)),
			&group.CreateGroupInput{OperatorID: fixtureUserID, OrganizationName: fixtureOrgName, GroupName: fixtureGroupName}},
		{"CreateGroupOutput", result(group.NewCreateGroupOutput(fixtureGroupID, fixtureOrgID, fixtureGroupName, true)),
			&group.CreateGroupOutput{GroupID: fixtureGroupID, OrganizationID: fixtureOrgID, Name: fixtureGroupName, Enabled: true}},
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
		zeroGroupID domain.GroupID
	)

	tests := []struct {
		name string
		got  outcome
	}{
		{"CreateGroupInput.OperatorID", result(group.NewCreateGroupInput(zeroUserID, fixtureOrgName, fixtureGroupName))},
		{"CreateGroupOutput.GroupID", result(group.NewCreateGroupOutput(zeroGroupID, fixtureOrgID, fixtureGroupName, true))},
		{"CreateGroupOutput.OrganizationID", result(group.NewCreateGroupOutput(fixtureGroupID, zeroOrgID, fixtureGroupName, true))},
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
		{"CreateGroupInput.OrganizationName", result(group.NewCreateGroupInput(fixtureUserID, "", fixtureGroupName))},
		{"CreateGroupInput.GroupName", result(group.NewCreateGroupInput(fixtureUserID, fixtureOrgName, ""))},
		{"CreateGroupOutput.Name", result(group.NewCreateGroupOutput(fixtureGroupID, fixtureOrgID, "", true))},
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

func Test_NewCreateGroupInput_shouldAcceptGroupName_whenLengthIsMaxCharacters(t *testing.T) {
	t.Parallel()

	// given
	groupName := strings.Repeat("あ", 255)

	// when
	_, err := group.NewCreateGroupInput(fixtureUserID, fixtureOrgName, groupName)

	// then
	require.NoError(t, err)
}

func Test_NewCreateGroupInput_shouldReturnValidationErrors_whenGroupNameExceedsMaxCharacters(t *testing.T) {
	t.Parallel()

	// given
	groupName := strings.Repeat("あ", 256)

	// when
	_, err := group.NewCreateGroupInput(fixtureUserID, fixtureOrgName, groupName)

	// then
	var verrs validator.ValidationErrors
	require.ErrorAs(t, err, &verrs)
}
