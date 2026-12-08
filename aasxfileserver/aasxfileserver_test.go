// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package aasxfileserver_test

import (
	"bytes"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/eclipse-aascw/aas-client3.2-golang/aasxfileserver"
	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	"github.com/eclipse-aascw/aas-client3.2-golang/internal/golden"
	"github.com/eclipse-aascw/aas-client3.2-golang/internal/multipart"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

// aasID is the identifier of the example shell; it contains characters which
// need encoding.
const aasID = "https://example.com/ids/aas/1?x=ü"

const packageID = "package-1"

// handleID contains a slash, so that the tests check its encoding.
const handleID = "handle/1"

// dir is the directory of the golden files of this package in testdata/.
const dir = "small_apis/"

// content is the beginning of a ZIP archive, as an AASX package starts.
var content = []byte("PK\x03\x04")

// none adapts an operation without a result to golden.Call.
func none(err error) (struct{}, error) {
	return struct{}{}, err
}

// fixBoundary makes the boundary of the multipart bodies "boundary", as in
// the golden files.
func fixBoundary(t *testing.T) {
	original := multipart.NewBoundary
	multipart.NewBoundary = func() string { return "boundary" }
	t.Cleanup(func() { multipart.NewBoundary = original })
}

func examplePackageDescription() *types.PackageDescription {
	description := types.NewPackageDescription(packageID)
	description.SetAASIDs([]string{aasID})
	return description
}

func TestGetAllAASXPackageIDs(t *testing.T) {
	page := types.NewGetPackageDescriptionsResult(types.NewPagingMetadata())
	page.SetResult([]types.IPackageDescription{examplePackageDescription()})

	got := golden.Call(t, dir+"get_all_aasx_package_ids", golden.Respond(t, page, http.StatusOK),
		func(server client.Server) (types.IGetPackageDescriptionsResult, error) {
			return aasxfileserver.GetAllAASXPackageIDs(t.Context(), server,
				&aasxfileserver.GetAllAASXPackageIDsOptions{
					AASID: new(aasID), Limit: new(1), Cursor: new("abc"),
				})
		})
	golden.AssertSameInstance(t, page, got)
}

func TestPostAASXPackage(t *testing.T) {
	fixBoundary(t)

	got := golden.Call(t, dir+"post_aasx_package",
		golden.Respond(t, examplePackageDescription(), http.StatusCreated),
		func(server client.Server) (types.IPackageDescription, error) {
			return aasxfileserver.PostAASXPackage(t.Context(), server, bytes.NewReader(content),
				&aasxfileserver.PostAASXPackageOptions{
					AASIDs:   []string{aasID, "urn:example:aas:2"},
					FileName: new("package.aasx"),
				})
		})
	golden.AssertSameInstance(t, examplePackageDescription(), got)
}

func TestGetAASXByPackageID(t *testing.T) {
	got := golden.Call(t, dir+"get_aasx_by_package_id",
		golden.Response{
			StatusCode: http.StatusOK,
			Header:     http.Header{"Content-Type": {aasxfileserver.ContentType}},
			Body:       content,
		},
		func(server client.Server) ([]byte, error) {
			download, err := aasxfileserver.GetAASXByPackageID(t.Context(), server, packageID)
			if err != nil {
				return nil, err
			}
			defer download.Close()

			if download.ContentType != aasxfileserver.ContentType {
				t.Errorf("unexpected content type: %q", download.ContentType)
			}
			return io.ReadAll(download)
		})
	if !bytes.Equal(content, got) {
		t.Fatalf("unexpected content: %q", got)
	}
}

func TestGetAASXByPackageIDNotFound(t *testing.T) {
	server, _ := golden.NewServer(golden.JSON(http.StatusNotFound, []byte(`{"messages": []}`)))
	download, err := aasxfileserver.GetAASXByPackageID(t.Context(), server, packageID)
	if !errors.Is(err, client.ErrNotFound) {
		t.Fatalf("expected ErrNotFound, but got %v", err)
	}
	if download != nil {
		t.Fatalf("expected no download on an error")
	}
}

func TestPutAASXByPackageID(t *testing.T) {
	fixBoundary(t)

	for _, response := range []golden.Response{
		golden.NoContent(),
		golden.Respond(t, examplePackageDescription(), http.StatusCreated),
	} {
		golden.Call(t, dir+"put_aasx_by_package_id", response,
			func(server client.Server) (struct{}, error) {
				return none(aasxfileserver.PutAASXByPackageID(
					t.Context(), server, packageID, bytes.NewReader(content), nil,
				))
			})
	}
}

func TestDeleteAASXByPackageID(t *testing.T) {
	golden.Call(t, dir+"delete_aasx_by_package_id", golden.NoContent(),
		func(server client.Server) (struct{}, error) {
			return none(aasxfileserver.DeleteAASXByPackageID(t.Context(), server, packageID))
		})
}

func TestPostAsyncAASXPackage(t *testing.T) {
	fixBoundary(t)

	got := golden.Call(t, dir+"post_async_aasx_package",
		golden.RawJSON(t, http.StatusAccepted, map[string]any{"handleId": handleID}),
		func(server client.Server) (types.IOperationHandle, error) {
			return aasxfileserver.PostAsyncAASXPackage(t.Context(), server, bytes.NewReader(content), nil)
		})
	if got.HandleID() != handleID {
		t.Fatalf("unexpected handle: %q", got.HandleID())
	}
}

func TestGetAASXAsyncStatus(t *testing.T) {
	running := types.NewBaseOperationResult(types.ExecutionStateRunning)

	got := golden.Call(t, dir+"get_aasx_async_status", golden.Respond(t, running, http.StatusOK),
		func(server client.Server) (types.IBaseOperationResult, error) {
			return aasxfileserver.GetAASXAsyncStatus(t.Context(), server, handleID)
		})
	golden.AssertSameInstance(t, running, got)
}

func TestStatusFollowsTheRedirectAtTheSameOrigin(t *testing.T) {
	completed := types.NewBaseOperationResult(types.ExecutionStateCompleted)
	completed.SetSuccess(new(true))

	server, transport := golden.NewServer(
		golden.Response{
			StatusCode: http.StatusFound,
			Header:     http.Header{"Location": {"/packages-async/result/abc"}},
		},
		golden.Respond(t, completed, http.StatusOK),
	)
	got, err := aasxfileserver.GetAASXAsyncStatus(t.Context(), server, handleID)
	if err != nil {
		t.Fatal(err)
	}
	golden.AssertSameInstance(t, completed, got)

	exchanges := transport.Exchanges()
	if len(exchanges) != 2 {
		t.Fatalf("expected two requests, but got %d", len(exchanges))
	}
	if url := exchanges[1].Request.URL.String(); url != "https://example.com/packages-async/result/abc" {
		t.Fatalf("unexpected URL of the result: %s", url)
	}
}

func TestStatusDoesNotFollowARedirectToAnotherOrigin(t *testing.T) {
	server, transport := golden.NewServer(golden.Response{
		StatusCode: http.StatusFound,
		Header:     http.Header{"Location": {"https://elsewhere.com/packages-async/result/abc"}},
	})
	_, err := aasxfileserver.GetAASXAsyncStatus(t.Context(), server, handleID)

	var unexpected *client.UnexpectedResponseError
	if !errors.As(err, &unexpected) || !strings.Contains(err.Error(), "elsewhere.com") {
		t.Fatalf("expected an UnexpectedResponseError naming elsewhere.com, but got %v", err)
	}
	if len(transport.Exchanges()) != 1 {
		t.Fatalf("expected a single request, but got %d", len(transport.Exchanges()))
	}
}

func TestGetAASXAsyncResult(t *testing.T) {
	failed := types.NewBaseOperationResult(types.ExecutionStateFailed)
	failed.SetSuccess(new(false))

	got := golden.Call(t, dir+"get_aasx_async_result", golden.Respond(t, failed, http.StatusOK),
		func(server client.Server) (types.IBaseOperationResult, error) {
			return aasxfileserver.GetAASXAsyncResult(t.Context(), server, handleID)
		})
	golden.AssertSameInstance(t, failed, got)
}

func TestAASIDWithTheBoundaryIsRefused(t *testing.T) {
	fixBoundary(t)

	server, transport := golden.NewServer()
	_, err := aasxfileserver.PostAASXPackage(t.Context(), server, bytes.NewReader([]byte("x")),
		&aasxfileserver.PostAASXPackageOptions{AASIDs: []string{"urn:x:--boundary"}})
	if !errors.Is(err, client.ErrInvalidArgument) {
		t.Fatalf("expected ErrInvalidArgument, but got %v", err)
	}
	if len(transport.Exchanges()) != 0 {
		t.Fatalf("expected no request")
	}
}

func TestNilContentIsRefused(t *testing.T) {
	server, transport := golden.NewServer()

	_, err := aasxfileserver.PostAASXPackage(t.Context(), server, nil, nil)
	if !errors.Is(err, client.ErrInvalidArgument) {
		t.Fatalf("expected ErrInvalidArgument, but got %v", err)
	}
	err = aasxfileserver.PutAASXByPackageID(t.Context(), server, packageID, nil, nil)
	if !errors.Is(err, client.ErrInvalidArgument) {
		t.Fatalf("expected ErrInvalidArgument, but got %v", err)
	}
	_, err = aasxfileserver.PostAsyncAASXPackage(t.Context(), server, nil, nil)
	if !errors.Is(err, client.ErrInvalidArgument) {
		t.Fatalf("expected ErrInvalidArgument, but got %v", err)
	}

	if len(transport.Exchanges()) != 0 {
		t.Fatalf("expected no request")
	}
}

func TestEmptyHandleIsRefused(t *testing.T) {
	server, transport := golden.NewServer()
	_, err := aasxfileserver.GetAASXAsyncStatus(t.Context(), server, "")
	if !errors.Is(err, client.ErrInvalidArgument) {
		t.Fatalf("expected ErrInvalidArgument, but got %v", err)
	}
	if len(transport.Exchanges()) != 0 {
		t.Fatalf("expected no request")
	}

	// NOTE: The handle is encoded in base64url, so "." is a handle like any
	// other.
	server, transport = golden.NewServer(golden.Respond(t, types.NewBaseOperationResult(types.ExecutionStateRunning), http.StatusOK))
	if _, err := aasxfileserver.GetAASXAsyncStatus(t.Context(), server, "."); err != nil {
		t.Fatal(err)
	}
	if url := transport.Exchanges()[0].Request.URL.String(); !strings.HasSuffix(url, "/packages-async/status/Lg") {
		t.Fatalf("unexpected URL %s", url)
	}
}
