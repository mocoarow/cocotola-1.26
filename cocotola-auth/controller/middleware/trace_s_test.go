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
	"go.opentelemetry.io/otel/baggage"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
	"go.opentelemetry.io/otel/trace"

	"github.com/mocoarow/cocotola-1.26/cocotola-auth/controller/middleware"
	"github.com/mocoarow/cocotola-1.26/cocotola-auth/domain"
	authservice "github.com/mocoarow/cocotola-1.26/cocotola-auth/service/auth"
)

const (
	tracedAPIKey      = "test-secret-key-that-is-long-enough"
	apiKeySpanName    = "APIKeyMiddleware"
	authSpanName      = "AuthMiddleware"
	tracedBearerToken = "Bearer access-token"
)

var tracedSessionCookie = testCookieConfig.Name + "=session-token"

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
	handlerBaggage baggage.Baggage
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
		got.handlerBaggage = baggage.FromContext(c.Request.Context())
		got.endedInHandler = endedSpanNames(got.request.TraceID())
	})

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "/", nil)
	require.NoError(t, err)
	req.Header.Set(header, value)
	r.ServeHTTP(httptest.NewRecorder(), req)
	got.ended = endedSpanNames(got.request.TraceID())
	return got
}

func newBearerMiddleware(t *testing.T) gin.HandlerFunc {
	t.Helper()

	output, err := authservice.NewValidateAccessTokenOutput(fixtureAppUserID, "user42", "org1")
	require.NoError(t, err)
	authUsecase := NewMockAuthUsecase(t)
	authUsecase.On("ValidateAccessToken", mock.Anything, mock.Anything).Return(output, nil).Once()
	return middleware.NewAuthMiddleware(authUsecase, testCookieConfig, 30)
}

func newSessionMiddleware(t *testing.T) gin.HandlerFunc {
	t.Helper()

	output, err := authservice.NewValidateSessionTokenOutput(fixtureAppUserID, "user42", "org1")
	require.NoError(t, err)
	authUsecase := NewMockAuthUsecase(t)
	authUsecase.On("ValidateSessionToken", mock.Anything, mock.Anything).Return(output, nil).Once()
	authUsecase.On("ExtendSessionToken", mock.Anything, mock.Anything).Return(nil).Once()
	return middleware.NewAuthMiddleware(authUsecase, testCookieConfig, 30)
}

func newAPIKeyMiddleware(t *testing.T) gin.HandlerFunc {
	t.Helper()

	return middleware.NewAPIKeyMiddleware(tracedAPIKey)
}

type tracedCase struct {
	name          string
	newMiddleware func(t *testing.T) gin.HandlerFunc
	header        string
	value         string
	spanName      string
}

func authVerifiedCases() []tracedCase {
	return []tracedCase{
		{name: "bearer token", newMiddleware: newBearerMiddleware, header: "Authorization", value: tracedBearerToken, spanName: authSpanName},
		{name: "session cookie", newMiddleware: newSessionMiddleware, header: "Cookie", value: tracedSessionCookie, spanName: authSpanName},
	}
}

func verifiedCases() []tracedCase {
	return append(authVerifiedCases(),
		tracedCase{name: "api key", newMiddleware: newAPIKeyMiddleware, header: "X-Service-Api-Key", value: tracedAPIKey, spanName: apiKeySpanName},
	)
}

func rejectedCases() []tracedCase {
	noValidation := func(t *testing.T) gin.HandlerFunc {
		t.Helper()

		return middleware.NewAuthMiddleware(NewMockAuthUsecase(t), testCookieConfig, 30)
	}
	rejectBearer := func(t *testing.T) gin.HandlerFunc {
		t.Helper()

		authUsecase := NewMockAuthUsecase(t)
		authUsecase.On("ValidateAccessToken", mock.Anything, mock.Anything).Return(nil, domain.ErrUnauthenticated).Once()
		return middleware.NewAuthMiddleware(authUsecase, testCookieConfig, 30)
	}
	rejectSession := func(t *testing.T) gin.HandlerFunc {
		t.Helper()

		authUsecase := NewMockAuthUsecase(t)
		authUsecase.On("ValidateSessionToken", mock.Anything, mock.Anything).Return(nil, domain.ErrTokenNotFound).Once()
		return middleware.NewAuthMiddleware(authUsecase, testCookieConfig, 30)
	}
	return []tracedCase{
		{name: "missing api key", newMiddleware: newAPIKeyMiddleware, header: "X-Service-Api-Key", value: "", spanName: apiKeySpanName},
		{name: "wrong api key", newMiddleware: newAPIKeyMiddleware, header: "X-Service-Api-Key", value: "wrong", spanName: apiKeySpanName},
		{name: "no token", newMiddleware: noValidation, header: "Authorization", value: "", spanName: authSpanName},
		{name: "rejected bearer token", newMiddleware: rejectBearer, header: "Authorization", value: tracedBearerToken, spanName: authSpanName},
		{name: "rejected session cookie", newMiddleware: rejectSession, header: "Cookie", value: tracedSessionCookie, spanName: authSpanName},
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

func Test_AuthMiddleware_shouldPassUserIDBaggageToHandler_whenVerified(t *testing.T) {
	t.Parallel()

	for _, tt := range authVerifiedCases() {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// given
			mw := tt.newMiddleware(t)

			// when
			got := serveTraced(t, mw, tt.header, tt.value)

			// then
			assert.Equal(t, fixtureAppUserID.String(), got.handlerBaggage.Member("user_id").Value())
		})
	}
}

func Test_AuthMiddleware_shouldValidateTokenInsideItsSpan_whenBearerTokenIsGiven(t *testing.T) {
	t.Parallel()

	// given
	var validating trace.Span
	authUsecase := NewMockAuthUsecase(t)
	authUsecase.On("ValidateAccessToken", mock.Anything, mock.Anything).
		Run(func(args mock.Arguments) {
			ctx, ok := args.Get(0).(context.Context)
			require.True(t, ok)
			validating = trace.SpanFromContext(ctx)
		}).
		Return(nil, domain.ErrUnauthenticated).Once()
	mw := middleware.NewAuthMiddleware(authUsecase, testCookieConfig, 30)

	// when
	serveTraced(t, mw, "Authorization", tracedBearerToken)

	// then
	span, ok := validating.(sdktrace.ReadOnlySpan)
	require.True(t, ok)
	assert.Equal(t, authSpanName, span.Name())
}
