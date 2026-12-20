//go:build small

package middleware_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
	"go.opentelemetry.io/otel/trace"

	"github.com/mocoarow/cocotola-1.26/cocotola-question/controller/middleware"
	"github.com/mocoarow/cocotola-1.26/cocotola-question/domain"
)

const (
	apiKeySpanName = "APIKeyMiddleware"
	authSpanName   = "AuthMiddleware"
)

var globalSpanRecorder = sync.OnceValue(func() *tracetest.SpanRecorder {
	recorder := tracetest.NewSpanRecorder()
	otel.SetTracerProvider(sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(recorder)))
	return recorder
})

func endedSpanNames(traceID trace.TraceID) []string {
	var names []string
	for _, span := range globalSpanRecorder().Ended() {
		if span.SpanContext().TraceID() == traceID {
			names = append(names, span.Name())
		}
	}
	return names
}

type tracedRequest struct {
	request        trace.SpanContext
	handler        trace.SpanContext
	reachedHandler bool
	endedInHandler []string
	ended          []string
}

func serveTraced(t *testing.T, mw gin.HandlerFunc, header, value string) tracedRequest {
	t.Helper()

	globalSpanRecorder()
	ctx, span := otel.Tracer("middleware_test").Start(context.Background(), "request")
	defer span.End()

	var got tracedRequest
	got.request = span.SpanContext()
	r := gin.New()
	r.Use(mw)
	r.GET("/", func(c *gin.Context) {
		got.reachedHandler = true
		got.handler = trace.SpanContextFromContext(c.Request.Context())
		got.endedInHandler = endedSpanNames(got.request.TraceID())
	})

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "/", nil)
	require.NoError(t, err)
	req.Header.Set(header, value)
	r.ServeHTTP(httptest.NewRecorder(), req)
	got.ended = endedSpanNames(got.request.TraceID())
	return got
}

func newAPIKeyMiddleware(t *testing.T) gin.HandlerFunc {
	t.Helper()

	return middleware.NewAPIKeyMiddleware(testAPIKey)
}

type tracedCase struct {
	name          string
	newMiddleware func(t *testing.T) gin.HandlerFunc
	header        string
	value         string
	spanName      string
}

func verifiedCases() []tracedCase {
	newAuthMiddleware := func(t *testing.T) gin.HandlerFunc {
		t.Helper()

		me := domain.AuthenticatedUser{UserID: "user-42", OrganizationName: "org-42", Language: "ja"}
		fetcher := NewMockAuthMeFetcher(t)
		fetcher.On("FetchMe", mock.Anything, testAuthorization).Return(me, nil).Once()
		return middleware.NewAuthMiddleware(fetcher)
	}
	return []tracedCase{
		{name: "api key", newMiddleware: newAPIKeyMiddleware, header: "X-Service-Api-Key", value: testAPIKey, spanName: apiKeySpanName},
		{name: "authorization", newMiddleware: newAuthMiddleware, header: "Authorization", value: testAuthorization, spanName: authSpanName},
	}
}

func Test_Middleware_shouldEndSpanBeforeHandler_whenVerified(t *testing.T) {
	t.Parallel()

	for _, tt := range verifiedCases() {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// given
			mw := tt.newMiddleware(t)

			// when
			got := serveTraced(t, mw, tt.header, tt.value)

			// then
			assert.Equal(t, []string{tt.spanName}, got.endedInHandler)
		})
	}
}

func Test_Middleware_shouldPassRequestSpanToHandler_whenVerified(t *testing.T) {
	t.Parallel()

	for _, tt := range verifiedCases() {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// given
			mw := tt.newMiddleware(t)

			// when
			got := serveTraced(t, mw, tt.header, tt.value)

			// then
			assert.Equal(t, got.request.SpanID(), got.handler.SpanID())
		})
	}
}

func rejectedCases() []tracedCase {
	noFetch := func(t *testing.T) gin.HandlerFunc {
		t.Helper()

		return middleware.NewAuthMiddleware(NewMockAuthMeFetcher(t))
	}
	rejectFetch := func(t *testing.T) gin.HandlerFunc {
		t.Helper()

		fetcher := NewMockAuthMeFetcher(t)
		fetcher.On("FetchMe", mock.Anything, testAuthorization).Return(domain.AuthenticatedUser{}, domain.ErrUnauthenticated).Once()
		return middleware.NewAuthMiddleware(fetcher)
	}
	return []tracedCase{
		{name: "missing api key", newMiddleware: newAPIKeyMiddleware, header: "X-Service-Api-Key", value: "", spanName: apiKeySpanName},
		{name: "wrong api key", newMiddleware: newAPIKeyMiddleware, header: "X-Service-Api-Key", value: testWrongKey, spanName: apiKeySpanName},
		{name: "missing authorization", newMiddleware: noFetch, header: "Authorization", value: "", spanName: authSpanName},
		{name: "rejected authorization", newMiddleware: rejectFetch, header: "Authorization", value: testAuthorization, spanName: authSpanName},
	}
}

func Test_Middleware_shouldEndSpan_whenVerificationFails(t *testing.T) {
	t.Parallel()

	for _, tt := range rejectedCases() {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// given
			mw := tt.newMiddleware(t)

			// when
			got := serveTraced(t, mw, tt.header, tt.value)

			// then
			assert.Equal(t, []string{tt.spanName}, got.ended)
		})
	}
}

func Test_Middleware_shouldNotReachHandler_whenVerificationFails(t *testing.T) {
	t.Parallel()

	for _, tt := range rejectedCases() {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// given
			mw := tt.newMiddleware(t)

			// when
			got := serveTraced(t, mw, tt.header, tt.value)

			// then
			assert.False(t, got.reachedHandler)
		})
	}
}

func Test_NewAuthMiddleware_shouldFetchMeInsideItsSpan_whenAuthorizationIsGiven(t *testing.T) {
	t.Parallel()

	// given
	var fetching trace.Span
	fetcher := NewMockAuthMeFetcher(t)
	fetcher.On("FetchMe", mock.Anything, testAuthorization).
		Run(func(args mock.Arguments) {
			ctx, ok := args.Get(0).(context.Context)
			require.True(t, ok)
			fetching = trace.SpanFromContext(ctx)
		}).
		Return(domain.AuthenticatedUser{}, domain.ErrUnauthenticated).Once()

	// when
	serveTraced(t, middleware.NewAuthMiddleware(fetcher), "Authorization", testAuthorization)

	// then
	span, ok := fetching.(sdktrace.ReadOnlySpan)
	require.True(t, ok)
	assert.Equal(t, authSpanName, span.Name())
}
