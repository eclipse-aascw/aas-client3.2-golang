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

// GetAllSubmodelElementsOptions are the optional parameters of [GetAllSubmodelElements].
type GetAllSubmodelElementsOptions = submodelrepository.GetAllSubmodelElementsOptions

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
	c := check.Begin(ctx, server, "submodelrepository.GetAllSubmodelElements")
	o := check.Options(options)
	c.Identifier("submodelIdentifier", submodelIdentifier)
	c.Limit(o.Limit)
	return check.Do(c, func(s client.Server) (types.IGetSubmodelElementsResult, error) {
		return submodelrepository.GetAllSubmodelElements(ctx, s, submodelIdentifier, options)
	}, func(x *check.Exchange, got types.IGetSubmodelElementsResult) {
		c.GotElements(x, o.Limit, o.Extent, got)
	})
}

// PostSubmodelElement creates a new top-level element in the submodel with
// the given identifier, and gives it as stored by the server.
//
// Implements PostSubmodelElement_SubmodelRepo: POST /submodels/{submodelIdentifier}/submodel-elements
func PostSubmodelElement(
	ctx context.Context,
	server client.Server,
	submodelIdentifier string,
	submodelElement types.ISubmodelElement,
) (types.ISubmodelElement, error) {
	c := check.Begin(ctx, server, "submodelrepository.PostSubmodelElement")
	c.Identifier("submodelIdentifier", submodelIdentifier)
	c.Valid("submodelElement", submodelElement)
	c.HasIDShort("submodelElement", submodelElement)
	check.Freeze(c, "submodelElement", submodelElement)
	return check.Do(c, func(s client.Server) (types.ISubmodelElement, error) {
		return submodelrepository.PostSubmodelElement(ctx, s, submodelIdentifier, submodelElement)
	}, func(x *check.Exchange, got types.ISubmodelElement) {
		c.PostedElement(x, submodelElement, got)
	})
}

// GetAllSubmodelElementsMetadataOptions are the optional parameters of [GetAllSubmodelElementsMetadata].
type GetAllSubmodelElementsMetadataOptions = submodelrepository.GetAllSubmodelElementsMetadataOptions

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
	c := check.Begin(ctx, server, "submodelrepository.GetAllSubmodelElementsMetadata")
	o := check.Options(options)
	c.Identifier("submodelIdentifier", submodelIdentifier)
	c.Limit(o.Limit)
	return check.Do(c, func(s client.Server) (types.IGetSubmodelElementsMetadataResult, error) {
		return submodelrepository.GetAllSubmodelElementsMetadata(ctx, s, submodelIdentifier, options)
	}, func(x *check.Exchange, got types.IGetSubmodelElementsMetadataResult) {
		c.GotPage(x, o.Limit, len(got.Result()), got)
	})
}

// GetAllSubmodelElementsValueOnlyOptions are the optional parameters of [GetAllSubmodelElementsValueOnly].
type GetAllSubmodelElementsValueOnlyOptions = submodelrepository.GetAllSubmodelElementsValueOnlyOptions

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
	c := check.Begin(ctx, server, "submodelrepository.GetAllSubmodelElementsValueOnly")
	o := check.Options(options)
	c.Identifier("submodelIdentifier", submodelIdentifier)
	c.Limit(o.Limit)
	return check.Do(c, func(s client.Server) (types.IGetSubmodelElementsValueResult, error) {
		return submodelrepository.GetAllSubmodelElementsValueOnly(ctx, s, submodelIdentifier, options)
	}, func(x *check.Exchange, got types.IGetSubmodelElementsValueResult) {
		c.GotElementsValueOnly(x, o.Limit, got)
	})
}

// GetAllSubmodelElementsReferenceOptions are the optional parameters of [GetAllSubmodelElementsReference].
type GetAllSubmodelElementsReferenceOptions = submodelrepository.GetAllSubmodelElementsReferenceOptions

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
	c := check.Begin(ctx, server, "submodelrepository.GetAllSubmodelElementsReference")
	o := check.Options(options)
	c.Identifier("submodelIdentifier", submodelIdentifier)
	c.Limit(o.Limit)
	return check.Do(c, func(s client.Server) (types.IGetReferencesResult, error) {
		return submodelrepository.GetAllSubmodelElementsReference(ctx, s, submodelIdentifier, options)
	}, func(x *check.Exchange, got types.IGetReferencesResult) {
		c.GotElementsReference(x, &submodelIdentifier, o.Limit, got)
	})
}

// GetAllSubmodelElementsPathOptions are the optional parameters of [GetAllSubmodelElementsPath].
type GetAllSubmodelElementsPathOptions = submodelrepository.GetAllSubmodelElementsPathOptions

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
	c := check.Begin(ctx, server, "submodelrepository.GetAllSubmodelElementsPath")
	o := check.Options(options)
	c.Identifier("submodelIdentifier", submodelIdentifier)
	c.Limit(o.Limit)
	return check.Do(c, func(s client.Server) (types.IGetPathItemsResult, error) {
		return submodelrepository.GetAllSubmodelElementsPath(ctx, s, submodelIdentifier, options)
	}, func(x *check.Exchange, got types.IGetPathItemsResult) {
		c.GotPage(x, o.Limit, len(got.Result()), got)
	})
}

// GetSubmodelElementByPathOptions are the optional parameters of [GetSubmodelElementByPath].
type GetSubmodelElementByPathOptions = submodelrepository.GetSubmodelElementByPathOptions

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
	c := check.Begin(ctx, server, "submodelrepository.GetSubmodelElementByPath")
	o := check.Options(options)
	c.Identifier("submodelIdentifier", submodelIdentifier)
	c.Identifier("idShortPath", idShortPath)
	return check.Do(c, func(s client.Server) (types.ISubmodelElement, error) {
		return submodelrepository.GetSubmodelElementByPath(ctx, s, submodelIdentifier, idShortPath, options)
	}, func(x *check.Exchange, got types.ISubmodelElement) {
		c.GotElement(x, idShortPath, o.Level, o.Extent, got)
	})
}

// PostSubmodelElementByPath creates a new element in the collection, list or
// entity at the ID-short path, and gives it as stored by the server.
//
// Implements PostSubmodelElementByPath_SubmodelRepo: POST /submodels/{submodelIdentifier}/submodel-elements/{idShortPath}
func PostSubmodelElementByPath(
	ctx context.Context,
	server client.Server,
	submodelIdentifier string,
	idShortPath string,
	submodelElement types.ISubmodelElement,
) (types.ISubmodelElement, error) {
	c := check.Begin(ctx, server, "submodelrepository.PostSubmodelElementByPath")
	c.Identifier("submodelIdentifier", submodelIdentifier)
	c.Identifier("idShortPath", idShortPath)
	c.Valid("submodelElement", submodelElement)
	check.Freeze(c, "submodelElement", submodelElement)
	return check.Do(c, func(s client.Server) (types.ISubmodelElement, error) {
		return submodelrepository.PostSubmodelElementByPath(ctx, s, submodelIdentifier, idShortPath, submodelElement)
	}, func(x *check.Exchange, got types.ISubmodelElement) {
		c.PostedElement(x, submodelElement, got)
	})
}

// PutSubmodelElementByPath replaces the element at the ID-short path, or
// creates it if there is none.
//
// Implements PutSubmodelElementByPath_SubmodelRepo: PUT /submodels/{submodelIdentifier}/submodel-elements/{idShortPath}
func PutSubmodelElementByPath(
	ctx context.Context,
	server client.Server,
	submodelIdentifier string,
	idShortPath string,
	submodelElement types.ISubmodelElement,
) error {
	c := check.Begin(ctx, server, "submodelrepository.PutSubmodelElementByPath")
	c.Identifier("submodelIdentifier", submodelIdentifier)
	c.Identifier("idShortPath", idShortPath)
	c.Valid("submodelElement", submodelElement)
	c.IDShortOfPath(idShortPath, submodelElement)
	check.Freeze(c, "submodelElement", submodelElement)
	return check.DoNone(c, func(s client.Server) error {
		return submodelrepository.PutSubmodelElementByPath(ctx, s, submodelIdentifier, idShortPath, submodelElement)
	}, func(x *check.Exchange) {
		check.BodySameOn201(c, x, "submodel element", jsonization.SubmodelElementFromJsonable, submodelElement)
	})
}

// PatchSubmodelElementByPath updates the element at the ID-short path with
// the attributes set in submodelElement.
//
// Implements PatchSubmodelElementByPath_SubmodelRepo: PATCH /submodels/{submodelIdentifier}/submodel-elements/{idShortPath}
func PatchSubmodelElementByPath(
	ctx context.Context,
	server client.Server,
	submodelIdentifier string,
	idShortPath string,
	submodelElement types.ISubmodelElement,
) error {
	c := check.Begin(ctx, server, "submodelrepository.PatchSubmodelElementByPath")
	c.Identifier("submodelIdentifier", submodelIdentifier)
	c.Identifier("idShortPath", idShortPath)
	c.Valid("submodelElement", submodelElement)
	c.IDShortOfPath(idShortPath, submodelElement)
	check.Freeze(c, "submodelElement", submodelElement)
	return check.DoNone(c, func(s client.Server) error {
		return submodelrepository.PatchSubmodelElementByPath(ctx, s, submodelIdentifier, idShortPath, submodelElement)
	}, nil)
}

// DeleteSubmodelElementByPath deletes the element at the ID-short path.
//
// Implements DeleteSubmodelElementByPath_SubmodelRepo: DELETE /submodels/{submodelIdentifier}/submodel-elements/{idShortPath}
func DeleteSubmodelElementByPath(
	ctx context.Context,
	server client.Server,
	submodelIdentifier string,
	idShortPath string,
) error {
	c := check.Begin(ctx, server, "submodelrepository.DeleteSubmodelElementByPath")
	c.Identifier("submodelIdentifier", submodelIdentifier)
	c.Identifier("idShortPath", idShortPath)
	return check.DoNone(c, func(s client.Server) error {
		return submodelrepository.DeleteSubmodelElementByPath(ctx, s, submodelIdentifier, idShortPath)
	}, nil)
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
	c := check.Begin(ctx, server, "submodelrepository.GetSubmodelElementByPathMetadata")
	c.Identifier("submodelIdentifier", submodelIdentifier)
	c.Identifier("idShortPath", idShortPath)
	return check.Do(c, func(s client.Server) (types.ISubmodelElementMetadata, error) {
		return submodelrepository.GetSubmodelElementByPathMetadata(ctx, s, submodelIdentifier, idShortPath)
	}, func(x *check.Exchange, got types.ISubmodelElementMetadata) {
		c.GotElementMetadata(x, idShortPath, got)
	})
}

// PatchSubmodelElementByPathMetadata updates the metadata of the element at
// the ID-short path.
//
// Implements PatchSubmodelElementByPath-Metadata_SubmodelRepo: PATCH /submodels/{submodelIdentifier}/submodel-elements/{idShortPath}/$metadata
func PatchSubmodelElementByPathMetadata(
	ctx context.Context,
	server client.Server,
	submodelIdentifier string,
	idShortPath string,
	submodelElementMetadata types.ISubmodelElementMetadata,
) error {
	c := check.Begin(ctx, server, "submodelrepository.PatchSubmodelElementByPathMetadata")
	c.Identifier("submodelIdentifier", submodelIdentifier)
	c.Identifier("idShortPath", idShortPath)
	c.Valid("submodelElementMetadata", submodelElementMetadata)
	c.IDShortOfPath(idShortPath, submodelElementMetadata)
	check.Freeze(c, "submodelElementMetadata", submodelElementMetadata)
	return check.DoNone(c, func(s client.Server) error {
		return submodelrepository.PatchSubmodelElementByPathMetadata(ctx, s, submodelIdentifier, idShortPath, submodelElementMetadata)
	}, nil)
}

// GetSubmodelElementByPathValueOnlyOptions are the optional parameters of [GetSubmodelElementByPathValueOnly].
type GetSubmodelElementByPathValueOnlyOptions = submodelrepository.GetSubmodelElementByPathValueOnlyOptions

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
	c := check.Begin(ctx, server, "submodelrepository.GetSubmodelElementByPathValueOnly")
	c.Identifier("submodelIdentifier", submodelIdentifier)
	c.Identifier("idShortPath", idShortPath)
	return check.Do(c, func(s client.Server) (types.JsonValue, error) {
		return submodelrepository.GetSubmodelElementByPathValueOnly(ctx, s, submodelIdentifier, idShortPath, options)
	}, func(x *check.Exchange, got types.JsonValue) {
		c.JSON(x)
	})
}

// PatchSubmodelElementByPathValueOnly updates the value of the element at the
// ID-short path.
//
// The client sends the ValueOnly serialization of submodelElement; an
// element without a value, such as an operation, gives an error matching
// [client.ErrInvalidArgument].
//
// Implements PatchSubmodelElementByPath-ValueOnly_SubmodelRepo: PATCH /submodels/{submodelIdentifier}/submodel-elements/{idShortPath}/$value
func PatchSubmodelElementByPathValueOnly(
	ctx context.Context,
	server client.Server,
	submodelIdentifier string,
	idShortPath string,
	submodelElement types.ISubmodelElement,
) error {
	c := check.Begin(ctx, server, "submodelrepository.PatchSubmodelElementByPathValueOnly")
	c.Identifier("submodelIdentifier", submodelIdentifier)
	c.Identifier("idShortPath", idShortPath)
	c.Valid("submodelElement", submodelElement)
	c.IDShortOfPath(idShortPath, submodelElement)
	c.ValueOnlySerializable("submodelElement", submodelElement)
	check.Freeze(c, "submodelElement", submodelElement)
	return check.DoNone(c, func(s client.Server) error {
		return submodelrepository.PatchSubmodelElementByPathValueOnly(ctx, s, submodelIdentifier, idShortPath, submodelElement)
	}, nil)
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
	c := check.Begin(ctx, server, "submodelrepository.GetSubmodelElementByPathReference")
	c.Identifier("submodelIdentifier", submodelIdentifier)
	c.Identifier("idShortPath", idShortPath)
	return check.Do(c, func(s client.Server) (types.IReference, error) {
		return submodelrepository.GetSubmodelElementByPathReference(ctx, s, submodelIdentifier, idShortPath)
	}, func(x *check.Exchange, got types.IReference) {
		c.GotElementReference(x, &submodelIdentifier, idShortPath, got)
	})
}

// GetSubmodelElementByPathPathOptions are the optional parameters of [GetSubmodelElementByPathPath].
type GetSubmodelElementByPathPathOptions = submodelrepository.GetSubmodelElementByPathPathOptions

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
	c := check.Begin(ctx, server, "submodelrepository.GetSubmodelElementByPathPath")
	o := check.Options(options)
	c.Identifier("submodelIdentifier", submodelIdentifier)
	c.Identifier("idShortPath", idShortPath)
	return check.Do(c, func(s client.Server) ([]string, error) {
		return submodelrepository.GetSubmodelElementByPathPath(ctx, s, submodelIdentifier, idShortPath, options)
	}, func(x *check.Exchange, got []string) {
		c.GotPaths(x, o.Level, &idShortPath, got)
	})
}
