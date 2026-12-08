// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package submodelrepository

import (
	"context"

	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/internal/snapshot"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/sequential/internal/effect"
	base "github.com/eclipse-aascw/aas-client3.2-golang/testingclient/submodelrepository"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

// GetSubmodelByIDOptions are the optional parameters of [GetSubmodelByID].
type GetSubmodelByIDOptions = base.GetSubmodelByIDOptions

// GetSubmodelByID gets the submodel with the given identifier.
//
// Implements GetSubmodelById: GET /submodels/{submodelIdentifier}
func GetSubmodelByID(
	ctx context.Context,
	server client.Server,
	submodelIdentifier string,
	options *GetSubmodelByIDOptions,
) (types.ISubmodel, error) {
	return base.GetSubmodelByID(ctx, server, submodelIdentifier, options)
}

// PutSubmodelByID replaces the submodel with the given identifier, or
// creates it if there is none.
//
// Implements PutSubmodelById: PUT /submodels/{submodelIdentifier}
//
// The sequential testing client checks that the server stores the submodel as
// sent, and answers 201 exactly if the submodel did not exist before.
func PutSubmodelByID(
	ctx context.Context,
	server client.Server,
	submodelIdentifier string,
	submodel types.ISubmodel,
) error {
	return effect.RunNone(server, "submodelrepository.PutSubmodelByID", storedSubmodel(ctx, server, submodelIdentifier), func(s client.Server) error {
		return base.PutSubmodelByID(ctx, s, submodelIdentifier, submodel)
	}, func(c *effect.Call, before, after snapshot.State[types.ISubmodel]) {
		c.Created(before.Exists, "submodel")
		c.Ensure(snapshot.Same(submodel, after.Value), "The server stores the submodel as sent")
	})
}

// PatchSubmodelByID updates the submodel with the given identifier with the
// attributes set in submodel.
//
// Implements PatchSubmodelById: PATCH /submodels/{submodelIdentifier}
//
// The sequential testing client checks that the submodel still exists; Part 2
// does not say how a patch merges with the stored submodel.
func PatchSubmodelByID(
	ctx context.Context,
	server client.Server,
	submodelIdentifier string,
	submodel types.ISubmodel,
) error {
	return effect.RunNone(server, "submodelrepository.PatchSubmodelByID", storedSubmodel(ctx, server, submodelIdentifier), func(s client.Server) error {
		return base.PatchSubmodelByID(ctx, s, submodelIdentifier, submodel)
	}, func(c *effect.Call, before, after snapshot.State[types.ISubmodel]) {
		c.Ensure(before.Exists, "Part 2 updates an existing submodel with a patch, it does not create one")
		c.Ensure(after.Exists, "The patched submodel still exists")
	})
}

// DeleteSubmodelByID deletes the submodel with the given identifier.
//
// Implements DeleteSubmodelById: DELETE /submodels/{submodelIdentifier}
//
// The sequential testing client checks that the submodel is gone.
func DeleteSubmodelByID(
	ctx context.Context,
	server client.Server,
	submodelIdentifier string,
) error {
	return effect.RunNone(server, "submodelrepository.DeleteSubmodelByID", storedSubmodel(ctx, server, submodelIdentifier), func(s client.Server) error {
		return base.DeleteSubmodelByID(ctx, s, submodelIdentifier)
	}, func(c *effect.Call, before, after snapshot.State[types.ISubmodel]) {
		c.Ensure(!after.Exists, "The deleted submodel is gone")
	})
}

// GetSubmodelVersionByIDAndDateOptions are the optional parameters of
// [GetSubmodelVersionByIDAndDate].
type GetSubmodelVersionByIDAndDateOptions = base.GetSubmodelVersionByIDAndDateOptions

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
	return base.GetSubmodelVersionByIDAndDate(ctx, server, submodelIdentifier, options)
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
	return base.GetSubmodelByIDMetadata(ctx, server, submodelIdentifier)
}

// PatchSubmodelByIDMetadata updates the metadata of the submodel with the
// given identifier.
//
// Implements PatchSubmodelById-Metadata: PATCH /submodels/{submodelIdentifier}/$metadata
//
// The sequential testing client checks that the submodel elements stay as they
// were.
func PatchSubmodelByIDMetadata(
	ctx context.Context,
	server client.Server,
	submodelIdentifier string,
	submodelMetadata types.ISubmodelMetadata,
) error {
	return effect.RunNone(server, "submodelrepository.PatchSubmodelByIDMetadata", storedSubmodel(ctx, server, submodelIdentifier), func(s client.Server) error {
		return base.PatchSubmodelByIDMetadata(ctx, s, submodelIdentifier, submodelMetadata)
	}, func(c *effect.Call, before, after snapshot.State[types.ISubmodel]) {
		c.Ensure(snapshot.MetadataPatched(before.Value, after.Value, nil), "The patch of the metadata leaves the submodel elements as they were")
	})
}

// GetSubmodelByIDValueOnlyOptions are the optional parameters of
// [GetSubmodelByIDValueOnly].
type GetSubmodelByIDValueOnlyOptions = base.GetSubmodelByIDValueOnlyOptions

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
	return base.GetSubmodelByIDValueOnly(ctx, server, submodelIdentifier, options)
}

// PatchSubmodelByIDValueOnly updates the values of the submodel with the
// given identifier.
//
// The client sends the ValueOnly serialization of submodel; its elements
// without a value, such as operations, are left out.
//
// Implements PatchSubmodelById-ValueOnly: PATCH /submodels/{submodelIdentifier}/$value
//
// The sequential testing client checks that the values are stored, and nothing
// else changes.
func PatchSubmodelByIDValueOnly(
	ctx context.Context,
	server client.Server,
	submodelIdentifier string,
	submodel types.ISubmodel,
) error {
	return effect.RunNone(server, "submodelrepository.PatchSubmodelByIDValueOnly", storedSubmodel(ctx, server, submodelIdentifier), func(s client.Server) error {
		return base.PatchSubmodelByIDValueOnly(ctx, s, submodelIdentifier, submodel)
	}, func(c *effect.Call, before, after snapshot.State[types.ISubmodel]) {
		c.Ensure(snapshot.ValuesPatched(before.Value, after.Value, nil), "The patch of the values changes nothing but the values")
		c.Ensure(snapshot.ValuesStored(submodel, after.Value, nil), "The normal view of the submodel gives back the values which were patched")
	})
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
	return base.GetSubmodelByIDReference(ctx, server, submodelIdentifier)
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
	return base.GetSubmodelByIDSigned(ctx, server, submodelIdentifier)
}

// GetSubmodelByIDPathOptions are the optional parameters of
// [GetSubmodelByIDPath].
type GetSubmodelByIDPathOptions = base.GetSubmodelByIDPathOptions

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
	return base.GetSubmodelByIDPath(ctx, server, submodelIdentifier, options)
}
