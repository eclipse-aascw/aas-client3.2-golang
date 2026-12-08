// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package aasxfileserver

import (
	"context"
	"io"

	"github.com/eclipse-aascw/aas-client3.2-golang/aasxfileserver"
	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/internal/check"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

// PostAsyncAASXPackageOptions are the optional parameters of
// [PostAsyncAASXPackage].
type PostAsyncAASXPackageOptions = aasxfileserver.PostAsyncAASXPackageOptions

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
	c := check.Begin(ctx, server, "aasxfileserver.PostAsyncAASXPackage")
	o := check.Options(options)
	c.Identifiers("options.AASIDs", o.AASIDs...)
	return check.Do(c, func(s client.Server) (types.IOperationHandle, error) {
		return aasxfileserver.PostAsyncAASXPackage(ctx, s, content, options)
	}, func(x *check.Exchange, got types.IOperationHandle) {
		c.JSON(x)
		c.Verifies("handle", got)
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
func GetAASXAsyncStatus(
	ctx context.Context,
	server client.Server,
	handleID string,
) (types.IBaseOperationResult, error) {
	c := check.Begin(ctx, server, "aasxfileserver.GetAASXAsyncStatus")
	c.Identifier("handleID", handleID)
	return check.Do(c, func(s client.Server) (types.IBaseOperationResult, error) {
		return aasxfileserver.GetAASXAsyncStatus(ctx, s, handleID)
	}, func(x *check.Exchange, got types.IBaseOperationResult) {
		c.Verifies("status", got)
	})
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
	c := check.Begin(ctx, server, "aasxfileserver.GetAASXAsyncResult")
	c.Identifier("handleID", handleID)
	return check.Do(c, func(s client.Server) (types.IBaseOperationResult, error) {
		return aasxfileserver.GetAASXAsyncResult(ctx, s, handleID)
	}, func(x *check.Exchange, got types.IBaseOperationResult) {
		c.GotOperationResult(x, got, got.ExecutionState())
	})
}
