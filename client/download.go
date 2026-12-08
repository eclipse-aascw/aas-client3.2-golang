// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package client

import (
	"io"
	"mime"
	"net/http"
)

// Download is the binary content of a file which the server is sending, such
// as the attachment of a File element.
//
// The content is read as it arrives, so a large file is never held in memory.
// Download is an [io.ReadCloser]: copy it with [io.Copy], and close it.
// Closing releases the connection, also when the content has not been read to
// the end.
type Download struct {
	// ContentType as the server announced it, or "".
	ContentType string

	// ContentLength as the server announced it, or -1 if it did not.
	ContentLength int64

	// FileName from Content-Disposition (filename or filename*), or "".
	FileName string

	body io.ReadCloser
}

// NewDownload wraps the response of the server, whose status has already
// been checked, as a download.
//
// The API packages call it; it is exported so that the users can construct
// a download in the fakes of their own tests.
func NewDownload(response *http.Response) *Download {
	return &Download{
		ContentType:   response.Header.Get("Content-Type"),
		ContentLength: response.ContentLength,
		FileName:      fileNameFrom(response.Header.Get("Content-Disposition")),
		body:          response.Body,
	}
}

// fileNameFrom gives the file name from the header Content-Disposition,
// with filename* (RFC 6266) taking precedence over filename, or "".
func fileNameFrom(contentDisposition string) string {
	if contentDisposition == "" {
		return ""
	}

	_, params, err := mime.ParseMediaType(contentDisposition)
	if err != nil {
		return ""
	}

	return params["filename"]
}

// Read reads the next bytes of the content.
func (d *Download) Read(p []byte) (int, error) {
	return d.body.Read(p)
}

// Close releases the connection.
func (d *Download) Close() error {
	return d.body.Close()
}
