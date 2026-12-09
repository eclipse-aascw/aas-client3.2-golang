// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package submodelrepository

import (
	"context"
	"net/http"
	"time"

	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	"github.com/eclipse-aascw/aas-client3.2-golang/internal/exchange"
	"github.com/eclipse-aascw/aas-client3.2-golang/internal/jsonbody"
	"github.com/eclipse-aascw/aas-client3.2-golang/internal/query"
	"github.com/eclipse-aascw/aas-client3.2-golang/internal/signed"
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
// Implements GetSubmodelById: GET /submodels/{submodelIdentifier}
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
	ctx context.Context, baseURL string, submodelIdentifier string, options *GetSubmodelByIDOptions,
) (*http.Request, error) {
	if options == nil {
		options = &GetSubmodelByIDOptions{}
	}
	path, err := submodelPath(submodelIdentifier)
	if err != nil {
		return nil, err
	}
	return submodelops.BuildGetSubmodelByID(
		ctx, baseURL, path,
		submodelops.Params{Level: options.Level, Extent: options.Extent},
	)
}

func parseGetSubmodelByID(response *http.Response) (types.ISubmodel, error) {
	return submodelops.ParseGetSubmodelByID(response)
}

// PutSubmodelByID replaces the submodel with the given identifier, or
// creates it if there is none.
//
// Implements PutSubmodelById: PUT /submodels/{submodelIdentifier}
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
	ctx context.Context, baseURL string, submodelIdentifier string, submodel types.ISubmodel,
) (*http.Request, error) {
	path, err := submodelPath(submodelIdentifier)
	if err != nil {
		return nil, err
	}
	return submodelops.BuildPutSubmodelByID(ctx, baseURL, path, submodel)
}

func parsePutSubmodelByID(response *http.Response) error {
	return submodelops.ParsePutSubmodelByID(response)
}

// PatchSubmodelByID updates the submodel with the given identifier with the
// attributes set in submodel.
//
// Implements PatchSubmodelById: PATCH /submodels/{submodelIdentifier}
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
	ctx context.Context, baseURL string, submodelIdentifier string, submodel types.ISubmodel,
) (*http.Request, error) {
	path, err := submodelPath(submodelIdentifier)
	if err != nil {
		return nil, err
	}
	return submodelops.BuildPatchSubmodelByID(
		ctx, baseURL, path, submodel, submodelops.Params{},
	)
}

func parsePatchSubmodelByID(response *http.Response) error {
	return submodelops.ParsePatchSubmodelByID(response)
}

// DeleteSubmodelByID deletes the submodel with the given identifier.
//
// Implements DeleteSubmodelById: DELETE /submodels/{submodelIdentifier}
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
	ctx context.Context, baseURL string, submodelIdentifier string,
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

// GetSubmodelVersionByIDAndDateOptions are the optional parameters of
// [GetSubmodelVersionByIDAndDate].
type GetSubmodelVersionByIDAndDateOptions struct {
	// Date is the point in time; if nil, the server gives the latest version.
	Date *time.Time

	// Level is the depth of the returned submodel.
	Level *types.Level

	// Extent tells whether the values of the blobs are included.
	Extent *types.Extent
}

// GetSubmodelVersionByIDAndDate gets the version of the submodel which was
// valid at the given point in time.
//
// The version is not the attribute version of the administrative
// information, but the state of the submodel as stored by the server; which
// changes make a new version is up to the server. An error matching
// [client.ErrNotFound] means that there was no such submodel at that point
// in time.
//
// Implements GetSubmodelVersionByIdAndDate: GET /submodels/{submodelIdentifier}/$history
func GetSubmodelVersionByIDAndDate(
	ctx context.Context,
	server client.Server,
	submodelIdentifier string,
	options *GetSubmodelVersionByIDAndDateOptions,
) (types.ISubmodel, error) {
	request, err := buildGetSubmodelVersionByIDAndDate(ctx, server.BaseURL, submodelIdentifier, options)
	if err != nil {
		return nil, err
	}

	response, err := exchange.Do(server, request)
	if err != nil {
		return nil, err
	}

	return parseGetSubmodelVersionByIDAndDate(response)
}

func buildGetSubmodelVersionByIDAndDate(
	ctx context.Context,
	baseURL string,
	submodelIdentifier string,
	options *GetSubmodelVersionByIDAndDateOptions,
) (*http.Request, error) {
	if options == nil {
		options = &GetSubmodelVersionByIDAndDateOptions{}
	}

	q, err := query.Modifiers(options.Level, options.Extent)
	if err != nil {
		return nil, err
	}
	q = append(q, query.Date(options.Date)...)

	path, err := submodelPath(submodelIdentifier)
	if err != nil {
		return nil, err
	}
	return jsonbody.NewRequest(
		ctx, http.MethodGet,
		exchange.URL(baseURL, path+"/$history", q.Encode()),
		nil,
	)
}

func parseGetSubmodelVersionByIDAndDate(response *http.Response) (types.ISubmodel, error) {
	return submodelops.ParseGetSubmodelByID(response)
}

// GetSubmodelByIDMetadata gets the metadata of the submodel with the given
// identifier.
//
// Implements GetSubmodelById-Metadata: GET /submodels/{submodelIdentifier}/$metadata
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
	ctx context.Context, baseURL string, submodelIdentifier string,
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

// PatchSubmodelByIDMetadata updates the metadata of the submodel with the
// given identifier.
//
// Implements PatchSubmodelById-Metadata: PATCH /submodels/{submodelIdentifier}/$metadata
func PatchSubmodelByIDMetadata(
	ctx context.Context,
	server client.Server,
	submodelIdentifier string,
	submodelMetadata types.ISubmodelMetadata,
) error {
	request, err := buildPatchSubmodelByIDMetadata(ctx, server.BaseURL, submodelIdentifier, submodelMetadata)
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
	submodelIdentifier string,
	submodelMetadata types.ISubmodelMetadata,
) (*http.Request, error) {
	path, err := submodelPath(submodelIdentifier)
	if err != nil {
		return nil, err
	}
	return submodelops.BuildPatchSubmodelByIDMetadata(
		ctx, baseURL, path, submodelMetadata,
	)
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
// with the given identifier, a JSON object keyed by the ID-shorts of its
// elements.
//
// Implements GetSubmodelById-ValueOnly: GET /submodels/{submodelIdentifier}/$value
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
	return submodelops.BuildGetSubmodelByIDValueOnly(
		ctx, baseURL, path,
		submodelops.Params{Level: options.Level, Extent: options.Extent},
	)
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
// Implements PatchSubmodelById-ValueOnly: PATCH /submodels/{submodelIdentifier}/$value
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
	ctx context.Context, baseURL string, submodelIdentifier string, submodel types.ISubmodel,
) (*http.Request, error) {
	path, err := submodelPath(submodelIdentifier)
	if err != nil {
		return nil, err
	}
	return submodelops.BuildPatchSubmodelByIDValueOnly(
		ctx, baseURL, path, submodel, submodelops.Params{},
	)
}

func parsePatchSubmodelByIDValueOnly(response *http.Response) error {
	return submodelops.ParsePatchSubmodelByIDValueOnly(response)
}

// GetSubmodelByIDReference gets a reference to the submodel with the given
// identifier.
//
// Implements GetSubmodelById-Reference: GET /submodels/{submodelIdentifier}/$reference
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
	ctx context.Context, baseURL string, submodelIdentifier string,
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

// GetSubmodelByIDSigned gets the submodel with the given identifier, signed
// by the server.
//
// The submodel is the payload of a JSON Web Signature (JWS, RFC 7515),
// signed with RS256, with the certificate chain of the signing key in the
// header x5c. The client gives the JWS in the compact serialization and does
// not verify the signature, since only the users know which certificates
// they trust. Verify it with a JWS library, and parse the verified payload
// with jsonization.SubmodelFromJsonable.
//
// Implements GetSubmodelByIdSigned: GET /submodels/{submodelIdentifier}/$signed
func GetSubmodelByIDSigned(
	ctx context.Context,
	server client.Server,
	submodelIdentifier string,
) (string, error) {
	request, err := buildGetSubmodelByIDSigned(ctx, server.BaseURL, submodelIdentifier)
	if err != nil {
		return "", err
	}

	response, err := exchange.Do(server, request)
	if err != nil {
		return "", err
	}

	return parseGetSubmodelByIDSigned(response)
}

func buildGetSubmodelByIDSigned(
	ctx context.Context, baseURL string, submodelIdentifier string,
) (*http.Request, error) {
	path, err := submodelPath(submodelIdentifier)
	if err != nil {
		return nil, err
	}
	return signed.NewRequest(
		ctx, exchange.URL(baseURL, path+"/$signed", ""),
	)
}

func parseGetSubmodelByIDSigned(response *http.Response) (string, error) {
	return signed.Parse(response)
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
// Implements GetSubmodelById-Path: GET /submodels/{submodelIdentifier}/$path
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
	ctx context.Context, baseURL string, submodelIdentifier string, options *GetSubmodelByIDPathOptions,
) (*http.Request, error) {
	if options == nil {
		options = &GetSubmodelByIDPathOptions{}
	}
	path, err := submodelPath(submodelIdentifier)
	if err != nil {
		return nil, err
	}
	return submodelops.BuildGetSubmodelByIDPath(
		ctx, baseURL, path, submodelops.Params{Level: options.Level},
	)
}

func parseGetSubmodelByIDPath(response *http.Response) ([]string, error) {
	return submodelops.ParseGetSubmodelByIDPath(response)
}
