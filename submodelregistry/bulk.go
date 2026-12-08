// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package submodelregistry

import (
	"context"
	"net/http"

	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	"github.com/eclipse-aascw/aas-client3.2-golang/internal/bulk"
	"github.com/eclipse-aascw/aas-client3.2-golang/internal/exchange"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

// BulkPostSubmodel starts registering the submodels with new descriptors at
// once.
//
// The operation ID of the OpenAPI speaks of submodels, but the operation
// creates their descriptors.
//
// The server processes the bulk request asynchronously. Follow its progress
// with asyncbulk.BulkGetAsyncStatus, and fetch its result with
// asyncbulk.BulkGetAsyncResult. The server may accept a bulk request which it
// later finds invalid; only the result tells.
//
// An empty slice gives an error matching [client.ErrInvalidArgument] before
// anything is sent.
//
// Implements BulkPostSubmodel: POST /bulk/submodel-descriptors
func BulkPostSubmodel(
	ctx context.Context,
	server client.Server,
	submodelDescriptors []types.ISubmodelDescriptor,
) (types.IOperationHandle, error) {
	request, err := buildBulkPostSubmodel(ctx, server.BaseURL, submodelDescriptors)
	if err != nil {
		return nil, err
	}

	response, err := exchange.Do(server, request)
	if err != nil {
		return nil, err
	}

	return parseBulkPostSubmodel(response)
}

func buildBulkPostSubmodel(
	ctx context.Context, baseURL string, submodelDescriptors []types.ISubmodelDescriptor,
) (*http.Request, error) {
	return bulk.NewOrderedDescriptorsRequest(
		ctx, http.MethodPost, exchange.URL(baseURL, "/bulk/submodel-descriptors", ""), submodelDescriptors,
	)
}

func parseBulkPostSubmodel(response *http.Response) (types.IOperationHandle, error) {
	return bulk.ParseAccepted(response)
}

// BulkPutSubmodelDescriptorsByID starts creating or replacing the submodel
// descriptors at once.
//
// The descriptors are matched to the stored ones by their identifiers. See
// [BulkPostSubmodel] for how to follow the bulk operation. An empty slice
// gives an error matching [client.ErrInvalidArgument] before anything is
// sent.
//
// Implements BulkPutSubmodelDescriptorsById: PUT /bulk/submodel-descriptors
func BulkPutSubmodelDescriptorsByID(
	ctx context.Context,
	server client.Server,
	submodelDescriptors []types.ISubmodelDescriptor,
) (types.IOperationHandle, error) {
	request, err := buildBulkPutSubmodelDescriptorsByID(ctx, server.BaseURL, submodelDescriptors)
	if err != nil {
		return nil, err
	}

	response, err := exchange.Do(server, request)
	if err != nil {
		return nil, err
	}

	return parseBulkPutSubmodelDescriptorsByID(response)
}

func buildBulkPutSubmodelDescriptorsByID(
	ctx context.Context, baseURL string, submodelDescriptors []types.ISubmodelDescriptor,
) (*http.Request, error) {
	return bulk.NewOrderedDescriptorsRequest(
		ctx, http.MethodPut, exchange.URL(baseURL, "/bulk/submodel-descriptors", ""), submodelDescriptors,
	)
}

func parseBulkPutSubmodelDescriptorsByID(response *http.Response) (types.IOperationHandle, error) {
	return bulk.ParseAccepted(response)
}

// BulkDeleteSubmodelDescriptorsByID starts de-registering the submodels with
// the identifiers at once.
//
// The identifiers are sent in the body as they are, not encoded in base64url.
// See [BulkPostSubmodel] for how to follow the bulk operation. An empty slice
// gives an error matching [client.ErrInvalidArgument] before anything is
// sent.
//
// Implements BulkDeleteSubmodelDescriptorsById: DELETE /bulk/submodel-descriptors
func BulkDeleteSubmodelDescriptorsByID(
	ctx context.Context,
	server client.Server,
	submodelIdentifiers []string,
) (types.IOperationHandle, error) {
	request, err := buildBulkDeleteSubmodelDescriptorsByID(ctx, server.BaseURL, submodelIdentifiers)
	if err != nil {
		return nil, err
	}

	response, err := exchange.Do(server, request)
	if err != nil {
		return nil, err
	}

	return parseBulkDeleteSubmodelDescriptorsByID(response)
}

func buildBulkDeleteSubmodelDescriptorsByID(
	ctx context.Context, baseURL string, submodelIdentifiers []string,
) (*http.Request, error) {
	return bulk.NewIdentifiersRequest(ctx, exchange.URL(baseURL, "/bulk/submodel-descriptors", ""), submodelIdentifiers)
}

func parseBulkDeleteSubmodelDescriptorsByID(response *http.Response) (types.IOperationHandle, error) {
	return bulk.ParseAccepted(response)
}
