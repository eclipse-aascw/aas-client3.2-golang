// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package submodelregistry

import (
	"context"

	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/internal/progress"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/sequential/internal/effect"
	base "github.com/eclipse-aascw/aas-client3.2-golang/testingclient/submodelregistry"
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
//
// The sequential testing client checks the effect once the status or the result
// of the bulk operation first tells its outcome (see package asyncbulk of the
// sequential testing client): a successful bulk operation stored all the descriptors as sent, and a failed one
// left all of them as they were. A rejected request must not change them either.
func BulkPostSubmodel(
	ctx context.Context,
	server client.Server,
	submodelDescriptors []types.ISubmodelDescriptor,
) (types.IOperationHandle, error) {
	return effect.Submit(server, "submodelregistry.BulkPostSubmodel", "bulk", func() (progress.Effect, error) {
		return storedDescriptors(ctx, server, submodelDescriptors)
	}, func() (types.IOperationHandle, error) {
		return base.BulkPostSubmodel(ctx, server, submodelDescriptors)
	})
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
//
// The sequential testing client checks the effect once the status or the result
// of the bulk operation first tells its outcome (see package asyncbulk of the
// sequential testing client): a successful bulk operation stored all the descriptors as sent, and a failed one
// left all of them as they were. A rejected request must not change them either.
func BulkPutSubmodelDescriptorsByID(
	ctx context.Context,
	server client.Server,
	submodelDescriptors []types.ISubmodelDescriptor,
) (types.IOperationHandle, error) {
	return effect.Submit(server, "submodelregistry.BulkPutSubmodelDescriptorsByID", "bulk", func() (progress.Effect, error) {
		return storedDescriptors(ctx, server, submodelDescriptors)
	}, func() (types.IOperationHandle, error) {
		return base.BulkPutSubmodelDescriptorsByID(ctx, server, submodelDescriptors)
	})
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
//
// The sequential testing client checks the effect once the status or the result
// of the bulk operation first tells its outcome (see package asyncbulk of the
// sequential testing client): a successful bulk operation deleted all the descriptors, and a failed one
// left all of them as they were. A rejected request must not change them either.
func BulkDeleteSubmodelDescriptorsByID(
	ctx context.Context,
	server client.Server,
	submodelIdentifiers []string,
) (types.IOperationHandle, error) {
	return effect.Submit(server, "submodelregistry.BulkDeleteSubmodelDescriptorsByID", "bulk", func() (progress.Effect, error) {
		return deletedDescriptors(ctx, server, submodelIdentifiers)
	}, func() (types.IOperationHandle, error) {
		return base.BulkDeleteSubmodelDescriptorsByID(ctx, server, submodelIdentifiers)
	})
}
