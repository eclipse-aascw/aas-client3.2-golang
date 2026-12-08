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

// GetAllSubmodelElementsOptions are the optional parameters of
// [GetAllSubmodelElements].
type GetAllSubmodelElementsOptions = base.GetAllSubmodelElementsOptions

// GetAllSubmodelElements lists a page of the top-level elements of the
// submodel with the given identifier through the Asset Administration Shell.
//
// Follow the pages with [client.All].
//
// Implements GetAllSubmodelElements_AasRepository: GET /shells/{aasIdentifier}/submodels/{submodelIdentifier}/submodel-elements
func GetAllSubmodelElements(
	ctx context.Context,
	server client.Server,
	aasIdentifier string,
	submodelIdentifier string,
	options *GetAllSubmodelElementsOptions,
) (types.IGetSubmodelElementsResult, error) {
	return base.GetAllSubmodelElements(ctx, server, aasIdentifier, submodelIdentifier, options)
}

// PostSubmodelElement creates a new top-level element in the submodel with
// the given identifier through the Asset Administration Shell, and gives it
// as stored by the server.
//
// Implements PostSubmodelElement_AasRepository: POST /shells/{aasIdentifier}/submodels/{submodelIdentifier}/submodel-elements
//
// The sequential testing client checks that the server adds the element, and
// leaves the rest of the submodel as it was.
func PostSubmodelElement(
	ctx context.Context,
	server client.Server,
	aasIdentifier string,
	submodelIdentifier string,
	submodelElement types.ISubmodelElement,
) (types.ISubmodelElement, error) {
	return effect.Run(server, "aasrepository.PostSubmodelElement", storedSubmodel(ctx, server, aasIdentifier, submodelIdentifier), func(s client.Server) (types.ISubmodelElement, error) {
		return base.PostSubmodelElement(ctx, s, aasIdentifier, submodelIdentifier, submodelElement)
	}, func(c *effect.Call, got types.ISubmodelElement, before, after snapshot.State[types.ISubmodel]) {
		c.Ensure(snapshot.Added(before.Value, after.Value, nil, submodelElement), "The server adds the element, and leaves the rest of the submodel as it was")
	})
}

// GetAllSubmodelElementsMetadataOptions are the optional parameters of
// [GetAllSubmodelElementsMetadata].
type GetAllSubmodelElementsMetadataOptions = base.GetAllSubmodelElementsMetadataOptions

// GetAllSubmodelElementsMetadata lists a page of the metadata of the
// top-level elements of the submodel with the given identifier through the
// Asset Administration Shell.
//
// Implements GetAllSubmodelElements-Metadata_AasRepository: GET /shells/{aasIdentifier}/submodels/{submodelIdentifier}/submodel-elements/$metadata
func GetAllSubmodelElementsMetadata(
	ctx context.Context,
	server client.Server,
	aasIdentifier string,
	submodelIdentifier string,
	options *GetAllSubmodelElementsMetadataOptions,
) (types.IGetSubmodelElementsMetadataResult, error) {
	return base.GetAllSubmodelElementsMetadata(ctx, server, aasIdentifier, submodelIdentifier, options)
}

// GetAllSubmodelElementsValueOnlyOptions are the optional parameters of
// [GetAllSubmodelElementsValueOnly].
type GetAllSubmodelElementsValueOnlyOptions = base.GetAllSubmodelElementsValueOnlyOptions

// GetAllSubmodelElementsValueOnly lists a page of the ValueOnly
// serializations of the top-level elements of the submodel with the given
// identifier through the Asset Administration Shell.
//
// Unlike the variant of the Submodel Repository, the OpenAPI gives this
// operation no extent.
//
// Implements GetAllSubmodelElements-ValueOnly_AasRepository: GET /shells/{aasIdentifier}/submodels/{submodelIdentifier}/submodel-elements/$value
func GetAllSubmodelElementsValueOnly(
	ctx context.Context,
	server client.Server,
	aasIdentifier string,
	submodelIdentifier string,
	options *GetAllSubmodelElementsValueOnlyOptions,
) (types.IGetSubmodelElementsValueResult, error) {
	return base.GetAllSubmodelElementsValueOnly(ctx, server, aasIdentifier, submodelIdentifier, options)
}

// GetAllSubmodelElementsReferenceOptions are the optional parameters of
// [GetAllSubmodelElementsReference].
type GetAllSubmodelElementsReferenceOptions = base.GetAllSubmodelElementsReferenceOptions

// GetAllSubmodelElementsReference lists a page of the references to the
// top-level elements of the submodel with the given identifier through the
// Asset Administration Shell.
//
// Implements GetAllSubmodelElements-Reference_AasRepository: GET /shells/{aasIdentifier}/submodels/{submodelIdentifier}/submodel-elements/$reference
func GetAllSubmodelElementsReference(
	ctx context.Context,
	server client.Server,
	aasIdentifier string,
	submodelIdentifier string,
	options *GetAllSubmodelElementsReferenceOptions,
) (types.IGetReferencesResult, error) {
	return base.GetAllSubmodelElementsReference(ctx, server, aasIdentifier, submodelIdentifier, options)
}

// GetAllSubmodelElementsPathOptions are the optional parameters of
// [GetAllSubmodelElementsPath].
type GetAllSubmodelElementsPathOptions = base.GetAllSubmodelElementsPathOptions

// GetAllSubmodelElementsPath lists a page of the ID-short paths of the
// elements of the submodel with the given identifier through the Asset
// Administration Shell.
//
// Implements GetAllSubmodelElements-Path_AasRepository: GET /shells/{aasIdentifier}/submodels/{submodelIdentifier}/submodel-elements/$path
func GetAllSubmodelElementsPath(
	ctx context.Context,
	server client.Server,
	aasIdentifier string,
	submodelIdentifier string,
	options *GetAllSubmodelElementsPathOptions,
) (types.IGetPathItemsResult, error) {
	return base.GetAllSubmodelElementsPath(ctx, server, aasIdentifier, submodelIdentifier, options)
}

// GetSubmodelElementByPathOptions are the optional parameters of
// [GetSubmodelElementByPath].
type GetSubmodelElementByPathOptions = base.GetSubmodelElementByPathOptions

// GetSubmodelElementByPath gets the element at the ID-short path in the
// submodel with the given identifier through the Asset Administration Shell.
//
// Implements GetSubmodelElementByPath_AasRepository: GET /shells/{aasIdentifier}/submodels/{submodelIdentifier}/submodel-elements/{idShortPath}
func GetSubmodelElementByPath(
	ctx context.Context,
	server client.Server,
	aasIdentifier string,
	submodelIdentifier string,
	idShortPath string,
	options *GetSubmodelElementByPathOptions,
) (types.ISubmodelElement, error) {
	return base.GetSubmodelElementByPath(ctx, server, aasIdentifier, submodelIdentifier, idShortPath, options)
}

// PostSubmodelElementByPath creates a new element in the collection, list or
// entity at the ID-short path, and gives it as stored by the server.
//
// Implements PostSubmodelElementByPath_AasRepository: POST /shells/{aasIdentifier}/submodels/{submodelIdentifier}/submodel-elements/{idShortPath}
//
// The sequential testing client checks that the server adds the element to its
// parent, and leaves the rest of the submodel as it was.
func PostSubmodelElementByPath(
	ctx context.Context,
	server client.Server,
	aasIdentifier string,
	submodelIdentifier string,
	idShortPath string,
	submodelElement types.ISubmodelElement,
) (types.ISubmodelElement, error) {
	return effect.Run(server, "aasrepository.PostSubmodelElementByPath", storedSubmodel(ctx, server, aasIdentifier, submodelIdentifier), func(s client.Server) (types.ISubmodelElement, error) {
		return base.PostSubmodelElementByPath(ctx, s, aasIdentifier, submodelIdentifier, idShortPath, submodelElement)
	}, func(c *effect.Call, got types.ISubmodelElement, before, after snapshot.State[types.ISubmodel]) {
		c.Ensure(snapshot.Added(before.Value, after.Value, &idShortPath, submodelElement), "The server adds the element to its parent, and leaves the rest of the submodel as it was")
	})
}

// PutSubmodelElementByPath replaces the element at the ID-short path, or
// creates it if there is none.
//
// Implements PutSubmodelElementByPath_AasRepository: PUT /shells/{aasIdentifier}/submodels/{submodelIdentifier}/submodel-elements/{idShortPath}
//
// The sequential testing client checks that the server stores the element as
// sent, leaves the rest of the submodel as it was, and answers 201 exactly if the
// element did not exist before.
func PutSubmodelElementByPath(
	ctx context.Context,
	server client.Server,
	aasIdentifier string,
	submodelIdentifier string,
	idShortPath string,
	submodelElement types.ISubmodelElement,
) error {
	return effect.RunNone(server, "aasrepository.PutSubmodelElementByPath", storedSubmodel(ctx, server, aasIdentifier, submodelIdentifier), func(s client.Server) error {
		return base.PutSubmodelElementByPath(ctx, s, aasIdentifier, submodelIdentifier, idShortPath, submodelElement)
	}, func(c *effect.Call, before, after snapshot.State[types.ISubmodel]) {
		c.Created(snapshot.Find(before.Value, idShortPath) != nil, "element")
		c.Ensure(snapshot.Same(snapshot.WithElement(before.Value, idShortPath, submodelElement), after.Value), "The server stores the element as sent, and leaves the rest of the submodel as it was")
	})
}

// PatchSubmodelElementValueByPathOptions are the optional parameters of
// [PatchSubmodelElementValueByPath].
type PatchSubmodelElementValueByPathOptions = base.PatchSubmodelElementValueByPathOptions

// PatchSubmodelElementValueByPath updates the element at the ID-short path
// with the attributes set in submodelElement.
//
// Implements PatchSubmodelElementValueByPath_AasRepository: PATCH /shells/{aasIdentifier}/submodels/{submodelIdentifier}/submodel-elements/{idShortPath}
//
// The sequential testing client checks that the rest of the submodel stays as it
// was; Part 2 does not say how a patch merges with the stored element.
func PatchSubmodelElementValueByPath(
	ctx context.Context,
	server client.Server,
	aasIdentifier string,
	submodelIdentifier string,
	idShortPath string,
	submodelElement types.ISubmodelElement,
	options *PatchSubmodelElementValueByPathOptions,
) error {
	return effect.RunNone(server, "aasrepository.PatchSubmodelElementValueByPath", storedSubmodel(ctx, server, aasIdentifier, submodelIdentifier), func(s client.Server) error {
		return base.PatchSubmodelElementValueByPath(ctx, s, aasIdentifier, submodelIdentifier, idShortPath, submodelElement, options)
	}, func(c *effect.Call, before, after snapshot.State[types.ISubmodel]) {
		c.Ensure(snapshot.ChangedOnlyAt(before.Value, after.Value, idShortPath), "The patch changes only the element at the path")
	})
}

// DeleteSubmodelElementByPath deletes the element at the ID-short path.
//
// Implements DeleteSubmodelElementByPath_AasRepository: DELETE /shells/{aasIdentifier}/submodels/{submodelIdentifier}/submodel-elements/{idShortPath}
//
// The sequential testing client checks that the server removes the element, and
// leaves the rest of the submodel as it was.
func DeleteSubmodelElementByPath(
	ctx context.Context,
	server client.Server,
	aasIdentifier string,
	submodelIdentifier string,
	idShortPath string,
) error {
	return effect.RunNone(server, "aasrepository.DeleteSubmodelElementByPath", storedSubmodel(ctx, server, aasIdentifier, submodelIdentifier), func(s client.Server) error {
		return base.DeleteSubmodelElementByPath(ctx, s, aasIdentifier, submodelIdentifier, idShortPath)
	}, func(c *effect.Call, before, after snapshot.State[types.ISubmodel]) {
		c.Ensure(snapshot.Same(snapshot.Without(before.Value, idShortPath), after.Value), "The server removes the element, and leaves the rest of the submodel as it was")
	})
}

// GetSubmodelElementByPathMetadata gets the metadata of the element at the
// ID-short path.
//
// Implements GetSubmodelElementByPath-Metadata_AasRepository: GET /shells/{aasIdentifier}/submodels/{submodelIdentifier}/submodel-elements/{idShortPath}/$metadata
func GetSubmodelElementByPathMetadata(
	ctx context.Context,
	server client.Server,
	aasIdentifier string,
	submodelIdentifier string,
	idShortPath string,
) (types.ISubmodelElementMetadata, error) {
	return base.GetSubmodelElementByPathMetadata(ctx, server, aasIdentifier, submodelIdentifier, idShortPath)
}

// PatchSubmodelElementValueByPathMetadata updates the metadata of the element
// at the ID-short path.
//
// Implements PatchSubmodelElementValueByPath-Metadata: PATCH /shells/{aasIdentifier}/submodels/{submodelIdentifier}/submodel-elements/{idShortPath}/$metadata
//
// The sequential testing client checks that the value and the children of the
// element, and the rest of the submodel, stay as they were.
func PatchSubmodelElementValueByPathMetadata(
	ctx context.Context,
	server client.Server,
	aasIdentifier string,
	submodelIdentifier string,
	idShortPath string,
	submodelElementMetadata types.ISubmodelElementMetadata,
) error {
	return effect.RunNone(server, "aasrepository.PatchSubmodelElementValueByPathMetadata", storedSubmodel(ctx, server, aasIdentifier, submodelIdentifier), func(s client.Server) error {
		return base.PatchSubmodelElementValueByPathMetadata(ctx, s, aasIdentifier, submodelIdentifier, idShortPath, submodelElementMetadata)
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
// Implements GetSubmodelElementByPath-ValueOnly_AasRepository: GET /shells/{aasIdentifier}/submodels/{submodelIdentifier}/submodel-elements/{idShortPath}/$value
func GetSubmodelElementByPathValueOnly(
	ctx context.Context,
	server client.Server,
	aasIdentifier string,
	submodelIdentifier string,
	idShortPath string,
	options *GetSubmodelElementByPathValueOnlyOptions,
) (types.JsonValue, error) {
	return base.GetSubmodelElementByPathValueOnly(ctx, server, aasIdentifier, submodelIdentifier, idShortPath, options)
}

// PatchSubmodelElementValueByPathValueOnlyOptions are the optional parameters of
// [PatchSubmodelElementValueByPathValueOnly].
type PatchSubmodelElementValueByPathValueOnlyOptions = base.PatchSubmodelElementValueByPathValueOnlyOptions

// PatchSubmodelElementValueByPathValueOnly updates the value of the element
// at the ID-short path.
//
// The client sends the ValueOnly serialization of submodelElement; an
// element without a value, such as an operation, gives an error matching
// [client.ErrInvalidArgument].
//
// Implements PatchSubmodelElementValueByPath-ValueOnly: PATCH /shells/{aasIdentifier}/submodels/{submodelIdentifier}/submodel-elements/{idShortPath}/$value
//
// The sequential testing client checks that the values are stored, and nothing
// else changes.
func PatchSubmodelElementValueByPathValueOnly(
	ctx context.Context,
	server client.Server,
	aasIdentifier string,
	submodelIdentifier string,
	idShortPath string,
	submodelElement types.ISubmodelElement,
	options *PatchSubmodelElementValueByPathValueOnlyOptions,
) error {
	return effect.RunNone(server, "aasrepository.PatchSubmodelElementValueByPathValueOnly", storedSubmodel(ctx, server, aasIdentifier, submodelIdentifier), func(s client.Server) error {
		return base.PatchSubmodelElementValueByPathValueOnly(ctx, s, aasIdentifier, submodelIdentifier, idShortPath, submodelElement, options)
	}, func(c *effect.Call, before, after snapshot.State[types.ISubmodel]) {
		c.Ensure(snapshot.ValuesPatched(before.Value, after.Value, &idShortPath), "The patch of the values changes nothing but the values of the element")
		c.Ensure(snapshot.ValuesStored(submodelElement, after.Value, &idShortPath), "The normal view of the element gives back the values which were patched")
	})
}

// GetSubmodelElementByPathReference gets a reference to the element at the
// ID-short path.
//
// Implements GetSubmodelElementByPath-Reference_AasRepository: GET /shells/{aasIdentifier}/submodels/{submodelIdentifier}/submodel-elements/{idShortPath}/$reference
func GetSubmodelElementByPathReference(
	ctx context.Context,
	server client.Server,
	aasIdentifier string,
	submodelIdentifier string,
	idShortPath string,
) (types.IReference, error) {
	return base.GetSubmodelElementByPathReference(ctx, server, aasIdentifier, submodelIdentifier, idShortPath)
}

// GetSubmodelElementByPathPathOptions are the optional parameters of
// [GetSubmodelElementByPathPath].
type GetSubmodelElementByPathPathOptions = base.GetSubmodelElementByPathPathOptions

// GetSubmodelElementByPathPath gets the ID-short paths of the element at the
// ID-short path and of the elements below it.
//
// Implements GetSubmodelElementByPath-Path_AasRepository: GET /shells/{aasIdentifier}/submodels/{submodelIdentifier}/submodel-elements/{idShortPath}/$path
func GetSubmodelElementByPathPath(
	ctx context.Context,
	server client.Server,
	aasIdentifier string,
	submodelIdentifier string,
	idShortPath string,
	options *GetSubmodelElementByPathPathOptions,
) ([]string, error) {
	return base.GetSubmodelElementByPathPath(ctx, server, aasIdentifier, submodelIdentifier, idShortPath, options)
}
