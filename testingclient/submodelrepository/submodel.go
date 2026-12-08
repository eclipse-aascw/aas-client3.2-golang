// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package submodelrepository

import (
	"context"

	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	"github.com/eclipse-aascw/aas-client3.2-golang/submodelrepository"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/internal/check"
	"github.com/eclipse-aascw/aas-core3.2-golang/jsonization"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

// GetSubmodelByIDOptions are the optional parameters of [GetSubmodelByID].
type GetSubmodelByIDOptions = submodelrepository.GetSubmodelByIDOptions

// GetSubmodelByID gets the submodel with the given identifier.
//
// Implements GetSubmodelById: GET /submodels/{submodelIdentifier}
func GetSubmodelByID(
	ctx context.Context,
	server client.Server,
	submodelIdentifier string,
	options *GetSubmodelByIDOptions,
) (types.ISubmodel, error) {
	c := check.Begin(ctx, server, "submodelrepository.GetSubmodelByID")
	o := check.Options(options)
	c.Identifier("submodelIdentifier", submodelIdentifier)
	return check.Do(c, func(s client.Server) (types.ISubmodel, error) {
		return submodelrepository.GetSubmodelByID(ctx, s, submodelIdentifier, options)
	}, func(x *check.Exchange, got types.ISubmodel) {
		c.GotSubmodel(x, &submodelIdentifier, o.Level, o.Extent, got)
	})
}

// PutSubmodelByID replaces the submodel with the given identifier, or
// creates it if there is none.
//
// Implements PutSubmodelById: PUT /submodels/{submodelIdentifier}
func PutSubmodelByID(
	ctx context.Context,
	server client.Server,
	submodelIdentifier string,
	submodel types.ISubmodel,
) error {
	c := check.Begin(ctx, server, "submodelrepository.PutSubmodelByID")
	c.Identifier("submodelIdentifier", submodelIdentifier)
	c.Valid("submodel", submodel)
	c.IdentifierOf("submodel", submodel, submodelIdentifier)
	check.Freeze(c, "submodel", submodel)
	return check.DoNone(c, func(s client.Server) error {
		return submodelrepository.PutSubmodelByID(ctx, s, submodelIdentifier, submodel)
	}, func(x *check.Exchange) {
		check.BodySameOn201(c, x, "submodel", jsonization.SubmodelFromJsonable, submodel)
	})
}

// PatchSubmodelByID updates the submodel with the given identifier with the
// attributes set in submodel.
//
// Implements PatchSubmodelById: PATCH /submodels/{submodelIdentifier}
func PatchSubmodelByID(
	ctx context.Context,
	server client.Server,
	submodelIdentifier string,
	submodel types.ISubmodel,
) error {
	c := check.Begin(ctx, server, "submodelrepository.PatchSubmodelByID")
	c.Identifier("submodelIdentifier", submodelIdentifier)
	c.Valid("submodel", submodel)
	c.IdentifierOf("submodel", submodel, submodelIdentifier)
	check.Freeze(c, "submodel", submodel)
	return check.DoNone(c, func(s client.Server) error {
		return submodelrepository.PatchSubmodelByID(ctx, s, submodelIdentifier, submodel)
	}, nil)
}

// DeleteSubmodelByID deletes the submodel with the given identifier.
//
// Implements DeleteSubmodelById: DELETE /submodels/{submodelIdentifier}
func DeleteSubmodelByID(
	ctx context.Context,
	server client.Server,
	submodelIdentifier string,
) error {
	c := check.Begin(ctx, server, "submodelrepository.DeleteSubmodelByID")
	c.Identifier("submodelIdentifier", submodelIdentifier)
	return check.DoNone(c, func(s client.Server) error {
		return submodelrepository.DeleteSubmodelByID(ctx, s, submodelIdentifier)
	}, nil)
}

// GetSubmodelVersionByIDAndDateOptions are the optional parameters of
// [GetSubmodelVersionByIDAndDate].
type GetSubmodelVersionByIDAndDateOptions = submodelrepository.GetSubmodelVersionByIDAndDateOptions

// GetSubmodelVersionByIDAndDate gets the version of the submodel which was
// valid at the given point in time.
//
// The version is not the attribute version of the administrative
// information, but the state of the submodel as stored by the server; which
// changes make a new version is up to the server. An error matching
// [client.ErrNotFound] means that there was no such submodel at that point
// in time.
//
// Implements GetSubmodelVersionByIdAndDate: GET /submodels/{submodelIdentifier}/$history
func GetSubmodelVersionByIDAndDate(
	ctx context.Context,
	server client.Server,
	submodelIdentifier string,
	options *GetSubmodelVersionByIDAndDateOptions,
) (types.ISubmodel, error) {
	c := check.Begin(ctx, server, "submodelrepository.GetSubmodelVersionByIDAndDate")
	o := check.Options(options)
	c.Identifier("submodelIdentifier", submodelIdentifier)
	return check.Do(c, func(s client.Server) (types.ISubmodel, error) {
		return submodelrepository.GetSubmodelVersionByIDAndDate(ctx, s, submodelIdentifier, options)
	}, func(x *check.Exchange, got types.ISubmodel) {
		c.GotSubmodel(x, &submodelIdentifier, o.Level, o.Extent, got)
	})
}

// GetSubmodelByIDMetadata gets the metadata of the submodel with the given
// identifier.
//
// Implements GetSubmodelById-Metadata: GET /submodels/{submodelIdentifier}/$metadata
func GetSubmodelByIDMetadata(
	ctx context.Context,
	server client.Server,
	submodelIdentifier string,
) (types.ISubmodelMetadata, error) {
	c := check.Begin(ctx, server, "submodelrepository.GetSubmodelByIDMetadata")
	c.Identifier("submodelIdentifier", submodelIdentifier)
	return check.Do(c, func(s client.Server) (types.ISubmodelMetadata, error) {
		return submodelrepository.GetSubmodelByIDMetadata(ctx, s, submodelIdentifier)
	}, func(x *check.Exchange, got types.ISubmodelMetadata) {
		c.GotSubmodelMetadata(x, &submodelIdentifier, got)
	})
}

// PatchSubmodelByIDMetadata updates the metadata of the submodel with the
// given identifier.
//
// Implements PatchSubmodelById-Metadata: PATCH /submodels/{submodelIdentifier}/$metadata
func PatchSubmodelByIDMetadata(
	ctx context.Context,
	server client.Server,
	submodelIdentifier string,
	submodelMetadata types.ISubmodelMetadata,
) error {
	c := check.Begin(ctx, server, "submodelrepository.PatchSubmodelByIDMetadata")
	c.Identifier("submodelIdentifier", submodelIdentifier)
	c.Valid("submodelMetadata", submodelMetadata)
	c.IdentifierOf("submodelMetadata", submodelMetadata, submodelIdentifier)
	check.Freeze(c, "submodelMetadata", submodelMetadata)
	return check.DoNone(c, func(s client.Server) error {
		return submodelrepository.PatchSubmodelByIDMetadata(ctx, s, submodelIdentifier, submodelMetadata)
	}, nil)
}

// GetSubmodelByIDValueOnlyOptions are the optional parameters of
// [GetSubmodelByIDValueOnly].
type GetSubmodelByIDValueOnlyOptions = submodelrepository.GetSubmodelByIDValueOnlyOptions

// GetSubmodelByIDValueOnly gets the ValueOnly serialization of the submodel
// with the given identifier, a JSON object keyed by the ID-shorts of its
// elements.
//
// Implements GetSubmodelById-ValueOnly: GET /submodels/{submodelIdentifier}/$value
func GetSubmodelByIDValueOnly(
	ctx context.Context,
	server client.Server,
	submodelIdentifier string,
	options *GetSubmodelByIDValueOnlyOptions,
) (types.JsonObject, error) {
	c := check.Begin(ctx, server, "submodelrepository.GetSubmodelByIDValueOnly")
	c.Identifier("submodelIdentifier", submodelIdentifier)
	return check.Do(c, func(s client.Server) (types.JsonObject, error) {
		return submodelrepository.GetSubmodelByIDValueOnly(ctx, s, submodelIdentifier, options)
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
// Implements PatchSubmodelById-ValueOnly: PATCH /submodels/{submodelIdentifier}/$value
func PatchSubmodelByIDValueOnly(
	ctx context.Context,
	server client.Server,
	submodelIdentifier string,
	submodel types.ISubmodel,
) error {
	c := check.Begin(ctx, server, "submodelrepository.PatchSubmodelByIDValueOnly")
	c.Identifier("submodelIdentifier", submodelIdentifier)
	c.Valid("submodel", submodel)
	c.IdentifierOf("submodel", submodel, submodelIdentifier)
	c.ValueOnlySerializable("submodel", submodel)
	check.Freeze(c, "submodel", submodel)
	return check.DoNone(c, func(s client.Server) error {
		return submodelrepository.PatchSubmodelByIDValueOnly(ctx, s, submodelIdentifier, submodel)
	}, nil)
}

// GetSubmodelByIDReference gets a reference to the submodel with the given
// identifier.
//
// Implements GetSubmodelById-Reference: GET /submodels/{submodelIdentifier}/$reference
func GetSubmodelByIDReference(
	ctx context.Context,
	server client.Server,
	submodelIdentifier string,
) (types.IReference, error) {
	c := check.Begin(ctx, server, "submodelrepository.GetSubmodelByIDReference")
	c.Identifier("submodelIdentifier", submodelIdentifier)
	return check.Do(c, func(s client.Server) (types.IReference, error) {
		return submodelrepository.GetSubmodelByIDReference(ctx, s, submodelIdentifier)
	}, func(x *check.Exchange, got types.IReference) {
		c.GotSubmodelReference(x, &submodelIdentifier, got)
	})
}

// GetSubmodelByIDSigned gets the submodel with the given identifier, signed
// by the server.
//
// The submodel is the payload of a JSON Web Signature (JWS, RFC 7515),
// signed with RS256, with the certificate chain of the signing key in the
// header x5c. The client gives the JWS in the compact serialization and does
// not verify the signature, since only the users know which certificates
// they trust. Verify it with a JWS library, and parse the verified payload
// with jsonization.SubmodelFromJsonable.
//
// Implements GetSubmodelByIdSigned: GET /submodels/{submodelIdentifier}/$signed
func GetSubmodelByIDSigned(
	ctx context.Context,
	server client.Server,
	submodelIdentifier string,
) (string, error) {
	c := check.Begin(ctx, server, "submodelrepository.GetSubmodelByIDSigned")
	c.Identifier("submodelIdentifier", submodelIdentifier)
	return check.Do(c, func(s client.Server) (string, error) {
		return submodelrepository.GetSubmodelByIDSigned(ctx, s, submodelIdentifier)
	}, func(x *check.Exchange, got string) {
		check.Signed(c, x, got, jsonization.SubmodelFromJsonable, submodelIdentifier)
	})
}

// GetSubmodelByIDPathOptions are the optional parameters of
// [GetSubmodelByIDPath].
type GetSubmodelByIDPathOptions = submodelrepository.GetSubmodelByIDPathOptions

// GetSubmodelByIDPath gets the ID-short paths of the elements of the
// submodel with the given identifier.
//
// Implements GetSubmodelById-Path: GET /submodels/{submodelIdentifier}/$path
func GetSubmodelByIDPath(
	ctx context.Context,
	server client.Server,
	submodelIdentifier string,
	options *GetSubmodelByIDPathOptions,
) ([]string, error) {
	c := check.Begin(ctx, server, "submodelrepository.GetSubmodelByIDPath")
	o := check.Options(options)
	c.Identifier("submodelIdentifier", submodelIdentifier)
	return check.Do(c, func(s client.Server) ([]string, error) {
		return submodelrepository.GetSubmodelByIDPath(ctx, s, submodelIdentifier, options)
	}, func(x *check.Exchange, got []string) {
		c.GotPaths(x, o.Level, nil, got)
	})
}
