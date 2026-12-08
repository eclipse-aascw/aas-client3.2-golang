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

// GetAllSubmodelElementsOptions are the optional parameters of
// [GetAllSubmodelElements].
type GetAllSubmodelElementsOptions = aas.GetAllSubmodelElementsOptions

// GetAllSubmodelElements lists a page of the top-level elements of the
// submodel with the given identifier.
//
// Follow the pages with [client.All].
//
// Implements GetAllSubmodelElements_AAS: GET /aas/submodels/{submodelIdentifier}/submodel-elements
func GetAllSubmodelElements(
	ctx context.Context,
	server client.Server,
	submodelIdentifier string,
	options *GetAllSubmodelElementsOptions,
) (types.IGetSubmodelElementsResult, error) {
	c := check.Begin(ctx, server, "aas.GetAllSubmodelElements")
	o := check.Options(options)
	c.Identifier("submodelIdentifier", submodelIdentifier)
	c.Limit(o.Limit)
	return check.Do(c, func(s client.Server) (types.IGetSubmodelElementsResult, error) {
		return aas.GetAllSubmodelElements(ctx, s, submodelIdentifier, options)
	}, func(x *check.Exchange, got types.IGetSubmodelElementsResult) {
		c.GotElements(x, o.Limit, o.Extent, got)
	})
}

// PostSubmodelElement creates a new top-level element in the submodel with
// the given identifier, and gives it as stored by the server.
//
// Implements PostSubmodelElement_AAS: POST /aas/submodels/{submodelIdentifier}/submodel-elements
func PostSubmodelElement(
	ctx context.Context,
	server client.Server,
	submodelIdentifier string,
	submodelElement types.ISubmodelElement,
) (types.ISubmodelElement, error) {
	c := check.Begin(ctx, server, "aas.PostSubmodelElement")
	c.Identifier("submodelIdentifier", submodelIdentifier)
	c.Valid("submodelElement", submodelElement)
	c.HasIDShort("submodelElement", submodelElement)
	check.Freeze(c, "submodelElement", submodelElement)
	return check.Do(c, func(s client.Server) (types.ISubmodelElement, error) {
		return aas.PostSubmodelElement(ctx, s, submodelIdentifier, submodelElement)
	}, func(x *check.Exchange, got types.ISubmodelElement) {
		c.PostedElement(x, submodelElement, got)
	})
}

// GetAllSubmodelElementsMetadataOptions are the optional parameters of
// [GetAllSubmodelElementsMetadata].
type GetAllSubmodelElementsMetadataOptions = aas.GetAllSubmodelElementsMetadataOptions

// GetAllSubmodelElementsMetadata lists a page of the metadata of the
// top-level elements of the submodel with the given identifier.
//
// Implements GetAllSubmodelElements-Metadata_AAS: GET /aas/submodels/{submodelIdentifier}/submodel-elements/$metadata
func GetAllSubmodelElementsMetadata(
	ctx context.Context,
	server client.Server,
	submodelIdentifier string,
	options *GetAllSubmodelElementsMetadataOptions,
) (types.IGetSubmodelElementsMetadataResult, error) {
	c := check.Begin(ctx, server, "aas.GetAllSubmodelElementsMetadata")
	o := check.Options(options)
	c.Identifier("submodelIdentifier", submodelIdentifier)
	c.Limit(o.Limit)
	return check.Do(c, func(s client.Server) (types.IGetSubmodelElementsMetadataResult, error) {
		return aas.GetAllSubmodelElementsMetadata(ctx, s, submodelIdentifier, options)
	}, func(x *check.Exchange, got types.IGetSubmodelElementsMetadataResult) {
		c.GotPage(x, o.Limit, len(got.Result()), got)
	})
}

// GetAllSubmodelElementsValueOnlyOptions are the optional parameters of
// [GetAllSubmodelElementsValueOnly].
type GetAllSubmodelElementsValueOnlyOptions = aas.GetAllSubmodelElementsValueOnlyOptions

// GetAllSubmodelElementsValueOnly lists a page of the ValueOnly
// serializations of the top-level elements of the submodel with the given
// identifier.
//
// Implements GetAllSubmodelElements-ValueOnly_AAS: GET /aas/submodels/{submodelIdentifier}/submodel-elements/$value
func GetAllSubmodelElementsValueOnly(
	ctx context.Context,
	server client.Server,
	submodelIdentifier string,
	options *GetAllSubmodelElementsValueOnlyOptions,
) (types.IGetSubmodelElementsValueResult, error) {
	c := check.Begin(ctx, server, "aas.GetAllSubmodelElementsValueOnly")
	o := check.Options(options)
	c.Identifier("submodelIdentifier", submodelIdentifier)
	c.Limit(o.Limit)
	return check.Do(c, func(s client.Server) (types.IGetSubmodelElementsValueResult, error) {
		return aas.GetAllSubmodelElementsValueOnly(ctx, s, submodelIdentifier, options)
	}, func(x *check.Exchange, got types.IGetSubmodelElementsValueResult) {
		c.GotElementsValueOnly(x, o.Limit, got)
	})
}

// GetAllSubmodelElementsReferenceOptions are the optional parameters of
// [GetAllSubmodelElementsReference].
type GetAllSubmodelElementsReferenceOptions = aas.GetAllSubmodelElementsReferenceOptions

// GetAllSubmodelElementsReference lists a page of the references to the
// top-level elements of the submodel with the given identifier.
//
// Implements GetAllSubmodelElementsReference_AAS: GET /aas/submodels/{submodelIdentifier}/submodel-elements/$reference
func GetAllSubmodelElementsReference(
	ctx context.Context,
	server client.Server,
	submodelIdentifier string,
	options *GetAllSubmodelElementsReferenceOptions,
) (types.IGetReferencesResult, error) {
	c := check.Begin(ctx, server, "aas.GetAllSubmodelElementsReference")
	o := check.Options(options)
	c.Identifier("submodelIdentifier", submodelIdentifier)
	c.Limit(o.Limit)
	return check.Do(c, func(s client.Server) (types.IGetReferencesResult, error) {
		return aas.GetAllSubmodelElementsReference(ctx, s, submodelIdentifier, options)
	}, func(x *check.Exchange, got types.IGetReferencesResult) {
		c.GotElementsReference(x, &submodelIdentifier, o.Limit, got)
	})
}

// GetAllSubmodelElementsPathOptions are the optional parameters of
// [GetAllSubmodelElementsPath].
type GetAllSubmodelElementsPathOptions = aas.GetAllSubmodelElementsPathOptions

// GetAllSubmodelElementsPath lists a page of the ID-short paths of the
// elements of the submodel with the given identifier.
//
// Implements GetAllSubmodelElementsPath_AAS: GET /aas/submodels/{submodelIdentifier}/submodel-elements/$path
func GetAllSubmodelElementsPath(
	ctx context.Context,
	server client.Server,
	submodelIdentifier string,
	options *GetAllSubmodelElementsPathOptions,
) (types.IGetPathItemsResult, error) {
	c := check.Begin(ctx, server, "aas.GetAllSubmodelElementsPath")
	o := check.Options(options)
	c.Identifier("submodelIdentifier", submodelIdentifier)
	c.Limit(o.Limit)
	return check.Do(c, func(s client.Server) (types.IGetPathItemsResult, error) {
		return aas.GetAllSubmodelElementsPath(ctx, s, submodelIdentifier, options)
	}, func(x *check.Exchange, got types.IGetPathItemsResult) {
		c.GotPage(x, o.Limit, len(got.Result()), got)
	})
}

// GetSubmodelElementByPathOptions are the optional parameters of
// [GetSubmodelElementByPath].
type GetSubmodelElementByPathOptions = aas.GetSubmodelElementByPathOptions

// GetSubmodelElementByPath gets the element at the ID-short path in the
// submodel with the given identifier.
//
// Implements GetSubmodelElementByPath_AAS: GET /aas/submodels/{submodelIdentifier}/submodel-elements/{idShortPath}
func GetSubmodelElementByPath(
	ctx context.Context,
	server client.Server,
	submodelIdentifier string,
	idShortPath string,
	options *GetSubmodelElementByPathOptions,
) (types.ISubmodelElement, error) {
	c := check.Begin(ctx, server, "aas.GetSubmodelElementByPath")
	o := check.Options(options)
	c.Identifier("submodelIdentifier", submodelIdentifier)
	c.Identifier("idShortPath", idShortPath)
	return check.Do(c, func(s client.Server) (types.ISubmodelElement, error) {
		return aas.GetSubmodelElementByPath(ctx, s, submodelIdentifier, idShortPath, options)
	}, func(x *check.Exchange, got types.ISubmodelElement) {
		c.GotElement(x, idShortPath, o.Level, o.Extent, got)
	})
}

// PostSubmodelElementByPath creates a new element in the collection, list or
// entity at the ID-short path, and gives it as stored by the server.
//
// Implements PostSubmodelElementByPath_AAS: POST /aas/submodels/{submodelIdentifier}/submodel-elements/{idShortPath}
func PostSubmodelElementByPath(
	ctx context.Context,
	server client.Server,
	submodelIdentifier string,
	idShortPath string,
	submodelElement types.ISubmodelElement,
) (types.ISubmodelElement, error) {
	c := check.Begin(ctx, server, "aas.PostSubmodelElementByPath")
	c.Identifier("submodelIdentifier", submodelIdentifier)
	c.Identifier("idShortPath", idShortPath)
	c.Valid("submodelElement", submodelElement)
	check.Freeze(c, "submodelElement", submodelElement)
	return check.Do(c, func(s client.Server) (types.ISubmodelElement, error) {
		return aas.PostSubmodelElementByPath(ctx, s, submodelIdentifier, idShortPath, submodelElement)
	}, func(x *check.Exchange, got types.ISubmodelElement) {
		c.PostedElement(x, submodelElement, got)
	})
}

// PutSubmodelElementByPath replaces the element at the ID-short path, or
// creates it if there is none.
//
// Implements PutSubmodelElementByPath_AAS: PUT /aas/submodels/{submodelIdentifier}/submodel-elements/{idShortPath}
func PutSubmodelElementByPath(
	ctx context.Context,
	server client.Server,
	submodelIdentifier string,
	idShortPath string,
	submodelElement types.ISubmodelElement,
) error {
	c := check.Begin(ctx, server, "aas.PutSubmodelElementByPath")
	c.Identifier("submodelIdentifier", submodelIdentifier)
	c.Identifier("idShortPath", idShortPath)
	c.Valid("submodelElement", submodelElement)
	c.IDShortOfPath(idShortPath, submodelElement)
	check.Freeze(c, "submodelElement", submodelElement)
	return check.DoNone(c, func(s client.Server) error {
		return aas.PutSubmodelElementByPath(ctx, s, submodelIdentifier, idShortPath, submodelElement)
	}, func(x *check.Exchange) {
		check.BodySameOn201(c, x, "submodel element", jsonization.SubmodelElementFromJsonable, submodelElement)
	})
}

// PatchSubmodelElementValueByPathOptions are the optional parameters of
// [PatchSubmodelElementValueByPath].
type PatchSubmodelElementValueByPathOptions = aas.PatchSubmodelElementValueByPathOptions

// PatchSubmodelElementValueByPath updates the element at the ID-short path
// with the attributes set in submodelElement.
//
// Implements PatchSubmodelElementValueByPath_AAS: PATCH /aas/submodels/{submodelIdentifier}/submodel-elements/{idShortPath}
func PatchSubmodelElementValueByPath(
	ctx context.Context,
	server client.Server,
	submodelIdentifier string,
	idShortPath string,
	submodelElement types.ISubmodelElement,
	options *PatchSubmodelElementValueByPathOptions,
) error {
	c := check.Begin(ctx, server, "aas.PatchSubmodelElementValueByPath")
	c.Identifier("submodelIdentifier", submodelIdentifier)
	c.Identifier("idShortPath", idShortPath)
	c.Valid("submodelElement", submodelElement)
	c.IDShortOfPath(idShortPath, submodelElement)
	check.Freeze(c, "submodelElement", submodelElement)
	return check.DoNone(c, func(s client.Server) error {
		return aas.PatchSubmodelElementValueByPath(ctx, s, submodelIdentifier, idShortPath, submodelElement, options)
	}, nil)
}

// DeleteSubmodelElementByPath deletes the element at the ID-short path.
//
// Implements DeleteSubmodelElementByPath_AAS: DELETE /aas/submodels/{submodelIdentifier}/submodel-elements/{idShortPath}
func DeleteSubmodelElementByPath(
	ctx context.Context,
	server client.Server,
	submodelIdentifier string,
	idShortPath string,
) error {
	c := check.Begin(ctx, server, "aas.DeleteSubmodelElementByPath")
	c.Identifier("submodelIdentifier", submodelIdentifier)
	c.Identifier("idShortPath", idShortPath)
	return check.DoNone(c, func(s client.Server) error {
		return aas.DeleteSubmodelElementByPath(ctx, s, submodelIdentifier, idShortPath)
	}, nil)
}

// GetSubmodelElementByPathMetadata gets the metadata of the element at the
// ID-short path.
//
// Implements GetSubmodelElementByPath-Metadata_AAS: GET /aas/submodels/{submodelIdentifier}/submodel-elements/{idShortPath}/$metadata
func GetSubmodelElementByPathMetadata(
	ctx context.Context,
	server client.Server,
	submodelIdentifier string,
	idShortPath string,
) (types.ISubmodelElementMetadata, error) {
	c := check.Begin(ctx, server, "aas.GetSubmodelElementByPathMetadata")
	c.Identifier("submodelIdentifier", submodelIdentifier)
	c.Identifier("idShortPath", idShortPath)
	return check.Do(c, func(s client.Server) (types.ISubmodelElementMetadata, error) {
		return aas.GetSubmodelElementByPathMetadata(ctx, s, submodelIdentifier, idShortPath)
	}, func(x *check.Exchange, got types.ISubmodelElementMetadata) {
		c.GotElementMetadata(x, idShortPath, got)
	})
}

// PatchSubmodelElementValueByPathMetadataOptions are the optional parameters
// of [PatchSubmodelElementValueByPathMetadata].
type PatchSubmodelElementValueByPathMetadataOptions = aas.PatchSubmodelElementValueByPathMetadataOptions

// PatchSubmodelElementValueByPathMetadata updates the metadata of the
// element at the ID-short path.
//
// Implements PatchSubmodelElementValueByPath-Metadata_AAS: PATCH /aas/submodels/{submodelIdentifier}/submodel-elements/{idShortPath}/$metadata
func PatchSubmodelElementValueByPathMetadata(
	ctx context.Context,
	server client.Server,
	submodelIdentifier string,
	idShortPath string,
	submodelElementMetadata types.ISubmodelElementMetadata,
	options *PatchSubmodelElementValueByPathMetadataOptions,
) error {
	c := check.Begin(ctx, server, "aas.PatchSubmodelElementValueByPathMetadata")
	c.Identifier("submodelIdentifier", submodelIdentifier)
	c.Identifier("idShortPath", idShortPath)
	c.Valid("submodelElementMetadata", submodelElementMetadata)
	c.IDShortOfPath(idShortPath, submodelElementMetadata)
	check.Freeze(c, "submodelElementMetadata", submodelElementMetadata)
	return check.DoNone(c, func(s client.Server) error {
		return aas.PatchSubmodelElementValueByPathMetadata(ctx, s, submodelIdentifier, idShortPath, submodelElementMetadata, options)
	}, nil)
}

// GetSubmodelElementByPathValueOnlyOptions are the optional parameters of
// [GetSubmodelElementByPathValueOnly].
type GetSubmodelElementByPathValueOnlyOptions = aas.GetSubmodelElementByPathValueOnlyOptions

// GetSubmodelElementByPathValueOnly gets the ValueOnly serialization of the
// element at the ID-short path, as parsed JSON.
//
// Implements GetSubmodelElementByPath-ValueOnly_AAS: GET /aas/submodels/{submodelIdentifier}/submodel-elements/{idShortPath}/$value
func GetSubmodelElementByPathValueOnly(
	ctx context.Context,
	server client.Server,
	submodelIdentifier string,
	idShortPath string,
	options *GetSubmodelElementByPathValueOnlyOptions,
) (types.JsonValue, error) {
	c := check.Begin(ctx, server, "aas.GetSubmodelElementByPathValueOnly")
	c.Identifier("submodelIdentifier", submodelIdentifier)
	c.Identifier("idShortPath", idShortPath)
	return check.Do(c, func(s client.Server) (types.JsonValue, error) {
		return aas.GetSubmodelElementByPathValueOnly(ctx, s, submodelIdentifier, idShortPath, options)
	}, func(x *check.Exchange, got types.JsonValue) {
		c.JSON(x)
	})
}

// PatchSubmodelElementValueByPathValueOnlyOptions are the optional
// parameters of [PatchSubmodelElementValueByPathValueOnly].
type PatchSubmodelElementValueByPathValueOnlyOptions = aas.PatchSubmodelElementValueByPathValueOnlyOptions

// PatchSubmodelElementValueByPathValueOnly updates the value of the element
// at the ID-short path.
//
// The client sends the ValueOnly serialization of submodelElement; an
// element without a value, such as an operation, gives an error matching
// [client.ErrInvalidArgument].
//
// Implements PatchSubmodelElementValueByPathValueOnly_AAS: PATCH /aas/submodels/{submodelIdentifier}/submodel-elements/{idShortPath}/$value
func PatchSubmodelElementValueByPathValueOnly(
	ctx context.Context,
	server client.Server,
	submodelIdentifier string,
	idShortPath string,
	submodelElement types.ISubmodelElement,
	options *PatchSubmodelElementValueByPathValueOnlyOptions,
) error {
	c := check.Begin(ctx, server, "aas.PatchSubmodelElementValueByPathValueOnly")
	c.Identifier("submodelIdentifier", submodelIdentifier)
	c.Identifier("idShortPath", idShortPath)
	c.Valid("submodelElement", submodelElement)
	c.IDShortOfPath(idShortPath, submodelElement)
	c.ValueOnlySerializable("submodelElement", submodelElement)
	check.Freeze(c, "submodelElement", submodelElement)
	return check.DoNone(c, func(s client.Server) error {
		return aas.PatchSubmodelElementValueByPathValueOnly(ctx, s, submodelIdentifier, idShortPath, submodelElement, options)
	}, nil)
}

// GetSubmodelElementByPathReference gets a reference to the element at the
// ID-short path.
//
// Implements GetSubmodelElementByPath-Reference_AAS: GET /aas/submodels/{submodelIdentifier}/submodel-elements/{idShortPath}/$reference
func GetSubmodelElementByPathReference(
	ctx context.Context,
	server client.Server,
	submodelIdentifier string,
	idShortPath string,
) (types.IReference, error) {
	c := check.Begin(ctx, server, "aas.GetSubmodelElementByPathReference")
	c.Identifier("submodelIdentifier", submodelIdentifier)
	c.Identifier("idShortPath", idShortPath)
	return check.Do(c, func(s client.Server) (types.IReference, error) {
		return aas.GetSubmodelElementByPathReference(ctx, s, submodelIdentifier, idShortPath)
	}, func(x *check.Exchange, got types.IReference) {
		c.GotElementReference(x, &submodelIdentifier, idShortPath, got)
	})
}

// GetSubmodelElementByPathPathOptions are the optional parameters of
// [GetSubmodelElementByPathPath].
type GetSubmodelElementByPathPathOptions = aas.GetSubmodelElementByPathPathOptions

// GetSubmodelElementByPathPath gets the ID-short paths of the element at the
// ID-short path and of the elements below it.
//
// Implements GetSubmodelElementByPath-Path_AAS: GET /aas/submodels/{submodelIdentifier}/submodel-elements/{idShortPath}/$path
func GetSubmodelElementByPathPath(
	ctx context.Context,
	server client.Server,
	submodelIdentifier string,
	idShortPath string,
	options *GetSubmodelElementByPathPathOptions,
) ([]string, error) {
	c := check.Begin(ctx, server, "aas.GetSubmodelElementByPathPath")
	o := check.Options(options)
	c.Identifier("submodelIdentifier", submodelIdentifier)
	c.Identifier("idShortPath", idShortPath)
	return check.Do(c, func(s client.Server) ([]string, error) {
		return aas.GetSubmodelElementByPathPath(ctx, s, submodelIdentifier, idShortPath, options)
	}, func(x *check.Exchange, got []string) {
		c.GotPaths(x, o.Level, &idShortPath, got)
	})
}
