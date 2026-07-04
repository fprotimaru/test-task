package processor

import (
	"context"
	"fmt"
	"hash/fnv"
	"time"

	"test-task/internal/entity"
)

type Mock struct {
	minLatency time.Duration
	maxLatency time.Duration
	failRate   float64
}

func NewMock(minLatency, maxLatency time.Duration, failRate float64) *Mock {
	if maxLatency < minLatency {
		maxLatency = minLatency
	}
	if failRate < 0 {
		failRate = 0
	}
	if failRate > 1 {
		failRate = 1
	}
	return &Mock{minLatency: minLatency, maxLatency: maxLatency, failRate: failRate}
}

func (m *Mock) Process(ctx context.Context, p entity.Payload) (Result, error) {
	h := hash(p.ID)

	span := m.maxLatency - m.minLatency
	var wait time.Duration
	if span > 0 {
		wait = m.minLatency + time.Duration(h%uint64(span+1))
	} else {
		wait = m.minLatency
	}

	select {
	case <-ctx.Done():
		return Result{}, ctx.Err()
	case <-time.After(wait):
	}

	if m.failRate > 0 {
		bucket := float64(h%1000) / 1000.0
		if bucket < m.failRate {
			return Result{}, fmt.Errorf("mock processor: transient failure processing %s payload", p.Kind)
		}
	}

	return Result{
		Summary:  summarise(p),
		Metadata: metadataFor(p, wait),
	}, nil
}

func summarise(p entity.Payload) string {
	switch p.Kind {
	case entity.KindText:
		return fmt.Sprintf("text processed: %d characters analysed", len([]rune(p.Text)))
	case entity.KindDocument:
		return fmt.Sprintf("document %q processed: %d bytes, %d page(s) extracted", p.Filename, p.Size, pages(p.Size))
	case entity.KindImage:
		return fmt.Sprintf("image %q processed: %d bytes, objects detected, thumbnail generated", p.Filename, p.Size)
	case entity.KindVideo:
		return fmt.Sprintf("video %q processed: %d bytes, keyframes extracted, transcoded", p.Filename, p.Size)
	default:
		return fmt.Sprintf("payload %q processed: %d bytes", p.Filename, p.Size)
	}
}

func metadataFor(p entity.Payload, wait time.Duration) map[string]string {
	return map[string]string{
		"kind":         string(p.Kind),
		"mime_type":    p.MIMEType,
		"processed_in": wait.String(),
	}
}

func pages(size int64) int {
	if size <= 0 {
		return 1
	}
	p := int(size/2048) + 1
	if p > 999 {
		p = 999
	}
	return p
}

func hash(s string) uint64 {
	h := fnv.New64a()
	_, _ = h.Write([]byte(s))
	return h.Sum64()
}
