package gateway

import (
	"context"
	"fmt"
	"log/slog"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"

	libprocess "github.com/mocoarow/cocotola-1.26/cocotola-lib/process"

	"github.com/mocoarow/cocotola-1.26/cocotola-auth/domain"
)

const (
	eventTypeKey        = "event_type"
	eventAggregateIDKey = "aggregate_id"
)

// EventHandler processes a domain event.
type EventHandler func(ctx context.Context, event domain.Event) error

type publishedEvent struct {
	event     domain.Event
	publisher trace.SpanContext
}

// EventBus dispatches domain events to registered handlers via a buffered channel.
type EventBus struct {
	eventChan chan publishedEvent
	handlers  map[string][]EventHandler
	logger    *slog.Logger
	tracer    trace.Tracer
	started   bool
}

// NewEventBus returns a new EventBus with the given buffer size. bufferSize must be positive.
func NewEventBus(bufferSize int, logger *slog.Logger) *EventBus {
	if bufferSize <= 0 {
		panic(fmt.Sprintf("event_bus: bufferSize must be positive, got %d", bufferSize))
	}

	return &EventBus{
		eventChan: make(chan publishedEvent, bufferSize),
		handlers:  make(map[string][]EventHandler),
		logger:    logger,
		tracer:    otel.Tracer("github.com/mocoarow/cocotola-1.26/cocotola-auth/gateway"),
		started:   false,
	}
}

// Publish sends an event to the bus. If the buffer is full, the event is dropped with an error log.
func (b *EventBus) Publish(ctx context.Context, event domain.Event) {
	select {
	case b.eventChan <- publishedEvent{event: event, publisher: trace.SpanContextFromContext(ctx)}:
	default:
		b.logger.ErrorContext(ctx, "event bus buffer full, dropping event",
			slog.String(eventTypeKey, event.EventType()),
			slog.String(eventAggregateIDKey, event.AggregateID()))
	}
}

// Subscribe registers a handler for the given event type.
// Subscribe must be called before Start. Calling Subscribe after Start will panic.
func (b *EventBus) Subscribe(eventType string, handler EventHandler) {
	if b.started {
		panic("event_bus: Subscribe called after Start")
	}

	b.handlers[eventType] = append(b.handlers[eventType], handler)
}

// Start returns a RunProcess that dispatches events until ctx is canceled, then drains remaining events.
// Its signature satisfies libprocess.RunProcessFunc so it can be passed directly to libprocess.Run.
func (b *EventBus) Start(ctx context.Context) libprocess.RunProcess {
	b.started = true

	return func() error {
		b.logger.InfoContext(ctx, "event bus started")

		for {
			select {
			case published := <-b.eventChan:
				b.dispatch(ctx, published)
			case <-ctx.Done():
				b.drain()
				b.logger.InfoContext(ctx, "event bus stopped")

				return ctx.Err()
			}
		}
	}
}

func (b *EventBus) dispatch(ctx context.Context, published publishedEvent) {
	event := published.event
	handlers := b.handlers[event.EventType()]
	if len(handlers) == 0 {
		return
	}

	ctx, span := b.tracer.Start(ctx, "EventBus "+event.EventType(),
		trace.WithNewRoot(),
		trace.WithSpanKind(trace.SpanKindConsumer),
		trace.WithLinks(trace.Link{SpanContext: published.publisher, Attributes: nil}),
		trace.WithAttributes(
			attribute.String(eventTypeKey, event.EventType()),
			attribute.String(eventAggregateIDKey, event.AggregateID()),
		))
	defer span.End()

	for _, h := range handlers {
		if err := h(ctx, event); err != nil {
			span.RecordError(err)
			span.SetStatus(codes.Error, "event handler failed")
			b.logger.ErrorContext(ctx, "event handler failed",
				slog.String(eventTypeKey, event.EventType()),
				slog.String(eventAggregateIDKey, event.AggregateID()),
				slog.Any("error", err))
		}
	}
}

func (b *EventBus) drain() {
	drainCtx := context.Background()

	for {
		select {
		case published := <-b.eventChan:
			b.dispatch(drainCtx, published)
		default:
			return
		}
	}
}
