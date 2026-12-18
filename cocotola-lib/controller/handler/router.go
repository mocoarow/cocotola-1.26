package handler

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"go.opentelemetry.io/contrib/instrumentation/github.com/gin-gonic/gin/otelgin"

	"github.com/mocoarow/cocotola-1.26/cocotola-lib/controller"
	"github.com/mocoarow/cocotola-1.26/cocotola-lib/controller/middleware"
)

// InitRootRouterGroup creates a Gin engine with recovery, CORS, metrics, tracing, and optional access logging.
func InitRootRouterGroup(_ context.Context, config controller.ServerConfig, appName string) (*gin.Engine, error) {
	if !config.Debug.Gin {
		gin.SetMode(gin.ReleaseMode)
	}

	corsMiddleware, err := controller.NewCORSMiddleware(&config.CORS)
	if err != nil {
		return nil, fmt.Errorf("new CORS middleware: %w", err)
	}

	router := gin.New()
	router.Use(corsMiddleware)
	router.Use(middleware.PrometheusMiddleware())
	router.Use(otelgin.Middleware(appName, otelgin.WithFilter(func(req *http.Request) bool {
		return req.URL.Path != middleware.RootPath
	})))

	if config.Log.AccessLog {
		router.Use(middleware.NewAccessLogMiddleware(slog.Default()))
	}

	router.Use(middleware.NewRecoveryMiddleware(slog.Default()))

	if config.Debug.Wait {
		router.Use(middleware.NewWaitMiddleware(time.Second))
	}

	return router, nil
}
