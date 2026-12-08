// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

// Package multipart builds the multipart bodies of the uploads, which stream
// the content of a file from an io.ReadSeeker.
//
// The content is read from its current position to its end, in chunks, and
// never held in memory. The body has a length known up-front, so it is sent
// with Content-Length, and it can be replayed (GetBody): every replay seeks
// back to the start position, and checks that the size of the content did
// not change.
package multipart

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/eclipse-aascw/aas-client3.2-golang/internal/exchange"
)

// DefaultContentType is the content type of the part of the file, if the
// users give none, as in the OpenAPI.
const DefaultContentType = "application/octet-stream"

// NewBoundary generates the boundary of the envelope. The tests replace it
// to get a fixed boundary.
//
// The content is not scanned for the boundary: a random boundary of 128 bits
// appears in a file only by an astronomically small chance.
var NewBoundary = func() string {
	random := make([]byte, 16)
	_, _ = rand.Read(random)
	return "aas-client3.2-" + hex.EncodeToString(random)
}

// Field is a further part of the envelope, which precedes the file, such as
// an item of aasIds of the AASX packages.
type Field struct {
	Name  string
	Value string
}

// File is the part of the envelope with the content of the file.
type File struct {
	// Content is read from its current position to its end.
	Content io.ReadSeeker

	// FileName is sent in the filename of the Content-Disposition, if not nil.
	FileName *string

	// ContentType of the part, or DefaultContentType if nil.
	ContentType *string
}

// checkHeaderValue refuses the characters which would break the envelope.
func checkHeaderValue(what string, value string) error {
	if strings.ContainsFunc(value, func(character rune) bool {
		return character < 0x20 || character == 0x7f || character == '"' || character == '\\'
	}) {
		return exchange.InvalidArgument(
			"expected the %s without double quotes, backslashes and control "+
				"characters, but got: %q", what, value,
		)
	}
	return nil
}

// NewRequest builds the request which uploads the file in the multipart
// envelope as the OpenAPI of Part 2 specifies: the fields, each as a part
// of its own in text/plain, and then the file in the part "file".
//
// The file name is sent in UTF-8 as it is (RFC 7578, section 4.2). A file
// name, a content type or a name of a field with double quotes, backslashes
// or control characters, and a content which can not be seeked, give an error
// matching client.ErrInvalidArgument before anything is sent.
func NewRequest(
	ctx context.Context, method string, url string, file File, fields ...Field,
) (*http.Request, error) {
	if file.Content == nil {
		return nil, exchange.InvalidArgument("expected the content of the file, but got nil")
	}

	if file.FileName != nil {
		if err := checkHeaderValue("file name", *file.FileName); err != nil {
			return nil, err
		}
	}

	contentType := DefaultContentType
	if file.ContentType != nil {
		contentType = *file.ContentType
	}
	if err := checkHeaderValue("content type", contentType); err != nil {
		return nil, err
	}

	boundary := NewBoundary()

	var preamble bytes.Buffer
	for _, field := range fields {
		if err := checkHeaderValue("name of the field", field.Name); err != nil {
			return nil, err
		}
		if strings.Contains(field.Value, "--"+boundary) {
			return nil, exchange.InvalidArgument(
				"expected the value of the field %q without the boundary of the envelope",
				field.Name,
			)
		}
		fmt.Fprintf(
			&preamble,
			"--%s\r\nContent-Disposition: form-data; name=\"%s\"\r\n"+
				"Content-Type: text/plain; charset=utf-8\r\n\r\n%s\r\n",
			boundary, field.Name, field.Value,
		)
	}

	disposition := `form-data; name="file"`
	if file.FileName != nil {
		disposition += fmt.Sprintf(`; filename="%s"`, *file.FileName)
	}
	fmt.Fprintf(
		&preamble,
		"--%s\r\nContent-Disposition: %s\r\nContent-Type: %s\r\n\r\n",
		boundary, disposition, contentType,
	)

	epilogue := []byte("\r\n--" + boundary + "--\r\n")

	source, err := newSource(file.Content)
	if err != nil {
		return nil, err
	}

	head := preamble.Bytes()
	getBody := func() (io.ReadCloser, error) {
		content, err := source.reader()
		if err != nil {
			return nil, err
		}
		return io.NopCloser(io.MultiReader(
			bytes.NewReader(head), content, bytes.NewReader(epilogue),
		)), nil
	}

	body, err := getBody()
	if err != nil {
		return nil, err
	}

	request, err := http.NewRequestWithContext(ctx, method, url, body)
	if err != nil {
		return nil, exchange.InvalidArgument("the request can not be built: %v", err)
	}
	request.GetBody = getBody
	request.ContentLength = int64(len(head)) + source.size + int64(len(epilogue))

	request.Header.Set("Accept", "application/json")
	request.Header.Set("Content-Type", "multipart/form-data; boundary="+boundary)
	return request, nil
}

// source reads the content again and again from the same position.
type source struct {
	content io.ReadSeeker
	start   int64
	end     int64
	size    int64
}

func newSource(content io.ReadSeeker) (*source, error) {
	start, err := content.Seek(0, io.SeekCurrent)
	if err != nil {
		return nil, exchange.InvalidArgument("the content of the file can not be seeked: %v", err)
	}

	end, err := content.Seek(0, io.SeekEnd)
	if err != nil {
		return nil, exchange.InvalidArgument("the content of the file can not be seeked: %v", err)
	}

	if _, err := content.Seek(start, io.SeekStart); err != nil {
		return nil, exchange.InvalidArgument("the content of the file can not be seeked: %v", err)
	}

	if end < start {
		return nil, exchange.InvalidArgument(
			"expected the position %d of the content to be at most its size %d", start, end,
		)
	}

	return &source{content: content, start: start, end: end, size: end - start}, nil
}

// reader seeks back to the start position, checks that the size of the
// content still holds, and gives the reader of the content.
func (s *source) reader() (io.Reader, error) {
	end, err := s.content.Seek(0, io.SeekEnd)
	if err != nil {
		return nil, err
	}
	if end != s.end {
		return nil, fmt.Errorf(
			"the size of the file changed from %d to %d bytes since the upload "+
				"started; the file must not be modified during an upload", s.end, end,
		)
	}

	if _, err := s.content.Seek(s.start, io.SeekStart); err != nil {
		return nil, err
	}

	return &exactReader{reader: io.LimitReader(s.content, s.size), remaining: s.size}, nil
}

// exactReader reports an error if the content ends before its recorded size,
// so that the body never contradicts its Content-Length.
type exactReader struct {
	reader    io.Reader
	remaining int64
}

func (r *exactReader) Read(p []byte) (int, error) {
	n, err := r.reader.Read(p)
	r.remaining -= int64(n)
	if err == io.EOF && r.remaining > 0 {
		return n, fmt.Errorf(
			"the file ended %d bytes before its recorded size; "+
				"the file must not be modified during an upload", r.remaining,
		)
	}
	return n, err
}
