package user_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/mocoarow/cocotola-1.26/cocotola-auth/domain/user"
)

func Test_ProvisionProvider_shouldReturnProvider_whenSaverSucceeds(t *testing.T) {
	t.Parallel()

	// given
	saver := NewMockAppUserProviderSaver(t)
	saver.EXPECT().Save(mock.Anything, mock.Anything).Return(nil)

	// when
	p, err := user.ProvisionProvider(context.Background(), saver, fixtureAppUserID, fixtureOrgID, "google", "google-sub-123")

	// then
	require.NoError(t, err)
	assert.False(t, p.ID().IsZero())
	assert.Equal(t, fixtureAppUserID, p.AppUserID())
	assert.Equal(t, fixtureOrgID, p.OrganizationID())
	assert.Equal(t, "google", p.Provider())
	assert.Equal(t, "google-sub-123", p.ProviderID())
}

func Test_ProvisionProvider_shouldReturnError_whenSaverFails(t *testing.T) {
	t.Parallel()

	// given
	saverErr := errors.New("db error")
	saver := NewMockAppUserProviderSaver(t)
	saver.EXPECT().Save(mock.Anything, mock.Anything).Return(saverErr)

	// when
	_, err := user.ProvisionProvider(context.Background(), saver, fixtureAppUserID, fixtureOrgID, "google", "google-sub-123")

	// then
	require.ErrorIs(t, err, saverErr)
}
