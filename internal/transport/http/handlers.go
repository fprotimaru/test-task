package http

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"mime"
	"strings"

	"github.com/gofiber/fiber/v2"

	"test-task/internal/entity"
	"test-task/internal/service"
	"test-task/internal/store"
)

type Submitter interface {
	Submit(ctx context.Context, p entity.Payload) (entity.Job, error)
	Get(ctx context.Context, id string) (entity.Job, error)
}

type handlers struct {
	svc            Submitter
	log            *slog.Logger
	maxUploadBytes int64
	ready          func() bool
}

type submitResponse struct {
	ID     string             `json:"id"`
	Kind   entity.PayloadKind `json:"kind"`
	Status entity.JobStatus   `json:"status"`
}

func (h *handlers) submit(c *fiber.Ctx) error {
	log := loggerFrom(c, h.log)

	mediaType, _, _ := mime.ParseMediaType(c.Get(fiber.HeaderContentType))

	var (
		payload entity.Payload
		err     error
	)
	switch {
	case mediaType == "multipart/form-data":
		payload, err = h.parseMultipart(c)
	case mediaType == "application/json":
		payload, err = parseJSON(c)
	default:
		return writeError(c, fiber.StatusUnsupportedMediaType,
			"content-type must be multipart/form-data or application/json")
	}
	if err != nil {
		return writeError(c, fiber.StatusBadRequest, err.Error())
	}

	job, err := h.svc.Submit(c.UserContext(), payload)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrEmptyPayload):
			return writeError(c, fiber.StatusBadRequest, err.Error())
		case errors.Is(err, context.Canceled), errors.Is(err, context.DeadlineExceeded):
			return writeError(c, fiber.StatusServiceUnavailable, "service busy, retry later")
		default:
			log.Error("submit failed", "error", err)
			return writeError(c, fiber.StatusInternalServerError, "internal error")
		}
	}

	return writeJSON(c, fiber.StatusAccepted, submitResponse{
		ID:     job.ID,
		Kind:   job.Kind,
		Status: job.Status,
	})
}

func (h *handlers) parseMultipart(c *fiber.Ctx) (entity.Payload, error) {
	p := entity.Payload{Text: strings.TrimSpace(c.FormValue("text"))}

	fh, err := c.FormFile("file")
	if err != nil {
		return p, nil
	}
	if fh.Size > h.maxUploadBytes {
		return entity.Payload{}, errors.New("file exceeds maximum allowed size")
	}

	file, err := fh.Open()
	if err != nil {
		return entity.Payload{}, errors.New("failed to read uploaded file")
	}
	defer file.Close()

	data, err := io.ReadAll(io.LimitReader(file, h.maxUploadBytes))
	if err != nil {
		return entity.Payload{}, errors.New("failed to read uploaded file")
	}

	p.Data = data
	p.Filename = fh.Filename
	p.Size = int64(len(data))
	p.MIMEType = fh.Header.Get("Content-Type")
	p.Kind = entity.KindFromMIME(p.MIMEType, p.Filename)
	return p, nil
}

func parseJSON(c *fiber.Ctx) (entity.Payload, error) {
	var body struct {
		Text string `json:"text"`
	}
	dec := json.NewDecoder(bytes.NewReader(c.Body()))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&body); err != nil {
		return entity.Payload{}, errors.New(`invalid JSON body; expected {"text": "..."}`)
	}
	return entity.Payload{
		Text: strings.TrimSpace(body.Text),
		Kind: entity.KindText,
	}, nil
}

func (h *handlers) get(c *fiber.Ctx) error {
	log := loggerFrom(c, h.log)
	id := c.Params("id")

	job, err := h.svc.Get(c.UserContext(), id)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return writeError(c, fiber.StatusNotFound, "job not found")
		}
		log.Error("get job failed", "error", err)
		return writeError(c, fiber.StatusInternalServerError, "internal error")
	}
	return writeJSON(c, fiber.StatusOK, job)
}

func (h *handlers) healthz(c *fiber.Ctx) error {
	return writeJSON(c, fiber.StatusOK, map[string]string{"status": "ok"})
}

func (h *handlers) readyz(c *fiber.Ctx) error {
	if h.ready == nil || !h.ready() {
		return writeError(c, fiber.StatusServiceUnavailable, "not ready")
	}
	return writeJSON(c, fiber.StatusOK, map[string]string{"status": "ready"})
}
