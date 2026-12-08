// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package submodel

import (
	"context"

	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/internal/snapshot"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/sequential/internal/effect"
	base "github.com/eclipse-aascw/aas-client3.2-golang/testingclient/submodel"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

// GetSubmodelOptions are the optional parameters of [GetSubmodel].
type GetSubmodelOptions = base.GetSubmodelOptions

// GetSubmodel gets the submodel.
//
// Implements GetSubmodel: GET /submodel
func GetSubmodel(
	ctx context.Context,
	server client.Server,
	options *GetSubmodelOptions,
) (types.ISubmodel, error) {
	return base.GetSubmodel(ctx, server, options)
}

// PutSubmodel replaces the submodel.
//
// Unlike in a repository, the submodel can only be replaced, not created, so
// the server responds only with 204.
//
// Implements PutSubmodel: PUT /submodel
//
// The sequential testing client checks that the server stores the submodel as
// sent.
// The OpenAPI gives only 204 to PutSubmodel, so the submodel at the endpoint is
// always replaced, never created, and there is no status code to check.
func PutSubmodel(
	ctx context.Context,
	server client.Server,
	submodel types.ISubmodel,
) error {
	return effect.RunNone(server, "submodel.PutSubmodel", storedSubmodel(ctx, server), func(s client.Server) error {
		return base.PutSubmodel(ctx, s, submodel)
	}, func(c *effect.Call, before, after snapshot.State[types.ISubmodel]) {
		c.Ensure(snapshot.Same(submodel, after.Value), "The server stores the submodel as sent")
	})
}

// PatchSubmodel updates the submodel with the attributes set in submodel.
//
// Implements PatchSubmodel: PATCH /submodel
//
// The sequential testing client checks that the submodel still exists; Part 2
// does not say how a patch merges with the stored submodel.
func PatchSubmodel(
	ctx context.Context,
	server client.Server,
	submodel types.ISubmodel,
) error {
	return effect.RunNone(server, "submodel.PatchSubmodel", storedSubmodel(ctx, server), func(s client.Server) error {
		return base.PatchSubmodel(ctx, s, submodel)
	}, func(c *effect.Call, before, after snapshot.State[types.ISubmodel]) {
		c.Ensure(after.Exists, "The patched submodel still exists")
	})
}

// GetSubmodelMetadata gets the metadata of the submodel.
//
// Implements GetSubmodel-Metadata: GET /submodel/$metadata
func GetSubmodelMetadata(
	ctx context.Context,
	server client.Server,
) (types.ISubmodelMetadata, error) {
	return base.GetSubmodelMetadata(ctx, server)
}

// PatchSubmodelMetadata updates the metadata of the submodel.
//
// Implements PatchSubmodel-Metadata: PATCH /submodel/$metadata
//
// The sequential testing client checks that the submodel elements stay as they
// were.
func PatchSubmodelMetadata(
	ctx context.Context,
	server client.Server,
	submodelMetadata types.ISubmodelMetadata,
) error {
	return effect.RunNone(server, "submodel.PatchSubmodelMetadata", storedSubmodel(ctx, server), func(s client.Server) error {
		return base.PatchSubmodelMetadata(ctx, s, submodelMetadata)
	}, func(c *effect.Call, before, after snapshot.State[types.ISubmodel]) {
		c.Ensure(snapshot.MetadataPatched(before.Value, after.Value, nil), "The patch of the metadata leaves the submodel elements as they were")
	})
}

// GetSubmodelValueOnlyOptions are the optional parameters of
// [GetSubmodelValueOnly].
type GetSubmodelValueOnlyOptions = base.GetSubmodelValueOnlyOptions

// GetSubmodelValueOnly gets the ValueOnly serialization of the submodel, a
// JSON object keyed by the ID-shorts of its elements.
//
// Implements GetSubmodel-ValueOnly: GET /submodel/$value
func GetSubmodelValueOnly(
	ctx context.Context,
	server client.Server,
	options *GetSubmodelValueOnlyOptions,
) (types.JsonObject, error) {
	return base.GetSubmodelValueOnly(ctx, server, options)
}

// PatchSubmodelValueOnly updates the values of the submodel.
//
// The client sends the ValueOnly serialization of submodel; its elements
// without a value, such as operations, are left out.
//
// Implements PatchSubmodel-ValueOnly: PATCH /submodel/$value
//
// The sequential testing client checks that the values are stored, and nothing
// else changes.
func PatchSubmodelValueOnly(
	ctx context.Context,
	server client.Server,
	submodel types.ISubmodel,
) error {
	return effect.RunNone(server, "submodel.PatchSubmodelValueOnly", storedSubmodel(ctx, server), func(s client.Server) error {
		return base.PatchSubmodelValueOnly(ctx, s, submodel)
	}, func(c *effect.Call, before, after snapshot.State[types.ISubmodel]) {
		c.Ensure(snapshot.ValuesPatched(before.Value, after.Value, nil), "The patch of the values changes nothing but the values")
		c.Ensure(snapshot.ValuesStored(submodel, after.Value, nil), "The normal view of the submodel gives back the values which were patched")
	})
}

// GetSubmodelReference gets a reference to the submodel.
//
// Implements GetSubmodel-Reference: GET /submodel/$reference
func GetSubmodelReference(
	ctx context.Context,
	server client.Server,
) (types.IReference, error) {
	return base.GetSubmodelReference(ctx, server)
}

// GetSubmodelPathOptions are the optional parameters of [GetSubmodelPath].
type GetSubmodelPathOptions = base.GetSubmodelPathOptions

// GetSubmodelPath gets the ID-short paths of the elements of the submodel.
//
// Implements GetSubmodel-Path: GET /submodel/$path
func GetSubmodelPath(
	ctx context.Context,
	server client.Server,
	options *GetSubmodelPathOptions,
) ([]string, error) {
	return base.GetSubmodelPath(ctx, server, options)
}
