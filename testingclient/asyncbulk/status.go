// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package asyncbulk

import (
	"context"

	"github.com/eclipse-aascw/aas-client3.2-golang/asyncbulk"
	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/internal/check"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

// BulkGetAsyncStatus gets the status of the bulk operation with the handle.
//
// While the bulk operation runs, the server gives its status, and possibly
// how long to wait before asking again. Once it is finished, the server
// redirects to the result, and the status is [BulkStatus.Finished]; fetch
// the result with [BulkGetAsyncResult] to learn whether it succeeded.
//
// The client does not follow the redirect, since the server may delete the
// result once it has been fetched. The *http.Client of the server is not
// modified: the request is sent with a shallow copy of it.
//
// Implements BulkGetAsyncStatus: GET /bulk/status/{handleId}
func BulkGetAsyncStatus(
	ctx context.Context,
	server client.Server,
	handleID string,
) (*BulkStatus, error) {
	c := check.Begin(ctx, server, "asyncbulk.BulkGetAsyncStatus")
	c.PathSegment("handleID", handleID)
	return check.Do(c, func(s client.Server) (*BulkStatus, error) {
		return asyncbulk.BulkGetAsyncStatus(ctx, s, handleID)
	}, func(x *check.Exchange, got *BulkStatus) {
		if !got.Finished() {
			c.JSON(x)
		}
		c.Verifies("status", got.Running)
		c.Ensure(got.Finished() || got.Running.ExecutionState() == types.ExecutionStateRunning,
			"the status endpoint gives the status only while the bulk operation runs, "+
				"and redirects to the result afterwards")
		if got.Finished() {
			c.RedirectsToTheBulkResult(x, handleID)
		}
	})
}
