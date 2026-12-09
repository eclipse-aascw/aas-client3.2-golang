// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package submodelregistry

import (
	"context"

	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	"github.com/eclipse-aascw/aas-client3.2-golang/submodelregistry"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/internal/check"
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
	c := check.Begin(ctx, server, "submodelregistry.BulkPostSubmodel")
	c.Require(len(submodelDescriptors) > 0, "a bulk request needs at least one descriptor")
	for _, descriptor := range submodelDescriptors {
		c.Valid("submodelDescriptors", descriptor)
	}
	check.Freeze(c, "submodelDescriptors", submodelDescriptors...)
	return check.Do(c, func(s client.Server) (types.IOperationHandle, error) {
		return submodelregistry.BulkPostSubmodel(ctx, s, submodelDescriptors)
	}, func(x *check.Exchange, got types.IOperationHandle) {
		c.BulkStatusLocation(x)
		c.Verifies("handle", got)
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
func BulkPutSubmodelDescriptorsByID(
	ctx context.Context,
	server client.Server,
	submodelDescriptors []types.ISubmodelDescriptor,
) (types.IOperationHandle, error) {
	c := check.Begin(ctx, server, "submodelregistry.BulkPutSubmodelDescriptorsByID")
	c.Require(len(submodelDescriptors) > 0, "a bulk request needs at least one descriptor")
	for _, descriptor := range submodelDescriptors {
		c.Valid("submodelDescriptors", descriptor)
	}
	check.Freeze(c, "submodelDescriptors", submodelDescriptors...)
	return check.Do(c, func(s client.Server) (types.IOperationHandle, error) {
		return submodelregistry.BulkPutSubmodelDescriptorsByID(ctx, s, submodelDescriptors)
	}, func(x *check.Exchange, got types.IOperationHandle) {
		c.BulkStatusLocation(x)
		c.Verifies("handle", got)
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
func BulkDeleteSubmodelDescriptorsByID(
	ctx context.Context,
	server client.Server,
	submodelIdentifiers []string,
) (types.IOperationHandle, error) {
	c := check.Begin(ctx, server, "submodelregistry.BulkDeleteSubmodelDescriptorsByID")
	c.Require(len(submodelIdentifiers) > 0, "a bulk request needs at least one identifier")
	c.Identifiers("submodelIdentifiers", submodelIdentifiers...)
	return check.Do(c, func(s client.Server) (types.IOperationHandle, error) {
		return submodelregistry.BulkDeleteSubmodelDescriptorsByID(ctx, s, submodelIdentifiers)
	}, func(x *check.Exchange, got types.IOperationHandle) {
		c.BulkStatusLocation(x)
		c.Verifies("handle", got)
	})
}
