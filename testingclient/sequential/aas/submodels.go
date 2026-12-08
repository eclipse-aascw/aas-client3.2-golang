// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package aas

import (
	"context"

	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	base "github.com/eclipse-aascw/aas-client3.2-golang/testingclient/aas"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/sequential/internal/effect"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

// GetSubmodelByIDOptions are the optional parameters of [GetSubmodelByID].
type GetSubmodelByIDOptions = base.GetSubmodelByIDOptions

// GetSubmodelByID gets the submodel with the given identifier.
//
// Implements GetSubmodelById_AAS: GET /aas/submodels/{submodelIdentifier}
func GetSubmodelByID(
	ctx context.Context,
	server client.Server,
	submodelIdentifier string,
	options *GetSubmodelByIDOptions,
) (types.ISubmodel, error) {
	return base.GetSubmodelByID(ctx, server, submodelIdentifier, options)
}

// PutSubmodelByID replaces the submodel with the given identifier.
//
// Unlike in a repository, the submodel can only be replaced, not created, so
// the server responds only with 204.
//
// Implements PutSubmodelById_AAS: PUT /aas/submodels/{submodelIdentifier}
//
// The sequential testing client checks that the server stores the submodel as
// sent.
// The OpenAPI gives only 204 to this operation, so whether the server created the
// submodel is not checked.
func PutSubmodelByID(
	ctx context.Context,
	server client.Server,
	submodelIdentifier string,
	submodel types.ISubmodel,
) error {
	return effect.RunNone(server, "aas.PutSubmodelByID", storedSubmodel(ctx, server, submodelIdentifier), func(s client.Server) error {
		return base.PutSubmodelByID(ctx, s, submodelIdentifier, submodel)
	}, effect.SubmodelReplaced(submodel))
}

// PatchSubmodelByID updates the submodel with the given identifier with the
// attributes set in submodel.
//
// Implements PatchSubmodelById_AAS: PATCH /aas/submodels/{submodelIdentifier}
//
// The sequential testing client checks that the submodel still exists; Part 2
// does not say how a patch merges with the stored submodel.
func PatchSubmodelByID(
	ctx context.Context,
	server client.Server,
	submodelIdentifier string,
	submodel types.ISubmodel,
) error {
	return effect.RunNone(server, "aas.PatchSubmodelByID", storedSubmodel(ctx, server, submodelIdentifier), func(s client.Server) error {
		return base.PatchSubmodelByID(ctx, s, submodelIdentifier, submodel)
	}, effect.SubmodelPatched)
}

// DeleteSubmodelByID deletes the submodel with the given identifier.
//
// Implements DeleteSubmodelById_AAS: DELETE /aas/submodels/{submodelIdentifier}
//
// The sequential testing client checks that the submodel is gone. Part 2 does not say whether
// the reference of the shell to the submodel goes as well, so it is not checked.
func DeleteSubmodelByID(
	ctx context.Context,
	server client.Server,
	submodelIdentifier string,
) error {
	return effect.RunNone(server, "aas.DeleteSubmodelByID", storedSubmodel(ctx, server, submodelIdentifier), func(s client.Server) error {
		return base.DeleteSubmodelByID(ctx, s, submodelIdentifier)
	}, effect.SubmodelDeleted)
}

// GetSubmodelByIDMetadata gets the metadata of the submodel with the given
// identifier.
//
// Implements GetSubmodelById-Metadata_AAS: GET /aas/submodels/{submodelIdentifier}/$metadata
func GetSubmodelByIDMetadata(
	ctx context.Context,
	server client.Server,
	submodelIdentifier string,
) (types.ISubmodelMetadata, error) {
	return base.GetSubmodelByIDMetadata(ctx, server, submodelIdentifier)
}

// PatchSubmodeByIDMetadata updates the metadata of the submodel with the
// given identifier.
//
// The name keeps the typo of the operation ID of the specification.
//
// Implements PatchSubmodeByIdMetadata_AAS: PATCH /aas/submodels/{submodelIdentifier}/$metadata
//
// The sequential testing client checks that the submodel elements stay as they
// were.
func PatchSubmodeByIDMetadata(
	ctx context.Context,
	server client.Server,
	submodelIdentifier string,
	submodelMetadata types.ISubmodelMetadata,
) error {
	return effect.RunNone(server, "aas.PatchSubmodeByIDMetadata", storedSubmodel(ctx, server, submodelIdentifier), func(s client.Server) error {
		return base.PatchSubmodeByIDMetadata(ctx, s, submodelIdentifier, submodelMetadata)
	}, effect.SubmodelMetadataPatched)
}

// GetSubmodelByIDValueOnlyOptions are the optional parameters of
// [GetSubmodelByIDValueOnly].
type GetSubmodelByIDValueOnlyOptions = base.GetSubmodelByIDValueOnlyOptions

// GetSubmodelByIDValueOnly gets the ValueOnly serialization of the submodel
// with the given identifier, a JSON object keyed by the ID-shorts of its
// elements.
//
// Implements GetSubmodelById-ValueOnly_AAS: GET /aas/submodels/{submodelIdentifier}/$value
func GetSubmodelByIDValueOnly(
	ctx context.Context,
	server client.Server,
	submodelIdentifier string,
	options *GetSubmodelByIDValueOnlyOptions,
) (types.JsonObject, error) {
	return base.GetSubmodelByIDValueOnly(ctx, server, submodelIdentifier, options)
}

// PatchSubmodelByIDValueOnly updates the values of the submodel with the
// given identifier.
//
// The client sends the ValueOnly serialization of submodel; its elements
// without a value, such as operations, are left out.
//
// Implements PatchSubmodelById-ValueOnly_AAS: PATCH /aas/submodels/{submodelIdentifier}/$value
//
// The sequential testing client checks that the values are stored, and nothing
// else changes.
func PatchSubmodelByIDValueOnly(
	ctx context.Context,
	server client.Server,
	submodelIdentifier string,
	submodel types.ISubmodel,
) error {
	return effect.RunNone(server, "aas.PatchSubmodelByIDValueOnly", storedSubmodel(ctx, server, submodelIdentifier), func(s client.Server) error {
		return base.PatchSubmodelByIDValueOnly(ctx, s, submodelIdentifier, submodel)
	}, effect.SubmodelValuesPatched(submodel))
}

// GetSubmodelByIDReference gets a reference to the submodel with the given
// identifier.
//
// Implements GetSubmodelById-Reference_AAS: GET /aas/submodels/{submodelIdentifier}/$reference
func GetSubmodelByIDReference(
	ctx context.Context,
	server client.Server,
	submodelIdentifier string,
) (types.IReference, error) {
	return base.GetSubmodelByIDReference(ctx, server, submodelIdentifier)
}

// GetSubmodelByIDPathOptions are the optional parameters of
// [GetSubmodelByIDPath].
type GetSubmodelByIDPathOptions = base.GetSubmodelByIDPathOptions

// GetSubmodelByIDPath gets the ID-short paths of the elements of the
// submodel with the given identifier.
//
// Implements GetSubmodelById-Path_AAS: GET /aas/submodels/{submodelIdentifier}/$path
func GetSubmodelByIDPath(
	ctx context.Context,
	server client.Server,
	submodelIdentifier string,
	options *GetSubmodelByIDPathOptions,
) ([]string, error) {
	return base.GetSubmodelByIDPath(ctx, server, submodelIdentifier, options)
}
