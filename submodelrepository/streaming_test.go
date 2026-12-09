// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package submodelrepository_test

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	"github.com/eclipse-aascw/aas-client3.2-golang/submodelrepository"
)

// TestUploadOverTheWire checks against a real HTTP server that the upload
// is sent with Content-Length, not chunked, and is replayed with GetBody
// when the server redirects with 307.
func TestUploadOverTheWire(t *testing.T) {
	content := bytes.Repeat([]byte("0123456789abcdef"), 100_000)

	var mu sync.Mutex
	var bodies [][]byte
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if len(r.TransferEncoding) != 0 || r.ContentLength <= int64(len(content)) {
			t.Errorf("expected Content-Length without chunked encoding, but got %d and %v",
				r.ContentLength, r.TransferEncoding)
		}

		body, err := io.ReadAll(r.Body)
		if err != nil {
			t.Error(err)
		}
		if int64(len(body)) != r.ContentLength {
			t.Errorf("expected %d bytes, but got %d", r.ContentLength, len(body))
		}

		mu.Lock()
		bodies = append(bodies, body)
		first := len(bodies) == 1
		mu.Unlock()

		if first {
			http.Redirect(w, r, r.URL.Path+"?moved", http.StatusTemporaryRedirect)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()

	err := submodelrepository.PutFileByPath(
		t.Context(), client.Server{BaseURL: server.URL}, submodelID, idShortPath,
		bytes.NewReader(content), nil,
	)
	if err != nil {
		t.Fatal(err)
	}

	if len(bodies) != 2 || !bytes.Equal(bodies[0], bodies[1]) || !bytes.Contains(bodies[0], content) {
		t.Fatalf("expected the same body twice, but got %d bodies", len(bodies))
	}
}

// TestDownloadClosedMidway checks that closing a download which has not
// been read to the end releases it without reading the rest.
func TestDownloadClosedMidway(t *testing.T) {
	chunk := bytes.Repeat([]byte("x"), 64*1024)
	done := make(chan struct{})

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer close(done)

		w.Header().Set("Content-Type", "application/octet-stream")
		// The server would stream for long; it stops once the client
		// disconnects.
		for range 100_000 {
			if _, err := w.Write(chunk); err != nil {
				return
			}
		}
	}))
	defer server.Close()

	download, err := submodelrepository.GetFileByPath(
		t.Context(), client.Server{BaseURL: server.URL}, submodelID, idShortPath,
	)
	if err != nil {
		t.Fatal(err)
	}
	if download.ContentLength != -1 || download.ContentType != "application/octet-stream" {
		t.Fatalf("unexpected download: %d, %q", download.ContentLength, download.ContentType)
	}

	if _, err := io.ReadFull(download, make([]byte, 1024)); err != nil {
		t.Fatal(err)
	}
	if err := download.Close(); err != nil {
		t.Fatal(err)
	}

	select {
	case <-done:
	case <-time.After(10 * time.Second):
		t.Fatal("expected the server to stop sending after the download was closed")
	}
}
