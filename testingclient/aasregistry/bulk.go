// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package aasregistry

import (
	"context"

	"github.com/eclipse-aascw/aas-client3.2-golang/aasregistry"
	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/internal/check"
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
	c := check.Begin(ctx, server, "aasregistry.BulkPostAssetAdministrationShellDescriptor")
	c.Require(len(assetAdministrationShellDescriptors) > 0, "a bulk request needs at least one descriptor")
	for _, descriptor := range assetAdministrationShellDescriptors {
		c.Valid("assetAdministrationShellDescriptors", descriptor)
	}
	check.Freeze(c, "assetAdministrationShellDescriptors", assetAdministrationShellDescriptors...)
	return check.Do(c, func(s client.Server) (types.IOperationHandle, error) {
		return aasregistry.BulkPostAssetAdministrationShellDescriptor(ctx, s, assetAdministrationShellDescriptors)
	}, func(x *check.Exchange, got types.IOperationHandle) {
		c.BulkStatusLocation(x)
		c.Verifies("handle", got)
	})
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
	c := check.Begin(ctx, server, "aasregistry.BulkPutAssetAdministrationShellDescriptorByID")
	c.Require(len(assetAdministrationShellDescriptors) > 0, "a bulk request needs at least one descriptor")
	for _, descriptor := range assetAdministrationShellDescriptors {
		c.Valid("assetAdministrationShellDescriptors", descriptor)
	}
	check.Freeze(c, "assetAdministrationShellDescriptors", assetAdministrationShellDescriptors...)
	return check.Do(c, func(s client.Server) (types.IOperationHandle, error) {
		return aasregistry.BulkPutAssetAdministrationShellDescriptorByID(ctx, s, assetAdministrationShellDescriptors)
	}, func(x *check.Exchange, got types.IOperationHandle) {
		c.BulkStatusLocation(x)
		c.Verifies("handle", got)
	})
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
	c := check.Begin(ctx, server, "aasregistry.BulkDeleteAssetAdministrationShellDescriptorByID")
	c.Require(len(aasIdentifiers) > 0, "a bulk request needs at least one identifier")
	c.Identifiers("aasIdentifiers", aasIdentifiers...)
	return check.Do(c, func(s client.Server) (types.IOperationHandle, error) {
		return aasregistry.BulkDeleteAssetAdministrationShellDescriptorByID(ctx, s, aasIdentifiers)
	}, func(x *check.Exchange, got types.IOperationHandle) {
		c.BulkStatusLocation(x)
		c.Verifies("handle", got)
	})
}
