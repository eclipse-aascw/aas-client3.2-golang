// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package bulk

import (
	"context"
	"net/http"

	"github.com/eclipse-aascw/aas-client3.2-golang/internal/exchange"
	"github.com/eclipse-aascw/aas-client3.2-golang/internal/jsonbody"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

// NewOrderedDescriptorsRequest is [NewDescriptorsRequest] which also refuses
// nil descriptors, and writes the properties of the submodel descriptors in
// the order of aas-core3.2 (see jsonbody.NewDescriptorRequest).
//
// An empty slice or a nil descriptor gives an error matching
// client.ErrInvalidArgument.
func NewOrderedDescriptorsRequest[T types.IClass](
	ctx context.Context, method string, url string, descriptors []T,
) (*http.Request, error) {
	if len(descriptors) == 0 {
		return nil, exchange.InvalidArgument(
			"expected at least one descriptor in a bulk request, but got none",
		)
	}
	return jsonbody.NewArrayRequest(ctx, method, url, descriptors, "descriptor")
}
