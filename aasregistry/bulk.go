// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package aasregistry

import (
	"context"
	"net/http"

	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	"github.com/eclipse-aascw/aas-client3.2-golang/internal/bulk"
	"github.com/eclipse-aascw/aas-client3.2-golang/internal/exchange"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

// BulkPostAssetAdministrationShellDescriptor starts registering the Asset
// Administration Shells with new descriptors at once.
//
// The server processes the bulk request asynchronously. Follow its progress
// with asyncbulk.BulkGetAsyncStatus, and fetch its result with
// asyncbulk.BulkGetAsyncResult. The server may accept a bulk request which it
// later finds invalid; only the result tells.
//
// An empty slice gives an error matching [client.ErrInvalidArgument] before
// anything is sent.
//
// Implements BulkPostAssetAdministrationShellDescriptor: POST /bulk/shell-descriptors
func BulkPostAssetAdministrationShellDescriptor(
	ctx context.Context,
	server client.Server,
	assetAdministrationShellDescriptors []types.IAssetAdministrationShellDescriptor,
) (types.IOperationHandle, error) {
	request, err := buildBulkPostAssetAdministrationShellDescriptor(ctx, server.BaseURL, assetAdministrationShellDescriptors)
	if err != nil {
		return nil, err
	}

	response, err := exchange.Do(server, request)
	if err != nil {
		return nil, err
	}

	return parseBulkPostAssetAdministrationShellDescriptor(response)
}

func buildBulkPostAssetAdministrationShellDescriptor(
	ctx context.Context, baseURL string, assetAdministrationShellDescriptors []types.IAssetAdministrationShellDescriptor,
) (*http.Request, error) {
	return bulk.NewOrderedDescriptorsRequest(
		ctx, http.MethodPost, exchange.URL(baseURL, "/bulk/shell-descriptors", ""), assetAdministrationShellDescriptors,
	)
}

func parseBulkPostAssetAdministrationShellDescriptor(response *http.Response) (types.IOperationHandle, error) {
	return bulk.ParseAccepted(response)
}

// BulkPutAssetAdministrationShellDescriptorByID starts creating or replacing
// the descriptors of the Asset Administration Shells at once.
//
// The descriptors are matched to the stored ones by their identifiers. See
// [BulkPostAssetAdministrationShellDescriptor] for how to follow the bulk
// operation. An empty slice gives an error matching
// [client.ErrInvalidArgument] before anything is sent.
//
// Implements BulkPutAssetAdministrationShellDescriptorById: PUT /bulk/shell-descriptors
func BulkPutAssetAdministrationShellDescriptorByID(
	ctx context.Context,
	server client.Server,
	assetAdministrationShellDescriptors []types.IAssetAdministrationShellDescriptor,
) (types.IOperationHandle, error) {
	request, err := buildBulkPutAssetAdministrationShellDescriptorByID(ctx, server.BaseURL, assetAdministrationShellDescriptors)
	if err != nil {
		return nil, err
	}

	response, err := exchange.Do(server, request)
	if err != nil {
		return nil, err
	}

	return parseBulkPutAssetAdministrationShellDescriptorByID(response)
}

func buildBulkPutAssetAdministrationShellDescriptorByID(
	ctx context.Context, baseURL string, assetAdministrationShellDescriptors []types.IAssetAdministrationShellDescriptor,
) (*http.Request, error) {
	return bulk.NewOrderedDescriptorsRequest(
		ctx, http.MethodPut, exchange.URL(baseURL, "/bulk/shell-descriptors", ""), assetAdministrationShellDescriptors,
	)
}

func parseBulkPutAssetAdministrationShellDescriptorByID(response *http.Response) (types.IOperationHandle, error) {
	return bulk.ParseAccepted(response)
}

// BulkDeleteAssetAdministrationShellDescriptorByID starts de-registering the
// Asset Administration Shells with the identifiers at once.
//
// The identifiers are sent in the body as they are, not encoded in base64url,
// as a JSON array of strings, as the OpenAPI requires. See
// [BulkPostAssetAdministrationShellDescriptor] for how to follow the bulk
// operation. An empty slice gives an error matching
// [client.ErrInvalidArgument] before anything is sent.
//
// Implements BulkDeleteAssetAdministrationShellDescriptorById: DELETE /bulk/shell-descriptors
func BulkDeleteAssetAdministrationShellDescriptorByID(
	ctx context.Context,
	server client.Server,
	aasIdentifiers []string,
) (types.IOperationHandle, error) {
	request, err := buildBulkDeleteAssetAdministrationShellDescriptorByID(ctx, server.BaseURL, aasIdentifiers)
	if err != nil {
		return nil, err
	}

	response, err := exchange.Do(server, request)
	if err != nil {
		return nil, err
	}

	return parseBulkDeleteAssetAdministrationShellDescriptorByID(response)
}

func buildBulkDeleteAssetAdministrationShellDescriptorByID(
	ctx context.Context, baseURL string, aasIdentifiers []string,
) (*http.Request, error) {
	return bulk.NewIdentifiersRequest(ctx, exchange.URL(baseURL, "/bulk/shell-descriptors", ""), aasIdentifiers)
}

func parseBulkDeleteAssetAdministrationShellDescriptorByID(response *http.Response) (types.IOperationHandle, error) {
	return bulk.ParseAccepted(response)
}
