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
