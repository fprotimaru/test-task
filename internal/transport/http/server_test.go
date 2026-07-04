package http

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"

	"test-task/internal/entity"
	"test-task/internal/observability"
	"test-task/internal/processor"
	"test-task/internal/service"
	"test-task/internal/store"
	"test-task/internal/worker"
)

func newTestApp(t *testing.T) *fiber.App {
	t.Helper()
	log := observability.NewLogger("error", "test")
	metrics := observability.NewMetrics()
	st := store.NewMemory()
	proc := processor.NewMock(0, 0, 0)
	pool := worker.New(proc, st, metrics, log, 2, 16)

	ctx, cancel := context.WithCancel(context.Background())
	pool.Start(ctx)
	t.Cleanup(cancel)

	svc := service.New(st, pool, metrics)
	return NewApp(Deps{
		Service:        svc,
		Metrics:        metrics,
		Logger:         log,
		MaxUploadBytes: 1 << 20,
		Ready:          func() bool { return true },
	})
}

func do(t *testing.T, app *fiber.App, req *http.Request) *http.Response {
	t.Helper()
	resp, err := app.Test(req, -1)
	if err != nil {
		t.Fatalf("app.Test: %v", err)
	}
	return resp
}

func TestSubmitJSONText(t *testing.T) {
	app := newTestApp(t)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/payloads", strings.NewReader(`{"text":"hello world"}`))
	req.Header.Set("Content-Type", "application/json")
	resp := do(t, app, req)
	if resp.StatusCode != http.StatusAccepted {
		t.Fatalf("status=%d", resp.StatusCode)
	}
	var sr submitResponse
	decode(t, resp.Body, &sr)
	if sr.Kind != entity.KindText || sr.Status != entity.StatusPending {
		t.Fatalf("unexpected: %+v", sr)
	}

	job := pollDone(t, app, sr.ID)
	if job.Status != entity.StatusDone || !strings.Contains(job.Result, "text processed") {
		t.Fatalf("unexpected final job: %+v", job)
	}
}

func TestSubmitMultipartFile(t *testing.T) {
	app := newTestApp(t)

	body := &bytes.Buffer{}
	mw := multipart.NewWriter(body)
	fw, _ := mw.CreateFormFile("file", "photo.png")
	_, _ = fw.Write(bytes.Repeat([]byte{0x89}, 2048))
	_ = mw.WriteField("text", "caption")
	_ = mw.Close()

	req := httptest.NewRequest(http.MethodPost, "/api/v1/payloads", body)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	resp := do(t, app, req)
	if resp.StatusCode != http.StatusAccepted {
		t.Fatalf("status=%d", resp.StatusCode)
	}
	var sr submitResponse
	decode(t, resp.Body, &sr)
	if sr.Kind != entity.KindImage {
		t.Fatalf("kind=%q want image", sr.Kind)
	}

	job := pollDone(t, app, sr.ID)
	if job.Status != entity.StatusDone || job.Size != 2048 {
		t.Fatalf("unexpected final job: %+v", job)
	}
}

func TestSubmitEmptyRejected(t *testing.T) {
	app := newTestApp(t)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/payloads", strings.NewReader(`{"text":""}`))
	req.Header.Set("Content-Type", "application/json")
	resp := do(t, app, req)
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("status=%d want 400", resp.StatusCode)
	}
}

func TestUnsupportedMediaType(t *testing.T) {
	app := newTestApp(t)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/payloads", strings.NewReader("hi"))
	req.Header.Set("Content-Type", "text/plain")
	resp := do(t, app, req)
	if resp.StatusCode != http.StatusUnsupportedMediaType {
		t.Fatalf("status=%d want 415", resp.StatusCode)
	}
}

func TestGetUnknownReturns404(t *testing.T) {
	app := newTestApp(t)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/payloads/does-not-exist", nil)
	resp := do(t, app, req)
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("status=%d want 404", resp.StatusCode)
	}
}

func TestHealthAndMetrics(t *testing.T) {
	app := newTestApp(t)

	for _, path := range []string{"/healthz", "/readyz"} {
		resp := do(t, app, httptest.NewRequest(http.MethodGet, path, nil))
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("%s status=%d", path, resp.StatusCode)
		}
	}

	post := httptest.NewRequest(http.MethodPost, "/api/v1/payloads", strings.NewReader(`{"text":"x"}`))
	post.Header.Set("Content-Type", "application/json")
	do(t, app, post)

	resp := do(t, app, httptest.NewRequest(http.MethodGet, "/metrics", nil))
	b, _ := io.ReadAll(resp.Body)
	for _, want := range []string{"http_requests_total", "payloads_submitted_total", "jobs_total"} {
		if !bytes.Contains(b, []byte(want)) {
			t.Fatalf("metrics missing %q", want)
		}
	}
}

func decode(t *testing.T, r io.Reader, v any) {
	t.Helper()
	if err := json.NewDecoder(r).Decode(v); err != nil {
		t.Fatalf("decode: %v", err)
	}
}

func pollDone(t *testing.T, app *fiber.App, id string) entity.Job {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		resp := do(t, app, httptest.NewRequest(http.MethodGet, "/api/v1/payloads/"+id, nil))
		var job entity.Job
		decode(t, resp.Body, &job)
		resp.Body.Close()
		if job.Status == entity.StatusDone || job.Status == entity.StatusFailed {
			return job
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("job %s did not reach terminal state", id)
	return entity.Job{}
}
