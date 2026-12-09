// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package submodel

import (
	"context"

	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	submodelapi "github.com/eclipse-aascw/aas-client3.2-golang/submodel"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/internal/check"
	"github.com/eclipse-aascw/aas-core3.2-golang/jsonization"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

// GetSubmodelOptions are the optional parameters of [GetSubmodel].
type GetSubmodelOptions = submodelapi.GetSubmodelOptions

// GetSubmodel gets the submodel.
//
// Implements GetSubmodel: GET /submodel
func GetSubmodel(
	ctx context.Context,
	server client.Server,
	options *GetSubmodelOptions,
) (types.ISubmodel, error) {
	c := check.Begin(ctx, server, "submodel.GetSubmodel")
	o := check.Options(options)
	return check.Do(c, func(s client.Server) (types.ISubmodel, error) {
		return submodelapi.GetSubmodel(ctx, s, options)
	}, func(x *check.Exchange, got types.ISubmodel) {
		c.GotSubmodel(x, nil, o.Level, o.Extent, got)
	})
}

// PutSubmodel replaces the submodel.
//
// Unlike in a repository, the submodel can only be replaced, not created, so
// the server responds only with 204.
//
// Implements PutSubmodel: PUT /submodel
func PutSubmodel(
	ctx context.Context,
	server client.Server,
	submodel types.ISubmodel,
) error {
	c := check.Begin(ctx, server, "submodel.PutSubmodel")
	c.Valid("submodel", submodel)
	check.Freeze(c, "submodel", submodel)
	return check.DoNone(c, func(s client.Server) error {
		return submodelapi.PutSubmodel(ctx, s, submodel)
	}, func(x *check.Exchange) {
		check.BodySameOn201(c, x, "submodel", jsonization.SubmodelFromJsonable, submodel)
	})
}

// PatchSubmodel updates the submodel with the attributes set in submodel.
//
// Implements PatchSubmodel: PATCH /submodel
func PatchSubmodel(
	ctx context.Context,
	server client.Server,
	submodel types.ISubmodel,
) error {
	c := check.Begin(ctx, server, "submodel.PatchSubmodel")
	c.Valid("submodel", submodel)
	check.Freeze(c, "submodel", submodel)
	return check.DoNone(c, func(s client.Server) error {
		return submodelapi.PatchSubmodel(ctx, s, submodel)
	}, nil)
}

// GetSubmodelMetadata gets the metadata of the submodel.
//
// Implements GetSubmodel-Metadata: GET /submodel/$metadata
func GetSubmodelMetadata(
	ctx context.Context,
	server client.Server,
) (types.ISubmodelMetadata, error) {
	c := check.Begin(ctx, server, "submodel.GetSubmodelMetadata")
	return check.Do(c, func(s client.Server) (types.ISubmodelMetadata, error) {
		return submodelapi.GetSubmodelMetadata(ctx, s)
	}, func(x *check.Exchange, got types.ISubmodelMetadata) {
		c.GotSubmodelMetadata(x, nil, got)
	})
}

// PatchSubmodelMetadata updates the metadata of the submodel.
//
// Implements PatchSubmodel-Metadata: PATCH /submodel/$metadata
func PatchSubmodelMetadata(
	ctx context.Context,
	server client.Server,
	submodelMetadata types.ISubmodelMetadata,
) error {
	c := check.Begin(ctx, server, "submodel.PatchSubmodelMetadata")
	c.Valid("submodelMetadata", submodelMetadata)
	check.Freeze(c, "submodelMetadata", submodelMetadata)
	return check.DoNone(c, func(s client.Server) error {
		return submodelapi.PatchSubmodelMetadata(ctx, s, submodelMetadata)
	}, nil)
}

// GetSubmodelValueOnlyOptions are the optional parameters of
// [GetSubmodelValueOnly].
type GetSubmodelValueOnlyOptions = submodelapi.GetSubmodelValueOnlyOptions

// GetSubmodelValueOnly gets the ValueOnly serialization of the submodel, a
// JSON object keyed by the ID-shorts of its elements.
//
// Implements GetSubmodel-ValueOnly: GET /submodel/$value
func GetSubmodelValueOnly(
	ctx context.Context,
	server client.Server,
	options *GetSubmodelValueOnlyOptions,
) (types.JsonObject, error) {
	c := check.Begin(ctx, server, "submodel.GetSubmodelValueOnly")
	return check.Do(c, func(s client.Server) (types.JsonObject, error) {
		return submodelapi.GetSubmodelValueOnly(ctx, s, options)
	}, func(x *check.Exchange, got types.JsonObject) {
		c.JSON(x)
	})
}

// PatchSubmodelValueOnly updates the values of the submodel.
//
// The client sends the ValueOnly serialization of submodel; its elements
// without a value, such as operations, are left out.
//
// Implements PatchSubmodel-ValueOnly: PATCH /submodel/$value
func PatchSubmodelValueOnly(
	ctx context.Context,
	server client.Server,
	submodel types.ISubmodel,
) error {
	c := check.Begin(ctx, server, "submodel.PatchSubmodelValueOnly")
	c.Valid("submodel", submodel)
	c.ValueOnlySerializable("submodel", submodel)
	check.Freeze(c, "submodel", submodel)
	return check.DoNone(c, func(s client.Server) error {
		return submodelapi.PatchSubmodelValueOnly(ctx, s, submodel)
	}, nil)
}

// GetSubmodelReference gets a reference to the submodel.
//
// Implements GetSubmodel-Reference: GET /submodel/$reference
func GetSubmodelReference(
	ctx context.Context,
	server client.Server,
) (types.IReference, error) {
	c := check.Begin(ctx, server, "submodel.GetSubmodelReference")
	return check.Do(c, func(s client.Server) (types.IReference, error) {
		return submodelapi.GetSubmodelReference(ctx, s)
	}, func(x *check.Exchange, got types.IReference) {
		c.GotSubmodelReference(x, nil, got)
	})
}

// GetSubmodelPathOptions are the optional parameters of [GetSubmodelPath].
type GetSubmodelPathOptions = submodelapi.GetSubmodelPathOptions

// GetSubmodelPath gets the ID-short paths of the elements of the submodel.
//
// Implements GetSubmodel-Path: GET /submodel/$path
func GetSubmodelPath(
	ctx context.Context,
	server client.Server,
	options *GetSubmodelPathOptions,
) ([]string, error) {
	c := check.Begin(ctx, server, "submodel.GetSubmodelPath")
	o := check.Options(options)
	return check.Do(c, func(s client.Server) ([]string, error) {
		return submodelapi.GetSubmodelPath(ctx, s, options)
	}, func(x *check.Exchange, got []string) {
		c.GotPaths(x, o.Level, nil, got)
	})
}
