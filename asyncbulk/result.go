// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package asyncbulk

import (
	"context"
	"net/http"

	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	"github.com/eclipse-aascw/aas-client3.2-golang/internal/bulk"
	"github.com/eclipse-aascw/aas-client3.2-golang/internal/exchange"
	"github.com/eclipse-aascw/aas-client3.2-golang/internal/invocation"
	"github.com/eclipse-aascw/aas-client3.2-golang/internal/jsonbody"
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
	request, err := buildBulkGetAsyncResult(ctx, server.BaseURL, handleID)
	if err != nil {
		return err
	}

	response, err := exchange.Do(server, request)
	if err != nil {
		return err
	}

	return parseBulkGetAsyncResult(response)
}

func buildBulkGetAsyncResult(ctx context.Context, baseURL string, handleID string) (*http.Request, error) {
	handle, err := invocation.EncodeHandleID(handleID)
	if err != nil {
		return nil, err
	}
	return jsonbody.NewRequest(
		ctx, http.MethodGet, exchange.URL(baseURL, bulk.ResultSegment+handle, ""), nil,
	)
}

func parseBulkGetAsyncResult(response *http.Response) error {
	return exchange.Expect(response, http.StatusNoContent)
}
