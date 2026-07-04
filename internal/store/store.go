package store

import (
	"context"
	"errors"

	"test-task/internal/entity"
)

var ErrNotFound = errors.New("job not found")

type Store interface {
	Create(ctx context.Context, job entity.Job) error
	Get(ctx context.Context, id string) (entity.Job, error)

	Update(ctx context.Context, id string, mutate func(*entity.Job)) (entity.Job, error)
}
