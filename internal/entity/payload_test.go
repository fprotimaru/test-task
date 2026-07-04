package entity

import "testing"

func TestKindFromMIME(t *testing.T) {
	cases := []struct {
		name     string
		mime     string
		filename string
		want     PayloadKind
	}{
		{"image mime", "image/png", "", KindImage},
		{"video mime", "video/mp4", "", KindVideo},
		{"pdf mime", "application/pdf", "", KindDocument},
		{"text mime", "text/plain", "", KindDocument},
		{"json mime", "application/json", "", KindDocument},
		{"image by ext", "application/octet-stream", "photo.JPG", KindImage},
		{"video by ext", "", "clip.mkv", KindVideo},
		{"doc by ext", "", "report.docx", KindDocument},
		{"unknown", "application/octet-stream", "blob.bin", KindUnknown},
		{"no ext", "", "noext", KindUnknown},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := KindFromMIME(c.mime, c.filename); got != c.want {
				t.Fatalf("KindFromMIME(%q,%q)=%q want %q", c.mime, c.filename, got, c.want)
			}
		})
	}
}
