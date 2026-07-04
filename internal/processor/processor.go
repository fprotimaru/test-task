package processor

import (
	"context"

	"test-task/internal/entity"
)

type Result struct {
	Summary  string
	Metadata map[string]string
}

type Processor interface {
	Process(ctx context.Context, p entity.Payload) (Result, error)
}
