package gateway_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"sync"
	"testing"
	"time"

	"github.com/mocoarow/slogotel"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
	"go.opentelemetry.io/otel/trace"

	"github.com/mocoarow/cocotola-1.26/cocotola-auth/domain"
	"github.com/mocoarow/cocotola-1.26/cocotola-auth/gateway"
)

func Test_EventBus_shouldDispatchEvents_whenHandlersRegistered(t *testing.T) {
	t.Parallel()

	// given
	logger := slog.Default()
	bus := gateway.NewEventBus(10, logger)

	var mu sync.Mutex
	var received []domain.Event

	bus.Subscribe(domain.EventTypeAppUserCreated, func(_ context.Context, event domain.Event) error {
		mu.Lock()
		defer mu.Unlock()
		received = append(received, event)
		return nil
	})

	ctx, cancel := context.WithCancel(context.Background())
	runProcess := bus.Start(ctx)

	var wg sync.WaitGroup

	wg.Go(func() {
		_ = runProcess()
	})

	// when
	now := time.Now()
	event := domain.NewAppUserCreated(fixtureAppUserID, fixtureOrgID, "user@example.com", now)
	bus.Publish(ctx, event)

	// then
	require.Eventually(t, func() bool {
		mu.Lock()
		defer mu.Unlock()
		return len(received) == 1
	}, time.Second, 10*time.Millisecond)

	mu.Lock()
	got, ok := received[0].(domain.AppUserCreated)
	mu.Unlock()
	require.True(t, ok)
	assert.True(t, fixtureAppUserID.Equal(got.AppUserID()))
	assert.True(t, fixtureOrgID.Equal(got.OrganizationID()))

	cancel()
	wg.Wait()
}

func Test_EventBus_shouldCallNextHandler_whenHandlerFails(t *testing.T) {
	t.Parallel()

	// given
	logger := slog.Default()
	bus := gateway.NewEventBus(10, logger)

	handlerErr := errors.New("handler failure")
	bus.Subscribe(domain.EventTypeAppUserCreated, func(_ context.Context, _ domain.Event) error {
		return handlerErr
	})

	var secondHandlerCalled sync.WaitGroup
	secondHandlerCalled.Add(1)
	bus.Subscribe(domain.EventTypeAppUserCreated, func(_ context.Context, _ domain.Event) error {
		secondHandlerCalled.Done()
		return nil
	})

	ctx, cancel := context.WithCancel(context.Background())
	runProcess := bus.Start(ctx)

	var wg sync.WaitGroup

	wg.Go(func() {
		_ = runProcess()
	})

	// when
	bus.Publish(ctx, domain.NewAppUserCreated(fixtureAppUserID, fixtureOrgID, "test", time.Now()))

	// then - second handler still called despite first handler error
	secondHandlerCalled.Wait()

	cancel()
	wg.Wait()
}

func Test_EventBus_shouldDrainEvents_whenContextCanceled(t *testing.T) {
	t.Parallel()

	// given
	logger := slog.Default()
	bus := gateway.NewEventBus(10, logger)

	var mu sync.Mutex
	var count int

	bus.Subscribe(domain.EventTypeAppUserCreated, func(_ context.Context, _ domain.Event) error {
		mu.Lock()
		defer mu.Unlock()

		count++

		return nil
	})

	ctx, cancel := context.WithCancel(context.Background())
	bus.Publish(ctx, domain.NewAppUserCreated(fixtureAppUserID, fixtureOrgID, "a", time.Now()))
	bus.Publish(ctx, domain.NewAppUserCreated(fixtureAppUserID, fixtureOrgID, "b", time.Now()))
	cancel()

	// when
	runProcess := bus.Start(ctx)
	_ = runProcess()

	// then
	mu.Lock()
	assert.Equal(t, 2, count)
	mu.Unlock()
}

// eventBurst is large because Start picks between dispatching and draining at random once ctx is canceled.
const eventBurst = 20

var globalSpanRecorder = sync.OnceValue(func() *tracetest.SpanRecorder {
	recorder := tracetest.NewSpanRecorder()
	otel.SetTracerProvider(sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(recorder)))
	return recorder
})

func newPublisherSpan(t *testing.T) trace.SpanContext {
	t.Helper()

	globalSpanRecorder()
	_, span := otel.Tracer("event_bus_test").Start(context.Background(), "publisher")
	defer span.End()
	return span.SpanContext()
}

func contextOf(publisher trace.SpanContext) context.Context {
	return trace.ContextWithSpanContext(context.Background(), publisher)
}

func spansLinkedTo(t *testing.T, publisher trace.SpanContext) []sdktrace.ReadOnlySpan {
	t.Helper()

	var linked []sdktrace.ReadOnlySpan
	for _, span := range globalSpanRecorder().Ended() {
		for _, link := range span.Links() {
			if link.SpanContext.Equal(publisher) {
				linked = append(linked, span)
			}
		}
	}
	return linked
}

func newUserCreated() domain.AppUserCreated {
	return domain.NewAppUserCreated(fixtureAppUserID, fixtureOrgID, "user@example.com", time.Now())
}

func publishBurst(t *testing.T, bus *gateway.EventBus, publisher trace.SpanContext) {
	t.Helper()

	for range eventBurst {
		bus.Publish(contextOf(publisher), newUserCreated())
	}
}

// runOneEvent dispatches one event while the bus is running and returns the span its handler ran in.
func runOneEvent(t *testing.T, logger *slog.Logger, publisher trace.SpanContext, handlerErr error) trace.SpanContext {
	t.Helper()

	ctx, cancel := context.WithCancel(contextOf(publisher))
	defer cancel()

	var handlerSpan trace.SpanContext
	bus := gateway.NewEventBus(1, logger)
	bus.Subscribe(domain.EventTypeAppUserCreated, func(ctx context.Context, _ domain.Event) error {
		handlerSpan = trace.SpanContextFromContext(ctx)
		cancel()
		return handlerErr
	})
	bus.Publish(contextOf(publisher), newUserCreated())
	require.ErrorIs(t, bus.Start(ctx)(), context.Canceled)

	return handlerSpan
}

func Test_EventBus_shouldLinkSpanToPublisher_whenRunning(t *testing.T) {
	t.Parallel()

	// given
	publisher := newPublisherSpan(t)

	// when
	runOneEvent(t, slog.New(slog.DiscardHandler), publisher, nil)

	// then
	assert.Len(t, spansLinkedTo(t, publisher), 1)
}

func Test_EventBus_shouldLinkEverySpanToPublisher_whenDraining(t *testing.T) {
	t.Parallel()

	// given
	publisher := newPublisherSpan(t)
	bus := gateway.NewEventBus(eventBurst, slog.New(slog.DiscardHandler))
	bus.Subscribe(domain.EventTypeAppUserCreated, func(_ context.Context, _ domain.Event) error { return nil })
	publishBurst(t, bus, publisher)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	// when
	err := bus.Start(ctx)()

	// then
	require.ErrorIs(t, err, context.Canceled)
	assert.Len(t, spansLinkedTo(t, publisher), eventBurst)
}

func Test_EventBus_shouldPassEventSpanToHandler_whenRunning(t *testing.T) {
	t.Parallel()

	// given
	publisher := newPublisherSpan(t)

	// when
	handlerSpan := runOneEvent(t, slog.New(slog.DiscardHandler), publisher, nil)

	// then
	spans := spansLinkedTo(t, publisher)
	require.Len(t, spans, 1)
	assert.Equal(t, spans[0].SpanContext().SpanID(), handlerSpan.SpanID())
}

func Test_EventBus_shouldStartNewTrace_whenRunning(t *testing.T) {
	t.Parallel()

	// given
	publisher := newPublisherSpan(t)

	// when
	handlerSpan := runOneEvent(t, slog.New(slog.DiscardHandler), publisher, nil)

	// then
	assert.NotEqual(t, publisher.TraceID(), handlerSpan.TraceID())
}

func Test_EventBus_shouldDescribeEventOnSpan_whenRunning(t *testing.T) {
	t.Parallel()

	// given
	publisher := newPublisherSpan(t)

	// when
	runOneEvent(t, slog.New(slog.DiscardHandler), publisher, nil)

	// then
	spans := spansLinkedTo(t, publisher)
	require.Len(t, spans, 1)
	assert.ElementsMatch(t, []attribute.KeyValue{
		attribute.String("event_type", domain.EventTypeAppUserCreated),
		attribute.String("aggregate_id", fixtureAppUserID.String()),
	}, spans[0].Attributes())
}

func Test_EventBus_shouldSetSpanStatusError_whenHandlerFails(t *testing.T) {
	t.Parallel()

	// given
	publisher := newPublisherSpan(t)

	// when
	runOneEvent(t, slog.New(slog.DiscardHandler), publisher, errors.New("handler failure"))

	// then
	spans := spansLinkedTo(t, publisher)
	require.Len(t, spans, 1)
	assert.Equal(t, codes.Error, spans[0].Status().Code)
}

func Test_EventBus_shouldRecordErrorOnSpan_whenHandlerFails(t *testing.T) {
	t.Parallel()

	// given
	publisher := newPublisherSpan(t)

	// when
	runOneEvent(t, slog.New(slog.DiscardHandler), publisher, errors.New("handler failure"))

	// then
	spans := spansLinkedTo(t, publisher)
	require.Len(t, spans, 1)
	require.Len(t, spans[0].Events(), 1)
	assert.Contains(t, spans[0].Events()[0].Attributes, attribute.String("exception.message", "handler failure"))
}

func Test_EventBus_shouldLogErrorWithEventTrace_whenHandlerFails(t *testing.T) {
	t.Parallel()

	// given
	publisher := newPublisherSpan(t)
	var buf bytes.Buffer
	logger := slog.New(slogotel.New(slog.NewJSONHandler(&buf, &slog.HandlerOptions{Level: slog.LevelError})))

	// when
	handlerSpan := runOneEvent(t, logger, publisher, errors.New("handler failure"))

	// then
	var record map[string]any
	require.NoError(t, json.Unmarshal(buf.Bytes(), &record))
	assert.Equal(t, handlerSpan.TraceID().String(), record["trace_id"])
}

func Test_EventBus_shouldLogAggregateID_whenHandlerFails(t *testing.T) {
	t.Parallel()

	// given
	publisher := newPublisherSpan(t)
	var buf bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&buf, &slog.HandlerOptions{Level: slog.LevelError}))

	// when
	runOneEvent(t, logger, publisher, errors.New("handler failure"))

	// then
	var record map[string]any
	require.NoError(t, json.Unmarshal(buf.Bytes(), &record))
	assert.Equal(t, fixtureAppUserID.String(), record["aggregate_id"])
}

func Test_EventBus_shouldNotStartSpan_whenNoHandlerIsRegistered(t *testing.T) {
	t.Parallel()

	// given
	publisher := newPublisherSpan(t)
	bus := gateway.NewEventBus(1, slog.New(slog.DiscardHandler))
	bus.Publish(contextOf(publisher), newUserCreated())
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	// when
	err := bus.Start(ctx)()

	// then
	require.ErrorIs(t, err, context.Canceled)
	assert.Empty(t, spansLinkedTo(t, publisher))
}

func Test_EventBus_Publish_shouldLogDroppedEventWithPublisherTrace_whenBufferIsFull(t *testing.T) {
	t.Parallel()

	// given
	publisher := newPublisherSpan(t)
	var buf bytes.Buffer
	bus := gateway.NewEventBus(1, slog.New(slogotel.New(slog.NewJSONHandler(&buf, nil))))
	bus.Publish(contextOf(publisher), newUserCreated())

	// when
	bus.Publish(contextOf(publisher), newUserCreated())

	// then
	var record map[string]any
	require.NoError(t, json.Unmarshal(buf.Bytes(), &record))
	delete(record, slog.TimeKey)
	assert.Equal(t, map[string]any{
		"level":        "ERROR",
		"msg":          "event bus buffer full, dropping event",
		"event_type":   domain.EventTypeAppUserCreated,
		"aggregate_id": fixtureAppUserID.String(),
		"trace_id":     publisher.TraceID().String(),
		"span_id":      publisher.SpanID().String(),
	}, record)
}
