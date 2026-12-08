// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package submodel

import (
	"context"
	"net/http"

	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	"github.com/eclipse-aascw/aas-client3.2-golang/internal/exchange"
	"github.com/eclipse-aascw/aas-client3.2-golang/internal/submodelops"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

// GetSubmodelOptions are the optional parameters of [GetSubmodel].
type GetSubmodelOptions struct {
	// Level is the depth of the returned submodel.
	Level *types.Level

	// Extent tells whether the values of the blobs are included.
	Extent *types.Extent
}

// GetSubmodel gets the submodel.
//
// Implements GetSubmodel: GET /submodel
func GetSubmodel(
	ctx context.Context,
	server client.Server,
	options *GetSubmodelOptions,
) (types.ISubmodel, error) {
	request, err := buildGetSubmodel(ctx, server.BaseURL, options)
	if err != nil {
		return nil, err
	}

	response, err := exchange.Do(server, request)
	if err != nil {
		return nil, err
	}

	return parseGetSubmodel(response)
}

func buildGetSubmodel(
	ctx context.Context,
	baseURL string,
	options *GetSubmodelOptions,
) (*http.Request, error) {
	if options == nil {
		options = &GetSubmodelOptions{}
	}
	return submodelops.BuildGetSubmodelByID(ctx, baseURL, submodelPath, submodelops.Params{Level: options.Level, Extent: options.Extent})
}

func parseGetSubmodel(response *http.Response) (types.ISubmodel, error) {
	return submodelops.ParseGetSubmodelByID(response)
}

// PutSubmodel replaces the submodel.
//
// Unlike in a repository, the submodel can only be replaced, not created, so
// the server responds only with 204.
//
// Implements PutSubmodel: PUT /submodel
func PutSubmodel(
	ctx context.Context,
	server client.Server,
	submodel types.ISubmodel,
) error {
	request, err := buildPutSubmodel(ctx, server.BaseURL, submodel)
	if err != nil {
		return err
	}

	response, err := exchange.Do(server, request)
	if err != nil {
		return err
	}

	return parsePutSubmodel(response)
}

func buildPutSubmodel(
	ctx context.Context,
	baseURL string,
	submodel types.ISubmodel,
) (*http.Request, error) {
	return submodelops.BuildPutSubmodelByID(ctx, baseURL, submodelPath, submodel)
}

func parsePutSubmodel(response *http.Response) error {
	return exchange.Expect(response, http.StatusNoContent)
}

// PatchSubmodel updates the submodel with the attributes set in submodel.
//
// Implements PatchSubmodel: PATCH /submodel
func PatchSubmodel(
	ctx context.Context,
	server client.Server,
	submodel types.ISubmodel,
) error {
	request, err := buildPatchSubmodel(ctx, server.BaseURL, submodel)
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
	submodel types.ISubmodel,
) (*http.Request, error) {
	return submodelops.BuildPatchSubmodelByID(ctx, baseURL, submodelPath, submodel, submodelops.Params{})
}

func parsePatchSubmodel(response *http.Response) error {
	return submodelops.ParsePatchSubmodelByID(response)
}

// GetSubmodelMetadata gets the metadata of the submodel.
//
// Implements GetSubmodel-Metadata: GET /submodel/$metadata
func GetSubmodelMetadata(
	ctx context.Context,
	server client.Server,
) (types.ISubmodelMetadata, error) {
	request, err := buildGetSubmodelMetadata(ctx, server.BaseURL)
	if err != nil {
		return nil, err
	}

	response, err := exchange.Do(server, request)
	if err != nil {
		return nil, err
	}

	return parseGetSubmodelMetadata(response)
}

func buildGetSubmodelMetadata(
	ctx context.Context,
	baseURL string,
) (*http.Request, error) {
	return submodelops.BuildGetSubmodelByIDMetadata(ctx, baseURL, submodelPath)
}

func parseGetSubmodelMetadata(response *http.Response) (types.ISubmodelMetadata, error) {
	return submodelops.ParseGetSubmodelByIDMetadata(response)
}

// PatchSubmodelMetadata updates the metadata of the submodel.
//
// Implements PatchSubmodel-Metadata: PATCH /submodel/$metadata
func PatchSubmodelMetadata(
	ctx context.Context,
	server client.Server,
	submodelMetadata types.ISubmodelMetadata,
) error {
	request, err := buildPatchSubmodelMetadata(ctx, server.BaseURL, submodelMetadata)
	if err != nil {
		return err
	}

	response, err := exchange.Do(server, request)
	if err != nil {
		return err
	}

	return parsePatchSubmodelMetadata(response)
}

func buildPatchSubmodelMetadata(
	ctx context.Context,
	baseURL string,
	submodelMetadata types.ISubmodelMetadata,
) (*http.Request, error) {
	return submodelops.BuildPatchSubmodelByIDMetadata(ctx, baseURL, submodelPath, submodelMetadata)
}

func parsePatchSubmodelMetadata(response *http.Response) error {
	return submodelops.ParsePatchSubmodelByIDMetadata(response)
}

// GetSubmodelValueOnlyOptions are the optional parameters of
// [GetSubmodelValueOnly].
type GetSubmodelValueOnlyOptions struct {
	// Level is the depth of the returned value.
	Level *types.Level

	// Extent tells whether the values of the blobs are included.
	Extent *types.Extent
}

// GetSubmodelValueOnly gets the ValueOnly serialization of the submodel, a
// JSON object keyed by the ID-shorts of its elements.
//
// Implements GetSubmodel-ValueOnly: GET /submodel/$value
func GetSubmodelValueOnly(
	ctx context.Context,
	server client.Server,
	options *GetSubmodelValueOnlyOptions,
) (types.JsonObject, error) {
	request, err := buildGetSubmodelValueOnly(ctx, server.BaseURL, options)
	if err != nil {
		return nil, err
	}

	response, err := exchange.Do(server, request)
	if err != nil {
		return nil, err
	}

	return parseGetSubmodelValueOnly(response)
}

func buildGetSubmodelValueOnly(
	ctx context.Context,
	baseURL string,
	options *GetSubmodelValueOnlyOptions,
) (*http.Request, error) {
	if options == nil {
		options = &GetSubmodelValueOnlyOptions{}
	}
	return submodelops.BuildGetSubmodelByIDValueOnly(ctx, baseURL, submodelPath, submodelops.Params{Level: options.Level, Extent: options.Extent})
}

func parseGetSubmodelValueOnly(response *http.Response) (types.JsonObject, error) {
	return submodelops.ParseGetSubmodelByIDValueOnly(response)
}

// PatchSubmodelValueOnly updates the values of the submodel.
//
// The client sends the ValueOnly serialization of submodel; its elements
// without a value, such as operations, are left out.
//
// Implements PatchSubmodel-ValueOnly: PATCH /submodel/$value
func PatchSubmodelValueOnly(
	ctx context.Context,
	server client.Server,
	submodel types.ISubmodel,
) error {
	request, err := buildPatchSubmodelValueOnly(ctx, server.BaseURL, submodel)
	if err != nil {
		return err
	}

	response, err := exchange.Do(server, request)
	if err != nil {
		return err
	}

	return parsePatchSubmodelValueOnly(response)
}

func buildPatchSubmodelValueOnly(
	ctx context.Context,
	baseURL string,
	submodel types.ISubmodel,
) (*http.Request, error) {
	return submodelops.BuildPatchSubmodelByIDValueOnly(ctx, baseURL, submodelPath, submodel, submodelops.Params{})
}

func parsePatchSubmodelValueOnly(response *http.Response) error {
	return submodelops.ParsePatchSubmodelByIDValueOnly(response)
}

// GetSubmodelReference gets a reference to the submodel.
//
// Implements GetSubmodel-Reference: GET /submodel/$reference
func GetSubmodelReference(
	ctx context.Context,
	server client.Server,
) (types.IReference, error) {
	request, err := buildGetSubmodelReference(ctx, server.BaseURL)
	if err != nil {
		return nil, err
	}

	response, err := exchange.Do(server, request)
	if err != nil {
		return nil, err
	}

	return parseGetSubmodelReference(response)
}

func buildGetSubmodelReference(
	ctx context.Context,
	baseURL string,
) (*http.Request, error) {
	return submodelops.BuildGetSubmodelByIDReference(ctx, baseURL, submodelPath)
}

func parseGetSubmodelReference(response *http.Response) (types.IReference, error) {
	return submodelops.ParseGetSubmodelByIDReference(response)
}

// GetSubmodelPathOptions are the optional parameters of [GetSubmodelPath].
type GetSubmodelPathOptions struct {
	// Level is the depth of the returned paths.
	Level *types.Level
}

// GetSubmodelPath gets the ID-short paths of the elements of the submodel.
//
// Implements GetSubmodel-Path: GET /submodel/$path
func GetSubmodelPath(
	ctx context.Context,
	server client.Server,
	options *GetSubmodelPathOptions,
) ([]string, error) {
	request, err := buildGetSubmodelPath(ctx, server.BaseURL, options)
	if err != nil {
		return nil, err
	}

	response, err := exchange.Do(server, request)
	if err != nil {
		return nil, err
	}

	return parseGetSubmodelPath(response)
}

func buildGetSubmodelPath(
	ctx context.Context,
	baseURL string,
	options *GetSubmodelPathOptions,
) (*http.Request, error) {
	if options == nil {
		options = &GetSubmodelPathOptions{}
	}
	return submodelops.BuildGetSubmodelByIDPath(ctx, baseURL, submodelPath, submodelops.Params{Level: options.Level})
}

func parseGetSubmodelPath(response *http.Response) ([]string, error) {
	return submodelops.ParseGetSubmodelByIDPath(response)
}
