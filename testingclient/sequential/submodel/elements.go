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

// GetAllSubmodelElementsOptions are the optional parameters of
// [GetAllSubmodelElements].
type GetAllSubmodelElementsOptions = base.GetAllSubmodelElementsOptions

// GetAllSubmodelElements lists a page of the top-level elements of the
// submodel.
//
// Follow the pages with [client.All].
//
// Implements GetAllSubmodelElements: GET /submodel/submodel-elements
func GetAllSubmodelElements(
	ctx context.Context,
	server client.Server,
	options *GetAllSubmodelElementsOptions,
) (types.IGetSubmodelElementsResult, error) {
	return base.GetAllSubmodelElements(ctx, server, options)
}

// PostSubmodelElement creates a new top-level element in the submodel, and
// gives it as stored by the server.
//
// Implements PostSubmodelElement: POST /submodel/submodel-elements
//
// The sequential testing client checks that the server adds the element, and
// leaves the rest of the submodel as it was.
func PostSubmodelElement(
	ctx context.Context,
	server client.Server,
	submodelElement types.ISubmodelElement,
) (types.ISubmodelElement, error) {
	return effect.Run(server, "submodel.PostSubmodelElement", storedSubmodel(ctx, server), func(s client.Server) (types.ISubmodelElement, error) {
		return base.PostSubmodelElement(ctx, s, submodelElement)
	}, func(c *effect.Call, got types.ISubmodelElement, before, after snapshot.State[types.ISubmodel]) {
		c.Ensure(snapshot.Added(before.Value, after.Value, nil, submodelElement), "The server adds the element, and leaves the rest of the submodel as it was")
	})
}

// GetAllSubmodelElementsMetadataOptions are the optional parameters of
// [GetAllSubmodelElementsMetadata].
type GetAllSubmodelElementsMetadataOptions = base.GetAllSubmodelElementsMetadataOptions

// GetAllSubmodelElementsMetadata lists a page of the metadata of the
// top-level elements of the submodel.
//
// Implements GetAllSubmodelElements-Metadata: GET /submodel/submodel-elements/$metadata
func GetAllSubmodelElementsMetadata(
	ctx context.Context,
	server client.Server,
	options *GetAllSubmodelElementsMetadataOptions,
) (types.IGetSubmodelElementsMetadataResult, error) {
	return base.GetAllSubmodelElementsMetadata(ctx, server, options)
}

// GetAllSubmodelElementsValueOnlyOptions are the optional parameters of
// [GetAllSubmodelElementsValueOnly].
type GetAllSubmodelElementsValueOnlyOptions = base.GetAllSubmodelElementsValueOnlyOptions

// GetAllSubmodelElementsValueOnly lists a page of the ValueOnly
// serializations of the top-level elements of the submodel.
//
// Implements GetAllSubmodelElements-ValueOnly: GET /submodel/submodel-elements/$value
func GetAllSubmodelElementsValueOnly(
	ctx context.Context,
	server client.Server,
	options *GetAllSubmodelElementsValueOnlyOptions,
) (types.IGetSubmodelElementsValueResult, error) {
	return base.GetAllSubmodelElementsValueOnly(ctx, server, options)
}

// GetAllSubmodelElementsReferenceOptions are the optional parameters of
// [GetAllSubmodelElementsReference].
type GetAllSubmodelElementsReferenceOptions = base.GetAllSubmodelElementsReferenceOptions

// GetAllSubmodelElementsReference lists a page of the references to the
// top-level elements of the submodel.
//
// Implements GetAllSubmodelElements-Reference: GET /submodel/submodel-elements/$reference
func GetAllSubmodelElementsReference(
	ctx context.Context,
	server client.Server,
	options *GetAllSubmodelElementsReferenceOptions,
) (types.IGetReferencesResult, error) {
	return base.GetAllSubmodelElementsReference(ctx, server, options)
}

// GetAllSubmodelElementsPathOptions are the optional parameters of
// [GetAllSubmodelElementsPath].
type GetAllSubmodelElementsPathOptions = base.GetAllSubmodelElementsPathOptions

// GetAllSubmodelElementsPath lists a page of the ID-short paths of the
// elements of the submodel.
//
// Implements GetAllSubmodelElements-Path: GET /submodel/submodel-elements/$path
func GetAllSubmodelElementsPath(
	ctx context.Context,
	server client.Server,
	options *GetAllSubmodelElementsPathOptions,
) (types.IGetPathItemsResult, error) {
	return base.GetAllSubmodelElementsPath(ctx, server, options)
}

// GetSubmodelElementByPathOptions are the optional parameters of
// [GetSubmodelElementByPath].
type GetSubmodelElementByPathOptions = base.GetSubmodelElementByPathOptions

// GetSubmodelElementByPath gets the element at the ID-short path in the
// submodel.
//
// Implements GetSubmodelElementByPath: GET /submodel/submodel-elements/{idShortPath}
func GetSubmodelElementByPath(
	ctx context.Context,
	server client.Server,
	idShortPath string,
	options *GetSubmodelElementByPathOptions,
) (types.ISubmodelElement, error) {
	return base.GetSubmodelElementByPath(ctx, server, idShortPath, options)
}

// PostSubmodelElementByPath creates a new element in the collection, list or
// entity at the ID-short path, and gives it as stored by the server.
//
// Implements PostSubmodelElementByPath: POST /submodel/submodel-elements/{idShortPath}
//
// The sequential testing client checks that the server adds the element to its
// parent, and leaves the rest of the submodel as it was.
func PostSubmodelElementByPath(
	ctx context.Context,
	server client.Server,
	idShortPath string,
	submodelElement types.ISubmodelElement,
) (types.ISubmodelElement, error) {
	return effect.Run(server, "submodel.PostSubmodelElementByPath", storedSubmodel(ctx, server), func(s client.Server) (types.ISubmodelElement, error) {
		return base.PostSubmodelElementByPath(ctx, s, idShortPath, submodelElement)
	}, func(c *effect.Call, got types.ISubmodelElement, before, after snapshot.State[types.ISubmodel]) {
		c.Ensure(snapshot.Added(before.Value, after.Value, &idShortPath, submodelElement), "The server adds the element to its parent, and leaves the rest of the submodel as it was")
	})
}

// PutSubmodelElementByPath replaces the element at the ID-short path, or
// creates it if there is none.
//
// Implements PutSubmodelElementByPath: PUT /submodel/submodel-elements/{idShortPath}
//
// The sequential testing client checks that the server stores the element as
// sent, leaves the rest of the submodel as it was, and answers 201 exactly if the
// element did not exist before.
func PutSubmodelElementByPath(
	ctx context.Context,
	server client.Server,
	idShortPath string,
	submodelElement types.ISubmodelElement,
) error {
	return effect.RunNone(server, "submodel.PutSubmodelElementByPath", storedSubmodel(ctx, server), func(s client.Server) error {
		return base.PutSubmodelElementByPath(ctx, s, idShortPath, submodelElement)
	}, func(c *effect.Call, before, after snapshot.State[types.ISubmodel]) {
		c.Created(snapshot.Find(before.Value, idShortPath) != nil, "element")
		c.Ensure(snapshot.Same(snapshot.WithElement(before.Value, idShortPath, submodelElement), after.Value), "The server stores the element as sent, and leaves the rest of the submodel as it was")
	})
}

// PatchSubmodelElementByPath updates the element at the ID-short path with
// the attributes set in submodelElement.
//
// Implements PatchSubmodelElementByPath: PATCH /submodel/submodel-elements/{idShortPath}
//
// The sequential testing client checks that the rest of the submodel stays as it
// was; Part 2 does not say how a patch merges with the stored element.
func PatchSubmodelElementByPath(
	ctx context.Context,
	server client.Server,
	idShortPath string,
	submodelElement types.ISubmodelElement,
) error {
	return effect.RunNone(server, "submodel.PatchSubmodelElementByPath", storedSubmodel(ctx, server), func(s client.Server) error {
		return base.PatchSubmodelElementByPath(ctx, s, idShortPath, submodelElement)
	}, func(c *effect.Call, before, after snapshot.State[types.ISubmodel]) {
		c.Ensure(snapshot.ChangedOnlyAt(before.Value, after.Value, idShortPath), "The patch changes only the element at the path")
	})
}

// DeleteSubmodelElementByPath deletes the element at the ID-short path.
//
// Implements DeleteSubmodelElementByPath: DELETE /submodel/submodel-elements/{idShortPath}
//
// The sequential testing client checks that the server removes the element, and
// leaves the rest of the submodel as it was.
func DeleteSubmodelElementByPath(
	ctx context.Context,
	server client.Server,
	idShortPath string,
) error {
	return effect.RunNone(server, "submodel.DeleteSubmodelElementByPath", storedSubmodel(ctx, server), func(s client.Server) error {
		return base.DeleteSubmodelElementByPath(ctx, s, idShortPath)
	}, func(c *effect.Call, before, after snapshot.State[types.ISubmodel]) {
		c.Ensure(snapshot.Same(snapshot.Without(before.Value, idShortPath), after.Value), "The server removes the element, and leaves the rest of the submodel as it was")
	})
}

// GetSubmodelElementByPathMetadata gets the metadata of the element at the
// ID-short path.
//
// Implements GetSubmodelElementByPath-Metadata: GET /submodel/submodel-elements/{idShortPath}/$metadata
func GetSubmodelElementByPathMetadata(
	ctx context.Context,
	server client.Server,
	idShortPath string,
) (types.ISubmodelElementMetadata, error) {
	return base.GetSubmodelElementByPathMetadata(ctx, server, idShortPath)
}

// PatchSubmodelElementByPathMetadata updates the metadata of the element at
// the ID-short path.
//
// Implements PatchSubmodelElementByPath-Metadata: PATCH /submodel/submodel-elements/{idShortPath}/$metadata
//
// The sequential testing client checks that the value and the children of the
// element, and the rest of the submodel, stay as they were.
func PatchSubmodelElementByPathMetadata(
	ctx context.Context,
	server client.Server,
	idShortPath string,
	submodelElementMetadata types.ISubmodelElementMetadata,
) error {
	return effect.RunNone(server, "submodel.PatchSubmodelElementByPathMetadata", storedSubmodel(ctx, server), func(s client.Server) error {
		return base.PatchSubmodelElementByPathMetadata(ctx, s, idShortPath, submodelElementMetadata)
	}, func(c *effect.Call, before, after snapshot.State[types.ISubmodel]) {
		c.Ensure(snapshot.MetadataPatched(before.Value, after.Value, &idShortPath), "The patch of the metadata leaves the value and the children of the element, and the rest of the submodel, as they were")
	})
}

// GetSubmodelElementByPathValueOnlyOptions are the optional parameters of
// [GetSubmodelElementByPathValueOnly].
type GetSubmodelElementByPathValueOnlyOptions = base.GetSubmodelElementByPathValueOnlyOptions

// GetSubmodelElementByPathValueOnly gets the ValueOnly serialization of the
// element at the ID-short path, as parsed JSON.
//
// Implements GetSubmodelElementByPath-ValueOnly: GET /submodel/submodel-elements/{idShortPath}/$value
func GetSubmodelElementByPathValueOnly(
	ctx context.Context,
	server client.Server,
	idShortPath string,
	options *GetSubmodelElementByPathValueOnlyOptions,
) (types.JsonValue, error) {
	return base.GetSubmodelElementByPathValueOnly(ctx, server, idShortPath, options)
}

// PatchSubmodelElementByPathValueOnly updates the value of the element at
// the ID-short path.
//
// The client sends the ValueOnly serialization of submodelElement; an
// element without a value, such as an operation, gives an error matching
// [client.ErrInvalidArgument].
//
// Implements PatchSubmodelElementByPath-ValueOnly: PATCH /submodel/submodel-elements/{idShortPath}/$value
//
// The sequential testing client checks that the values are stored, and nothing
// else changes.
func PatchSubmodelElementByPathValueOnly(
	ctx context.Context,
	server client.Server,
	idShortPath string,
	submodelElement types.ISubmodelElement,
) error {
	return effect.RunNone(server, "submodel.PatchSubmodelElementByPathValueOnly", storedSubmodel(ctx, server), func(s client.Server) error {
		return base.PatchSubmodelElementByPathValueOnly(ctx, s, idShortPath, submodelElement)
	}, func(c *effect.Call, before, after snapshot.State[types.ISubmodel]) {
		c.Ensure(snapshot.ValuesPatched(before.Value, after.Value, &idShortPath), "The patch of the values changes nothing but the values of the element")
		c.Ensure(snapshot.ValuesStored(submodelElement, after.Value, &idShortPath), "The normal view of the element gives back the values which were patched")
	})
}

// GetSubmodelElementByPathReference gets a reference to the element at the
// ID-short path.
//
// Implements GetSubmodelElementByPath-Reference: GET /submodel/submodel-elements/{idShortPath}/$reference
func GetSubmodelElementByPathReference(
	ctx context.Context,
	server client.Server,
	idShortPath string,
) (types.IReference, error) {
	return base.GetSubmodelElementByPathReference(ctx, server, idShortPath)
}

// GetSubmodelElementByPathPathOptions are the optional parameters of
// [GetSubmodelElementByPathPath].
type GetSubmodelElementByPathPathOptions = base.GetSubmodelElementByPathPathOptions

// GetSubmodelElementByPathPath gets the ID-short paths of the element at the
// ID-short path and of the elements below it.
//
// Implements GetSubmodelElementByPath-Path: GET /submodel/submodel-elements/{idShortPath}/$path
func GetSubmodelElementByPathPath(
	ctx context.Context,
	server client.Server,
	idShortPath string,
	options *GetSubmodelElementByPathPathOptions,
) ([]string, error) {
	return base.GetSubmodelElementByPathPath(ctx, server, idShortPath, options)
}
