package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"API-portofolio-website/internal/config"
	"API-portofolio-website/internal/helper"
	"API-portofolio-website/internal/router"
)

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	cfg := config.Load()

	// Initialize PostgreSQL (UTC+7 / Asia/Jakarta)
	dbPool, err := config.NewPostgresPool(ctx, cfg)
	if err != nil {
		appErr := helper.ClassifyError(err)
		appErr.Endpoint = "STARTUP:POSTGRES"
		helper.LogErrorToTerminal(appErr)
		log.Printf("[WARN] %s | Server starting without active PostgreSQL connection", helper.FormatWIB(helper.NowWIB()))
	} else {
		defer dbPool.Close()
		log.Printf("[DB] %s | PostgreSQL connected (timezone=%s)", helper.FormatWIB(helper.NowWIB()), cfg.DBTimezone)
		if err := config.RunMigrations(ctx, dbPool); err != nil {
			appErr := helper.ClassifyError(err)
			appErr.Endpoint = "STARTUP:MIGRATE"
			helper.LogErrorToTerminal(appErr)
		}
	}

	// Initialize HTTP rate limiter (with background cleanup goroutine)
	rateLimiter := helper.NewRateLimiter(ctx, cfg.RateLimitRPS, cfg.RateLimitBurst)

	// Initialize goroutine worker pool
	workerPool := helper.NewWorkerPool(4, 64)
	workerPool.Start(ctx)
	defer workerPool.Shutdown()

	// Setup httprouter with middlewares
	handler := router.New(router.Dependencies{
		DB:               dbPool,
		RateLimiter:      rateLimiter,
		WorkerPool:       workerPool,
		JWTAccessSecret:  cfg.JWTAccessSecret,
		JWTRefreshSecret: cfg.JWTRefreshSecret,
		JWTAccessTTL:     cfg.JWTAccessTTL,
		JWTRefreshTTL:    cfg.JWTRefreshTTL,
	})

	srv := &http.Server{
		Addr:              ":" + cfg.AppPort,
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	// Run HTTP server in a goroutine
	go func() {
		log.Printf("[SERVER] %s | Listening on http://localhost:%s (TZ=%s)",
			helper.FormatWIB(helper.NowWIB()), cfg.AppPort, cfg.Timezone)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			appErr := helper.ClassifyError(err)
			appErr.Endpoint = "SERVER:LISTEN"
			helper.LogErrorToTerminal(appErr)
			cancel()
		}
	}()

	<-ctx.Done()
	log.Printf("[SERVER] %s | Shutting down gracefully...", helper.FormatWIB(helper.NowWIB()))

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		appErr := helper.ClassifyError(err)
		appErr.Endpoint = "SERVER:SHUTDOWN"
		helper.LogErrorToTerminal(appErr)
	}
}
