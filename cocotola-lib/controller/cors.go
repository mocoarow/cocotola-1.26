package controller

import (
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"

	"github.com/gin-gonic/gin"
)

const (
	wildcardOrigin = "*"
	headerOrigin   = "Origin"
	headerVary     = "Vary"
	schemeHTTP     = "http://"
	schemeHTTPS    = "https://"

	headerAllowOrigin      = "Access-Control-Allow-Origin"
	headerAllowCredentials = "Access-Control-Allow-Credentials"
	headerAllowMethods     = "Access-Control-Allow-Methods"
	headerAllowHeaders     = "Access-Control-Allow-Headers"
	headerRequestMethod    = "Access-Control-Request-Method"
	headerRequestHeaders   = "Access-Control-Request-Headers"
)

// ErrCORSCredentialsWithWildcard is returned when AllowCredentials is true but AllowOrigins is wildcard.
var ErrCORSCredentialsWithWildcard = errors.New("CORS: AllowCredentials=true with wildcard origin is not allowed; set specific AllowOrigins")

// ErrCORSWildcardMixedWithOrigins is returned when AllowOrigins contains the wildcard together with any other entry.
var ErrCORSWildcardMixedWithOrigins = errors.New("CORS: wildcard origin '*' must be the only entry in AllowOrigins")

// ErrCORSNoAllowOrigins is returned when AllowOrigins has no entry.
var ErrCORSNoAllowOrigins = errors.New("CORS: AllowOrigins must have at least one entry")

// ErrCORSInvalidOrigin is returned when an AllowOrigins entry does not start with http:// or https://, or contains '*'.
var ErrCORSInvalidOrigin = errors.New("CORS: AllowOrigins entries must start with http:// or https:// and must not contain '*'")

// CORSConfig holds allowed origins, methods, headers, and credentials as comma-separated strings.
type CORSConfig struct {
	AllowOrigins     string `yaml:"allowOrigins" validate:"required"`
	AllowMethods     string `yaml:"allowMethods" validate:"required"`
	AllowHeaders     string `yaml:"allowHeaders" validate:"required"`
	AllowCredentials bool   `yaml:"allowCredentials"`
}

type corsPolicy struct {
	allowAllOrigins  bool
	allowOrigins     []string
	normalHeaders    http.Header
	preflightHeaders http.Header
}

// NewCORSMiddleware returns a Gin middleware that applies cfg, or one of the ErrCORS* errors for an invalid cfg.
// A disallowed origin is aborted with 403; a preflight (OPTIONS) from an allowed origin is answered with 204.
func NewCORSMiddleware(cfg *CORSConfig) (gin.HandlerFunc, error) {
	policy, err := newCORSPolicy(cfg)
	if err != nil {
		return nil, fmt.Errorf("new CORS policy: %w", err)
	}

	return policy.apply, nil
}

func newCORSPolicy(cfg *CORSConfig) (*corsPolicy, error) {
	allowOrigins := SplitCommaSeparated(cfg.AllowOrigins)
	if err := validateAllowOrigins(allowOrigins, cfg.AllowCredentials); err != nil {
		return nil, err
	}

	allowAll := allowOrigins[0] == wildcardOrigin
	normalHeaders := http.Header{}
	preflightHeaders := http.Header{}

	if cfg.AllowCredentials {
		normalHeaders.Set(headerAllowCredentials, "true")
		preflightHeaders.Set(headerAllowCredentials, "true")
	}

	setJoined(preflightHeaders, headerAllowMethods, SplitCommaSeparated(cfg.AllowMethods), strings.ToUpper)
	setJoined(preflightHeaders, headerAllowHeaders, SplitCommaSeparated(cfg.AllowHeaders), http.CanonicalHeaderKey)

	if allowAll {
		normalHeaders.Set(headerAllowOrigin, wildcardOrigin)
		preflightHeaders.Set(headerAllowOrigin, wildcardOrigin)
	} else {
		normalHeaders.Set(headerVary, headerOrigin)
		preflightHeaders[headerVary] = []string{headerOrigin, headerRequestMethod, headerRequestHeaders}
	}

	return &corsPolicy{
		allowAllOrigins:  allowAll,
		allowOrigins:     lowerAll(allowOrigins),
		normalHeaders:    normalHeaders,
		preflightHeaders: preflightHeaders,
	}, nil
}

func validateAllowOrigins(origins []string, allowCredentials bool) error {
	switch {
	case len(origins) == 0:
		return ErrCORSNoAllowOrigins
	case len(origins) > 1 && slices.Contains(origins, wildcardOrigin):
		return ErrCORSWildcardMixedWithOrigins
	case origins[0] == wildcardOrigin && allowCredentials:
		return ErrCORSCredentialsWithWildcard
	case origins[0] == wildcardOrigin:
		return nil
	}

	for _, origin := range origins {
		if !hasAllowedScheme(origin) || strings.Contains(origin, wildcardOrigin) {
			return fmt.Errorf("origin %q: %w", origin, ErrCORSInvalidOrigin)
		}
	}

	return nil
}

func hasAllowedScheme(origin string) bool {
	return strings.HasPrefix(origin, schemeHTTP) || strings.HasPrefix(origin, schemeHTTPS)
}

// setJoined lower-cases and de-duplicates values before converting them, so "get,GET" yields one "GET".
func setJoined(header http.Header, key string, values []string, convert func(string) string) {
	if len(values) == 0 {
		return
	}

	converted := make([]string, 0, len(values))
	for _, v := range lowerAllUnique(values) {
		converted = append(converted, convert(v))
	}
	header.Set(key, strings.Join(converted, ","))
}

func lowerAll(values []string) []string {
	res := make([]string, 0, len(values))
	for _, v := range values {
		res = append(res, strings.ToLower(v))
	}

	return res
}

func lowerAllUnique(values []string) []string {
	res := make([]string, 0, len(values))
	for _, v := range lowerAll(values) {
		if !slices.Contains(res, v) {
			res = append(res, v)
		}
	}

	return res
}

func (p *corsPolicy) apply(c *gin.Context) {
	origin := c.Request.Header.Get(headerOrigin)
	if origin == "" || isSameOrigin(origin, c.Request.Host) {
		return
	}

	if !p.isOriginAllowed(origin) {
		c.AbortWithStatus(http.StatusForbidden)
		return
	}

	header := c.Writer.Header()
	if c.Request.Method == http.MethodOptions {
		copyHeader(header, p.preflightHeaders)
	} else {
		copyHeader(header, p.normalHeaders)
	}

	if !p.allowAllOrigins {
		header.Set(headerAllowOrigin, origin)
	}

	if c.Request.Method == http.MethodOptions {
		c.AbortWithStatus(http.StatusNoContent)
	}
}

// isSameOrigin treats a request whose Origin is its own host as non-CORS, e.g. a same-site fetch() call.
func isSameOrigin(origin, host string) bool {
	return origin == schemeHTTP+host || origin == schemeHTTPS+host
}

// isOriginAllowed compares the raw Origin with the lower-cased configuration, matching gin-contrib/cors.
func (p *corsPolicy) isOriginAllowed(origin string) bool {
	return p.allowAllOrigins || slices.Contains(p.allowOrigins, origin)
}

func copyHeader(dst, src http.Header) {
	for k, v := range src {
		dst[k] = slices.Clone(v)
	}
}
