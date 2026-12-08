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

// GetAllSubmodelElementsOptions are the optional parameters of
// [GetAllSubmodelElements].
type GetAllSubmodelElementsOptions = aasrepository.GetAllSubmodelElementsOptions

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
	c := check.Begin(ctx, server, "aasrepository.GetAllSubmodelElements")
	o := check.Options(options)
	c.Identifier("aasIdentifier", aasIdentifier)
	c.Identifier("submodelIdentifier", submodelIdentifier)
	c.Limit(o.Limit)
	return check.Do(c, func(s client.Server) (types.IGetSubmodelElementsResult, error) {
		return aasrepository.GetAllSubmodelElements(ctx, s, aasIdentifier, submodelIdentifier, options)
	}, func(x *check.Exchange, got types.IGetSubmodelElementsResult) {
		c.GotElements(x, o.Limit, o.Extent, got)
	})
}

// PostSubmodelElement creates a new top-level element in the submodel with
// the given identifier through the Asset Administration Shell, and gives it
// as stored by the server.
//
// Implements PostSubmodelElement_AasRepository: POST /shells/{aasIdentifier}/submodels/{submodelIdentifier}/submodel-elements
func PostSubmodelElement(
	ctx context.Context,
	server client.Server,
	aasIdentifier string,
	submodelIdentifier string,
	submodelElement types.ISubmodelElement,
) (types.ISubmodelElement, error) {
	c := check.Begin(ctx, server, "aasrepository.PostSubmodelElement")
	c.Identifier("aasIdentifier", aasIdentifier)
	c.Identifier("submodelIdentifier", submodelIdentifier)
	c.Valid("submodelElement", submodelElement)
	c.HasIDShort("submodelElement", submodelElement)
	check.Freeze(c, "submodelElement", submodelElement)
	return check.Do(c, func(s client.Server) (types.ISubmodelElement, error) {
		return aasrepository.PostSubmodelElement(ctx, s, aasIdentifier, submodelIdentifier, submodelElement)
	}, func(x *check.Exchange, got types.ISubmodelElement) {
		c.PostedElement(x, submodelElement, got)
	})
}

// GetAllSubmodelElementsMetadataOptions are the optional parameters of
// [GetAllSubmodelElementsMetadata].
type GetAllSubmodelElementsMetadataOptions = aasrepository.GetAllSubmodelElementsMetadataOptions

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
	c := check.Begin(ctx, server, "aasrepository.GetAllSubmodelElementsMetadata")
	o := check.Options(options)
	c.Identifier("aasIdentifier", aasIdentifier)
	c.Identifier("submodelIdentifier", submodelIdentifier)
	c.Limit(o.Limit)
	return check.Do(c, func(s client.Server) (types.IGetSubmodelElementsMetadataResult, error) {
		return aasrepository.GetAllSubmodelElementsMetadata(ctx, s, aasIdentifier, submodelIdentifier, options)
	}, func(x *check.Exchange, got types.IGetSubmodelElementsMetadataResult) {
		c.GotPage(x, o.Limit, len(got.Result()), got)
	})
}

// GetAllSubmodelElementsValueOnlyOptions are the optional parameters of
// [GetAllSubmodelElementsValueOnly].
type GetAllSubmodelElementsValueOnlyOptions = aasrepository.GetAllSubmodelElementsValueOnlyOptions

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
	c := check.Begin(ctx, server, "aasrepository.GetAllSubmodelElementsValueOnly")
	o := check.Options(options)
	c.Identifier("aasIdentifier", aasIdentifier)
	c.Identifier("submodelIdentifier", submodelIdentifier)
	c.Limit(o.Limit)
	return check.Do(c, func(s client.Server) (types.IGetSubmodelElementsValueResult, error) {
		return aasrepository.GetAllSubmodelElementsValueOnly(ctx, s, aasIdentifier, submodelIdentifier, options)
	}, func(x *check.Exchange, got types.IGetSubmodelElementsValueResult) {
		c.GotElementsValueOnly(x, o.Limit, got)
	})
}

// GetAllSubmodelElementsReferenceOptions are the optional parameters of
// [GetAllSubmodelElementsReference].
type GetAllSubmodelElementsReferenceOptions = aasrepository.GetAllSubmodelElementsReferenceOptions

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
	c := check.Begin(ctx, server, "aasrepository.GetAllSubmodelElementsReference")
	o := check.Options(options)
	c.Identifier("aasIdentifier", aasIdentifier)
	c.Identifier("submodelIdentifier", submodelIdentifier)
	c.Limit(o.Limit)
	return check.Do(c, func(s client.Server) (types.IGetReferencesResult, error) {
		return aasrepository.GetAllSubmodelElementsReference(ctx, s, aasIdentifier, submodelIdentifier, options)
	}, func(x *check.Exchange, got types.IGetReferencesResult) {
		c.GotElementsReference(x, &submodelIdentifier, o.Limit, got)
	})
}

// GetAllSubmodelElementsPathOptions are the optional parameters of
// [GetAllSubmodelElementsPath].
type GetAllSubmodelElementsPathOptions = aasrepository.GetAllSubmodelElementsPathOptions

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
	c := check.Begin(ctx, server, "aasrepository.GetAllSubmodelElementsPath")
	o := check.Options(options)
	c.Identifier("aasIdentifier", aasIdentifier)
	c.Identifier("submodelIdentifier", submodelIdentifier)
	c.Limit(o.Limit)
	return check.Do(c, func(s client.Server) (types.IGetPathItemsResult, error) {
		return aasrepository.GetAllSubmodelElementsPath(ctx, s, aasIdentifier, submodelIdentifier, options)
	}, func(x *check.Exchange, got types.IGetPathItemsResult) {
		c.GotPage(x, o.Limit, len(got.Result()), got)
	})
}

// GetSubmodelElementByPathOptions are the optional parameters of
// [GetSubmodelElementByPath].
type GetSubmodelElementByPathOptions = aasrepository.GetSubmodelElementByPathOptions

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
	c := check.Begin(ctx, server, "aasrepository.GetSubmodelElementByPath")
	o := check.Options(options)
	c.Identifier("aasIdentifier", aasIdentifier)
	c.Identifier("submodelIdentifier", submodelIdentifier)
	c.Identifier("idShortPath", idShortPath)
	return check.Do(c, func(s client.Server) (types.ISubmodelElement, error) {
		return aasrepository.GetSubmodelElementByPath(ctx, s, aasIdentifier, submodelIdentifier, idShortPath, options)
	}, func(x *check.Exchange, got types.ISubmodelElement) {
		c.GotElement(x, idShortPath, o.Level, o.Extent, got)
	})
}

// PostSubmodelElementByPath creates a new element in the collection, list or
// entity at the ID-short path, and gives it as stored by the server.
//
// Implements PostSubmodelElementByPath_AasRepository: POST /shells/{aasIdentifier}/submodels/{submodelIdentifier}/submodel-elements/{idShortPath}
func PostSubmodelElementByPath(
	ctx context.Context,
	server client.Server,
	aasIdentifier string,
	submodelIdentifier string,
	idShortPath string,
	submodelElement types.ISubmodelElement,
) (types.ISubmodelElement, error) {
	c := check.Begin(ctx, server, "aasrepository.PostSubmodelElementByPath")
	c.Identifier("aasIdentifier", aasIdentifier)
	c.Identifier("submodelIdentifier", submodelIdentifier)
	c.Identifier("idShortPath", idShortPath)
	c.Valid("submodelElement", submodelElement)
	check.Freeze(c, "submodelElement", submodelElement)
	return check.Do(c, func(s client.Server) (types.ISubmodelElement, error) {
		return aasrepository.PostSubmodelElementByPath(ctx, s, aasIdentifier, submodelIdentifier, idShortPath, submodelElement)
	}, func(x *check.Exchange, got types.ISubmodelElement) {
		c.PostedElement(x, submodelElement, got)
	})
}

// PutSubmodelElementByPath replaces the element at the ID-short path, or
// creates it if there is none.
//
// Implements PutSubmodelElementByPath_AasRepository: PUT /shells/{aasIdentifier}/submodels/{submodelIdentifier}/submodel-elements/{idShortPath}
func PutSubmodelElementByPath(
	ctx context.Context,
	server client.Server,
	aasIdentifier string,
	submodelIdentifier string,
	idShortPath string,
	submodelElement types.ISubmodelElement,
) error {
	c := check.Begin(ctx, server, "aasrepository.PutSubmodelElementByPath")
	c.Identifier("aasIdentifier", aasIdentifier)
	c.Identifier("submodelIdentifier", submodelIdentifier)
	c.Identifier("idShortPath", idShortPath)
	c.Valid("submodelElement", submodelElement)
	c.IDShortOfPath(idShortPath, submodelElement)
	check.Freeze(c, "submodelElement", submodelElement)
	return check.DoNone(c, func(s client.Server) error {
		return aasrepository.PutSubmodelElementByPath(ctx, s, aasIdentifier, submodelIdentifier, idShortPath, submodelElement)
	}, func(x *check.Exchange) {
		check.BodySameOn201(c, x, "submodel element", jsonization.SubmodelElementFromJsonable, submodelElement)
	})
}

// PatchSubmodelElementValueByPathOptions are the optional parameters of
// [PatchSubmodelElementValueByPath].
type PatchSubmodelElementValueByPathOptions = aasrepository.PatchSubmodelElementValueByPathOptions

// PatchSubmodelElementValueByPath updates the element at the ID-short path
// with the attributes set in submodelElement.
//
// Implements PatchSubmodelElementValueByPath_AasRepository: PATCH /shells/{aasIdentifier}/submodels/{submodelIdentifier}/submodel-elements/{idShortPath}
func PatchSubmodelElementValueByPath(
	ctx context.Context,
	server client.Server,
	aasIdentifier string,
	submodelIdentifier string,
	idShortPath string,
	submodelElement types.ISubmodelElement,
	options *PatchSubmodelElementValueByPathOptions,
) error {
	c := check.Begin(ctx, server, "aasrepository.PatchSubmodelElementValueByPath")
	c.Identifier("aasIdentifier", aasIdentifier)
	c.Identifier("submodelIdentifier", submodelIdentifier)
	c.Identifier("idShortPath", idShortPath)
	c.Valid("submodelElement", submodelElement)
	c.IDShortOfPath(idShortPath, submodelElement)
	check.Freeze(c, "submodelElement", submodelElement)
	return check.DoNone(c, func(s client.Server) error {
		return aasrepository.PatchSubmodelElementValueByPath(ctx, s, aasIdentifier, submodelIdentifier, idShortPath, submodelElement, options)
	}, nil)
}

// DeleteSubmodelElementByPath deletes the element at the ID-short path.
//
// Implements DeleteSubmodelElementByPath_AasRepository: DELETE /shells/{aasIdentifier}/submodels/{submodelIdentifier}/submodel-elements/{idShortPath}
func DeleteSubmodelElementByPath(
	ctx context.Context,
	server client.Server,
	aasIdentifier string,
	submodelIdentifier string,
	idShortPath string,
) error {
	c := check.Begin(ctx, server, "aasrepository.DeleteSubmodelElementByPath")
	c.Identifier("aasIdentifier", aasIdentifier)
	c.Identifier("submodelIdentifier", submodelIdentifier)
	c.Identifier("idShortPath", idShortPath)
	return check.DoNone(c, func(s client.Server) error {
		return aasrepository.DeleteSubmodelElementByPath(ctx, s, aasIdentifier, submodelIdentifier, idShortPath)
	}, nil)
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
	c := check.Begin(ctx, server, "aasrepository.GetSubmodelElementByPathMetadata")
	c.Identifier("aasIdentifier", aasIdentifier)
	c.Identifier("submodelIdentifier", submodelIdentifier)
	c.Identifier("idShortPath", idShortPath)
	return check.Do(c, func(s client.Server) (types.ISubmodelElementMetadata, error) {
		return aasrepository.GetSubmodelElementByPathMetadata(ctx, s, aasIdentifier, submodelIdentifier, idShortPath)
	}, func(x *check.Exchange, got types.ISubmodelElementMetadata) {
		c.GotElementMetadata(x, idShortPath, got)
	})
}

// PatchSubmodelElementValueByPathMetadata updates the metadata of the element
// at the ID-short path.
//
// Implements PatchSubmodelElementValueByPath-Metadata: PATCH /shells/{aasIdentifier}/submodels/{submodelIdentifier}/submodel-elements/{idShortPath}/$metadata
func PatchSubmodelElementValueByPathMetadata(
	ctx context.Context,
	server client.Server,
	aasIdentifier string,
	submodelIdentifier string,
	idShortPath string,
	submodelElementMetadata types.ISubmodelElementMetadata,
) error {
	c := check.Begin(ctx, server, "aasrepository.PatchSubmodelElementValueByPathMetadata")
	c.Identifier("aasIdentifier", aasIdentifier)
	c.Identifier("submodelIdentifier", submodelIdentifier)
	c.Identifier("idShortPath", idShortPath)
	c.Valid("submodelElementMetadata", submodelElementMetadata)
	c.IDShortOfPath(idShortPath, submodelElementMetadata)
	check.Freeze(c, "submodelElementMetadata", submodelElementMetadata)
	return check.DoNone(c, func(s client.Server) error {
		return aasrepository.PatchSubmodelElementValueByPathMetadata(ctx, s, aasIdentifier, submodelIdentifier, idShortPath, submodelElementMetadata)
	}, nil)
}

// GetSubmodelElementByPathValueOnlyOptions are the optional parameters of
// [GetSubmodelElementByPathValueOnly].
type GetSubmodelElementByPathValueOnlyOptions = aasrepository.GetSubmodelElementByPathValueOnlyOptions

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
	c := check.Begin(ctx, server, "aasrepository.GetSubmodelElementByPathValueOnly")
	c.Identifier("aasIdentifier", aasIdentifier)
	c.Identifier("submodelIdentifier", submodelIdentifier)
	c.Identifier("idShortPath", idShortPath)
	return check.Do(c, func(s client.Server) (types.JsonValue, error) {
		return aasrepository.GetSubmodelElementByPathValueOnly(ctx, s, aasIdentifier, submodelIdentifier, idShortPath, options)
	}, func(x *check.Exchange, got types.JsonValue) {
		c.JSON(x)
	})
}

// PatchSubmodelElementValueByPathValueOnlyOptions are the optional parameters of
// [PatchSubmodelElementValueByPathValueOnly].
type PatchSubmodelElementValueByPathValueOnlyOptions = aasrepository.PatchSubmodelElementValueByPathValueOnlyOptions

// PatchSubmodelElementValueByPathValueOnly updates the value of the element
// at the ID-short path.
//
// The client sends the ValueOnly serialization of submodelElement; an
// element without a value, such as an operation, gives an error matching
// [client.ErrInvalidArgument].
//
// Implements PatchSubmodelElementValueByPath-ValueOnly: PATCH /shells/{aasIdentifier}/submodels/{submodelIdentifier}/submodel-elements/{idShortPath}/$value
func PatchSubmodelElementValueByPathValueOnly(
	ctx context.Context,
	server client.Server,
	aasIdentifier string,
	submodelIdentifier string,
	idShortPath string,
	submodelElement types.ISubmodelElement,
	options *PatchSubmodelElementValueByPathValueOnlyOptions,
) error {
	c := check.Begin(ctx, server, "aasrepository.PatchSubmodelElementValueByPathValueOnly")
	c.Identifier("aasIdentifier", aasIdentifier)
	c.Identifier("submodelIdentifier", submodelIdentifier)
	c.Identifier("idShortPath", idShortPath)
	c.Valid("submodelElement", submodelElement)
	c.IDShortOfPath(idShortPath, submodelElement)
	c.ValueOnlySerializable("submodelElement", submodelElement)
	check.Freeze(c, "submodelElement", submodelElement)
	return check.DoNone(c, func(s client.Server) error {
		return aasrepository.PatchSubmodelElementValueByPathValueOnly(ctx, s, aasIdentifier, submodelIdentifier, idShortPath, submodelElement, options)
	}, nil)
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
	c := check.Begin(ctx, server, "aasrepository.GetSubmodelElementByPathReference")
	c.Identifier("aasIdentifier", aasIdentifier)
	c.Identifier("submodelIdentifier", submodelIdentifier)
	c.Identifier("idShortPath", idShortPath)
	return check.Do(c, func(s client.Server) (types.IReference, error) {
		return aasrepository.GetSubmodelElementByPathReference(ctx, s, aasIdentifier, submodelIdentifier, idShortPath)
	}, func(x *check.Exchange, got types.IReference) {
		c.GotElementReference(x, &submodelIdentifier, idShortPath, got)
	})
}

// GetSubmodelElementByPathPathOptions are the optional parameters of
// [GetSubmodelElementByPathPath].
type GetSubmodelElementByPathPathOptions = aasrepository.GetSubmodelElementByPathPathOptions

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
	c := check.Begin(ctx, server, "aasrepository.GetSubmodelElementByPathPath")
	o := check.Options(options)
	c.Identifier("aasIdentifier", aasIdentifier)
	c.Identifier("submodelIdentifier", submodelIdentifier)
	c.Identifier("idShortPath", idShortPath)
	return check.Do(c, func(s client.Server) ([]string, error) {
		return aasrepository.GetSubmodelElementByPathPath(ctx, s, aasIdentifier, submodelIdentifier, idShortPath, options)
	}, func(x *check.Exchange, got []string) {
		c.GotPaths(x, o.Level, &idShortPath, got)
	})
}
