package main

import (
	"context"
	"os"
	"os/signal"
	"sync/atomic"
	"syscall"
	"time"

	"test-task/internal/config"
	"test-task/internal/observability"
	"test-task/internal/processor"
	"test-task/internal/service"
	"test-task/internal/store"
	transporthttp "test-task/internal/transport/http"
	"test-task/internal/worker"
)

func main() {
	if err := run(); err != nil {

		println("fatal:", err.Error())
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.New()
	if err != nil {
		return err
	}

	log := observability.NewLogger(cfg.LogLevel, cfg.ServiceName)
	metrics := observability.NewMetrics()

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	shutdownTracer, err := observability.InitTracer(ctx, observability.TracerConfig{
		Enabled:     cfg.OTELEnabled,
		ServiceName: cfg.ServiceName,
		Endpoint:    cfg.OTELEndpoint,
		SampleRate:  cfg.OTELSampleRate,
	})
	if err != nil {
		return err
	}
	defer func() {
		sctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = shutdownTracer(sctx)
	}()

	st := store.NewMemory()
	proc := processor.NewMock(cfg.ProcMinLatency, cfg.ProcMaxLatency, cfg.ProcFailRate)
	pool := worker.New(proc, st, metrics, log, cfg.Workers, cfg.QueueSize)
	pool.Start(ctx)

	svc := service.New(st, pool, metrics)

	ready := &readiness{}
	app := transporthttp.NewApp(transporthttp.Deps{
		Service:        svc,
		Metrics:        metrics,
		Logger:         log,
		MaxUploadBytes: cfg.MaxUploadBytes,
		Ready:          ready.ok,
		ReadTimeout:    cfg.ReadTimeout,
		WriteTimeout:   cfg.WriteTimeout,
	})
	ready.set(true)

	serverErr := make(chan error, 1)
	go func() {
		log.Info("http server starting",
			"address", cfg.HTTPAddress, "workers", cfg.Workers, "otel", cfg.OTELEnabled)
		if err := app.Listen(cfg.HTTPAddress); err != nil {
			serverErr <- err
		}
	}()

	select {
	case err := <-serverErr:
		return err
	case <-ctx.Done():
		log.Info("shutdown signal received")
	}

	ready.set(false)
	shutCtx, cancel := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
	defer cancel()

	if err := app.ShutdownWithContext(shutCtx); err != nil {
		log.Error("http shutdown error", "error", err)
	}
	pool.Stop(shutCtx)
	log.Info("shutdown complete")
	return nil
}

type readiness struct {
	v atomic.Bool
}

func (r *readiness) set(ok bool) { r.v.Store(ok) }
func (r *readiness) ok() bool    { return r.v.Load() }
