// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

// Package bulk builds the requests of the bulk operations of the registries,
// and parses their acceptance.
//
// A bulk request sends a JSON array of at least one item: the descriptors to
// be created or replaced, or the identifiers of the descriptors to be
// deleted. The server accepts it with 202, and the header Location points to
// the status endpoint /bulk/status/{handleId}; the handle is taken from it as
// for the invocations of operations.
package bulk

import (
	"context"
	"net/http"

	"github.com/eclipse-aascw/aas-client3.2-golang/internal/exchange"
	"github.com/eclipse-aascw/aas-client3.2-golang/internal/invocation"
	"github.com/eclipse-aascw/aas-client3.2-golang/internal/jsonbody"
	"github.com/eclipse-aascw/aas-core3.2-golang/jsonization"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

// StatusSegment is the path segment of the status endpoint, followed by the
// handle.
const StatusSegment = "/bulk/status/"

// ResultSegment is the path segment of the result endpoint, followed by the
// handle.
const ResultSegment = "/bulk/result/"

// NewDescriptorsRequest builds the bulk request which sends the descriptors
// as a JSON array.
//
// An empty slice gives an error matching client.ErrInvalidArgument, since
// the OpenAPI requires at least one item.
func NewDescriptorsRequest[T types.IClass](
	ctx context.Context, method string, url string, descriptors []T,
) (*http.Request, error) {
	if len(descriptors) == 0 {
		return nil, exchange.InvalidArgument(
			"expected at least one descriptor in a bulk request, but got none",
		)
	}

	items := make([]any, len(descriptors))
	for i, descriptor := range descriptors {
		jsonable, err := jsonization.ToJsonable(descriptor)
		if err != nil {
			return nil, exchange.InvalidArgument(
				"the descriptor at index %d can not be serialized to JSON: %v", i, err,
			)
		}
		items[i] = jsonable
	}

	body, err := jsonbody.Marshal(items, false)
	if err != nil {
		return nil, exchange.InvalidArgument("the descriptors can not be serialized to JSON: %v", err)
	}

	return jsonbody.NewRequest(ctx, method, url, body)
}

// NewIdentifiersRequest builds the bulk request which deletes the
// descriptors with the identifiers.
//
// The identifiers are sent as they are, as a JSON array of strings, not
// encoded in base64url, since they are in the body. An empty slice gives an
// error matching client.ErrInvalidArgument.
func NewIdentifiersRequest(ctx context.Context, url string, identifiers []string) (*http.Request, error) {
	if len(identifiers) == 0 {
		return nil, exchange.InvalidArgument(
			"expected at least one identifier in a bulk request, but got none",
		)
	}

	items := make([]any, len(identifiers))
	for i, identifier := range identifiers {
		items[i] = identifier
	}

	body, err := jsonbody.Marshal(items, false)
	if err != nil {
		return nil, err
	}

	return jsonbody.NewRequest(ctx, http.MethodDelete, url, body)
}

// ParseAccepted parses the acceptance of a bulk request, and gives the handle
// from its Location.
func ParseAccepted(response *http.Response) (types.IOperationHandle, error) {
	return invocation.ParseAccepted(response, StatusSegment)
}
