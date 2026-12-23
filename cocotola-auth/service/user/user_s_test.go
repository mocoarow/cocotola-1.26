package user_test

import (
	"strings"
	"testing"

	"github.com/go-playground/validator/v10"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/mocoarow/cocotola-1.26/cocotola-auth/domain"
	"github.com/mocoarow/cocotola-1.26/cocotola-auth/service/user"
)

const (
	fixtureOrgName  = "fixture-org-name"
	fixtureLoginID  = "fixture-login-id"
	fixturePassword = "fixture-password"
)

var (
	fixtureOperatorID = domain.MustParseAppUserID("00000000-0000-7000-8000-000000000541")
	fixtureUserID     = domain.MustParseAppUserID("00000000-0000-7000-8000-000000000542")
	fixtureOrgID      = domain.MustParseOrganizationID("00000000-0000-7000-8000-000000000543")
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
		{"CreateAppUserInput", result(user.NewCreateAppUserInput(fixtureOperatorID, fixtureOrgName, fixtureLoginID, fixturePassword)),
			&user.CreateAppUserInput{OperatorID: fixtureOperatorID, OrganizationName: fixtureOrgName, LoginID: fixtureLoginID, Password: fixturePassword}},
		{"CreateAppUserOutput", result(user.NewCreateAppUserOutput(fixtureUserID, fixtureOrgID, fixtureLoginID, true)),
			&user.CreateAppUserOutput{AppUserID: fixtureUserID, OrganizationID: fixtureOrgID, LoginID: fixtureLoginID, Enabled: true}},
		{"ChangePasswordInput", result(user.NewChangePasswordInput(fixtureOperatorID, fixtureUserID, fixturePassword)),
			&user.ChangePasswordInput{OperatorID: fixtureOperatorID, AppUserID: fixtureUserID, NewPassword: fixturePassword}},
		{"ChangePasswordOutput", result(user.NewChangePasswordOutput(fixtureUserID)),
			&user.ChangePasswordOutput{AppUserID: fixtureUserID}},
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
		zeroUserID domain.AppUserID
		zeroOrgID  domain.OrganizationID
	)

	tests := []struct {
		name string
		got  outcome
	}{
		{"CreateAppUserInput.OperatorID", result(user.NewCreateAppUserInput(zeroUserID, fixtureOrgName, fixtureLoginID, fixturePassword))},
		{"CreateAppUserOutput.AppUserID", result(user.NewCreateAppUserOutput(zeroUserID, fixtureOrgID, fixtureLoginID, true))},
		{"CreateAppUserOutput.OrganizationID", result(user.NewCreateAppUserOutput(fixtureUserID, zeroOrgID, fixtureLoginID, true))},
		{"ChangePasswordInput.OperatorID", result(user.NewChangePasswordInput(zeroUserID, fixtureUserID, fixturePassword))},
		{"ChangePasswordInput.AppUserID", result(user.NewChangePasswordInput(fixtureOperatorID, zeroUserID, fixturePassword))},
		{"ChangePasswordOutput.AppUserID", result(user.NewChangePasswordOutput(zeroUserID))},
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
		{"CreateAppUserInput.OrganizationName", result(user.NewCreateAppUserInput(fixtureOperatorID, "", fixtureLoginID, fixturePassword))},
		{"CreateAppUserInput.LoginID", result(user.NewCreateAppUserInput(fixtureOperatorID, fixtureOrgName, "", fixturePassword))},
		{"CreateAppUserInput.Password", result(user.NewCreateAppUserInput(fixtureOperatorID, fixtureOrgName, fixtureLoginID, ""))},
		{"CreateAppUserOutput.LoginID", result(user.NewCreateAppUserOutput(fixtureUserID, fixtureOrgID, "", true))},
		{"ChangePasswordInput.NewPassword", result(user.NewChangePasswordInput(fixtureOperatorID, fixtureUserID, ""))},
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

func Test_constructors_shouldAcceptPassword_whenLengthIsMinCharacters(t *testing.T) {
	t.Parallel()

	password := strings.Repeat("あ", 8)

	tests := []struct {
		name string
		got  outcome
	}{
		{"CreateAppUserInput.Password", result(user.NewCreateAppUserInput(fixtureOperatorID, fixtureOrgName, fixtureLoginID, password))},
		{"ChangePasswordInput.NewPassword", result(user.NewChangePasswordInput(fixtureOperatorID, fixtureUserID, password))},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// given / when: tt.got is built with a password of the minimum length

			// then
			require.NoError(t, tt.got.err)
		})
	}
}

func Test_constructors_shouldReturnValidationErrors_whenPasswordIsShorterThanMinCharacters(t *testing.T) {
	t.Parallel()

	password := strings.Repeat("あ", 7)

	tests := []struct {
		name string
		got  outcome
	}{
		{"CreateAppUserInput.Password", result(user.NewCreateAppUserInput(fixtureOperatorID, fixtureOrgName, fixtureLoginID, password))},
		{"ChangePasswordInput.NewPassword", result(user.NewChangePasswordInput(fixtureOperatorID, fixtureUserID, password))},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// given / when: tt.got is built with a password one character too short

			// then
			var verrs validator.ValidationErrors
			require.ErrorAs(t, tt.got.err, &verrs)
		})
	}
}
