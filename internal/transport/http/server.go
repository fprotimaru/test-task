package http

import (
	"errors"
	"log/slog"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/adaptor"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/gofiber/fiber/v2/middleware/requestid"
	"github.com/prometheus/client_golang/prometheus/promhttp"

	"test-task/internal/observability"
)

type Deps struct {
	Service        Submitter
	Metrics        *observability.Metrics
	Logger         *slog.Logger
	MaxUploadBytes int64
	Ready          func() bool

	ReadTimeout  time.Duration
	WriteTimeout time.Duration
}

func NewApp(d Deps) *fiber.App {
	h := &handlers{
		svc:            d.Service,
		log:            d.Logger,
		maxUploadBytes: d.MaxUploadBytes,
		ready:          d.Ready,
	}

	app := fiber.New(fiber.Config{
		AppName:               "payload-service",
		ReadTimeout:           d.ReadTimeout,
		WriteTimeout:          d.WriteTimeout,
		BodyLimit:             int(d.MaxUploadBytes) + (1 << 20),
		DisableStartupMessage: true,
		ErrorHandler:          errorHandler(d.Logger),
	})

	app.Use(requestid.New(requestid.Config{ContextKey: requestIDLocal}))
	app.Use(recover.New())
	app.Use(requestLogger(d.Logger))
	app.Use(metricsMiddleware(d.Metrics))

	api := app.Group("/api/v1", otelMiddleware())
	api.Post("/payloads", h.submit)
	api.Get("/payloads/:id", h.get)

	app.Get("/healthz", h.healthz)
	app.Get("/readyz", h.readyz)
	app.Get("/metrics", adaptor.HTTPHandler(
		promhttp.HandlerFor(d.Metrics.Registry, promhttp.HandlerOpts{}),
	))

	return app
}

func errorHandler(log *slog.Logger) fiber.ErrorHandler {
	return func(c *fiber.Ctx, err error) error {
		code := fiber.StatusInternalServerError
		var fe *fiber.Error
		if errors.As(err, &fe) {
			code = fe.Code
		}

		msg := err.Error()
		switch code {
		case fiber.StatusRequestEntityTooLarge:
			msg = "payload exceeds maximum allowed size"
		case fiber.StatusInternalServerError:
			log.Error("unhandled request error", "error", err, "path", c.Path())
			msg = "internal error"
		}
		return c.Status(code).JSON(errorBody{Error: msg})
	}
}
