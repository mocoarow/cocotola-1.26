package middleware

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	liblogging "github.com/mocoarow/cocotola-1.26/cocotola-lib/logging"
	libtelemetry "github.com/mocoarow/cocotola-1.26/cocotola-lib/telemetry"

	"github.com/mocoarow/cocotola-1.26/cocotola-auth/controller"
	"github.com/mocoarow/cocotola-1.26/cocotola-auth/domain"
	authservice "github.com/mocoarow/cocotola-1.26/cocotola-auth/service/auth"
)

// AuthUsecase defines the use case for validating tokens.
type AuthUsecase interface {
	ValidateSessionToken(ctx context.Context, input *authservice.ValidateSessionTokenInput) (*authservice.ValidateSessionTokenOutput, error)
	ExtendSessionToken(ctx context.Context, input *authservice.ExtendSessionTokenInput) error
	ValidateAccessToken(ctx context.Context, input *authservice.ValidateAccessTokenInput) (*authservice.ValidateAccessTokenOutput, error)
}

// NewAuthMiddleware returns a Gin middleware that validates Bearer tokens (JWT)
// or session cookies (opaque token) and sets the user identity in the Gin context.
func NewAuthMiddleware(authUsecase AuthUsecase, cookieConfig controller.CookieConfig, sessionTokenTTLMin int) gin.HandlerFunc {
	logger := slog.Default().With(slog.String(liblogging.LoggerNameKey, domain.AppName+"-AuthMiddleware"))

	return func(c *gin.Context) {
		if !authenticate(c, logger, authUsecase, cookieConfig, sessionTokenTTLMin) {
			c.Abort()
			return
		}
		c.Next()
	}
}

func authenticate(c *gin.Context, logger *slog.Logger, authUsecase AuthUsecase, cookieConfig controller.CookieConfig, sessionTokenTTLMin int) bool {
	ctx, span := tracer.Start(c.Request.Context(), "AuthMiddleware")
	defer span.End()

	// Try Bearer token first (JWT)
	if token := extractBearerToken(c); token != "" {
		output, err := authUsecase.ValidateAccessToken(ctx, &authservice.ValidateAccessTokenInput{JWTString: token})
		if err != nil {
			c.Status(tokenErrorStatus(ctx, logger, "validate access token", err))
			return false
		}
		setUserContext(c, output.UserID, output.LoginID, output.OrganizationName, logger)
		return true
	}

	// Fall back to session cookie (opaque token)
	cookie, err := c.Cookie(cookieConfig.Name)
	if err != nil || cookie == "" {
		logger.InfoContext(ctx, "no token found in Authorization header or cookie")
		c.Status(http.StatusUnauthorized)
		return false
	}

	output, err := authUsecase.ValidateSessionToken(ctx, &authservice.ValidateSessionTokenInput{RawToken: cookie})
	if err != nil {
		c.Status(tokenErrorStatus(ctx, logger, "validate session token", err))
		return false
	}
	setUserContext(c, output.UserID, output.LoginID, output.OrganizationName, logger)

	// Sliding window: extend the session
	if err := authUsecase.ExtendSessionToken(ctx, &authservice.ExtendSessionTokenInput{RawToken: cookie}); err != nil {
		logger.WarnContext(ctx, "extend session token", slog.Any("error", err))
	} else {
		cookieConfig.SetTokenCookie(c.Writer, cookie, sessionTokenTTLMin)
	}
	return true
}

func tokenErrorStatus(ctx context.Context, logger *slog.Logger, msg string, err error) int {
	if isTokenRejected(err) {
		logger.WarnContext(ctx, msg, slog.Any("error", err))
		return http.StatusUnauthorized
	}
	logger.ErrorContext(ctx, msg, slog.Any("error", err))
	return http.StatusInternalServerError
}

func isTokenRejected(err error) bool {
	return errors.Is(err, domain.ErrUnauthenticated) ||
		errors.Is(err, domain.ErrTokenNotFound) ||
		errors.Is(err, domain.ErrTokenRevoked) ||
		errors.Is(err, domain.ErrSessionExpired)
}

func extractBearerToken(c *gin.Context) string {
	authorization := c.GetHeader("Authorization")
	if strings.HasPrefix(authorization, "Bearer ") {
		return authorization[len("Bearer "):]
	}
	return ""
}

func setUserContext(c *gin.Context, userID domain.AppUserID, loginID string, organizationName string, logger *slog.Logger) {
	c.Set(controller.ContextFieldUserID{}, userID.String())
	c.Set(controller.ContextFieldLoginID{}, loginID)
	c.Set(controller.ContextFieldOrganizationName{}, organizationName)
	ctx := libtelemetry.AddBaggageMembers(c.Request.Context(), map[string]string{
		"user_id": userID.String(),
	}, logger)
	c.Request = c.Request.WithContext(ctx)
}
