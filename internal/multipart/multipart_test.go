// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package multipart_test

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	"github.com/eclipse-aascw/aas-client3.2-golang/internal/multipart"
)

func envelope(content string, disposition string, contentType string) string {
	return "--boundary\r\nContent-Disposition: " + disposition +
		"\r\nContent-Type: " + contentType + "\r\n\r\n" + content + "\r\n--boundary--\r\n"
}

func newRequest(t *testing.T, content io.ReadSeeker, fileName *string, contentType *string) (*http.Request, error) {
	t.Helper()

	original := multipart.NewBoundary
	multipart.NewBoundary = func() string { return "boundary" }
	defer func() { multipart.NewBoundary = original }()

	return multipart.NewRequest(
		context.Background(), http.MethodPut, "https://example.com/file",
		multipart.File{Content: content, FileName: fileName, ContentType: contentType},
	)
}

// read reads the body, and checks that it replays the same bytes, as many as
// ContentLength.
func read(t *testing.T, request *http.Request) string {
	t.Helper()

	first, err := io.ReadAll(request.Body)
	if err != nil {
		t.Fatal(err)
	}
	replay, err := request.GetBody()
	if err != nil {
		t.Fatal(err)
	}
	second, err := io.ReadAll(replay)
	if err != nil {
		t.Fatal(err)
	}

	if !bytes.Equal(first, second) || int64(len(first)) != request.ContentLength {
		t.Fatalf("expected %d bytes on every replay, but got %q and %q", request.ContentLength, first, second)
	}
	return string(first)
}

func TestBytes(t *testing.T) {
	request, err := newRequest(t, strings.NewReader("%PDF"), new("manual.pdf"), new("application/pdf"))
	if err != nil {
		t.Fatal(err)
	}

	expected := envelope("%PDF", `form-data; name="file"; filename="manual.pdf"`, "application/pdf")
	if got := read(t, request); got != expected {
		t.Fatalf("expected %q, but got %q", expected, got)
	}
	if got := request.Header.Get("Content-Type"); got != "multipart/form-data; boundary=boundary" {
		t.Fatalf("unexpected Content-Type: %q", got)
	}
}

func TestEmptyContent(t *testing.T) {
	request, err := newRequest(t, strings.NewReader(""), nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	read(t, request)
}

func TestDefaults(t *testing.T) {
	request, err := newRequest(t, strings.NewReader("x"), nil, nil)
	if err != nil {
		t.Fatal(err)
	}

	expected := envelope("x", `form-data; name="file"`, "application/octet-stream")
	if got := read(t, request); got != expected {
		t.Fatalf("expected %q, but got %q", expected, got)
	}
}

func TestNonASCIIFileNameInUTF8(t *testing.T) {
	request, err := newRequest(t, strings.NewReader("x"), new("résumé.txt"), nil)
	if err != nil {
		t.Fatal(err)
	}
	if got := read(t, request); !strings.Contains(got, `filename="résumé.txt"`) {
		t.Fatalf("expected the file name in UTF-8, but got %q", got)
	}
}

func TestContentFromItsCurrentPosition(t *testing.T) {
	content := strings.NewReader("skip-content")
	if _, err := content.Seek(int64(len("skip-")), io.SeekStart); err != nil {
		t.Fatal(err)
	}

	request, err := newRequest(t, content, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	got := read(t, request)
	if !strings.HasSuffix(got, "content\r\n--boundary--\r\n") || strings.Contains(got, "skip") {
		t.Fatalf("unexpected body: %q", got)
	}
}

func TestContentLargerThanABuffer(t *testing.T) {
	content := bytes.Repeat([]byte{0, 1, 2, 3, 255}, 100_000)

	request, err := newRequest(t, bytes.NewReader(content), nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if got := read(t, request); !strings.Contains(got, string(content)) {
		t.Fatalf("expected the whole content in the body")
	}
}

// growing is a file to which another process appends.
type growing struct {
	*bytes.Reader
	grown bool
}

func (g *growing) Seek(offset int64, whence int) (int64, error) {
	if g.grown && whence == io.SeekEnd {
		return g.Size() + int64(len(" and more")), nil
	}
	return g.Reader.Seek(offset, whence)
}

func TestContentWhichGrew(t *testing.T) {
	content := &growing{Reader: bytes.NewReader([]byte("content"))}
	request, err := newRequest(t, content, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	content.grown = true

	_, err = request.GetBody()
	if err == nil || !strings.Contains(err.Error(), "size of the file changed") {
		t.Fatalf("expected an error on the changed size, but got %v", err)
	}
}

// truncated is a file which ends before its size, as if it was truncated
// during the upload.
type truncated struct {
	*strings.Reader
}

func (truncated) Read([]byte) (int, error) {
	return 0, io.EOF
}

func TestContentWhichEndedEarly(t *testing.T) {
	request, err := newRequest(t, truncated{strings.NewReader("content")}, nil, nil)
	if err != nil {
		t.Fatal(err)
	}

	_, err = io.ReadAll(request.Body)
	if err == nil || !strings.Contains(err.Error(), "ended") {
		t.Fatalf("expected an error on the early end, but got %v", err)
	}
}

// pipe is a source which can not seek.
type pipe struct {
	io.Reader
}

func (pipe) Seek(int64, int) (int64, error) {
	return 0, errors.New("illegal seek")
}

func TestNotSeekable(t *testing.T) {
	_, err := newRequest(t, pipe{strings.NewReader("content")}, nil, nil)
	if !errors.Is(err, client.ErrInvalidArgument) {
		t.Fatalf("expected ErrInvalidArgument, but got %v", err)
	}
}

func TestNilContent(t *testing.T) {
	_, err := newRequest(t, nil, nil, nil)
	if !errors.Is(err, client.ErrInvalidArgument) {
		t.Fatalf("expected ErrInvalidArgument, but got %v", err)
	}
}

func TestHeaderValuesWhichBreakTheEnvelope(t *testing.T) {
	for _, fileName := range []string{`a"b.txt`, `a\b.txt`, "a\r\nContent-Type: x", "a\x7fb"} {
		if _, err := newRequest(t, strings.NewReader("x"), new(fileName), nil); !errors.Is(err, client.ErrInvalidArgument) {
			t.Fatalf("%q: expected ErrInvalidArgument, but got %v", fileName, err)
		}
	}

	if _, err := newRequest(t, strings.NewReader("x"), nil, new("text/plain\r\nX-Injected: 1")); !errors.Is(err, client.ErrInvalidArgument) {
		t.Fatalf("expected ErrInvalidArgument, but got %v", err)
	}
}

func TestDefaultBoundaryIsUnique(t *testing.T) {
	first, second := multipart.NewBoundary(), multipart.NewBoundary()
	if first == second || !strings.HasPrefix(first, "aas-client3.2-") {
		t.Fatalf("unexpected boundaries: %q and %q", first, second)
	}
}
