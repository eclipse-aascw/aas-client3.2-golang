// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package submodelrepository_test

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"runtime"
	"strconv"
	"sync"
	"testing"
	"time"

	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	"github.com/eclipse-aascw/aas-client3.2-golang/submodelrepository"
)

// pattern is a file of any size, generated on the fly.
type pattern struct{}

func (pattern) ReadAt(p []byte, off int64) (int, error) {
	for i := range p {
		p[i] = byte(off + int64(i))
	}
	return len(p), nil
}

// peakHeap samples the heap in use until stop is called, and gives its
// growth over the heap at the start.
func peakHeap() (stop func() uint64) {
	runtime.GC()
	var stats runtime.MemStats
	runtime.ReadMemStats(&stats)
	baseline, peak := stats.HeapInuse, stats.HeapInuse

	done := make(chan struct{})
	var wg sync.WaitGroup
	wg.Go(func() {
		ticker := time.NewTicker(10 * time.Millisecond)
		defer ticker.Stop()
		for {
			select {
			case <-done:
				return
			case <-ticker.C:
				runtime.ReadMemStats(&stats)
				peak = max(peak, stats.HeapInuse)
			}
		}
	})

	return func() uint64 {
		close(done)
		wg.Wait()
		return peak - baseline
	}
}

// TestLargeFilePassesThrough checks that a file far larger than the memory
// budget of the test is uploaded and downloaded without the memory growing
// with its size.
func TestLargeFilePassesThrough(t *testing.T) {
	if testing.Short() {
		t.Skip("streams 1 GiB in each direction")
	}

	const size = 1 << 30
	const budget = 64 << 20

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPut {
			received, err := io.Copy(io.Discard, r.Body)
			if err != nil || received < size {
				t.Errorf("expected at least %d bytes, but got %d (%v)", size, received, err)
			}
			w.WriteHeader(http.StatusNoContent)
			return
		}
		w.Header().Set("Content-Type", "application/octet-stream")
		w.Header().Set("Content-Length", strconv.Itoa(size))
		_, _ = io.Copy(w, io.NewSectionReader(pattern{}, 0, size))
	}))
	defer server.Close()
	api := client.Server{BaseURL: server.URL}

	stop := peakHeap()
	err := submodelrepository.PutFileByPath(
		t.Context(), api, submodelID, idShortPath, io.NewSectionReader(pattern{}, 0, size), nil,
	)
	if growth := stop(); growth > budget {
		t.Errorf("expected the heap to grow by at most %d bytes on upload, but it grew by %d", budget, growth)
	}
	if err != nil {
		t.Fatal(err)
	}

	stop = peakHeap()
	download, err := submodelrepository.GetFileByPath(t.Context(), api, submodelID, idShortPath)
	if err != nil {
		t.Fatal(err)
	}
	defer download.Close()
	received, err := io.Copy(io.Discard, download)
	if growth := stop(); growth > budget {
		t.Errorf("expected the heap to grow by at most %d bytes on download, but it grew by %d", budget, growth)
	}
	if err != nil || received != size {
		t.Fatalf("expected %d bytes, but got %d (%v)", size, received, err)
	}
}

// TestDownloadArrivesInChunks checks that the first part of a download can
// be read before the server sends the rest.
func TestDownloadArrivesInChunks(t *testing.T) {
	first := bytes.Repeat([]byte("a"), 4096)
	firstRead := make(chan struct{})

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/octet-stream")
		_, _ = w.Write(first)
		w.(http.Flusher).Flush()

		select {
		case <-firstRead:
		case <-time.After(10 * time.Second):
			t.Error("expected the client to read the first chunk before the rest was sent")
			return
		}
		_, _ = w.Write([]byte("rest"))
	}))
	defer server.Close()

	download, err := submodelrepository.GetFileByPath(
		t.Context(), client.Server{BaseURL: server.URL}, submodelID, idShortPath,
	)
	if err != nil {
		t.Fatal(err)
	}
	defer download.Close()

	got := make([]byte, len(first))
	if _, err := io.ReadFull(download, got); err != nil {
		t.Fatal(err)
	}
	close(firstRead)

	rest, err := io.ReadAll(download)
	if err != nil || !bytes.Equal(got, first) || string(rest) != "rest" {
		t.Fatalf("unexpected download: %q... and %q (%v)", got[:8], rest, err)
	}
}
