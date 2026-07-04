package store

import (
	"context"
	"sync"

	"test-task/internal/entity"
)

type Memory struct {
	mu   sync.RWMutex
	jobs map[string]entity.Job
}

func NewMemory() *Memory {
	return &Memory{jobs: make(map[string]entity.Job)}
}

func (m *Memory) Create(_ context.Context, job entity.Job) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.jobs[job.ID] = job
	return nil
}

func (m *Memory) Get(_ context.Context, id string) (entity.Job, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	job, ok := m.jobs[id]
	if !ok {
		return entity.Job{}, ErrNotFound
	}
	return job.Clone(), nil
}

func (m *Memory) Update(_ context.Context, id string, mutate func(*entity.Job)) (entity.Job, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	job, ok := m.jobs[id]
	if !ok {
		return entity.Job{}, ErrNotFound
	}
	mutate(&job)
	m.jobs[id] = job
	return job.Clone(), nil
}
