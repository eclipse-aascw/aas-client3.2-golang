// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package aasxfileserver_test

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
	"time"

	"github.com/eclipse-aascw/aas-client3.2-golang/aasxfileserver"
	"github.com/eclipse-aascw/aas-client3.2-golang/client"
)

// TestUploadOverTheWire checks against a real HTTP server that the package
// is sent with Content-Length, not chunked, and that the multipart parser of
// net/http reads every identifier of the shells as a value of aasIds, and the
// package as the file with its name and content type.
func TestUploadOverTheWire(t *testing.T) {
	aasx := bytes.Repeat([]byte("PK\x03\x04"), 400_000)
	aasIDs := []string{aasID, "urn:example:aas:2"}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if len(r.TransferEncoding) != 0 || r.ContentLength <= int64(len(aasx)) {
			t.Errorf("expected Content-Length without chunked encoding, but got %d and %v",
				r.ContentLength, r.TransferEncoding)
		}

		if err := r.ParseMultipartForm(1 << 20); err != nil {
			t.Error(err)
			return
		}
		if got := r.MultipartForm.Value["aasIds"]; !reflect.DeepEqual(aasIDs, got) {
			t.Errorf("expected the identifiers %v, but got %v", aasIDs, got)
		}

		file, header, err := r.FormFile("file")
		if err != nil {
			t.Error(err)
			return
		}
		defer file.Close()

		got, err := io.ReadAll(file)
		if err != nil {
			t.Error(err)
		}
		if !bytes.Equal(aasx, got) || header.Filename != "example.aasx" ||
			header.Header.Get("Content-Type") != aasxfileserver.ContentType {
			t.Errorf("unexpected file: %q, %q, %d bytes",
				header.Filename, header.Header.Get("Content-Type"), len(got))
		}

		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()

	err := aasxfileserver.PutAASXByPackageID(
		t.Context(), client.Server{BaseURL: server.URL}, packageID, bytes.NewReader(aasx),
		&aasxfileserver.PutAASXByPackageIDOptions{AASIDs: aasIDs, FileName: new("example.aasx")},
	)
	if err != nil {
		t.Fatal(err)
	}
}

// TestDownloadOverTheWire checks against a real HTTP server that a package
// larger than a buffer arrives complete, with its length.
func TestDownloadOverTheWire(t *testing.T) {
	aasx := bytes.Repeat([]byte("PK\x03\x04"), 400_000)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", aasxfileserver.ContentType)
		http.ServeContent(w, r, "", time.Time{}, bytes.NewReader(aasx))
	}))
	defer server.Close()

	download, err := aasxfileserver.GetAASXByPackageID(t.Context(), client.Server{BaseURL: server.URL}, packageID)
	if err != nil {
		t.Fatal(err)
	}
	defer download.Close()

	if download.ContentLength != int64(len(aasx)) {
		t.Fatalf("expected the length %d, but got %d", len(aasx), download.ContentLength)
	}
	got, err := io.ReadAll(download)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(aasx, got) {
		t.Fatalf("expected %d bytes, but got %d", len(aasx), len(got))
	}
}
