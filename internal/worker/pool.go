package worker

import (
	"context"
	"log/slog"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"

	"test-task/internal/entity"
	"test-task/internal/observability"
	"test-task/internal/processor"
	"test-task/internal/store"
)

var tracer = otel.Tracer("test-task/worker")

type Pool struct {
	proc    processor.Processor
	store   store.Store
	metrics *observability.Metrics
	log     *slog.Logger

	workers int
	queue   chan entity.Payload
	done    chan struct{}
}

func New(
	proc processor.Processor,
	st store.Store,
	metrics *observability.Metrics,
	log *slog.Logger,
	workers, queueSize int,
) *Pool {
	if workers < 1 {
		workers = 1
	}
	if queueSize < 1 {
		queueSize = 1
	}
	return &Pool{
		proc:    proc,
		store:   st,
		metrics: metrics,
		log:     log,
		workers: workers,
		queue:   make(chan entity.Payload, queueSize),
		done:    make(chan struct{}),
	}
}

func (p *Pool) Start(ctx context.Context) {
	remaining := make(chan struct{}, p.workers)
	for i := 0; i < p.workers; i++ {
		go func(id int) {
			defer func() { remaining <- struct{}{} }()
			p.run(ctx, id)
		}(i)
	}
	go func() {
		for i := 0; i < p.workers; i++ {
			<-remaining
		}
		close(p.done)
	}()
}

func (p *Pool) Submit(ctx context.Context, payload entity.Payload) error {
	select {
	case p.queue <- payload:
		p.metrics.QueueDepth.Set(float64(len(p.queue)))
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (p *Pool) Stop(ctx context.Context) {
	select {
	case <-p.done:
	case <-ctx.Done():
	}
}

func (p *Pool) run(ctx context.Context, id int) {
	for {
		select {
		case <-ctx.Done():
			return
		case payload := <-p.queue:
			p.metrics.QueueDepth.Set(float64(len(p.queue)))
			p.process(ctx, id, payload)
		}
	}
}

func (p *Pool) process(ctx context.Context, workerID int, payload entity.Payload) {
	ctx, span := tracer.Start(ctx, "process_payload", trace.WithAttributes(
		attribute.String("payload.id", payload.ID),
		attribute.String("payload.kind", string(payload.Kind)),
		attribute.Int64("payload.size", payload.Size),
	))
	defer span.End()

	log := p.log.With("job_id", payload.ID, "worker", workerID, "kind", string(payload.Kind))

	if _, err := p.store.Update(ctx, payload.ID, func(j *entity.Job) {
		j.Status = entity.StatusProcessing
		j.UpdatedAt = now()
	}); err != nil {
		log.Error("mark processing failed", "error", err)
		return
	}

	start := now()
	result, err := p.proc.Process(ctx, payload)
	elapsed := now().Sub(start)

	outcome := "success"
	if err != nil {
		outcome = "failure"
	}
	p.metrics.ProcDuration.WithLabelValues(string(payload.Kind), outcome).Observe(elapsed.Seconds())

	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		p.metrics.JobsTotal.WithLabelValues(string(entity.StatusFailed)).Inc()
		if _, uerr := p.store.Update(ctx, payload.ID, func(j *entity.Job) {
			j.Status = entity.StatusFailed
			j.Error = err.Error()
			j.UpdatedAt = now()
		}); uerr != nil {
			log.Error("mark failed failed", "error", uerr)
		}
		log.Warn("payload processing failed", "error", err, "elapsed", elapsed.String())
		return
	}

	p.metrics.JobsTotal.WithLabelValues(string(entity.StatusDone)).Inc()
	if _, uerr := p.store.Update(ctx, payload.ID, func(j *entity.Job) {
		j.Status = entity.StatusDone
		j.Result = result.Summary
		j.UpdatedAt = now()
	}); uerr != nil {
		log.Error("mark done failed", "error", uerr)
	}
	log.Info("payload processed", "elapsed", elapsed.String())
}

func now() time.Time { return time.Now() }
