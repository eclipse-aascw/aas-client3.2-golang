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

// BulkGetAsyncResult gets the result of the finished bulk operation with
// the handle.
//
// A bulk operation is atomic: either all of its items are processed, or none
// of them. Hence a successful result has no content, and the function returns
// nil. A failed bulk operation gives a [*client.HTTPError] matching
// [client.ErrBadRequest], whose Result gives the messages of the server.
//
// The server may delete the result once it has been fetched, or after a
// while, and then gives an error matching [client.ErrNotFound].
//
// Implements BulkGetAsyncResult: GET /bulk/result/{handleId}
//
// The sequential testing client checks that the outcome of a finished bulk
// operation does not change, and that a result which is gone does not come back.
// For a bulk operation submitted through it, it checks the effect once the result
// tells the outcome: a successful bulk operation has its full effect, and a failed
// one none.
func BulkGetAsyncResult(
	ctx context.Context,
	server client.Server,
	handleID string,
) error {
	_, err := effect.Track(server, "asyncbulk.BulkGetAsyncResult", progress.KeyOf("bulk", server.BaseURL, handleID), struct{}{}, base.BulkGetAsyncResult(ctx, server, handleID), func(struct{}) progress.Observation {
		return progress.Observation{Stage: progress.Finished, Outcome: progress.Succeeded}
	}, true)
	return err
}
