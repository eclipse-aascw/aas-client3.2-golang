// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package aasrepository

import (
	"context"

	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	base "github.com/eclipse-aascw/aas-client3.2-golang/testingclient/aasrepository"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/internal/snapshot"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/sequential/internal/effect"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

// GetSubmodelByIDOptions are the optional parameters of [GetSubmodelByID].
type GetSubmodelByIDOptions = base.GetSubmodelByIDOptions

// GetSubmodelByID gets the submodel with the given identifier through the
// Asset Administration Shell.
//
// Implements GetSubmodelById_AasRepository: GET /shells/{aasIdentifier}/submodels/{submodelIdentifier}
func GetSubmodelByID(
	ctx context.Context,
	server client.Server,
	aasIdentifier string,
	submodelIdentifier string,
	options *GetSubmodelByIDOptions,
) (types.ISubmodel, error) {
	return base.GetSubmodelByID(ctx, server, aasIdentifier, submodelIdentifier, options)
}

// PutSubmodelByID replaces the submodel with the given identifier through
// the Asset Administration Shell, or creates it if there is none.
//
// Implements PutSubmodelById_AasRepository: PUT /shells/{aasIdentifier}/submodels/{submodelIdentifier}
//
// The sequential testing client checks that the server stores the submodel as
// sent, and answers 201 exactly if the submodel did not exist before.
func PutSubmodelByID(
	ctx context.Context,
	server client.Server,
	aasIdentifier string,
	submodelIdentifier string,
	submodel types.ISubmodel,
) error {
	return effect.RunNone(server, "aasrepository.PutSubmodelByID", storedSubmodel(ctx, server, aasIdentifier, submodelIdentifier), func(s client.Server) error {
		return base.PutSubmodelByID(ctx, s, aasIdentifier, submodelIdentifier, submodel)
	}, func(c *effect.Call, before, after snapshot.State[types.ISubmodel]) {
		c.Created(before.Exists, "submodel")
		c.Ensure(snapshot.Same(submodel, after.Value), "The server stores the submodel as sent")
	})
}

// PatchSubmodel updates the submodel with the given identifier through the
// Asset Administration Shell with the attributes set in submodel.
//
// Implements PatchSubmodel_AasRepository: PATCH /shells/{aasIdentifier}/submodels/{submodelIdentifier}
//
// The sequential testing client checks that the submodel still exists; Part 2
// does not say how a patch merges with the stored submodel.
func PatchSubmodel(
	ctx context.Context,
	server client.Server,
	aasIdentifier string,
	submodelIdentifier string,
	submodel types.ISubmodel,
) error {
	return effect.RunNone(server, "aasrepository.PatchSubmodel", storedSubmodel(ctx, server, aasIdentifier, submodelIdentifier), func(s client.Server) error {
		return base.PatchSubmodel(ctx, s, aasIdentifier, submodelIdentifier, submodel)
	}, func(c *effect.Call, before, after snapshot.State[types.ISubmodel]) {
		c.Ensure(before.Exists, "Part 2 updates an existing submodel with a patch, it does not create one")
		c.Ensure(after.Exists, "The patched submodel still exists")
	})
}

// DeleteSubmodelByID deletes the submodel with the given identifier through
// the Asset Administration Shell.
//
// Implements DeleteSubmodelById_AasRepository: DELETE /shells/{aasIdentifier}/submodels/{submodelIdentifier}
//
// The sequential testing client checks that the submodel is gone, and that the
// shell no longer refers to it.
func DeleteSubmodelByID(
	ctx context.Context,
	server client.Server,
	aasIdentifier string,
	submodelIdentifier string,
) error {
	return effect.RunNone(server, "aasrepository.DeleteSubmodelByID", storedSubmodel(ctx, server, aasIdentifier, submodelIdentifier), func(s client.Server) error {
		return base.DeleteSubmodelByID(ctx, s, aasIdentifier, submodelIdentifier)
	}, func(c *effect.Call, before, after snapshot.State[types.ISubmodel]) {
		c.Ensure(!after.Exists, "The deleted submodel is gone")
		c.Ensure(!snapshot.RefersTo(effect.Read(c, storedShell(ctx, server, aasIdentifier)).Value, submodelIdentifier),
			"The OpenAPI deletes the submodel from the shell and the repository, so the shell no longer refers to it")
	})
}

// GetSubmodelByIDMetadata gets the metadata of the submodel with the given
// identifier through the Asset Administration Shell.
//
// Implements GetSubmodelById-Metadata_AasRepository: GET /shells/{aasIdentifier}/submodels/{submodelIdentifier}/$metadata
func GetSubmodelByIDMetadata(
	ctx context.Context,
	server client.Server,
	aasIdentifier string,
	submodelIdentifier string,
) (types.ISubmodelMetadata, error) {
	return base.GetSubmodelByIDMetadata(ctx, server, aasIdentifier, submodelIdentifier)
}

// PatchSubmodelByIDMetadata updates the metadata of the submodel with the
// given identifier through the Asset Administration Shell.
//
// Implements PatchSubmodelById-Metadata_AasRepository: PATCH /shells/{aasIdentifier}/submodels/{submodelIdentifier}/$metadata
//
// The sequential testing client checks that the submodel elements stay as they
// were.
func PatchSubmodelByIDMetadata(
	ctx context.Context,
	server client.Server,
	aasIdentifier string,
	submodelIdentifier string,
	submodelMetadata types.ISubmodelMetadata,
) error {
	return effect.RunNone(server, "aasrepository.PatchSubmodelByIDMetadata", storedSubmodel(ctx, server, aasIdentifier, submodelIdentifier), func(s client.Server) error {
		return base.PatchSubmodelByIDMetadata(ctx, s, aasIdentifier, submodelIdentifier, submodelMetadata)
	}, func(c *effect.Call, before, after snapshot.State[types.ISubmodel]) {
		c.Ensure(snapshot.MetadataPatched(before.Value, after.Value, nil), "The patch of the metadata leaves the submodel elements as they were")
	})
}

// GetSubmodelByIDValueOnlyOptions are the optional parameters of
// [GetSubmodelByIDValueOnly].
type GetSubmodelByIDValueOnlyOptions = base.GetSubmodelByIDValueOnlyOptions

// GetSubmodelByIDValueOnly gets the ValueOnly serialization of the submodel
// with the given identifier through the Asset Administration Shell, a JSON
// object keyed by the ID-shorts of its elements.
//
// Implements GetSubmodelById-ValueOnly_AasRepository: GET /shells/{aasIdentifier}/submodels/{submodelIdentifier}/$value
func GetSubmodelByIDValueOnly(
	ctx context.Context,
	server client.Server,
	aasIdentifier string,
	submodelIdentifier string,
	options *GetSubmodelByIDValueOnlyOptions,
) (types.JsonObject, error) {
	return base.GetSubmodelByIDValueOnly(ctx, server, aasIdentifier, submodelIdentifier, options)
}

// PatchSubmodelByIDValueOnly updates the values of the submodel with the
// given identifier through the Asset Administration Shell.
//
// The client sends the ValueOnly serialization of submodel; its elements
// without a value, such as operations, are left out.
//
// Implements PatchSubmodelById-ValueOnly_AasRepository: PATCH /shells/{aasIdentifier}/submodels/{submodelIdentifier}/$value
//
// The sequential testing client checks that the values are stored, and nothing
// else changes.
func PatchSubmodelByIDValueOnly(
	ctx context.Context,
	server client.Server,
	aasIdentifier string,
	submodelIdentifier string,
	submodel types.ISubmodel,
) error {
	return effect.RunNone(server, "aasrepository.PatchSubmodelByIDValueOnly", storedSubmodel(ctx, server, aasIdentifier, submodelIdentifier), func(s client.Server) error {
		return base.PatchSubmodelByIDValueOnly(ctx, s, aasIdentifier, submodelIdentifier, submodel)
	}, func(c *effect.Call, before, after snapshot.State[types.ISubmodel]) {
		c.Ensure(snapshot.ValuesPatched(before.Value, after.Value, nil), "The patch of the values changes nothing but the values")
		c.Ensure(snapshot.ValuesStored(submodel, after.Value, nil), "The normal view of the submodel gives back the values which were patched")
	})
}

// GetSubmodelByIDReference gets a reference to the submodel with the given
// identifier through the Asset Administration Shell.
//
// Implements GetSubmodelById-Reference_AasRepository: GET /shells/{aasIdentifier}/submodels/{submodelIdentifier}/$reference
func GetSubmodelByIDReference(
	ctx context.Context,
	server client.Server,
	aasIdentifier string,
	submodelIdentifier string,
) (types.IReference, error) {
	return base.GetSubmodelByIDReference(ctx, server, aasIdentifier, submodelIdentifier)
}

// GetSubmodelByIDPathOptions are the optional parameters of
// [GetSubmodelByIDPath].
type GetSubmodelByIDPathOptions = base.GetSubmodelByIDPathOptions

// GetSubmodelByIDPath gets the ID-short paths of the elements of the
// submodel with the given identifier through the Asset Administration Shell.
//
// Implements GetSubmodelById-Path_AasRepository: GET /shells/{aasIdentifier}/submodels/{submodelIdentifier}/$path
func GetSubmodelByIDPath(
	ctx context.Context,
	server client.Server,
	aasIdentifier string,
	submodelIdentifier string,
	options *GetSubmodelByIDPathOptions,
) ([]string, error) {
	return base.GetSubmodelByIDPath(ctx, server, aasIdentifier, submodelIdentifier, options)
}
