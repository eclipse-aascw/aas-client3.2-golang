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

// GetAllSubmodelElementsOptions are the optional parameters of [GetAllSubmodelElements].
type GetAllSubmodelElementsOptions = base.GetAllSubmodelElementsOptions

// GetAllSubmodelElements lists a page of the top-level elements of the
// submodel with the given identifier.
//
// Follow the pages with [client.All].
//
// Implements GetAllSubmodelElements_SubmodelRepository: GET /submodels/{submodelIdentifier}/submodel-elements
func GetAllSubmodelElements(
	ctx context.Context,
	server client.Server,
	submodelIdentifier string,
	options *GetAllSubmodelElementsOptions,
) (types.IGetSubmodelElementsResult, error) {
	return base.GetAllSubmodelElements(ctx, server, submodelIdentifier, options)
}

// PostSubmodelElement creates a new top-level element in the submodel with
// the given identifier, and gives it as stored by the server.
//
// Implements PostSubmodelElement_SubmodelRepo: POST /submodels/{submodelIdentifier}/submodel-elements
//
// The sequential testing client checks that the server adds the element, and
// leaves the rest of the submodel as it was.
func PostSubmodelElement(
	ctx context.Context,
	server client.Server,
	submodelIdentifier string,
	submodelElement types.ISubmodelElement,
) (types.ISubmodelElement, error) {
	return effect.Run(server, "submodelrepository.PostSubmodelElement", storedSubmodel(ctx, server, submodelIdentifier), func(s client.Server) (types.ISubmodelElement, error) {
		return base.PostSubmodelElement(ctx, s, submodelIdentifier, submodelElement)
	}, func(c *effect.Call, got types.ISubmodelElement, before, after snapshot.State[types.ISubmodel]) {
		c.Ensure(snapshot.Added(before.Value, after.Value, nil, submodelElement), "The server adds the element, and leaves the rest of the submodel as it was")
	})
}

// GetAllSubmodelElementsMetadataOptions are the optional parameters of [GetAllSubmodelElementsMetadata].
type GetAllSubmodelElementsMetadataOptions = base.GetAllSubmodelElementsMetadataOptions

// GetAllSubmodelElementsMetadata lists a page of the metadata of the
// top-level elements of the submodel with the given identifier.
//
// Implements GetAllSubmodelElements-Metadata_SubmodelRepo: GET /submodels/{submodelIdentifier}/submodel-elements/$metadata
func GetAllSubmodelElementsMetadata(
	ctx context.Context,
	server client.Server,
	submodelIdentifier string,
	options *GetAllSubmodelElementsMetadataOptions,
) (types.IGetSubmodelElementsMetadataResult, error) {
	return base.GetAllSubmodelElementsMetadata(ctx, server, submodelIdentifier, options)
}

// GetAllSubmodelElementsValueOnlyOptions are the optional parameters of [GetAllSubmodelElementsValueOnly].
type GetAllSubmodelElementsValueOnlyOptions = base.GetAllSubmodelElementsValueOnlyOptions

// GetAllSubmodelElementsValueOnly lists a page of the ValueOnly
// serializations of the top-level elements of the submodel with the given
// identifier.
//
// Implements GetAllSubmodelElements-ValueOnly_SubmodelRepo: GET /submodels/{submodelIdentifier}/submodel-elements/$value
func GetAllSubmodelElementsValueOnly(
	ctx context.Context,
	server client.Server,
	submodelIdentifier string,
	options *GetAllSubmodelElementsValueOnlyOptions,
) (types.IGetSubmodelElementsValueResult, error) {
	return base.GetAllSubmodelElementsValueOnly(ctx, server, submodelIdentifier, options)
}

// GetAllSubmodelElementsReferenceOptions are the optional parameters of [GetAllSubmodelElementsReference].
type GetAllSubmodelElementsReferenceOptions = base.GetAllSubmodelElementsReferenceOptions

// GetAllSubmodelElementsReference lists a page of the references to the
// top-level elements of the submodel with the given identifier.
//
// Implements GetAllSubmodelElements-Reference_SubmodelRepo: GET /submodels/{submodelIdentifier}/submodel-elements/$reference
func GetAllSubmodelElementsReference(
	ctx context.Context,
	server client.Server,
	submodelIdentifier string,
	options *GetAllSubmodelElementsReferenceOptions,
) (types.IGetReferencesResult, error) {
	return base.GetAllSubmodelElementsReference(ctx, server, submodelIdentifier, options)
}

// GetAllSubmodelElementsPathOptions are the optional parameters of [GetAllSubmodelElementsPath].
type GetAllSubmodelElementsPathOptions = base.GetAllSubmodelElementsPathOptions

// GetAllSubmodelElementsPath lists a page of the ID-short paths of the
// elements of the submodel with the given identifier.
//
// Implements GetAllSubmodelElements-Path_SubmodelRepo: GET /submodels/{submodelIdentifier}/submodel-elements/$path
func GetAllSubmodelElementsPath(
	ctx context.Context,
	server client.Server,
	submodelIdentifier string,
	options *GetAllSubmodelElementsPathOptions,
) (types.IGetPathItemsResult, error) {
	return base.GetAllSubmodelElementsPath(ctx, server, submodelIdentifier, options)
}

// GetSubmodelElementByPathOptions are the optional parameters of [GetSubmodelElementByPath].
type GetSubmodelElementByPathOptions = base.GetSubmodelElementByPathOptions

// GetSubmodelElementByPath gets the element at the ID-short path in the
// submodel with the given identifier.
//
// Implements GetSubmodelElementByPath_SubmodelRepo: GET /submodels/{submodelIdentifier}/submodel-elements/{idShortPath}
func GetSubmodelElementByPath(
	ctx context.Context,
	server client.Server,
	submodelIdentifier string,
	idShortPath string,
	options *GetSubmodelElementByPathOptions,
) (types.ISubmodelElement, error) {
	return base.GetSubmodelElementByPath(ctx, server, submodelIdentifier, idShortPath, options)
}

// PostSubmodelElementByPath creates a new element in the collection, list or
// entity at the ID-short path, and gives it as stored by the server.
//
// Implements PostSubmodelElementByPath_SubmodelRepo: POST /submodels/{submodelIdentifier}/submodel-elements/{idShortPath}
//
// The sequential testing client checks that the server adds the element to its
// parent, and leaves the rest of the submodel as it was.
func PostSubmodelElementByPath(
	ctx context.Context,
	server client.Server,
	submodelIdentifier string,
	idShortPath string,
	submodelElement types.ISubmodelElement,
) (types.ISubmodelElement, error) {
	return effect.Run(server, "submodelrepository.PostSubmodelElementByPath", storedSubmodel(ctx, server, submodelIdentifier), func(s client.Server) (types.ISubmodelElement, error) {
		return base.PostSubmodelElementByPath(ctx, s, submodelIdentifier, idShortPath, submodelElement)
	}, func(c *effect.Call, got types.ISubmodelElement, before, after snapshot.State[types.ISubmodel]) {
		c.Ensure(snapshot.Added(before.Value, after.Value, &idShortPath, submodelElement), "The server adds the element to its parent, and leaves the rest of the submodel as it was")
	})
}

// PutSubmodelElementByPath replaces the element at the ID-short path, or
// creates it if there is none.
//
// Implements PutSubmodelElementByPath_SubmodelRepo: PUT /submodels/{submodelIdentifier}/submodel-elements/{idShortPath}
//
// The sequential testing client checks that the server stores the element as
// sent, leaves the rest of the submodel as it was, and answers 201 exactly if the
// element did not exist before.
func PutSubmodelElementByPath(
	ctx context.Context,
	server client.Server,
	submodelIdentifier string,
	idShortPath string,
	submodelElement types.ISubmodelElement,
) error {
	return effect.RunNone(server, "submodelrepository.PutSubmodelElementByPath", storedSubmodel(ctx, server, submodelIdentifier), func(s client.Server) error {
		return base.PutSubmodelElementByPath(ctx, s, submodelIdentifier, idShortPath, submodelElement)
	}, func(c *effect.Call, before, after snapshot.State[types.ISubmodel]) {
		c.Created(snapshot.Find(before.Value, idShortPath) != nil, "element")
		c.Ensure(snapshot.Same(snapshot.WithElement(before.Value, idShortPath, submodelElement), after.Value), "The server stores the element as sent, and leaves the rest of the submodel as it was")
	})
}

// PatchSubmodelElementByPath updates the element at the ID-short path with
// the attributes set in submodelElement.
//
// Implements PatchSubmodelElementByPath_SubmodelRepo: PATCH /submodels/{submodelIdentifier}/submodel-elements/{idShortPath}
//
// The sequential testing client checks that the rest of the submodel stays as it
// was; Part 2 does not say how a patch merges with the stored element.
func PatchSubmodelElementByPath(
	ctx context.Context,
	server client.Server,
	submodelIdentifier string,
	idShortPath string,
	submodelElement types.ISubmodelElement,
) error {
	return effect.RunNone(server, "submodelrepository.PatchSubmodelElementByPath", storedSubmodel(ctx, server, submodelIdentifier), func(s client.Server) error {
		return base.PatchSubmodelElementByPath(ctx, s, submodelIdentifier, idShortPath, submodelElement)
	}, func(c *effect.Call, before, after snapshot.State[types.ISubmodel]) {
		c.Ensure(snapshot.ChangedOnlyAt(before.Value, after.Value, idShortPath), "The patch changes only the element at the path")
	})
}

// DeleteSubmodelElementByPath deletes the element at the ID-short path.
//
// Implements DeleteSubmodelElementByPath_SubmodelRepo: DELETE /submodels/{submodelIdentifier}/submodel-elements/{idShortPath}
//
// The sequential testing client checks that the server removes the element, and
// leaves the rest of the submodel as it was.
func DeleteSubmodelElementByPath(
	ctx context.Context,
	server client.Server,
	submodelIdentifier string,
	idShortPath string,
) error {
	return effect.RunNone(server, "submodelrepository.DeleteSubmodelElementByPath", storedSubmodel(ctx, server, submodelIdentifier), func(s client.Server) error {
		return base.DeleteSubmodelElementByPath(ctx, s, submodelIdentifier, idShortPath)
	}, func(c *effect.Call, before, after snapshot.State[types.ISubmodel]) {
		c.Ensure(snapshot.Same(snapshot.Without(before.Value, idShortPath), after.Value), "The server removes the element, and leaves the rest of the submodel as it was")
	})
}

// GetSubmodelElementByPathMetadata gets the metadata of the element at the
// ID-short path.
//
// Implements GetSubmodelElementByPath-Metadata_SubmodelRepo: GET /submodels/{submodelIdentifier}/submodel-elements/{idShortPath}/$metadata
func GetSubmodelElementByPathMetadata(
	ctx context.Context,
	server client.Server,
	submodelIdentifier string,
	idShortPath string,
) (types.ISubmodelElementMetadata, error) {
	return base.GetSubmodelElementByPathMetadata(ctx, server, submodelIdentifier, idShortPath)
}

// PatchSubmodelElementByPathMetadata updates the metadata of the element at
// the ID-short path.
//
// Implements PatchSubmodelElementByPath-Metadata_SubmodelRepo: PATCH /submodels/{submodelIdentifier}/submodel-elements/{idShortPath}/$metadata
//
// The sequential testing client checks that the value and the children of the
// element, and the rest of the submodel, stay as they were.
func PatchSubmodelElementByPathMetadata(
	ctx context.Context,
	server client.Server,
	submodelIdentifier string,
	idShortPath string,
	submodelElementMetadata types.ISubmodelElementMetadata,
) error {
	return effect.RunNone(server, "submodelrepository.PatchSubmodelElementByPathMetadata", storedSubmodel(ctx, server, submodelIdentifier), func(s client.Server) error {
		return base.PatchSubmodelElementByPathMetadata(ctx, s, submodelIdentifier, idShortPath, submodelElementMetadata)
	}, func(c *effect.Call, before, after snapshot.State[types.ISubmodel]) {
		c.Ensure(snapshot.MetadataPatched(before.Value, after.Value, &idShortPath), "The patch of the metadata leaves the value and the children of the element, and the rest of the submodel, as they were")
	})
}

// GetSubmodelElementByPathValueOnlyOptions are the optional parameters of [GetSubmodelElementByPathValueOnly].
type GetSubmodelElementByPathValueOnlyOptions = base.GetSubmodelElementByPathValueOnlyOptions

// GetSubmodelElementByPathValueOnly gets the ValueOnly serialization of the
// element at the ID-short path, as parsed JSON.
//
// Implements GetSubmodelElementByPath-ValueOnly_SubmodelRepo: GET /submodels/{submodelIdentifier}/submodel-elements/{idShortPath}/$value
func GetSubmodelElementByPathValueOnly(
	ctx context.Context,
	server client.Server,
	submodelIdentifier string,
	idShortPath string,
	options *GetSubmodelElementByPathValueOnlyOptions,
) (types.JsonValue, error) {
	return base.GetSubmodelElementByPathValueOnly(ctx, server, submodelIdentifier, idShortPath, options)
}

// PatchSubmodelElementByPathValueOnly updates the value of the element at the
// ID-short path.
//
// The client sends the ValueOnly serialization of submodelElement; an
// element without a value, such as an operation, gives an error matching
// [client.ErrInvalidArgument].
//
// Implements PatchSubmodelElementByPath-ValueOnly_SubmodelRepo: PATCH /submodels/{submodelIdentifier}/submodel-elements/{idShortPath}/$value
//
// The sequential testing client checks that the values are stored, and nothing
// else changes.
func PatchSubmodelElementByPathValueOnly(
	ctx context.Context,
	server client.Server,
	submodelIdentifier string,
	idShortPath string,
	submodelElement types.ISubmodelElement,
) error {
	return effect.RunNone(server, "submodelrepository.PatchSubmodelElementByPathValueOnly", storedSubmodel(ctx, server, submodelIdentifier), func(s client.Server) error {
		return base.PatchSubmodelElementByPathValueOnly(ctx, s, submodelIdentifier, idShortPath, submodelElement)
	}, func(c *effect.Call, before, after snapshot.State[types.ISubmodel]) {
		c.Ensure(snapshot.ValuesPatched(before.Value, after.Value, &idShortPath), "The patch of the values changes nothing but the values of the element")
		c.Ensure(snapshot.ValuesStored(submodelElement, after.Value, &idShortPath), "The normal view of the element gives back the values which were patched")
	})
}

// GetSubmodelElementByPathReference gets a reference to the element at the
// ID-short path.
//
// Implements GetSubmodelElementByPath-Reference_SubmodelRepo: GET /submodels/{submodelIdentifier}/submodel-elements/{idShortPath}/$reference
func GetSubmodelElementByPathReference(
	ctx context.Context,
	server client.Server,
	submodelIdentifier string,
	idShortPath string,
) (types.IReference, error) {
	return base.GetSubmodelElementByPathReference(ctx, server, submodelIdentifier, idShortPath)
}

// GetSubmodelElementByPathPathOptions are the optional parameters of [GetSubmodelElementByPathPath].
type GetSubmodelElementByPathPathOptions = base.GetSubmodelElementByPathPathOptions

// GetSubmodelElementByPathPath gets the ID-short paths of the element at the
// ID-short path and of the elements below it.
//
// Implements GetSubmodelElementByPath-Path_SubmodelRepo: GET /submodels/{submodelIdentifier}/submodel-elements/{idShortPath}/$path
func GetSubmodelElementByPathPath(
	ctx context.Context,
	server client.Server,
	submodelIdentifier string,
	idShortPath string,
	options *GetSubmodelElementByPathPathOptions,
) ([]string, error) {
	return base.GetSubmodelElementByPathPath(ctx, server, submodelIdentifier, idShortPath, options)
}
