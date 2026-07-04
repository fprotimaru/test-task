package config

import (
	"time"

	"github.com/kelseyhightower/envconfig"
)

type Config struct {
	HTTPAddress     string        `envconfig:"HTTP_ADDRESS" default:":8080"`
	ReadTimeout     time.Duration `envconfig:"HTTP_READ_TIMEOUT" default:"15s"`
	WriteTimeout    time.Duration `envconfig:"HTTP_WRITE_TIMEOUT" default:"30s"`
	ShutdownTimeout time.Duration `envconfig:"HTTP_SHUTDOWN_TIMEOUT" default:"20s"`

	MaxUploadBytes int64 `envconfig:"MAX_UPLOAD_BYTES" default:"33554432"`

	Workers   int `envconfig:"WORKERS" default:"4"`
	QueueSize int `envconfig:"QUEUE_SIZE" default:"128"`

	ProcMinLatency time.Duration `envconfig:"PROC_MIN_LATENCY" default:"200ms"`
	ProcMaxLatency time.Duration `envconfig:"PROC_MAX_LATENCY" default:"1500ms"`
	ProcFailRate   float64       `envconfig:"PROC_FAIL_RATE" default:"0.05"`

	LogLevel       string  `envconfig:"LOG_LEVEL" default:"info"`
	ServiceName    string  `envconfig:"SERVICE_NAME" default:"payload-service"`
	OTELEnabled    bool    `envconfig:"OTEL_ENABLED" default:"false"`
	OTELEndpoint   string  `envconfig:"OTEL_EXPORTER_OTLP_ENDPOINT" default:"otel-collector:4317"`
	OTELSampleRate float64 `envconfig:"OTEL_SAMPLE_RATE" default:"1.0"`
}

func New() (*Config, error) {
	var cfg Config
	if err := envconfig.Process("", &cfg); err != nil {
		return nil, err
	}
	return &cfg, nil
}
