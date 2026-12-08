// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package aasrepository

import (
	"context"
	"net/http"

	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	"github.com/eclipse-aascw/aas-client3.2-golang/internal/exchange"
	"github.com/eclipse-aascw/aas-client3.2-golang/internal/submodelops"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

// GetAllSubmodelElementsOptions are the optional parameters of
// [GetAllSubmodelElements].
type GetAllSubmodelElementsOptions struct {
	// Limit is the maximum number of the elements in the page.
	Limit *int

	// Cursor is where to continue the listing from.
	Cursor *string

	// Level is the depth of the returned elements.
	Level *types.Level

	// Extent tells whether the values of the blobs are included.
	Extent *types.Extent
}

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
	request, err := buildGetAllSubmodelElements(ctx, server.BaseURL, aasIdentifier, submodelIdentifier, options)
	if err != nil {
		return nil, err
	}

	response, err := exchange.Do(server, request)
	if err != nil {
		return nil, err
	}

	return parseGetAllSubmodelElements(response)
}

func buildGetAllSubmodelElements(
	ctx context.Context,
	baseURL string,
	aasIdentifier string,
	submodelIdentifier string,
	options *GetAllSubmodelElementsOptions,
) (*http.Request, error) {
	if options == nil {
		options = &GetAllSubmodelElementsOptions{}
	}
	path, err := submodelPath(aasIdentifier, submodelIdentifier)
	if err != nil {
		return nil, err
	}
	return submodelops.BuildGetAllSubmodelElements(ctx, baseURL, path, submodelops.Params{Limit: options.Limit, Cursor: options.Cursor, Level: options.Level, Extent: options.Extent})
}

func parseGetAllSubmodelElements(response *http.Response) (types.IGetSubmodelElementsResult, error) {
	return submodelops.ParseGetAllSubmodelElements(response)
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
	request, err := buildPostSubmodelElement(ctx, server.BaseURL, aasIdentifier, submodelIdentifier, submodelElement)
	if err != nil {
		return nil, err
	}

	response, err := exchange.Do(server, request)
	if err != nil {
		return nil, err
	}

	return parsePostSubmodelElement(response)
}

func buildPostSubmodelElement(
	ctx context.Context,
	baseURL string,
	aasIdentifier string,
	submodelIdentifier string,
	submodelElement types.ISubmodelElement,
) (*http.Request, error) {
	path, err := submodelPath(aasIdentifier, submodelIdentifier)
	if err != nil {
		return nil, err
	}
	return submodelops.BuildPostSubmodelElement(ctx, baseURL, path, submodelElement)
}

func parsePostSubmodelElement(response *http.Response) (types.ISubmodelElement, error) {
	return submodelops.ParsePostSubmodelElement(response)
}

// GetAllSubmodelElementsMetadataOptions are the optional parameters of
// [GetAllSubmodelElementsMetadata].
type GetAllSubmodelElementsMetadataOptions struct {
	// Limit is the maximum number of the elements in the page.
	Limit *int

	// Cursor is where to continue the listing from.
	Cursor *string
}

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
	request, err := buildGetAllSubmodelElementsMetadata(ctx, server.BaseURL, aasIdentifier, submodelIdentifier, options)
	if err != nil {
		return nil, err
	}

	response, err := exchange.Do(server, request)
	if err != nil {
		return nil, err
	}

	return parseGetAllSubmodelElementsMetadata(response)
}

func buildGetAllSubmodelElementsMetadata(
	ctx context.Context,
	baseURL string,
	aasIdentifier string,
	submodelIdentifier string,
	options *GetAllSubmodelElementsMetadataOptions,
) (*http.Request, error) {
	if options == nil {
		options = &GetAllSubmodelElementsMetadataOptions{}
	}
	path, err := submodelPath(aasIdentifier, submodelIdentifier)
	if err != nil {
		return nil, err
	}
	return submodelops.BuildGetAllSubmodelElementsMetadata(ctx, baseURL, path, submodelops.Params{Limit: options.Limit, Cursor: options.Cursor})
}

func parseGetAllSubmodelElementsMetadata(response *http.Response) (types.IGetSubmodelElementsMetadataResult, error) {
	return submodelops.ParseGetAllSubmodelElementsMetadata(response)
}

// GetAllSubmodelElementsValueOnlyOptions are the optional parameters of
// [GetAllSubmodelElementsValueOnly].
type GetAllSubmodelElementsValueOnlyOptions struct {
	// Limit is the maximum number of the elements in the page.
	Limit *int

	// Cursor is where to continue the listing from.
	Cursor *string

	// Level is the depth of the returned values.
	Level *types.Level
}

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
	request, err := buildGetAllSubmodelElementsValueOnly(ctx, server.BaseURL, aasIdentifier, submodelIdentifier, options)
	if err != nil {
		return nil, err
	}

	response, err := exchange.Do(server, request)
	if err != nil {
		return nil, err
	}

	return parseGetAllSubmodelElementsValueOnly(response)
}

func buildGetAllSubmodelElementsValueOnly(
	ctx context.Context,
	baseURL string,
	aasIdentifier string,
	submodelIdentifier string,
	options *GetAllSubmodelElementsValueOnlyOptions,
) (*http.Request, error) {
	if options == nil {
		options = &GetAllSubmodelElementsValueOnlyOptions{}
	}
	path, err := submodelPath(aasIdentifier, submodelIdentifier)
	if err != nil {
		return nil, err
	}
	return submodelops.BuildGetAllSubmodelElementsValueOnly(ctx, baseURL, path, submodelops.Params{Limit: options.Limit, Cursor: options.Cursor, Level: options.Level})
}

func parseGetAllSubmodelElementsValueOnly(response *http.Response) (types.IGetSubmodelElementsValueResult, error) {
	return submodelops.ParseGetAllSubmodelElementsValueOnly(response)
}

// GetAllSubmodelElementsReferenceOptions are the optional parameters of
// [GetAllSubmodelElementsReference].
type GetAllSubmodelElementsReferenceOptions struct {
	// Limit is the maximum number of the references in the page.
	Limit *int

	// Cursor is where to continue the listing from.
	Cursor *string
}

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
	request, err := buildGetAllSubmodelElementsReference(ctx, server.BaseURL, aasIdentifier, submodelIdentifier, options)
	if err != nil {
		return nil, err
	}

	response, err := exchange.Do(server, request)
	if err != nil {
		return nil, err
	}

	return parseGetAllSubmodelElementsReference(response)
}

func buildGetAllSubmodelElementsReference(
	ctx context.Context,
	baseURL string,
	aasIdentifier string,
	submodelIdentifier string,
	options *GetAllSubmodelElementsReferenceOptions,
) (*http.Request, error) {
	if options == nil {
		options = &GetAllSubmodelElementsReferenceOptions{}
	}
	path, err := submodelPath(aasIdentifier, submodelIdentifier)
	if err != nil {
		return nil, err
	}
	return submodelops.BuildGetAllSubmodelElementsReference(ctx, baseURL, path, submodelops.Params{Limit: options.Limit, Cursor: options.Cursor})
}

func parseGetAllSubmodelElementsReference(response *http.Response) (types.IGetReferencesResult, error) {
	return submodelops.ParseGetAllSubmodelElementsReference(response)
}

// GetAllSubmodelElementsPathOptions are the optional parameters of
// [GetAllSubmodelElementsPath].
type GetAllSubmodelElementsPathOptions struct {
	// Limit is the maximum number of the paths in the page.
	Limit *int

	// Cursor is where to continue the listing from.
	Cursor *string

	// Level is the depth of the returned paths.
	Level *types.Level

	// Extent tells whether the values of the blobs are included.
	Extent *types.Extent
}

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
	request, err := buildGetAllSubmodelElementsPath(ctx, server.BaseURL, aasIdentifier, submodelIdentifier, options)
	if err != nil {
		return nil, err
	}

	response, err := exchange.Do(server, request)
	if err != nil {
		return nil, err
	}

	return parseGetAllSubmodelElementsPath(response)
}

func buildGetAllSubmodelElementsPath(
	ctx context.Context,
	baseURL string,
	aasIdentifier string,
	submodelIdentifier string,
	options *GetAllSubmodelElementsPathOptions,
) (*http.Request, error) {
	if options == nil {
		options = &GetAllSubmodelElementsPathOptions{}
	}
	path, err := submodelPath(aasIdentifier, submodelIdentifier)
	if err != nil {
		return nil, err
	}
	return submodelops.BuildGetAllSubmodelElementsPath(ctx, baseURL, path, submodelops.Params{Limit: options.Limit, Cursor: options.Cursor, Level: options.Level, Extent: options.Extent})
}

func parseGetAllSubmodelElementsPath(response *http.Response) (types.IGetPathItemsResult, error) {
	return submodelops.ParseGetAllSubmodelElementsPath(response)
}

// GetSubmodelElementByPathOptions are the optional parameters of
// [GetSubmodelElementByPath].
type GetSubmodelElementByPathOptions struct {
	// Level is the depth of the returned element.
	Level *types.Level

	// Extent tells whether the values of the blobs are included.
	Extent *types.Extent
}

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
	request, err := buildGetSubmodelElementByPath(ctx, server.BaseURL, aasIdentifier, submodelIdentifier, idShortPath, options)
	if err != nil {
		return nil, err
	}

	response, err := exchange.Do(server, request)
	if err != nil {
		return nil, err
	}

	return parseGetSubmodelElementByPath(response)
}

func buildGetSubmodelElementByPath(
	ctx context.Context,
	baseURL string,
	aasIdentifier string,
	submodelIdentifier string,
	idShortPath string,
	options *GetSubmodelElementByPathOptions,
) (*http.Request, error) {
	if options == nil {
		options = &GetSubmodelElementByPathOptions{}
	}
	path, err := submodelPath(aasIdentifier, submodelIdentifier)
	if err != nil {
		return nil, err
	}
	return submodelops.BuildGetSubmodelElementByPath(ctx, baseURL, path, idShortPath, submodelops.Params{Level: options.Level, Extent: options.Extent})
}

func parseGetSubmodelElementByPath(response *http.Response) (types.ISubmodelElement, error) {
	return submodelops.ParseGetSubmodelElementByPath(response)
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
	request, err := buildPostSubmodelElementByPath(ctx, server.BaseURL, aasIdentifier, submodelIdentifier, idShortPath, submodelElement)
	if err != nil {
		return nil, err
	}

	response, err := exchange.Do(server, request)
	if err != nil {
		return nil, err
	}

	return parsePostSubmodelElementByPath(response)
}

func buildPostSubmodelElementByPath(
	ctx context.Context,
	baseURL string,
	aasIdentifier string,
	submodelIdentifier string,
	idShortPath string,
	submodelElement types.ISubmodelElement,
) (*http.Request, error) {
	path, err := submodelPath(aasIdentifier, submodelIdentifier)
	if err != nil {
		return nil, err
	}
	return submodelops.BuildPostSubmodelElementByPath(ctx, baseURL, path, idShortPath, submodelElement)
}

func parsePostSubmodelElementByPath(response *http.Response) (types.ISubmodelElement, error) {
	return submodelops.ParsePostSubmodelElementByPath(response)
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
	request, err := buildPutSubmodelElementByPath(ctx, server.BaseURL, aasIdentifier, submodelIdentifier, idShortPath, submodelElement)
	if err != nil {
		return err
	}

	response, err := exchange.Do(server, request)
	if err != nil {
		return err
	}

	return parsePutSubmodelElementByPath(response)
}

func buildPutSubmodelElementByPath(
	ctx context.Context,
	baseURL string,
	aasIdentifier string,
	submodelIdentifier string,
	idShortPath string,
	submodelElement types.ISubmodelElement,
) (*http.Request, error) {
	path, err := submodelPath(aasIdentifier, submodelIdentifier)
	if err != nil {
		return nil, err
	}
	return submodelops.BuildPutSubmodelElementByPath(ctx, baseURL, path, idShortPath, submodelElement)
}

func parsePutSubmodelElementByPath(response *http.Response) error {
	return submodelops.ParsePutSubmodelElementByPath(response)
}

// PatchSubmodelElementValueByPathOptions are the optional parameters of
// [PatchSubmodelElementValueByPath].
type PatchSubmodelElementValueByPathOptions struct {
	// Level is the depth of the returned element.
	Level *types.Level
}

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
	request, err := buildPatchSubmodelElementValueByPath(ctx, server.BaseURL, aasIdentifier, submodelIdentifier, idShortPath, submodelElement, options)
	if err != nil {
		return err
	}

	response, err := exchange.Do(server, request)
	if err != nil {
		return err
	}

	return parsePatchSubmodelElementValueByPath(response)
}

func buildPatchSubmodelElementValueByPath(
	ctx context.Context,
	baseURL string,
	aasIdentifier string,
	submodelIdentifier string,
	idShortPath string,
	submodelElement types.ISubmodelElement,
	options *PatchSubmodelElementValueByPathOptions,
) (*http.Request, error) {
	if options == nil {
		options = &PatchSubmodelElementValueByPathOptions{}
	}
	path, err := submodelPath(aasIdentifier, submodelIdentifier)
	if err != nil {
		return nil, err
	}
	return submodelops.BuildPatchSubmodelElementByPath(ctx, baseURL, path, idShortPath, submodelElement, submodelops.Params{Level: options.Level})
}

func parsePatchSubmodelElementValueByPath(response *http.Response) error {
	return submodelops.ParsePatchSubmodelElementByPath(response)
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
	request, err := buildDeleteSubmodelElementByPath(ctx, server.BaseURL, aasIdentifier, submodelIdentifier, idShortPath)
	if err != nil {
		return err
	}

	response, err := exchange.Do(server, request)
	if err != nil {
		return err
	}

	return parseDeleteSubmodelElementByPath(response)
}

func buildDeleteSubmodelElementByPath(
	ctx context.Context,
	baseURL string,
	aasIdentifier string,
	submodelIdentifier string,
	idShortPath string,
) (*http.Request, error) {
	path, err := submodelPath(aasIdentifier, submodelIdentifier)
	if err != nil {
		return nil, err
	}
	return submodelops.BuildDeleteSubmodelElementByPath(ctx, baseURL, path, idShortPath)
}

func parseDeleteSubmodelElementByPath(response *http.Response) error {
	return submodelops.ParseDeleteSubmodelElementByPath(response)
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
	request, err := buildGetSubmodelElementByPathMetadata(ctx, server.BaseURL, aasIdentifier, submodelIdentifier, idShortPath)
	if err != nil {
		return nil, err
	}

	response, err := exchange.Do(server, request)
	if err != nil {
		return nil, err
	}

	return parseGetSubmodelElementByPathMetadata(response)
}

func buildGetSubmodelElementByPathMetadata(
	ctx context.Context,
	baseURL string,
	aasIdentifier string,
	submodelIdentifier string,
	idShortPath string,
) (*http.Request, error) {
	path, err := submodelPath(aasIdentifier, submodelIdentifier)
	if err != nil {
		return nil, err
	}
	return submodelops.BuildGetSubmodelElementByPathMetadata(ctx, baseURL, path, idShortPath)
}

func parseGetSubmodelElementByPathMetadata(response *http.Response) (types.ISubmodelElementMetadata, error) {
	return submodelops.ParseGetSubmodelElementByPathMetadata(response)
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
	request, err := buildPatchSubmodelElementValueByPathMetadata(ctx, server.BaseURL, aasIdentifier, submodelIdentifier, idShortPath, submodelElementMetadata)
	if err != nil {
		return err
	}

	response, err := exchange.Do(server, request)
	if err != nil {
		return err
	}

	return parsePatchSubmodelElementValueByPathMetadata(response)
}

func buildPatchSubmodelElementValueByPathMetadata(
	ctx context.Context,
	baseURL string,
	aasIdentifier string,
	submodelIdentifier string,
	idShortPath string,
	submodelElementMetadata types.ISubmodelElementMetadata,
) (*http.Request, error) {
	path, err := submodelPath(aasIdentifier, submodelIdentifier)
	if err != nil {
		return nil, err
	}
	return submodelops.BuildPatchSubmodelElementByPathMetadata(ctx, baseURL, path, idShortPath, submodelElementMetadata, submodelops.Params{})
}

func parsePatchSubmodelElementValueByPathMetadata(response *http.Response) error {
	return submodelops.ParsePatchSubmodelElementByPathMetadata(response)
}

// GetSubmodelElementByPathValueOnlyOptions are the optional parameters of
// [GetSubmodelElementByPathValueOnly].
type GetSubmodelElementByPathValueOnlyOptions struct {
	// Level is the depth of the returned value.
	Level *types.Level

	// Extent tells whether the values of the blobs are included.
	Extent *types.Extent
}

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
	request, err := buildGetSubmodelElementByPathValueOnly(ctx, server.BaseURL, aasIdentifier, submodelIdentifier, idShortPath, options)
	if err != nil {
		return nil, err
	}

	response, err := exchange.Do(server, request)
	if err != nil {
		return nil, err
	}

	return parseGetSubmodelElementByPathValueOnly(response)
}

func buildGetSubmodelElementByPathValueOnly(
	ctx context.Context,
	baseURL string,
	aasIdentifier string,
	submodelIdentifier string,
	idShortPath string,
	options *GetSubmodelElementByPathValueOnlyOptions,
) (*http.Request, error) {
	if options == nil {
		options = &GetSubmodelElementByPathValueOnlyOptions{}
	}
	path, err := submodelPath(aasIdentifier, submodelIdentifier)
	if err != nil {
		return nil, err
	}
	return submodelops.BuildGetSubmodelElementByPathValueOnly(ctx, baseURL, path, idShortPath, submodelops.Params{Level: options.Level, Extent: options.Extent})
}

func parseGetSubmodelElementByPathValueOnly(response *http.Response) (types.JsonValue, error) {
	return submodelops.ParseGetSubmodelElementByPathValueOnly(response)
}

// PatchSubmodelElementValueByPathValueOnlyOptions are the optional parameters of
// [PatchSubmodelElementValueByPathValueOnly].
type PatchSubmodelElementValueByPathValueOnlyOptions struct {
	// Level is the depth of the returned element.
	Level *types.Level
}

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
	request, err := buildPatchSubmodelElementValueByPathValueOnly(ctx, server.BaseURL, aasIdentifier, submodelIdentifier, idShortPath, submodelElement, options)
	if err != nil {
		return err
	}

	response, err := exchange.Do(server, request)
	if err != nil {
		return err
	}

	return parsePatchSubmodelElementValueByPathValueOnly(response)
}

func buildPatchSubmodelElementValueByPathValueOnly(
	ctx context.Context,
	baseURL string,
	aasIdentifier string,
	submodelIdentifier string,
	idShortPath string,
	submodelElement types.ISubmodelElement,
	options *PatchSubmodelElementValueByPathValueOnlyOptions,
) (*http.Request, error) {
	if options == nil {
		options = &PatchSubmodelElementValueByPathValueOnlyOptions{}
	}
	path, err := submodelPath(aasIdentifier, submodelIdentifier)
	if err != nil {
		return nil, err
	}
	return submodelops.BuildPatchSubmodelElementByPathValueOnly(ctx, baseURL, path, idShortPath, submodelElement, submodelops.Params{Level: options.Level})
}

func parsePatchSubmodelElementValueByPathValueOnly(response *http.Response) error {
	return submodelops.ParsePatchSubmodelElementByPathValueOnly(response)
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
	request, err := buildGetSubmodelElementByPathReference(ctx, server.BaseURL, aasIdentifier, submodelIdentifier, idShortPath)
	if err != nil {
		return nil, err
	}

	response, err := exchange.Do(server, request)
	if err != nil {
		return nil, err
	}

	return parseGetSubmodelElementByPathReference(response)
}

func buildGetSubmodelElementByPathReference(
	ctx context.Context,
	baseURL string,
	aasIdentifier string,
	submodelIdentifier string,
	idShortPath string,
) (*http.Request, error) {
	path, err := submodelPath(aasIdentifier, submodelIdentifier)
	if err != nil {
		return nil, err
	}
	return submodelops.BuildGetSubmodelElementByPathReference(ctx, baseURL, path, idShortPath)
}

func parseGetSubmodelElementByPathReference(response *http.Response) (types.IReference, error) {
	return submodelops.ParseGetSubmodelElementByPathReference(response)
}

// GetSubmodelElementByPathPathOptions are the optional parameters of
// [GetSubmodelElementByPathPath].
type GetSubmodelElementByPathPathOptions struct {
	// Level is the depth of the returned paths.
	Level *types.Level
}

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
	request, err := buildGetSubmodelElementByPathPath(ctx, server.BaseURL, aasIdentifier, submodelIdentifier, idShortPath, options)
	if err != nil {
		return nil, err
	}

	response, err := exchange.Do(server, request)
	if err != nil {
		return nil, err
	}

	return parseGetSubmodelElementByPathPath(response)
}

func buildGetSubmodelElementByPathPath(
	ctx context.Context,
	baseURL string,
	aasIdentifier string,
	submodelIdentifier string,
	idShortPath string,
	options *GetSubmodelElementByPathPathOptions,
) (*http.Request, error) {
	if options == nil {
		options = &GetSubmodelElementByPathPathOptions{}
	}
	path, err := submodelPath(aasIdentifier, submodelIdentifier)
	if err != nil {
		return nil, err
	}
	return submodelops.BuildGetSubmodelElementByPathPath(ctx, baseURL, path, idShortPath, submodelops.Params{Level: options.Level})
}

func parseGetSubmodelElementByPathPath(response *http.Response) ([]string, error) {
	return submodelops.ParseGetSubmodelElementByPathPath(response)
}
