// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package aas

import (
	"context"

	"github.com/eclipse-aascw/aas-client3.2-golang/aas"
	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/internal/check"
	"github.com/eclipse-aascw/aas-core3.2-golang/jsonization"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

// GetSubmodelByIDOptions are the optional parameters of [GetSubmodelByID].
type GetSubmodelByIDOptions = aas.GetSubmodelByIDOptions

// GetSubmodelByID gets the submodel with the given identifier.
//
// Implements GetSubmodelById_AAS: GET /aas/submodels/{submodelIdentifier}
func GetSubmodelByID(
	ctx context.Context,
	server client.Server,
	submodelIdentifier string,
	options *GetSubmodelByIDOptions,
) (types.ISubmodel, error) {
	c := check.Begin(ctx, server, "aas.GetSubmodelByID")
	o := check.Options(options)
	c.Identifier("submodelIdentifier", submodelIdentifier)
	return check.Do(c, func(s client.Server) (types.ISubmodel, error) {
		return aas.GetSubmodelByID(ctx, s, submodelIdentifier, options)
	}, func(x *check.Exchange, got types.ISubmodel) {
		c.GotSubmodel(x, &submodelIdentifier, o.Level, o.Extent, got)
	})
}

// PutSubmodelByID replaces the submodel with the given identifier.
//
// Unlike in a repository, the submodel can only be replaced, not created, so
// the server responds only with 204.
//
// Implements PutSubmodelById_AAS: PUT /aas/submodels/{submodelIdentifier}
func PutSubmodelByID(
	ctx context.Context,
	server client.Server,
	submodelIdentifier string,
	submodel types.ISubmodel,
) error {
	c := check.Begin(ctx, server, "aas.PutSubmodelByID")
	c.Identifier("submodelIdentifier", submodelIdentifier)
	c.Valid("submodel", submodel)
	c.IdentifierOf("submodel", submodel, submodelIdentifier)
	check.Freeze(c, "submodel", submodel)
	return check.DoNone(c, func(s client.Server) error {
		return aas.PutSubmodelByID(ctx, s, submodelIdentifier, submodel)
	}, func(x *check.Exchange) {
		check.BodySameOn201(c, x, "submodel", jsonization.SubmodelFromJsonable, submodel)
	})
}

// PatchSubmodelByID updates the submodel with the given identifier with the
// attributes set in submodel.
//
// Implements PatchSubmodelById_AAS: PATCH /aas/submodels/{submodelIdentifier}
func PatchSubmodelByID(
	ctx context.Context,
	server client.Server,
	submodelIdentifier string,
	submodel types.ISubmodel,
) error {
	c := check.Begin(ctx, server, "aas.PatchSubmodelByID")
	c.Identifier("submodelIdentifier", submodelIdentifier)
	c.Valid("submodel", submodel)
	c.IdentifierOf("submodel", submodel, submodelIdentifier)
	check.Freeze(c, "submodel", submodel)
	return check.DoNone(c, func(s client.Server) error {
		return aas.PatchSubmodelByID(ctx, s, submodelIdentifier, submodel)
	}, nil)
}

// DeleteSubmodelByID deletes the submodel with the given identifier.
//
// Implements DeleteSubmodelById_AAS: DELETE /aas/submodels/{submodelIdentifier}
func DeleteSubmodelByID(
	ctx context.Context,
	server client.Server,
	submodelIdentifier string,
) error {
	c := check.Begin(ctx, server, "aas.DeleteSubmodelByID")
	c.Identifier("submodelIdentifier", submodelIdentifier)
	return check.DoNone(c, func(s client.Server) error {
		return aas.DeleteSubmodelByID(ctx, s, submodelIdentifier)
	}, nil)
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
	c := check.Begin(ctx, server, "aas.GetSubmodelByIDMetadata")
	c.Identifier("submodelIdentifier", submodelIdentifier)
	return check.Do(c, func(s client.Server) (types.ISubmodelMetadata, error) {
		return aas.GetSubmodelByIDMetadata(ctx, s, submodelIdentifier)
	}, func(x *check.Exchange, got types.ISubmodelMetadata) {
		c.GotSubmodelMetadata(x, &submodelIdentifier, got)
	})
}

// PatchSubmodeByIDMetadata updates the metadata of the submodel with the
// given identifier.
//
// The name keeps the typo of the operation ID of the specification.
//
// Implements PatchSubmodeByIdMetadata_AAS: PATCH /aas/submodels/{submodelIdentifier}/$metadata
func PatchSubmodeByIDMetadata(
	ctx context.Context,
	server client.Server,
	submodelIdentifier string,
	submodelMetadata types.ISubmodelMetadata,
) error {
	c := check.Begin(ctx, server, "aas.PatchSubmodeByIDMetadata")
	c.Identifier("submodelIdentifier", submodelIdentifier)
	c.Valid("submodelMetadata", submodelMetadata)
	c.IdentifierOf("submodelMetadata", submodelMetadata, submodelIdentifier)
	check.Freeze(c, "submodelMetadata", submodelMetadata)
	return check.DoNone(c, func(s client.Server) error {
		return aas.PatchSubmodeByIDMetadata(ctx, s, submodelIdentifier, submodelMetadata)
	}, nil)
}

// GetSubmodelByIDValueOnlyOptions are the optional parameters of
// [GetSubmodelByIDValueOnly].
type GetSubmodelByIDValueOnlyOptions = aas.GetSubmodelByIDValueOnlyOptions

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
	c := check.Begin(ctx, server, "aas.GetSubmodelByIDValueOnly")
	c.Identifier("submodelIdentifier", submodelIdentifier)
	return check.Do(c, func(s client.Server) (types.JsonObject, error) {
		return aas.GetSubmodelByIDValueOnly(ctx, s, submodelIdentifier, options)
	}, func(x *check.Exchange, got types.JsonObject) {
		c.JSON(x)
	})
}

// PatchSubmodelByIDValueOnly updates the values of the submodel with the
// given identifier.
//
// The client sends the ValueOnly serialization of submodel; its elements
// without a value, such as operations, are left out.
//
// Implements PatchSubmodelById-ValueOnly_AAS: PATCH /aas/submodels/{submodelIdentifier}/$value
func PatchSubmodelByIDValueOnly(
	ctx context.Context,
	server client.Server,
	submodelIdentifier string,
	submodel types.ISubmodel,
) error {
	c := check.Begin(ctx, server, "aas.PatchSubmodelByIDValueOnly")
	c.Identifier("submodelIdentifier", submodelIdentifier)
	c.Valid("submodel", submodel)
	c.IdentifierOf("submodel", submodel, submodelIdentifier)
	c.ValueOnlySerializable("submodel", submodel)
	check.Freeze(c, "submodel", submodel)
	return check.DoNone(c, func(s client.Server) error {
		return aas.PatchSubmodelByIDValueOnly(ctx, s, submodelIdentifier, submodel)
	}, nil)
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
	c := check.Begin(ctx, server, "aas.GetSubmodelByIDReference")
	c.Identifier("submodelIdentifier", submodelIdentifier)
	return check.Do(c, func(s client.Server) (types.IReference, error) {
		return aas.GetSubmodelByIDReference(ctx, s, submodelIdentifier)
	}, func(x *check.Exchange, got types.IReference) {
		c.GotSubmodelReference(x, &submodelIdentifier, got)
	})
}

// GetSubmodelByIDPathOptions are the optional parameters of
// [GetSubmodelByIDPath].
type GetSubmodelByIDPathOptions = aas.GetSubmodelByIDPathOptions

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
	c := check.Begin(ctx, server, "aas.GetSubmodelByIDPath")
	o := check.Options(options)
	c.Identifier("submodelIdentifier", submodelIdentifier)
	return check.Do(c, func(s client.Server) ([]string, error) {
		return aas.GetSubmodelByIDPath(ctx, s, submodelIdentifier, options)
	}, func(x *check.Exchange, got []string) {
		c.GotPaths(x, o.Level, nil, got)
	})
}
