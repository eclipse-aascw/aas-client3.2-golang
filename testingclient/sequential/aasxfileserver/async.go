// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package aasxfileserver

import (
	"context"
	"io"

	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	base "github.com/eclipse-aascw/aas-client3.2-golang/testingclient/aasxfileserver"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/internal/progress"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/sequential/internal/effect"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

// PostAsyncAASXPackageOptions are the optional parameters of
// [PostAsyncAASXPackage].
type PostAsyncAASXPackageOptions = base.PostAsyncAASXPackageOptions

// PostAsyncAASXPackage starts uploading a new AASX package, and returns as
// soon as the server accepted it, with the handle of the upload.
//
// The server processes the package asynchronously. Follow its progress with
// [GetAASXAsyncStatus], and fetch the result with [GetAASXAsyncResult]. See
// [PostAASXPackage] for how the content is sent. Unlike the asynchronous
// invocations of operations, the server gives the handle in the body.
//
// Implements PostAsyncAASXPackage: POST /packages-async
//
// The sequential testing client checks the effect once the status or the result
// of the upload first tells its outcome: a completed upload adds a package with
// the uploaded content, and a failed one adds none. It reads content once more
// before the upload, and seeks back.
func PostAsyncAASXPackage(
	ctx context.Context,
	server client.Server,
	content io.ReadSeeker,
	options *PostAsyncAASXPackageOptions,
) (types.IOperationHandle, error) {
	return effect.Submit(server, "aasxfileserver.PostAsyncAASXPackage", "aasx", func() (progress.Effect, error) {
		return uploaded(ctx, server, content)
	}, func() (types.IOperationHandle, error) {
		return base.PostAsyncAASXPackage(ctx, server, content, options)
	})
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
//
// The sequential testing client checks that the progress of the upload moves only
// forward, and, for an upload submitted through it, the effect once the status
// tells the outcome.
func GetAASXAsyncStatus(
	ctx context.Context,
	server client.Server,
	handleID string,
) (types.IBaseOperationResult, error) {
	got, err := base.GetAASXAsyncStatus(ctx, server, handleID)
	return effect.Track(server, "aasxfileserver.GetAASXAsyncStatus", progress.KeyOf("aasx", server.BaseURL, handleID), got, err, progress.OfResult, false)
}

// GetAASXAsyncResult gets the result of the finished asynchronous upload
// with the given handle, as [PostAsyncAASXPackage] gave it.
//
// A failed upload is a result with the ExecutionState
// types.ExecutionStateFailed, not an error.
//
// Implements GetAasxAsyncResult: GET /packages-async/result/{handleId}
//
// The sequential testing client checks that a finished upload keeps its outcome,
// and, for an upload submitted through it, the effect once the result tells the
// outcome.
func GetAASXAsyncResult(
	ctx context.Context,
	server client.Server,
	handleID string,
) (types.IBaseOperationResult, error) {
	got, err := base.GetAASXAsyncResult(ctx, server, handleID)
	return effect.Track(server, "aasxfileserver.GetAASXAsyncResult", progress.KeyOf("aasx", server.BaseURL, handleID), got, err, progress.OfResult, false)
}
