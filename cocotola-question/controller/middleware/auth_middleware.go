package middleware

import (
	"context"
	"errors"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/mocoarow/cocotola-1.26/cocotola-question/controller"
	"github.com/mocoarow/cocotola-1.26/cocotola-question/domain"

	liblogging "github.com/mocoarow/cocotola-1.26/cocotola-lib/logging"
)

// AuthMeFetcher resolves the caller identified by an Authorization header value.
type AuthMeFetcher interface {
	FetchMe(ctx context.Context, authorization string) (domain.AuthenticatedUser, error)
}

// NewAuthMiddleware authenticates end-user requests by resolving the Authorization header through fetcher.
func NewAuthMiddleware(fetcher AuthMeFetcher) gin.HandlerFunc {
	logger := slog.Default().With(slog.String(liblogging.LoggerNameKey, domain.AppName+"-AuthMiddleware"))

	return func(c *gin.Context) {
		if !authenticate(c, logger, fetcher) {
			c.Abort()
			return
		}
		c.Next()
	}
}

func authenticate(c *gin.Context, logger *slog.Logger, fetcher AuthMeFetcher) bool {
	ctx, span := tracer.Start(c.Request.Context(), "AuthMiddleware")
	defer span.End()

	authorization := c.GetHeader("Authorization")
	if authorization == "" {
		logger.InfoContext(ctx, "no Authorization header")
		c.Status(http.StatusUnauthorized)
		return false
	}

	me, err := fetcher.FetchMe(ctx, authorization)
	if err != nil {
		c.Status(authErrorStatus(ctx, logger, err))
		return false
	}

	c.Set(controller.ContextFieldUserID{}, me.UserID)
	c.Set(controller.ContextFieldOrganizationName{}, me.OrganizationName)
	c.Set(controller.ContextFieldUserLanguage{}, me.Language)
	return true
}

func authErrorStatus(ctx context.Context, logger *slog.Logger, err error) int {
	switch {
	case errors.Is(err, domain.ErrUnauthenticated):
		logger.InfoContext(ctx, "auth service rejected credentials")
		return http.StatusUnauthorized
	case errors.Is(err, domain.ErrAuthServiceUnavailable):
		logger.ErrorContext(ctx, "auth service unavailable", slog.Any("error", err))
		return http.StatusBadGateway
	default:
		logger.ErrorContext(ctx, "fetch auth me", slog.Any("error", err))
		return http.StatusInternalServerError
	}
}
