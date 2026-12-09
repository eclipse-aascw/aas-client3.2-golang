// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package aasrepository

import (
	"context"

	"github.com/eclipse-aascw/aas-client3.2-golang/aasrepository"
	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/internal/check"
	"github.com/eclipse-aascw/aas-core3.2-golang/jsonization"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

// GetSubmodelByIDOptions are the optional parameters of [GetSubmodelByID].
type GetSubmodelByIDOptions = aasrepository.GetSubmodelByIDOptions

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
	c := check.Begin(ctx, server, "aasrepository.GetSubmodelByID")
	o := check.Options(options)
	c.Identifier("aasIdentifier", aasIdentifier)
	c.Identifier("submodelIdentifier", submodelIdentifier)
	return check.Do(c, func(s client.Server) (types.ISubmodel, error) {
		return aasrepository.GetSubmodelByID(ctx, s, aasIdentifier, submodelIdentifier, options)
	}, func(x *check.Exchange, got types.ISubmodel) {
		c.GotSubmodel(x, &submodelIdentifier, o.Level, o.Extent, got)
	})
}

// PutSubmodelByID replaces the submodel with the given identifier through
// the Asset Administration Shell, or creates it if there is none.
//
// Implements PutSubmodelById_AasRepository: PUT /shells/{aasIdentifier}/submodels/{submodelIdentifier}
func PutSubmodelByID(
	ctx context.Context,
	server client.Server,
	aasIdentifier string,
	submodelIdentifier string,
	submodel types.ISubmodel,
) error {
	c := check.Begin(ctx, server, "aasrepository.PutSubmodelByID")
	c.Identifier("aasIdentifier", aasIdentifier)
	c.Identifier("submodelIdentifier", submodelIdentifier)
	c.Valid("submodel", submodel)
	c.IdentifierOf("submodel", submodel, submodelIdentifier)
	check.Freeze(c, "submodel", submodel)
	return check.DoNone(c, func(s client.Server) error {
		return aasrepository.PutSubmodelByID(ctx, s, aasIdentifier, submodelIdentifier, submodel)
	}, func(x *check.Exchange) {
		check.BodySameOn201(c, x, "submodel", jsonization.SubmodelFromJsonable, submodel)
	})
}

// PatchSubmodel updates the submodel with the given identifier through the
// Asset Administration Shell with the attributes set in submodel.
//
// Implements PatchSubmodel_AasRepository: PATCH /shells/{aasIdentifier}/submodels/{submodelIdentifier}
func PatchSubmodel(
	ctx context.Context,
	server client.Server,
	aasIdentifier string,
	submodelIdentifier string,
	submodel types.ISubmodel,
) error {
	c := check.Begin(ctx, server, "aasrepository.PatchSubmodel")
	c.Identifier("aasIdentifier", aasIdentifier)
	c.Identifier("submodelIdentifier", submodelIdentifier)
	c.Valid("submodel", submodel)
	c.IdentifierOf("submodel", submodel, submodelIdentifier)
	check.Freeze(c, "submodel", submodel)
	return check.DoNone(c, func(s client.Server) error {
		return aasrepository.PatchSubmodel(ctx, s, aasIdentifier, submodelIdentifier, submodel)
	}, nil)
}

// DeleteSubmodelByID deletes the submodel with the given identifier through
// the Asset Administration Shell.
//
// Implements DeleteSubmodelById_AasRepository: DELETE /shells/{aasIdentifier}/submodels/{submodelIdentifier}
func DeleteSubmodelByID(
	ctx context.Context,
	server client.Server,
	aasIdentifier string,
	submodelIdentifier string,
) error {
	c := check.Begin(ctx, server, "aasrepository.DeleteSubmodelByID")
	c.Identifier("aasIdentifier", aasIdentifier)
	c.Identifier("submodelIdentifier", submodelIdentifier)
	return check.DoNone(c, func(s client.Server) error {
		return aasrepository.DeleteSubmodelByID(ctx, s, aasIdentifier, submodelIdentifier)
	}, nil)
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
	c := check.Begin(ctx, server, "aasrepository.GetSubmodelByIDMetadata")
	c.Identifier("aasIdentifier", aasIdentifier)
	c.Identifier("submodelIdentifier", submodelIdentifier)
	return check.Do(c, func(s client.Server) (types.ISubmodelMetadata, error) {
		return aasrepository.GetSubmodelByIDMetadata(ctx, s, aasIdentifier, submodelIdentifier)
	}, func(x *check.Exchange, got types.ISubmodelMetadata) {
		c.GotSubmodelMetadata(x, &submodelIdentifier, got)
	})
}

// PatchSubmodelByIDMetadata updates the metadata of the submodel with the
// given identifier through the Asset Administration Shell.
//
// Implements PatchSubmodelById-Metadata_AasRepository: PATCH /shells/{aasIdentifier}/submodels/{submodelIdentifier}/$metadata
func PatchSubmodelByIDMetadata(
	ctx context.Context,
	server client.Server,
	aasIdentifier string,
	submodelIdentifier string,
	submodelMetadata types.ISubmodelMetadata,
) error {
	c := check.Begin(ctx, server, "aasrepository.PatchSubmodelByIDMetadata")
	c.Identifier("aasIdentifier", aasIdentifier)
	c.Identifier("submodelIdentifier", submodelIdentifier)
	c.Valid("submodelMetadata", submodelMetadata)
	c.IdentifierOf("submodelMetadata", submodelMetadata, submodelIdentifier)
	check.Freeze(c, "submodelMetadata", submodelMetadata)
	return check.DoNone(c, func(s client.Server) error {
		return aasrepository.PatchSubmodelByIDMetadata(ctx, s, aasIdentifier, submodelIdentifier, submodelMetadata)
	}, nil)
}

// GetSubmodelByIDValueOnlyOptions are the optional parameters of
// [GetSubmodelByIDValueOnly].
type GetSubmodelByIDValueOnlyOptions = aasrepository.GetSubmodelByIDValueOnlyOptions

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
	c := check.Begin(ctx, server, "aasrepository.GetSubmodelByIDValueOnly")
	c.Identifier("aasIdentifier", aasIdentifier)
	c.Identifier("submodelIdentifier", submodelIdentifier)
	return check.Do(c, func(s client.Server) (types.JsonObject, error) {
		return aasrepository.GetSubmodelByIDValueOnly(ctx, s, aasIdentifier, submodelIdentifier, options)
	}, func(x *check.Exchange, got types.JsonObject) {
		c.JSON(x)
	})
}

// PatchSubmodelByIDValueOnly updates the values of the submodel with the
// given identifier through the Asset Administration Shell.
//
// The client sends the ValueOnly serialization of submodel; its elements
// without a value, such as operations, are left out.
//
// Implements PatchSubmodelById-ValueOnly_AasRepository: PATCH /shells/{aasIdentifier}/submodels/{submodelIdentifier}/$value
func PatchSubmodelByIDValueOnly(
	ctx context.Context,
	server client.Server,
	aasIdentifier string,
	submodelIdentifier string,
	submodel types.ISubmodel,
) error {
	c := check.Begin(ctx, server, "aasrepository.PatchSubmodelByIDValueOnly")
	c.Identifier("aasIdentifier", aasIdentifier)
	c.Identifier("submodelIdentifier", submodelIdentifier)
	c.Valid("submodel", submodel)
	c.IdentifierOf("submodel", submodel, submodelIdentifier)
	c.ValueOnlySerializable("submodel", submodel)
	check.Freeze(c, "submodel", submodel)
	return check.DoNone(c, func(s client.Server) error {
		return aasrepository.PatchSubmodelByIDValueOnly(ctx, s, aasIdentifier, submodelIdentifier, submodel)
	}, nil)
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
	c := check.Begin(ctx, server, "aasrepository.GetSubmodelByIDReference")
	c.Identifier("aasIdentifier", aasIdentifier)
	c.Identifier("submodelIdentifier", submodelIdentifier)
	return check.Do(c, func(s client.Server) (types.IReference, error) {
		return aasrepository.GetSubmodelByIDReference(ctx, s, aasIdentifier, submodelIdentifier)
	}, func(x *check.Exchange, got types.IReference) {
		c.GotSubmodelReference(x, &submodelIdentifier, got)
	})
}

// GetSubmodelByIDPathOptions are the optional parameters of
// [GetSubmodelByIDPath].
type GetSubmodelByIDPathOptions = aasrepository.GetSubmodelByIDPathOptions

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
	c := check.Begin(ctx, server, "aasrepository.GetSubmodelByIDPath")
	o := check.Options(options)
	c.Identifier("aasIdentifier", aasIdentifier)
	c.Identifier("submodelIdentifier", submodelIdentifier)
	return check.Do(c, func(s client.Server) ([]string, error) {
		return aasrepository.GetSubmodelByIDPath(ctx, s, aasIdentifier, submodelIdentifier, options)
	}, func(x *check.Exchange, got []string) {
		c.GotPaths(x, o.Level, nil, got)
	})
}
