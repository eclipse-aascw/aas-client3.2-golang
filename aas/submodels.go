// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package aas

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

// GetSubmodelByID gets the submodel with the given identifier.
//
// Implements GetSubmodelById_AAS: GET /aas/submodels/{submodelIdentifier}
func GetSubmodelByID(
	ctx context.Context,
	server client.Server,
	submodelIdentifier string,
	options *GetSubmodelByIDOptions,
) (types.ISubmodel, error) {
	request, err := buildGetSubmodelByID(ctx, server.BaseURL, submodelIdentifier, options)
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
	submodelIdentifier string,
	options *GetSubmodelByIDOptions,
) (*http.Request, error) {
	if options == nil {
		options = &GetSubmodelByIDOptions{}
	}
	path, err := submodelPath(submodelIdentifier)
	if err != nil {
		return nil, err
	}
	return submodelops.BuildGetSubmodelByID(ctx, baseURL, path, submodelops.Params{Level: options.Level, Extent: options.Extent})
}

func parseGetSubmodelByID(response *http.Response) (types.ISubmodel, error) {
	return submodelops.ParseGetSubmodelByID(response)
}

// PutSubmodelByID replaces the submodel with the given identifier.
//
// Unlike in a repository, the submodel can only be replaced, not created, so
// the server responds only with 204.
//
// Implements PutSubmodelById_AAS: PUT /aas/submodels/{submodelIdentifier}
func PutSubmodelByID(
	ctx context.Context,
	server client.Server,
	submodelIdentifier string,
	submodel types.ISubmodel,
) error {
	request, err := buildPutSubmodelByID(ctx, server.BaseURL, submodelIdentifier, submodel)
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
	submodelIdentifier string,
	submodel types.ISubmodel,
) (*http.Request, error) {
	path, err := submodelPath(submodelIdentifier)
	if err != nil {
		return nil, err
	}
	return submodelops.BuildPutSubmodelByID(ctx, baseURL, path, submodel)
}

func parsePutSubmodelByID(response *http.Response) error {
	return exchange.Expect(response, http.StatusNoContent)
}

// PatchSubmodelByID updates the submodel with the given identifier with the
// attributes set in submodel.
//
// Implements PatchSubmodelById_AAS: PATCH /aas/submodels/{submodelIdentifier}
func PatchSubmodelByID(
	ctx context.Context,
	server client.Server,
	submodelIdentifier string,
	submodel types.ISubmodel,
) error {
	request, err := buildPatchSubmodelByID(ctx, server.BaseURL, submodelIdentifier, submodel)
	if err != nil {
		return err
	}

	response, err := exchange.Do(server, request)
	if err != nil {
		return err
	}

	return parsePatchSubmodelByID(response)
}

func buildPatchSubmodelByID(
	ctx context.Context,
	baseURL string,
	submodelIdentifier string,
	submodel types.ISubmodel,
) (*http.Request, error) {
	path, err := submodelPath(submodelIdentifier)
	if err != nil {
		return nil, err
	}
	return submodelops.BuildPatchSubmodelByID(ctx, baseURL, path, submodel, submodelops.Params{})
}

func parsePatchSubmodelByID(response *http.Response) error {
	return submodelops.ParsePatchSubmodelByID(response)
}

// DeleteSubmodelByID deletes the submodel with the given identifier.
//
// Implements DeleteSubmodelById_AAS: DELETE /aas/submodels/{submodelIdentifier}
func DeleteSubmodelByID(
	ctx context.Context,
	server client.Server,
	submodelIdentifier string,
) error {
	request, err := buildDeleteSubmodelByID(ctx, server.BaseURL, submodelIdentifier)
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
	submodelIdentifier string,
) (*http.Request, error) {
	path, err := submodelPath(submodelIdentifier)
	if err != nil {
		return nil, err
	}
	return submodelops.BuildDeleteSubmodelByID(ctx, baseURL, path)
}

func parseDeleteSubmodelByID(response *http.Response) error {
	return submodelops.ParseDeleteSubmodelByID(response)
}

// GetSubmodelByIDMetadata gets the metadata of the submodel with the given
// identifier.
//
// Implements GetSubmodelById-Metadata_AAS: GET /aas/submodels/{submodelIdentifier}/$metadata
func GetSubmodelByIDMetadata(
	ctx context.Context,
	server client.Server,
	submodelIdentifier string,
) (types.ISubmodelMetadata, error) {
	request, err := buildGetSubmodelByIDMetadata(ctx, server.BaseURL, submodelIdentifier)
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
	submodelIdentifier string,
) (*http.Request, error) {
	path, err := submodelPath(submodelIdentifier)
	if err != nil {
		return nil, err
	}
	return submodelops.BuildGetSubmodelByIDMetadata(ctx, baseURL, path)
}

func parseGetSubmodelByIDMetadata(response *http.Response) (types.ISubmodelMetadata, error) {
	return submodelops.ParseGetSubmodelByIDMetadata(response)
}

// PatchSubmodeByIDMetadata updates the metadata of the submodel with the
// given identifier.
//
// The name keeps the typo of the operation ID of the specification.
//
// Implements PatchSubmodeByIdMetadata_AAS: PATCH /aas/submodels/{submodelIdentifier}/$metadata
func PatchSubmodeByIDMetadata(
	ctx context.Context,
	server client.Server,
	submodelIdentifier string,
	submodelMetadata types.ISubmodelMetadata,
) error {
	request, err := buildPatchSubmodeByIDMetadata(ctx, server.BaseURL, submodelIdentifier, submodelMetadata)
	if err != nil {
		return err
	}

	response, err := exchange.Do(server, request)
	if err != nil {
		return err
	}

	return parsePatchSubmodeByIDMetadata(response)
}

func buildPatchSubmodeByIDMetadata(
	ctx context.Context,
	baseURL string,
	submodelIdentifier string,
	submodelMetadata types.ISubmodelMetadata,
) (*http.Request, error) {
	path, err := submodelPath(submodelIdentifier)
	if err != nil {
		return nil, err
	}
	return submodelops.BuildPatchSubmodelByIDMetadata(ctx, baseURL, path, submodelMetadata)
}

func parsePatchSubmodeByIDMetadata(response *http.Response) error {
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
// with the given identifier, a JSON object keyed by the ID-shorts of its
// elements.
//
// Implements GetSubmodelById-ValueOnly_AAS: GET /aas/submodels/{submodelIdentifier}/$value
func GetSubmodelByIDValueOnly(
	ctx context.Context,
	server client.Server,
	submodelIdentifier string,
	options *GetSubmodelByIDValueOnlyOptions,
) (types.JsonObject, error) {
	request, err := buildGetSubmodelByIDValueOnly(ctx, server.BaseURL, submodelIdentifier, options)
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
	submodelIdentifier string,
	options *GetSubmodelByIDValueOnlyOptions,
) (*http.Request, error) {
	if options == nil {
		options = &GetSubmodelByIDValueOnlyOptions{}
	}
	path, err := submodelPath(submodelIdentifier)
	if err != nil {
		return nil, err
	}
	return submodelops.BuildGetSubmodelByIDValueOnly(ctx, baseURL, path, submodelops.Params{Level: options.Level, Extent: options.Extent})
}

func parseGetSubmodelByIDValueOnly(response *http.Response) (types.JsonObject, error) {
	return submodelops.ParseGetSubmodelByIDValueOnly(response)
}

// PatchSubmodelByIDValueOnly updates the values of the submodel with the
// given identifier.
//
// The client sends the ValueOnly serialization of submodel; its elements
// without a value, such as operations, are left out.
//
// Implements PatchSubmodelById-ValueOnly_AAS: PATCH /aas/submodels/{submodelIdentifier}/$value
func PatchSubmodelByIDValueOnly(
	ctx context.Context,
	server client.Server,
	submodelIdentifier string,
	submodel types.ISubmodel,
) error {
	request, err := buildPatchSubmodelByIDValueOnly(ctx, server.BaseURL, submodelIdentifier, submodel)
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
	submodelIdentifier string,
	submodel types.ISubmodel,
) (*http.Request, error) {
	path, err := submodelPath(submodelIdentifier)
	if err != nil {
		return nil, err
	}
	return submodelops.BuildPatchSubmodelByIDValueOnly(ctx, baseURL, path, submodel, submodelops.Params{})
}

func parsePatchSubmodelByIDValueOnly(response *http.Response) error {
	return submodelops.ParsePatchSubmodelByIDValueOnly(response)
}

// GetSubmodelByIDReference gets a reference to the submodel with the given
// identifier.
//
// Implements GetSubmodelById-Reference_AAS: GET /aas/submodels/{submodelIdentifier}/$reference
func GetSubmodelByIDReference(
	ctx context.Context,
	server client.Server,
	submodelIdentifier string,
) (types.IReference, error) {
	request, err := buildGetSubmodelByIDReference(ctx, server.BaseURL, submodelIdentifier)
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
	submodelIdentifier string,
) (*http.Request, error) {
	path, err := submodelPath(submodelIdentifier)
	if err != nil {
		return nil, err
	}
	return submodelops.BuildGetSubmodelByIDReference(ctx, baseURL, path)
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
// submodel with the given identifier.
//
// Implements GetSubmodelById-Path_AAS: GET /aas/submodels/{submodelIdentifier}/$path
func GetSubmodelByIDPath(
	ctx context.Context,
	server client.Server,
	submodelIdentifier string,
	options *GetSubmodelByIDPathOptions,
) ([]string, error) {
	request, err := buildGetSubmodelByIDPath(ctx, server.BaseURL, submodelIdentifier, options)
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
	submodelIdentifier string,
	options *GetSubmodelByIDPathOptions,
) (*http.Request, error) {
	if options == nil {
		options = &GetSubmodelByIDPathOptions{}
	}
	path, err := submodelPath(submodelIdentifier)
	if err != nil {
		return nil, err
	}
	return submodelops.BuildGetSubmodelByIDPath(ctx, baseURL, path, submodelops.Params{Level: options.Level})
}

func parseGetSubmodelByIDPath(response *http.Response) ([]string, error) {
	return submodelops.ParseGetSubmodelByIDPath(response)
}
