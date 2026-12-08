// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package aasregistry

import (
	"context"

	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	base "github.com/eclipse-aascw/aas-client3.2-golang/testingclient/aasregistry"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/internal/progress"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/sequential/internal/effect"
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
//
// The sequential testing client checks the effect once the status or the result
// of the bulk operation first tells its outcome (see package asyncbulk of the
// sequential testing client): a successful bulk operation stored all the descriptors as sent, and a failed one
// left all of them as they were. A rejected request must not change them either.
func BulkPostAssetAdministrationShellDescriptor(
	ctx context.Context,
	server client.Server,
	assetAdministrationShellDescriptors []types.IAssetAdministrationShellDescriptor,
) (types.IOperationHandle, error) {
	return effect.Submit(server, "aasregistry.BulkPostAssetAdministrationShellDescriptor", "bulk", func() (progress.Effect, error) {
		return storedDescriptors(ctx, server, assetAdministrationShellDescriptors)
	}, func() (types.IOperationHandle, error) {
		return base.BulkPostAssetAdministrationShellDescriptor(ctx, server, assetAdministrationShellDescriptors)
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
//
// The sequential testing client checks the effect once the status or the result
// of the bulk operation first tells its outcome (see package asyncbulk of the
// sequential testing client): a successful bulk operation stored all the descriptors as sent, and a failed one
// left all of them as they were. A rejected request must not change them either.
func BulkPutAssetAdministrationShellDescriptorByID(
	ctx context.Context,
	server client.Server,
	assetAdministrationShellDescriptors []types.IAssetAdministrationShellDescriptor,
) (types.IOperationHandle, error) {
	return effect.Submit(server, "aasregistry.BulkPutAssetAdministrationShellDescriptorByID", "bulk", func() (progress.Effect, error) {
		return storedDescriptors(ctx, server, assetAdministrationShellDescriptors)
	}, func() (types.IOperationHandle, error) {
		return base.BulkPutAssetAdministrationShellDescriptorByID(ctx, server, assetAdministrationShellDescriptors)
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
//
// The sequential testing client checks the effect once the status or the result
// of the bulk operation first tells its outcome (see package asyncbulk of the
// sequential testing client): a successful bulk operation deleted all the descriptors, and a failed one
// left all of them as they were. A rejected request must not change them either.
func BulkDeleteAssetAdministrationShellDescriptorByID(
	ctx context.Context,
	server client.Server,
	aasIdentifiers []string,
) (types.IOperationHandle, error) {
	return effect.Submit(server, "aasregistry.BulkDeleteAssetAdministrationShellDescriptorByID", "bulk", func() (progress.Effect, error) {
		return deletedDescriptors(ctx, server, aasIdentifiers)
	}, func() (types.IOperationHandle, error) {
		return base.BulkDeleteAssetAdministrationShellDescriptorByID(ctx, server, aasIdentifiers)
	})
}
