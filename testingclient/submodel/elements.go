// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package submodel

import (
	"context"

	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	"github.com/eclipse-aascw/aas-client3.2-golang/submodel"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/internal/check"
	"github.com/eclipse-aascw/aas-core3.2-golang/jsonization"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

// GetAllSubmodelElementsOptions are the optional parameters of
// [GetAllSubmodelElements].
type GetAllSubmodelElementsOptions = submodel.GetAllSubmodelElementsOptions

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
	c := check.Begin(ctx, server, "submodel.GetAllSubmodelElements")
	o := check.Options(options)
	c.Limit(o.Limit)
	return check.Do(c, func(s client.Server) (types.IGetSubmodelElementsResult, error) {
		return submodel.GetAllSubmodelElements(ctx, s, options)
	}, func(x *check.Exchange, got types.IGetSubmodelElementsResult) {
		c.GotElements(x, o.Limit, o.Extent, got)
	})
}

// PostSubmodelElement creates a new top-level element in the submodel, and
// gives it as stored by the server.
//
// Implements PostSubmodelElement: POST /submodel/submodel-elements
func PostSubmodelElement(
	ctx context.Context,
	server client.Server,
	submodelElement types.ISubmodelElement,
) (types.ISubmodelElement, error) {
	c := check.Begin(ctx, server, "submodel.PostSubmodelElement")
	c.Valid("submodelElement", submodelElement)
	c.HasIDShort("submodelElement", submodelElement)
	check.Freeze(c, "submodelElement", submodelElement)
	return check.Do(c, func(s client.Server) (types.ISubmodelElement, error) {
		return submodel.PostSubmodelElement(ctx, s, submodelElement)
	}, func(x *check.Exchange, got types.ISubmodelElement) {
		c.PostedElement(x, submodelElement, got)
	})
}

// GetAllSubmodelElementsMetadataOptions are the optional parameters of
// [GetAllSubmodelElementsMetadata].
type GetAllSubmodelElementsMetadataOptions = submodel.GetAllSubmodelElementsMetadataOptions

// GetAllSubmodelElementsMetadata lists a page of the metadata of the
// top-level elements of the submodel.
//
// Implements GetAllSubmodelElements-Metadata: GET /submodel/submodel-elements/$metadata
func GetAllSubmodelElementsMetadata(
	ctx context.Context,
	server client.Server,
	options *GetAllSubmodelElementsMetadataOptions,
) (types.IGetSubmodelElementsMetadataResult, error) {
	c := check.Begin(ctx, server, "submodel.GetAllSubmodelElementsMetadata")
	o := check.Options(options)
	c.Limit(o.Limit)
	return check.Do(c, func(s client.Server) (types.IGetSubmodelElementsMetadataResult, error) {
		return submodel.GetAllSubmodelElementsMetadata(ctx, s, options)
	}, func(x *check.Exchange, got types.IGetSubmodelElementsMetadataResult) {
		c.GotPage(x, o.Limit, len(got.Result()), got)
	})
}

// GetAllSubmodelElementsValueOnlyOptions are the optional parameters of
// [GetAllSubmodelElementsValueOnly].
type GetAllSubmodelElementsValueOnlyOptions = submodel.GetAllSubmodelElementsValueOnlyOptions

// GetAllSubmodelElementsValueOnly lists a page of the ValueOnly
// serializations of the top-level elements of the submodel.
//
// Implements GetAllSubmodelElements-ValueOnly: GET /submodel/submodel-elements/$value
func GetAllSubmodelElementsValueOnly(
	ctx context.Context,
	server client.Server,
	options *GetAllSubmodelElementsValueOnlyOptions,
) (types.IGetSubmodelElementsValueResult, error) {
	c := check.Begin(ctx, server, "submodel.GetAllSubmodelElementsValueOnly")
	o := check.Options(options)
	c.Limit(o.Limit)
	return check.Do(c, func(s client.Server) (types.IGetSubmodelElementsValueResult, error) {
		return submodel.GetAllSubmodelElementsValueOnly(ctx, s, options)
	}, func(x *check.Exchange, got types.IGetSubmodelElementsValueResult) {
		c.GotElementsValueOnly(x, o.Limit, got)
	})
}

// GetAllSubmodelElementsReferenceOptions are the optional parameters of
// [GetAllSubmodelElementsReference].
type GetAllSubmodelElementsReferenceOptions = submodel.GetAllSubmodelElementsReferenceOptions

// GetAllSubmodelElementsReference lists a page of the references to the
// top-level elements of the submodel.
//
// Implements GetAllSubmodelElements-Reference: GET /submodel/submodel-elements/$reference
func GetAllSubmodelElementsReference(
	ctx context.Context,
	server client.Server,
	options *GetAllSubmodelElementsReferenceOptions,
) (types.IGetReferencesResult, error) {
	c := check.Begin(ctx, server, "submodel.GetAllSubmodelElementsReference")
	o := check.Options(options)
	c.Limit(o.Limit)
	return check.Do(c, func(s client.Server) (types.IGetReferencesResult, error) {
		return submodel.GetAllSubmodelElementsReference(ctx, s, options)
	}, func(x *check.Exchange, got types.IGetReferencesResult) {
		c.GotElementsReference(x, nil, o.Limit, got)
	})
}

// GetAllSubmodelElementsPathOptions are the optional parameters of
// [GetAllSubmodelElementsPath].
type GetAllSubmodelElementsPathOptions = submodel.GetAllSubmodelElementsPathOptions

// GetAllSubmodelElementsPath lists a page of the ID-short paths of the
// elements of the submodel.
//
// Implements GetAllSubmodelElements-Path: GET /submodel/submodel-elements/$path
func GetAllSubmodelElementsPath(
	ctx context.Context,
	server client.Server,
	options *GetAllSubmodelElementsPathOptions,
) (types.IGetPathItemsResult, error) {
	c := check.Begin(ctx, server, "submodel.GetAllSubmodelElementsPath")
	o := check.Options(options)
	c.Limit(o.Limit)
	return check.Do(c, func(s client.Server) (types.IGetPathItemsResult, error) {
		return submodel.GetAllSubmodelElementsPath(ctx, s, options)
	}, func(x *check.Exchange, got types.IGetPathItemsResult) {
		c.GotPage(x, o.Limit, len(got.Result()), got)
	})
}

// GetSubmodelElementByPathOptions are the optional parameters of
// [GetSubmodelElementByPath].
type GetSubmodelElementByPathOptions = submodel.GetSubmodelElementByPathOptions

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
	c := check.Begin(ctx, server, "submodel.GetSubmodelElementByPath")
	o := check.Options(options)
	c.Identifier("idShortPath", idShortPath)
	return check.Do(c, func(s client.Server) (types.ISubmodelElement, error) {
		return submodel.GetSubmodelElementByPath(ctx, s, idShortPath, options)
	}, func(x *check.Exchange, got types.ISubmodelElement) {
		c.GotElement(x, idShortPath, o.Level, o.Extent, got)
	})
}

// PostSubmodelElementByPath creates a new element in the collection, list or
// entity at the ID-short path, and gives it as stored by the server.
//
// Implements PostSubmodelElementByPath: POST /submodel/submodel-elements/{idShortPath}
func PostSubmodelElementByPath(
	ctx context.Context,
	server client.Server,
	idShortPath string,
	submodelElement types.ISubmodelElement,
) (types.ISubmodelElement, error) {
	c := check.Begin(ctx, server, "submodel.PostSubmodelElementByPath")
	c.Identifier("idShortPath", idShortPath)
	c.Valid("submodelElement", submodelElement)
	check.Freeze(c, "submodelElement", submodelElement)
	return check.Do(c, func(s client.Server) (types.ISubmodelElement, error) {
		return submodel.PostSubmodelElementByPath(ctx, s, idShortPath, submodelElement)
	}, func(x *check.Exchange, got types.ISubmodelElement) {
		c.PostedElement(x, submodelElement, got)
	})
}

// PutSubmodelElementByPath replaces the element at the ID-short path, or
// creates it if there is none.
//
// Implements PutSubmodelElementByPath: PUT /submodel/submodel-elements/{idShortPath}
func PutSubmodelElementByPath(
	ctx context.Context,
	server client.Server,
	idShortPath string,
	submodelElement types.ISubmodelElement,
) error {
	c := check.Begin(ctx, server, "submodel.PutSubmodelElementByPath")
	c.Identifier("idShortPath", idShortPath)
	c.Valid("submodelElement", submodelElement)
	c.IDShortOfPath(idShortPath, submodelElement)
	check.Freeze(c, "submodelElement", submodelElement)
	return check.DoNone(c, func(s client.Server) error {
		return submodel.PutSubmodelElementByPath(ctx, s, idShortPath, submodelElement)
	}, func(x *check.Exchange) {
		check.BodySameOn201(c, x, "submodel element", jsonization.SubmodelElementFromJsonable, submodelElement)
	})
}

// PatchSubmodelElementByPath updates the element at the ID-short path with
// the attributes set in submodelElement.
//
// Implements PatchSubmodelElementByPath: PATCH /submodel/submodel-elements/{idShortPath}
func PatchSubmodelElementByPath(
	ctx context.Context,
	server client.Server,
	idShortPath string,
	submodelElement types.ISubmodelElement,
) error {
	c := check.Begin(ctx, server, "submodel.PatchSubmodelElementByPath")
	c.Identifier("idShortPath", idShortPath)
	c.Valid("submodelElement", submodelElement)
	c.IDShortOfPath(idShortPath, submodelElement)
	check.Freeze(c, "submodelElement", submodelElement)
	return check.DoNone(c, func(s client.Server) error {
		return submodel.PatchSubmodelElementByPath(ctx, s, idShortPath, submodelElement)
	}, nil)
}

// DeleteSubmodelElementByPath deletes the element at the ID-short path.
//
// Implements DeleteSubmodelElementByPath: DELETE /submodel/submodel-elements/{idShortPath}
func DeleteSubmodelElementByPath(
	ctx context.Context,
	server client.Server,
	idShortPath string,
) error {
	c := check.Begin(ctx, server, "submodel.DeleteSubmodelElementByPath")
	c.Identifier("idShortPath", idShortPath)
	return check.DoNone(c, func(s client.Server) error {
		return submodel.DeleteSubmodelElementByPath(ctx, s, idShortPath)
	}, nil)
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
	c := check.Begin(ctx, server, "submodel.GetSubmodelElementByPathMetadata")
	c.Identifier("idShortPath", idShortPath)
	return check.Do(c, func(s client.Server) (types.ISubmodelElementMetadata, error) {
		return submodel.GetSubmodelElementByPathMetadata(ctx, s, idShortPath)
	}, func(x *check.Exchange, got types.ISubmodelElementMetadata) {
		c.GotElementMetadata(x, idShortPath, got)
	})
}

// PatchSubmodelElementByPathMetadata updates the metadata of the element at
// the ID-short path.
//
// Implements PatchSubmodelElementByPath-Metadata: PATCH /submodel/submodel-elements/{idShortPath}/$metadata
func PatchSubmodelElementByPathMetadata(
	ctx context.Context,
	server client.Server,
	idShortPath string,
	submodelElementMetadata types.ISubmodelElementMetadata,
) error {
	c := check.Begin(ctx, server, "submodel.PatchSubmodelElementByPathMetadata")
	c.Identifier("idShortPath", idShortPath)
	c.Valid("submodelElementMetadata", submodelElementMetadata)
	c.IDShortOfPath(idShortPath, submodelElementMetadata)
	check.Freeze(c, "submodelElementMetadata", submodelElementMetadata)
	return check.DoNone(c, func(s client.Server) error {
		return submodel.PatchSubmodelElementByPathMetadata(ctx, s, idShortPath, submodelElementMetadata)
	}, nil)
}

// GetSubmodelElementByPathValueOnlyOptions are the optional parameters of
// [GetSubmodelElementByPathValueOnly].
type GetSubmodelElementByPathValueOnlyOptions = submodel.GetSubmodelElementByPathValueOnlyOptions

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
	c := check.Begin(ctx, server, "submodel.GetSubmodelElementByPathValueOnly")
	c.Identifier("idShortPath", idShortPath)
	return check.Do(c, func(s client.Server) (types.JsonValue, error) {
		return submodel.GetSubmodelElementByPathValueOnly(ctx, s, idShortPath, options)
	}, func(x *check.Exchange, got types.JsonValue) {
		c.JSON(x)
	})
}

// PatchSubmodelElementByPathValueOnly updates the value of the element at
// the ID-short path.
//
// The client sends the ValueOnly serialization of submodelElement; an
// element without a value, such as an operation, gives an error matching
// [client.ErrInvalidArgument].
//
// Implements PatchSubmodelElementByPath-ValueOnly: PATCH /submodel/submodel-elements/{idShortPath}/$value
func PatchSubmodelElementByPathValueOnly(
	ctx context.Context,
	server client.Server,
	idShortPath string,
	submodelElement types.ISubmodelElement,
) error {
	c := check.Begin(ctx, server, "submodel.PatchSubmodelElementByPathValueOnly")
	c.Identifier("idShortPath", idShortPath)
	c.Valid("submodelElement", submodelElement)
	c.IDShortOfPath(idShortPath, submodelElement)
	c.ValueOnlySerializable("submodelElement", submodelElement)
	check.Freeze(c, "submodelElement", submodelElement)
	return check.DoNone(c, func(s client.Server) error {
		return submodel.PatchSubmodelElementByPathValueOnly(ctx, s, idShortPath, submodelElement)
	}, nil)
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
	c := check.Begin(ctx, server, "submodel.GetSubmodelElementByPathReference")
	c.Identifier("idShortPath", idShortPath)
	return check.Do(c, func(s client.Server) (types.IReference, error) {
		return submodel.GetSubmodelElementByPathReference(ctx, s, idShortPath)
	}, func(x *check.Exchange, got types.IReference) {
		c.GotElementReference(x, nil, idShortPath, got)
	})
}

// GetSubmodelElementByPathPathOptions are the optional parameters of
// [GetSubmodelElementByPathPath].
type GetSubmodelElementByPathPathOptions = submodel.GetSubmodelElementByPathPathOptions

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
	c := check.Begin(ctx, server, "submodel.GetSubmodelElementByPathPath")
	o := check.Options(options)
	c.Identifier("idShortPath", idShortPath)
	return check.Do(c, func(s client.Server) ([]string, error) {
		return submodel.GetSubmodelElementByPathPath(ctx, s, idShortPath, options)
	}, func(x *check.Exchange, got []string) {
		c.GotPaths(x, o.Level, &idShortPath, got)
	})
}
