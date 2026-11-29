// Package main is the entry point for the cocotola-auth microservice.
package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"time"

	libcontroller "github.com/mocoarow/cocotola-1.26/cocotola-lib/controller"
	libhandler "github.com/mocoarow/cocotola-1.26/cocotola-lib/controller/handler"
	libgateway "github.com/mocoarow/cocotola-1.26/cocotola-lib/gateway"
	liblogging "github.com/mocoarow/cocotola-1.26/cocotola-lib/logging"
	libprocess "github.com/mocoarow/cocotola-1.26/cocotola-lib/process"

	"github.com/mocoarow/cocotola-1.26/cocotola-auth/config"
	"github.com/mocoarow/cocotola-1.26/cocotola-auth/domain"
	authinit "github.com/mocoarow/cocotola-1.26/cocotola-auth/initialize"
)

func main() {
	exitCode, err := run()
	if err != nil {
		slog.Error("run", slog.Any("error", err))
	}
	os.Exit(exitCode)
}

func run() (int, error) {
	ctx := context.Background()
	cfg, err := config.LoadConfig()
	if err != nil {
		return 1, fmt.Errorf("load config: %w", err)
	}
	logger := slog.Default().With(slog.String(liblogging.LoggerNameKey, domain.AppName+"-main"))

	shutdownlog, err := libgateway.InitLog(ctx, cfg.Log, domain.AppName)
	if err != nil {
		return 0, fmt.Errorf("init log: %w", err)
	}
	defer shutdownlog()

	shutdownTrace, err := libgateway.InitTracerProvider(ctx, cfg.Trace, domain.AppName)
	if err != nil {
		return 0, fmt.Errorf("init trace: %w", err)
	}
	defer shutdownTrace()

	dbConn, shutdownDB, err := libgateway.InitDB(ctx, cfg.DB, cfg.Log, domain.AppName)
	if err != nil {
		return 1, fmt.Errorf("init db: %w", err)
	}
	defer shutdownDB()

	router, err := libhandler.InitRootRouterGroup(ctx, cfg.Server, domain.AppName)
	if err != nil {
		return 1, fmt.Errorf("init router: %w", err)
	}

	authResult, err := authinit.Initialize(ctx, router, dbConn.DB, cfg.Auth)
	if err != nil {
		return 1, fmt.Errorf("initialize auth: %w", err)
	}
	defer authResult.Close()

	timeouts := cfg.Server.HTTPServerTimeouts()
	result := libprocess.Run(ctx,
		libcontroller.WithWebServerProcess(router, cfg.Server.HTTPPort, timeouts),
		libcontroller.WithMetricsServerProcess(cfg.Server.MetricsPort, timeouts),
		libgateway.WithSignalWatchProcess(),
		authResult.EventBusStart,
	)

	gracefulShutdownTime2 := time.Duration(cfg.Server.Shutdown.GracePeriodSec) * time.Second
	time.Sleep(gracefulShutdownTime2)
	logger.InfoContext(ctx, "exited")
	return result, nil
}
