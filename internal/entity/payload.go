package entity

import (
	"strings"
	"time"
)

type PayloadKind string

const (
	KindText     PayloadKind = "text"
	KindDocument PayloadKind = "document"
	KindImage    PayloadKind = "image"
	KindVideo    PayloadKind = "video"
	KindUnknown  PayloadKind = "unknown"
)

type JobStatus string

const (
	StatusPending    JobStatus = "pending"
	StatusProcessing JobStatus = "processing"
	StatusDone       JobStatus = "done"
	StatusFailed     JobStatus = "failed"
)

type Payload struct {
	ID       string
	Kind     PayloadKind
	Text     string
	Filename string
	MIMEType string
	Size     int64
	Data     []byte
}

type Job struct {
	ID        string      `json:"id"`
	Kind      PayloadKind `json:"kind"`
	Filename  string      `json:"filename,omitempty"`
	Size      int64       `json:"size,omitempty"`
	Status    JobStatus   `json:"status"`
	Result    string      `json:"result,omitempty"`
	Error     string      `json:"error,omitempty"`
	CreatedAt time.Time   `json:"created_at"`
	UpdatedAt time.Time   `json:"updated_at"`
}

func (j Job) Clone() Job { return j }

func KindFromMIME(mimeType, filename string) PayloadKind {
	mt := strings.ToLower(strings.TrimSpace(mimeType))
	switch {
	case strings.HasPrefix(mt, "image/"):
		return KindImage
	case strings.HasPrefix(mt, "video/"):
		return KindVideo
	case strings.HasPrefix(mt, "text/"):
		return KindDocument
	case isDocumentMIME(mt):
		return KindDocument
	}

	switch ext(filename) {
	case "png", "jpg", "jpeg", "gif", "webp", "bmp", "tiff", "svg":
		return KindImage
	case "mp4", "mov", "avi", "mkv", "webm", "m4v", "mpeg":
		return KindVideo
	case "pdf", "doc", "docx", "xls", "xlsx", "ppt", "pptx", "txt", "csv", "md", "rtf", "odt":
		return KindDocument
	}
	return KindUnknown
}

func isDocumentMIME(mt string) bool {
	switch mt {
	case "application/pdf",
		"application/msword",
		"application/vnd.openxmlformats-officedocument.wordprocessingml.document",
		"application/vnd.ms-excel",
		"application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
		"application/vnd.ms-powerpoint",
		"application/vnd.openxmlformats-officedocument.presentationml.presentation",
		"application/rtf",
		"application/json":
		return true
	}
	return false
}

func ext(filename string) string {
	i := strings.LastIndexByte(filename, '.')
	if i < 0 || i == len(filename)-1 {
		return ""
	}
	return strings.ToLower(filename[i+1:])
}
