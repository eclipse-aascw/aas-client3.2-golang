// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package asyncbulk

import (
	"context"

	"github.com/eclipse-aascw/aas-client3.2-golang/asyncbulk"
	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/internal/check"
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
func BulkGetAsyncResult(
	ctx context.Context,
	server client.Server,
	handleID string,
) error {
	c := check.Begin(ctx, server, "asyncbulk.BulkGetAsyncResult")
	c.PathSegment("handleID", handleID)
	return check.DoNone(c, func(s client.Server) error {
		return asyncbulk.BulkGetAsyncResult(ctx, s, handleID)
	}, nil)
}
