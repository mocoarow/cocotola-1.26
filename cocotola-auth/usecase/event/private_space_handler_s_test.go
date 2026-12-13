package event_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/mocoarow/cocotola-1.26/cocotola-auth/domain"
	eventusecase "github.com/mocoarow/cocotola-1.26/cocotola-auth/usecase/event"
)

func Test_PrivateSpaceHandler_Handle_shouldEnsurePrivateSpaceOfEventUser_whenEventValid(t *testing.T) {
	t.Parallel()

	// given
	loginID := "user@example.com"
	ensurerMock := newMockprivateSpaceEnsurer(t)
	ensurerMock.On("EnsurePrivateSpace", mock.Anything, fixtureOrgID, fixtureAppUserID, loginID).Return(nil).Once()

	handler := eventusecase.NewPrivateSpaceHandler(ensurerMock)
	event := domain.NewAppUserCreated(fixtureAppUserID, fixtureOrgID, loginID, time.Now())

	// when
	err := handler.Handle(context.Background(), event)

	// then
	require.NoError(t, err)
}

func Test_PrivateSpaceHandler_Handle_shouldReturnError_whenEnsureFails(t *testing.T) {
	t.Parallel()

	// given
	ensureErr := errors.New("db error")
	ensurerMock := newMockprivateSpaceEnsurer(t)
	ensurerMock.On("EnsurePrivateSpace", mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return(ensureErr)

	handler := eventusecase.NewPrivateSpaceHandler(ensurerMock)
	event := domain.NewAppUserCreated(fixtureAppUserID, fixtureOrgID, "user@example.com", time.Now())

	// when
	err := handler.Handle(context.Background(), event)

	// then
	require.ErrorIs(t, err, ensureErr)
}

func Test_PrivateSpaceHandler_Handle_shouldReturnError_whenEventTypeIsWrong(t *testing.T) {
	t.Parallel()

	// given
	ensurerMock := newMockprivateSpaceEnsurer(t)

	handler := eventusecase.NewPrivateSpaceHandler(ensurerMock)

	// when
	err := handler.Handle(context.Background(), badEvent{})

	// then
	require.ErrorIs(t, err, domain.ErrInvalidArgument)
}

// badEvent is a dummy Event implementation for testing type assertion failure.
type badEvent struct{}

func (badEvent) EventType() string     { return "bad" }
func (badEvent) OccurredAt() time.Time { return time.Now() }
