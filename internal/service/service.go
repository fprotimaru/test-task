package service

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"

	"test-task/internal/entity"
	"test-task/internal/observability"
	"test-task/internal/store"
)

var ErrEmptyPayload = errors.New("payload must contain text or a file")

type Enqueuer interface {
	Submit(ctx context.Context, payload entity.Payload) error
}

type Service struct {
	store   store.Store
	queue   Enqueuer
	metrics *observability.Metrics
}

func New(st store.Store, queue Enqueuer, metrics *observability.Metrics) *Service {
	return &Service{store: st, queue: queue, metrics: metrics}
}

func (s *Service) Submit(ctx context.Context, p entity.Payload) (entity.Job, error) {
	if p.Text == "" && len(p.Data) == 0 {
		return entity.Job{}, ErrEmptyPayload
	}

	if p.ID == "" {
		p.ID = uuid.NewString()
	}
	if p.Kind == "" {
		if len(p.Data) > 0 {
			p.Kind = entity.KindFromMIME(p.MIMEType, p.Filename)
		} else {
			p.Kind = entity.KindText
		}
	}

	nowT := time.Now()
	job := entity.Job{
		ID:        p.ID,
		Kind:      p.Kind,
		Filename:  p.Filename,
		Size:      p.Size,
		Status:    entity.StatusPending,
		CreatedAt: nowT,
		UpdatedAt: nowT,
	}
	if err := s.store.Create(ctx, job); err != nil {
		return entity.Job{}, err
	}

	if err := s.queue.Submit(ctx, p); err != nil {

		_, _ = s.store.Update(ctx, p.ID, func(j *entity.Job) {
			j.Status = entity.StatusFailed
			j.Error = "not accepted: " + err.Error()
			j.UpdatedAt = time.Now()
		})
		return entity.Job{}, err
	}

	s.metrics.PayloadsTotal.WithLabelValues(string(p.Kind)).Inc()
	s.metrics.JobsTotal.WithLabelValues(string(entity.StatusPending)).Inc()
	return job, nil
}

func (s *Service) Get(ctx context.Context, id string) (entity.Job, error) {
	return s.store.Get(ctx, id)
}
