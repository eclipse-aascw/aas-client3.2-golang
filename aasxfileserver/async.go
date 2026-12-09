// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package aasxfileserver

import (
	"context"
	"io"
	"net/http"

	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	"github.com/eclipse-aascw/aas-client3.2-golang/internal/exchange"
	"github.com/eclipse-aascw/aas-client3.2-golang/internal/invocation"
	"github.com/eclipse-aascw/aas-client3.2-golang/internal/jsonbody"
	"github.com/eclipse-aascw/aas-core3.2-golang/jsonization"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

// handleSegment encodes the handle as the path segment of the status and the
// result.
//
// The OpenAPI gives the handle in the path "UTF8-BASE64-URL-encoded". Unlike
// the handles of the invocations, which the client takes from the Location
// the server gives, this handle comes from the body as it is, so the client
// encodes it. The encoding makes "." and ".." harmless, so only the handle
// "" is refused.
func handleSegment(handleID string) (string, error) {
	return exchange.IDSegment("handle", handleID)
}

// PostAsyncAASXPackageOptions are the optional parameters of
// [PostAsyncAASXPackage].
type PostAsyncAASXPackageOptions struct {
	// AASIDs are the identifiers of the shells which the package contains;
	// each is sent as a part aasIds of the multipart body.
	AASIDs []string

	// FileName is the name of the file of the package, sent in the multipart
	// body; if nil, the client sends none.
	FileName *string
}

// PostAsyncAASXPackage starts uploading a new AASX package, and returns as
// soon as the server accepted it, with the handle of the upload.
//
// The server processes the package asynchronously. Follow its progress with
// [GetAASXAsyncStatus], and fetch the result with [GetAASXAsyncResult]. See
// [PostAASXPackage] for how the content is sent. Unlike the asynchronous
// invocations of operations, the server gives the handle in the body.
//
// Implements PostAsyncAASXPackage: POST /packages-async
func PostAsyncAASXPackage(
	ctx context.Context,
	server client.Server,
	content io.ReadSeeker,
	options *PostAsyncAASXPackageOptions,
) (types.IOperationHandle, error) {
	request, err := buildPostAsyncAASXPackage(ctx, server.BaseURL, content, options)
	if err != nil {
		return nil, err
	}

	response, err := exchange.Do(server, request)
	if err != nil {
		return nil, err
	}

	return parsePostAsyncAASXPackage(response)
}

func buildPostAsyncAASXPackage(
	ctx context.Context, baseURL string, content io.ReadSeeker, options *PostAsyncAASXPackageOptions,
) (*http.Request, error) {
	if options == nil {
		options = &PostAsyncAASXPackageOptions{}
	}
	return newUploadRequest(
		ctx, http.MethodPost, exchange.URL(baseURL, "/packages-async", ""),
		content, options.AASIDs, options.FileName,
	)
}

func parsePostAsyncAASXPackage(response *http.Response) (types.IOperationHandle, error) {
	if err := exchange.Expect(response, http.StatusAccepted); err != nil {
		return nil, err
	}
	return jsonbody.Parse(response, jsonization.OperationHandleFromJsonable)
}

// GetAASXAsyncStatus gets the status of the asynchronous upload with the
// given handle, as [PostAsyncAASXPackage] gave it.
//
// The server redirects to the result once the upload is finished. The client
// follows the redirect, but only to the origin of the server, since it sends
// the same headers, including the credentials; a redirect to another origin
// gives a [*client.UnexpectedResponseError]. Either way, the ExecutionState
// of the status tells whether the upload is running, completed or failed.
//
// Implements GetAasxAsyncStatus: GET /packages-async/status/{handleId}
func GetAASXAsyncStatus(
	ctx context.Context,
	server client.Server,
	handleID string,
) (types.IBaseOperationResult, error) {
	request, err := buildGetAASXAsyncStatus(ctx, server.BaseURL, handleID)
	if err != nil {
		return nil, err
	}

	response, err := exchange.DoWithCheckRedirect(server, request, invocation.CheckRedirect(server.BaseURL))
	if err != nil {
		return nil, err
	}

	return parseGetAASXAsyncStatus(response)
}

func buildGetAASXAsyncStatus(
	ctx context.Context, baseURL string, handleID string,
) (*http.Request, error) {
	segment, err := handleSegment(handleID)
	if err != nil {
		return nil, err
	}
	return jsonbody.NewRequest(
		ctx, http.MethodGet,
		exchange.URL(baseURL, "/packages-async/status/"+segment, ""),
		nil,
	)
}

func parseGetAASXAsyncStatus(response *http.Response) (types.IBaseOperationResult, error) {
	return invocation.ParseStatus(response)
}

// GetAASXAsyncResult gets the result of the finished asynchronous upload
// with the given handle, as [PostAsyncAASXPackage] gave it.
//
// A failed upload is a result with the ExecutionState
// types.ExecutionStateFailed, not an error.
//
// Implements GetAasxAsyncResult: GET /packages-async/result/{handleId}
func GetAASXAsyncResult(
	ctx context.Context,
	server client.Server,
	handleID string,
) (types.IBaseOperationResult, error) {
	request, err := buildGetAASXAsyncResult(ctx, server.BaseURL, handleID)
	if err != nil {
		return nil, err
	}

	response, err := exchange.Do(server, request)
	if err != nil {
		return nil, err
	}

	return parseGetAASXAsyncResult(response)
}

func buildGetAASXAsyncResult(
	ctx context.Context, baseURL string, handleID string,
) (*http.Request, error) {
	segment, err := handleSegment(handleID)
	if err != nil {
		return nil, err
	}
	return jsonbody.NewRequest(
		ctx, http.MethodGet,
		exchange.URL(baseURL, "/packages-async/result/"+segment, ""),
		nil,
	)
}

func parseGetAASXAsyncResult(response *http.Response) (types.IBaseOperationResult, error) {
	if err := exchange.Expect(response, http.StatusOK); err != nil {
		return nil, err
	}
	return jsonbody.Parse(response, jsonization.BaseOperationResultFromJsonable)
}
