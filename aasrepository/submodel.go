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

// GetSubmodelByIDOptions are the optional parameters of [GetSubmodelByID].
type GetSubmodelByIDOptions struct {
	// Level is the depth of the returned submodel.
	Level *types.Level

	// Extent tells whether the values of the blobs are included.
	Extent *types.Extent
}

// GetSubmodelByID gets the submodel with the given identifier through the
// Asset Administration Shell.
//
// Implements GetSubmodelById_AasRepository: GET /shells/{aasIdentifier}/submodels/{submodelIdentifier}
func GetSubmodelByID(
	ctx context.Context,
	server client.Server,
	aasIdentifier string,
	submodelIdentifier string,
	options *GetSubmodelByIDOptions,
) (types.ISubmodel, error) {
	request, err := buildGetSubmodelByID(ctx, server.BaseURL, aasIdentifier, submodelIdentifier, options)
	if err != nil {
		return nil, err
	}

	response, err := exchange.Do(server, request)
	if err != nil {
		return nil, err
	}

	return parseGetSubmodelByID(response)
}

func buildGetSubmodelByID(
	ctx context.Context,
	baseURL string,
	aasIdentifier string,
	submodelIdentifier string,
	options *GetSubmodelByIDOptions,
) (*http.Request, error) {
	if options == nil {
		options = &GetSubmodelByIDOptions{}
	}
	return submodelops.BuildGetSubmodelByID(ctx, baseURL, submodelPath(aasIdentifier, submodelIdentifier), submodelops.Params{Level: options.Level, Extent: options.Extent})
}

func parseGetSubmodelByID(response *http.Response) (types.ISubmodel, error) {
	return submodelops.ParseGetSubmodelByID(response)
}

// PutSubmodelByID replaces the submodel with the given identifier through
// the Asset Administration Shell, or creates it if there is none.
//
// Implements PutSubmodelById_AasRepository: PUT /shells/{aasIdentifier}/submodels/{submodelIdentifier}
func PutSubmodelByID(
	ctx context.Context,
	server client.Server,
	aasIdentifier string,
	submodelIdentifier string,
	submodel types.ISubmodel,
) error {
	request, err := buildPutSubmodelByID(ctx, server.BaseURL, aasIdentifier, submodelIdentifier, submodel)
	if err != nil {
		return err
	}

	response, err := exchange.Do(server, request)
	if err != nil {
		return err
	}

	return parsePutSubmodelByID(response)
}

func buildPutSubmodelByID(
	ctx context.Context,
	baseURL string,
	aasIdentifier string,
	submodelIdentifier string,
	submodel types.ISubmodel,
) (*http.Request, error) {
	return submodelops.BuildPutSubmodelByID(ctx, baseURL, submodelPath(aasIdentifier, submodelIdentifier), submodel)
}

func parsePutSubmodelByID(response *http.Response) error {
	return submodelops.ParsePutSubmodelByID(response)
}

// PatchSubmodel updates the submodel with the given identifier through the
// Asset Administration Shell with the attributes set in submodel.
//
// Implements PatchSubmodel_AasRepository: PATCH /shells/{aasIdentifier}/submodels/{submodelIdentifier}
func PatchSubmodel(
	ctx context.Context,
	server client.Server,
	aasIdentifier string,
	submodelIdentifier string,
	submodel types.ISubmodel,
) error {
	request, err := buildPatchSubmodel(ctx, server.BaseURL, aasIdentifier, submodelIdentifier, submodel)
	if err != nil {
		return err
	}

	response, err := exchange.Do(server, request)
	if err != nil {
		return err
	}

	return parsePatchSubmodel(response)
}

func buildPatchSubmodel(
	ctx context.Context,
	baseURL string,
	aasIdentifier string,
	submodelIdentifier string,
	submodel types.ISubmodel,
) (*http.Request, error) {
	return submodelops.BuildPatchSubmodelByID(ctx, baseURL, submodelPath(aasIdentifier, submodelIdentifier), submodel, submodelops.Params{})
}

func parsePatchSubmodel(response *http.Response) error {
	return submodelops.ParsePatchSubmodelByID(response)
}

// DeleteSubmodelByID deletes the submodel with the given identifier through
// the Asset Administration Shell.
//
// Implements DeleteSubmodelById_AasRepository: DELETE /shells/{aasIdentifier}/submodels/{submodelIdentifier}
func DeleteSubmodelByID(
	ctx context.Context,
	server client.Server,
	aasIdentifier string,
	submodelIdentifier string,
) error {
	request, err := buildDeleteSubmodelByID(ctx, server.BaseURL, aasIdentifier, submodelIdentifier)
	if err != nil {
		return err
	}

	response, err := exchange.Do(server, request)
	if err != nil {
		return err
	}

	return parseDeleteSubmodelByID(response)
}

func buildDeleteSubmodelByID(
	ctx context.Context,
	baseURL string,
	aasIdentifier string,
	submodelIdentifier string,
) (*http.Request, error) {
	return submodelops.BuildDeleteSubmodelByID(ctx, baseURL, submodelPath(aasIdentifier, submodelIdentifier))
}

func parseDeleteSubmodelByID(response *http.Response) error {
	return submodelops.ParseDeleteSubmodelByID(response)
}

// GetSubmodelByIDMetadata gets the metadata of the submodel with the given
// identifier through the Asset Administration Shell.
//
// Implements GetSubmodelById-Metadata_AasRepository: GET /shells/{aasIdentifier}/submodels/{submodelIdentifier}/$metadata
func GetSubmodelByIDMetadata(
	ctx context.Context,
	server client.Server,
	aasIdentifier string,
	submodelIdentifier string,
) (types.ISubmodelMetadata, error) {
	request, err := buildGetSubmodelByIDMetadata(ctx, server.BaseURL, aasIdentifier, submodelIdentifier)
	if err != nil {
		return nil, err
	}

	response, err := exchange.Do(server, request)
	if err != nil {
		return nil, err
	}

	return parseGetSubmodelByIDMetadata(response)
}

func buildGetSubmodelByIDMetadata(
	ctx context.Context,
	baseURL string,
	aasIdentifier string,
	submodelIdentifier string,
) (*http.Request, error) {
	return submodelops.BuildGetSubmodelByIDMetadata(ctx, baseURL, submodelPath(aasIdentifier, submodelIdentifier))
}

func parseGetSubmodelByIDMetadata(response *http.Response) (types.ISubmodelMetadata, error) {
	return submodelops.ParseGetSubmodelByIDMetadata(response)
}

// PatchSubmodelByIDMetadata updates the metadata of the submodel with the
// given identifier through the Asset Administration Shell.
//
// Implements PatchSubmodelById-Metadata_AasRepository: PATCH /shells/{aasIdentifier}/submodels/{submodelIdentifier}/$metadata
func PatchSubmodelByIDMetadata(
	ctx context.Context,
	server client.Server,
	aasIdentifier string,
	submodelIdentifier string,
	submodelMetadata types.ISubmodelMetadata,
) error {
	request, err := buildPatchSubmodelByIDMetadata(ctx, server.BaseURL, aasIdentifier, submodelIdentifier, submodelMetadata)
	if err != nil {
		return err
	}

	response, err := exchange.Do(server, request)
	if err != nil {
		return err
	}

	return parsePatchSubmodelByIDMetadata(response)
}

func buildPatchSubmodelByIDMetadata(
	ctx context.Context,
	baseURL string,
	aasIdentifier string,
	submodelIdentifier string,
	submodelMetadata types.ISubmodelMetadata,
) (*http.Request, error) {
	return submodelops.BuildPatchSubmodelByIDMetadata(ctx, baseURL, submodelPath(aasIdentifier, submodelIdentifier), submodelMetadata)
}

func parsePatchSubmodelByIDMetadata(response *http.Response) error {
	return submodelops.ParsePatchSubmodelByIDMetadata(response)
}

// GetSubmodelByIDValueOnlyOptions are the optional parameters of
// [GetSubmodelByIDValueOnly].
type GetSubmodelByIDValueOnlyOptions struct {
	// Level is the depth of the returned value.
	Level *types.Level

	// Extent tells whether the values of the blobs are included.
	Extent *types.Extent
}

// GetSubmodelByIDValueOnly gets the ValueOnly serialization of the submodel
// with the given identifier through the Asset Administration Shell, a JSON
// object keyed by the ID-shorts of its elements.
//
// Implements GetSubmodelById-ValueOnly_AasRepository: GET /shells/{aasIdentifier}/submodels/{submodelIdentifier}/$value
func GetSubmodelByIDValueOnly(
	ctx context.Context,
	server client.Server,
	aasIdentifier string,
	submodelIdentifier string,
	options *GetSubmodelByIDValueOnlyOptions,
) (types.JsonObject, error) {
	request, err := buildGetSubmodelByIDValueOnly(ctx, server.BaseURL, aasIdentifier, submodelIdentifier, options)
	if err != nil {
		return nil, err
	}

	response, err := exchange.Do(server, request)
	if err != nil {
		return nil, err
	}

	return parseGetSubmodelByIDValueOnly(response)
}

func buildGetSubmodelByIDValueOnly(
	ctx context.Context,
	baseURL string,
	aasIdentifier string,
	submodelIdentifier string,
	options *GetSubmodelByIDValueOnlyOptions,
) (*http.Request, error) {
	if options == nil {
		options = &GetSubmodelByIDValueOnlyOptions{}
	}
	return submodelops.BuildGetSubmodelByIDValueOnly(ctx, baseURL, submodelPath(aasIdentifier, submodelIdentifier), submodelops.Params{Level: options.Level, Extent: options.Extent})
}

func parseGetSubmodelByIDValueOnly(response *http.Response) (types.JsonObject, error) {
	return submodelops.ParseGetSubmodelByIDValueOnly(response)
}

// PatchSubmodelByIDValueOnly updates the values of the submodel with the
// given identifier through the Asset Administration Shell.
//
// The client sends the ValueOnly serialization of submodel; its elements
// without a value, such as operations, are left out.
//
// Implements PatchSubmodelById-ValueOnly_AasRepository: PATCH /shells/{aasIdentifier}/submodels/{submodelIdentifier}/$value
func PatchSubmodelByIDValueOnly(
	ctx context.Context,
	server client.Server,
	aasIdentifier string,
	submodelIdentifier string,
	submodel types.ISubmodel,
) error {
	request, err := buildPatchSubmodelByIDValueOnly(ctx, server.BaseURL, aasIdentifier, submodelIdentifier, submodel)
	if err != nil {
		return err
	}

	response, err := exchange.Do(server, request)
	if err != nil {
		return err
	}

	return parsePatchSubmodelByIDValueOnly(response)
}

func buildPatchSubmodelByIDValueOnly(
	ctx context.Context,
	baseURL string,
	aasIdentifier string,
	submodelIdentifier string,
	submodel types.ISubmodel,
) (*http.Request, error) {
	return submodelops.BuildPatchSubmodelByIDValueOnly(ctx, baseURL, submodelPath(aasIdentifier, submodelIdentifier), submodel, submodelops.Params{})
}

func parsePatchSubmodelByIDValueOnly(response *http.Response) error {
	return submodelops.ParsePatchSubmodelByIDValueOnly(response)
}

// GetSubmodelByIDReference gets a reference to the submodel with the given
// identifier through the Asset Administration Shell.
//
// Implements GetSubmodelById-Reference_AasRepository: GET /shells/{aasIdentifier}/submodels/{submodelIdentifier}/$reference
func GetSubmodelByIDReference(
	ctx context.Context,
	server client.Server,
	aasIdentifier string,
	submodelIdentifier string,
) (types.IReference, error) {
	request, err := buildGetSubmodelByIDReference(ctx, server.BaseURL, aasIdentifier, submodelIdentifier)
	if err != nil {
		return nil, err
	}

	response, err := exchange.Do(server, request)
	if err != nil {
		return nil, err
	}

	return parseGetSubmodelByIDReference(response)
}

func buildGetSubmodelByIDReference(
	ctx context.Context,
	baseURL string,
	aasIdentifier string,
	submodelIdentifier string,
) (*http.Request, error) {
	return submodelops.BuildGetSubmodelByIDReference(ctx, baseURL, submodelPath(aasIdentifier, submodelIdentifier))
}

func parseGetSubmodelByIDReference(response *http.Response) (types.IReference, error) {
	return submodelops.ParseGetSubmodelByIDReference(response)
}

// GetSubmodelByIDPathOptions are the optional parameters of
// [GetSubmodelByIDPath].
type GetSubmodelByIDPathOptions struct {
	// Level is the depth of the returned paths.
	Level *types.Level
}

// GetSubmodelByIDPath gets the ID-short paths of the elements of the
// submodel with the given identifier through the Asset Administration Shell.
//
// Implements GetSubmodelById-Path_AasRepository: GET /shells/{aasIdentifier}/submodels/{submodelIdentifier}/$path
func GetSubmodelByIDPath(
	ctx context.Context,
	server client.Server,
	aasIdentifier string,
	submodelIdentifier string,
	options *GetSubmodelByIDPathOptions,
) ([]string, error) {
	request, err := buildGetSubmodelByIDPath(ctx, server.BaseURL, aasIdentifier, submodelIdentifier, options)
	if err != nil {
		return nil, err
	}

	response, err := exchange.Do(server, request)
	if err != nil {
		return nil, err
	}

	return parseGetSubmodelByIDPath(response)
}

func buildGetSubmodelByIDPath(
	ctx context.Context,
	baseURL string,
	aasIdentifier string,
	submodelIdentifier string,
	options *GetSubmodelByIDPathOptions,
) (*http.Request, error) {
	if options == nil {
		options = &GetSubmodelByIDPathOptions{}
	}
	return submodelops.BuildGetSubmodelByIDPath(ctx, baseURL, submodelPath(aasIdentifier, submodelIdentifier), submodelops.Params{Level: options.Level})
}

func parseGetSubmodelByIDPath(response *http.Response) ([]string, error) {
	return submodelops.ParseGetSubmodelByIDPath(response)
}
