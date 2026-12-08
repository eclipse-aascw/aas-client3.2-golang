// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package asyncbulk

import (
	"context"

	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	base "github.com/eclipse-aascw/aas-client3.2-golang/testingclient/asyncbulk"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/internal/progress"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/sequential/internal/effect"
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
//
// The sequential testing client checks that the status moves only forward, and,
// for a bulk operation submitted through it, the effect once the status tells the
// outcome.
func BulkGetAsyncStatus(
	ctx context.Context,
	server client.Server,
	handleID string,
) (*BulkStatus, error) {
	got, err := base.BulkGetAsyncStatus(ctx, server, handleID)
	return effect.Track(server, "asyncbulk.BulkGetAsyncStatus", progress.KeyOf("bulk", server.BaseURL, handleID), got, err, progress.OfBulkStatus, false)
}
