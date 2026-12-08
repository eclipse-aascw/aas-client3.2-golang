// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package livetests

// The AASX File Server API against a live server, as test_aasx_file_server.py
// of aas-client3.2-python.

import (
	"bytes"
	"context"
	"errors"
	"io"
	"mime"
	"net/http"
	"slices"
	"testing"
	"time"

	"github.com/eclipse-aascw/aas-client3.2-golang/aasxfileserver"
	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

// aasxServerCase is the setup of a test: the server, the identifier of
// the shell in the package, and the package.
type aasxServerCase struct {
	server        client.Server
	aasIdentifier string
	aasxPackage   []byte
}

func aasxServerSetUp(t *testing.T) aasxServerCase {
	t.Helper()
	aasIdentifier := uniqueIdentifier("aas")
	return aasxServerCase{
		server:        serverFromEnvironment(t, aasxFileServerURLVariable),
		aasIdentifier: aasIdentifier,
		aasxPackage:   minimalAASX(aasIdentifier),
	}
}

// aasxServerDeleteAfter deletes the package after the test, if it still
// exists.
func aasxServerDeleteAfter(t *testing.T, server client.Server, packageID string) {
	t.Cleanup(func() {
		// t.Context() is already canceled when the cleanups run.
		err := aasxfileserver.DeleteAASXByPackageID(context.Background(), server, packageID)
		if err != nil && !errors.Is(err, client.ErrNotFound) {
			t.Error(err)
		}
	})
}

// aasxServerPostPackage uploads the package, and gives its description.
func aasxServerPostPackage(t *testing.T, c aasxServerCase) types.IPackageDescription {
	t.Helper()
	description, err := aasxfileserver.PostAASXPackage(
		t.Context(), c.server, bytes.NewReader(c.aasxPackage),
		&aasxfileserver.PostAASXPackageOptions{
			AASIDs: []string{c.aasIdentifier}, FileName: new("package.aasx"),
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	aasxServerDeleteAfter(t, c.server, description.PackageID())
	return description
}

// aasxServerDownload downloads the package.
func aasxServerDownload(t *testing.T, server client.Server, packageID string) []byte {
	t.Helper()
	download, err := aasxfileserver.GetAASXByPackageID(t.Context(), server, packageID)
	if err != nil {
		t.Fatal(err)
	}
	defer download.Close()
	content, err := io.ReadAll(download)
	if err != nil {
		t.Fatal(err)
	}
	return content
}

func TestAasxPackages_Post(t *testing.T) {
	c := aasxServerSetUp(t)

	got := aasxServerPostPackage(t, c)

	if !slices.Equal([]string{c.aasIdentifier}, got.AASIDs()) {
		t.Fatalf("Expected the shells [%s], got %v", c.aasIdentifier, got.AASIDs())
	}
}

func TestAasxPackages_ListingByTheShell(t *testing.T) {
	c := aasxServerSetUp(t)
	packageID := aasxServerPostPackage(t, c).PackageID()

	page, err := aasxfileserver.GetAllAASXPackageIDs(
		t.Context(), c.server,
		&aasxfileserver.GetAllAASXPackageIDsOptions{AASID: &c.aasIdentifier},
	)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, description := range page.Result() {
		got = append(got, description.PackageID())
	}
	if !slices.Equal([]string{packageID}, got) {
		t.Fatalf("Expected [%s], got %v", packageID, got)
	}
}

func TestAasxPackages_DownloadHasTheContentTypeOfAPackage(t *testing.T) {
	c := aasxServerSetUp(t)
	packageID := aasxServerPostPackage(t, c).PackageID()

	download, err := aasxfileserver.GetAASXByPackageID(t.Context(), c.server, packageID)
	if err != nil {
		t.Fatal(err)
	}
	defer download.Close()

	mediaType, _, err := mime.ParseMediaType(download.ContentType)
	if err != nil || mediaType != aasxfileserver.ContentType {
		t.Fatalf("Expected the content type %s, got %q", aasxfileserver.ContentType, download.ContentType)
	}
}

func TestAasxPackages_DownloadGivesTheUploadedPackage(t *testing.T) {
	c := aasxServerSetUp(t)
	packageID := aasxServerPostPackage(t, c).PackageID()

	if got := aasxServerDownload(t, c.server, packageID); !bytes.Equal(c.aasxPackage, got) {
		t.Fatalf("Expected the uploaded package of %d bytes, got %d bytes", len(c.aasxPackage), len(got))
	}
}

func TestAasxPackages_PutCreatesAndThenReplaces(t *testing.T) {
	c := aasxServerSetUp(t)
	packageID := uniqueIdentifier("package")
	aasxServerDeleteAfter(t, c.server, packageID)

	recording, recorder := recordStatuses(c.server)

	err := aasxfileserver.PutAASXByPackageID(t.Context(), recording, packageID, bytes.NewReader(c.aasxPackage), nil)
	if err != nil {
		t.Fatal(err)
	}
	if got := recorder.lastStatus(); got != http.StatusCreated {
		t.Fatalf("Expected 201 on creating, got %d", got)
	}

	replacement := minimalAASX(uniqueIdentifier("aas"))
	err = aasxfileserver.PutAASXByPackageID(t.Context(), recording, packageID, bytes.NewReader(replacement), nil)
	if err != nil {
		t.Fatal(err)
	}
	if got := recorder.lastStatus(); got != http.StatusNoContent {
		t.Fatalf("Expected 204 on replacing, got %d", got)
	}

	if got := aasxServerDownload(t, c.server, packageID); !bytes.Equal(replacement, got) {
		t.Fatalf("Expected the replacement of %d bytes, got %d bytes", len(replacement), len(got))
	}
}

func TestAasxPackages_Delete(t *testing.T) {
	c := aasxServerSetUp(t)
	packageID := aasxServerPostPackage(t, c).PackageID()

	if err := aasxfileserver.DeleteAASXByPackageID(t.Context(), c.server, packageID); err != nil {
		t.Fatal(err)
	}

	download, err := aasxfileserver.GetAASXByPackageID(t.Context(), c.server, packageID)
	if err == nil {
		download.Close()
	}
	if !errors.Is(err, client.ErrNotFound) {
		t.Fatalf("Expected not found, got %v", err)
	}
}

func TestAasxPackages_InvalidPackageIsABadRequest(t *testing.T) {
	c := aasxServerSetUp(t)

	description, err := aasxfileserver.PostAASXPackage(
		t.Context(), c.server, bytes.NewReader([]byte("not a package")), nil,
	)
	if err == nil {
		aasxServerDeleteAfter(t, c.server, description.PackageID())
	}
	if !errors.Is(err, client.ErrBadRequest) {
		t.Fatalf("Expected a bad request, got %v", err)
	}
}

func TestAasxAsync_Upload(t *testing.T) {
	c := aasxServerSetUp(t)
	sinceVersion(t, 3, 2, "The asynchronous upload of the packages")

	handle, err := aasxfileserver.PostAsyncAASXPackage(
		t.Context(), c.server, bytes.NewReader(c.aasxPackage),
		&aasxfileserver.PostAsyncAASXPackageOptions{AASIDs: []string{c.aasIdentifier}},
	)
	if err != nil {
		t.Fatal(err)
	}

	deadline := time.Now().Add(30 * time.Second)
	var status types.IBaseOperationResult
	for {
		status, err = aasxfileserver.GetAASXAsyncStatus(t.Context(), c.server, handle.HandleID())
		if err != nil {
			t.Fatal(err)
		}
		state := status.ExecutionState()
		if state != types.ExecutionStateInitiated && state != types.ExecutionStateRunning {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("The upload did not finish")
		}
		time.Sleep(100 * time.Millisecond)
	}

	if status.ExecutionState() != types.ExecutionStateCompleted {
		t.Fatalf("Expected the status Completed, got %v", status.ExecutionState())
	}

	result, err := aasxfileserver.GetAASXAsyncResult(t.Context(), c.server, handle.HandleID())
	if err != nil {
		t.Fatal(err)
	}
	if result.ExecutionState() != types.ExecutionStateCompleted {
		t.Fatalf("Expected the result Completed, got %v", result.ExecutionState())
	}
	if result.Success() == nil || !*result.Success() {
		t.Fatalf("Expected a success, got %v", result.Success())
	}
}

func TestAasxAsync_StatusOfAnUnknownHandle(t *testing.T) {
	c := aasxServerSetUp(t)
	sinceVersion(t, 3, 2, "The asynchronous upload of the packages")

	_, err := aasxfileserver.GetAASXAsyncStatus(t.Context(), c.server, "unknown-handle")
	if !errors.Is(err, client.ErrNotFound) {
		t.Fatalf("Expected not found, got %v", err)
	}
}
