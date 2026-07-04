package store

import (
	"context"
	"errors"
	"sync"
	"testing"

	"test-task/internal/entity"
)

func TestMemoryCreateGet(t *testing.T) {
	m := NewMemory()
	ctx := context.Background()

	if _, err := m.Get(ctx, "missing"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("want ErrNotFound, got %v", err)
	}

	job := entity.Job{ID: "a", Status: entity.StatusPending}
	if err := m.Create(ctx, job); err != nil {
		t.Fatalf("create: %v", err)
	}
	got, err := m.Get(ctx, "a")
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if got.Status != entity.StatusPending {
		t.Fatalf("status=%q", got.Status)
	}
}

func TestMemoryUpdate(t *testing.T) {
	m := NewMemory()
	ctx := context.Background()
	_ = m.Create(ctx, entity.Job{ID: "a", Status: entity.StatusPending})

	updated, err := m.Update(ctx, "a", func(j *entity.Job) {
		j.Status = entity.StatusDone
		j.Result = "ok"
	})
	if err != nil {
		t.Fatalf("update: %v", err)
	}
	if updated.Status != entity.StatusDone || updated.Result != "ok" {
		t.Fatalf("unexpected job: %+v", updated)
	}

	if _, err := m.Update(ctx, "missing", func(*entity.Job) {}); !errors.Is(err, ErrNotFound) {
		t.Fatalf("want ErrNotFound, got %v", err)
	}
}

func TestMemoryConcurrent(t *testing.T) {
	m := NewMemory()
	ctx := context.Background()
	_ = m.Create(ctx, entity.Job{ID: "a"})

	var wg sync.WaitGroup
	for i := 0; i < 50; i++ {
		wg.Add(2)
		go func() { defer wg.Done(); _, _ = m.Get(ctx, "a") }()
		go func() {
			defer wg.Done()
			_, _ = m.Update(ctx, "a", func(j *entity.Job) { j.Size++ })
		}()
	}
	wg.Wait()

	got, _ := m.Get(ctx, "a")
	if got.Size != 50 {
		t.Fatalf("size=%d want 50", got.Size)
	}
}
