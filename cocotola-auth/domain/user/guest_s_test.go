package user_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/mocoarow/cocotola-1.26/cocotola-auth/domain/user"
)

func Test_NewGuestLoginID_shouldJoinPrefixAndOrganizationName(t *testing.T) {
	t.Parallel()

	// given
	organizationName := "cocotola"

	// when
	loginID := user.NewGuestLoginID(organizationName)

	// then
	assert.Equal(t, "guest@@cocotola", loginID)
}

func Test_IsGuestLoginID_shouldReturnTrue_whenLoginIDIsGuest(t *testing.T) {
	t.Parallel()

	// given
	loginID := user.NewGuestLoginID("cocotola")

	// when
	isGuest := user.IsGuestLoginID(loginID)

	// then
	assert.True(t, isGuest)
}

func Test_IsGuestLoginID_shouldReturnFalse_whenLoginIDIsEmail(t *testing.T) {
	t.Parallel()

	// given
	loginID := "guest@example.com"

	// when
	isGuest := user.IsGuestLoginID(loginID)

	// then
	assert.False(t, isGuest)
}
