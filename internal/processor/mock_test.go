package processor

import (
	"context"
	"strings"
	"testing"
	"time"

	"test-task/internal/entity"
)

func TestMockDeterministicSuccess(t *testing.T) {
	m := NewMock(time.Millisecond, 2*time.Millisecond, 0)
	p := entity.Payload{ID: "job-1", Kind: entity.KindImage, Filename: "a.png", Size: 100}

	r1, err := m.Process(context.Background(), p)
	if err != nil {
		t.Fatalf("process: %v", err)
	}
	r2, _ := m.Process(context.Background(), p)
	if r1.Summary != r2.Summary {
		t.Fatalf("non-deterministic summary: %q vs %q", r1.Summary, r2.Summary)
	}
	if !strings.Contains(r1.Summary, "image") {
		t.Fatalf("summary missing kind: %q", r1.Summary)
	}
}

func TestMockAlwaysFails(t *testing.T) {
	m := NewMock(0, 0, 1.0)
	_, err := m.Process(context.Background(), entity.Payload{ID: "x", Kind: entity.KindText})
	if err == nil {
		t.Fatal("expected failure with failRate=1")
	}
}

func TestMockRespectsContext(t *testing.T) {
	m := NewMock(time.Hour, time.Hour, 0)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := m.Process(ctx, entity.Payload{ID: "x"}); err == nil {
		t.Fatal("expected context error")
	}
}
