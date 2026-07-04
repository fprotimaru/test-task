package service

import (
	"context"
	"errors"
	"testing"

	"test-task/internal/entity"
	"test-task/internal/observability"
	"test-task/internal/store"
)

type fakeQueue struct {
	submitted []entity.Payload
	err       error
}

func (f *fakeQueue) Submit(_ context.Context, p entity.Payload) error {
	if f.err != nil {
		return f.err
	}
	f.submitted = append(f.submitted, p)
	return nil
}

func newSvc(q Enqueuer) (*Service, *store.Memory) {
	st := store.NewMemory()
	return New(st, q, observability.NewMetrics()), st
}

func TestSubmitTextAssignsKindAndID(t *testing.T) {
	q := &fakeQueue{}
	svc, st := newSvc(q)

	job, err := svc.Submit(context.Background(), entity.Payload{Text: "hello"})
	if err != nil {
		t.Fatalf("submit: %v", err)
	}
	if job.ID == "" {
		t.Fatal("expected generated id")
	}
	if job.Kind != entity.KindText || job.Status != entity.StatusPending {
		t.Fatalf("unexpected job: %+v", job)
	}
	if len(q.submitted) != 1 || q.submitted[0].ID != job.ID {
		t.Fatalf("payload not enqueued: %+v", q.submitted)
	}
	if _, err := st.Get(context.Background(), job.ID); err != nil {
		t.Fatalf("job not stored: %v", err)
	}
}

func TestSubmitFileDetectsKind(t *testing.T) {
	q := &fakeQueue{}
	svc, _ := newSvc(q)

	job, err := svc.Submit(context.Background(), entity.Payload{
		Data:     []byte{1, 2, 3},
		Filename: "clip.mp4",
		MIMEType: "video/mp4",
	})
	if err != nil {
		t.Fatalf("submit: %v", err)
	}
	if job.Kind != entity.KindVideo {
		t.Fatalf("kind=%q want video", job.Kind)
	}
}

func TestSubmitEmptyRejected(t *testing.T) {
	svc, _ := newSvc(&fakeQueue{})
	_, err := svc.Submit(context.Background(), entity.Payload{})
	if !errors.Is(err, ErrEmptyPayload) {
		t.Fatalf("want ErrEmptyPayload, got %v", err)
	}
}

func TestSubmitEnqueueFailureMarksJobFailed(t *testing.T) {
	q := &fakeQueue{err: errors.New("queue full")}
	svc, st := newSvc(q)

	job, err := svc.Submit(context.Background(), entity.Payload{ID: "x", Text: "hi"})
	if err == nil {
		t.Fatal("expected error")
	}
	_ = job
	stored, gerr := st.Get(context.Background(), "x")
	if gerr != nil {
		t.Fatalf("job should still be stored: %v", gerr)
	}
	if stored.Status != entity.StatusFailed {
		t.Fatalf("status=%q want failed", stored.Status)
	}
}
