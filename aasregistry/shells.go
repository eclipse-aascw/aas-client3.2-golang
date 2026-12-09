// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package aasregistry

import (
	"context"
	"net/http"
	"time"

	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	"github.com/eclipse-aascw/aas-client3.2-golang/internal/exchange"
	"github.com/eclipse-aascw/aas-client3.2-golang/internal/jsonbody"
	"github.com/eclipse-aascw/aas-core3.2-golang/jsonization"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

// GetAllAssetAdministrationShellDescriptorsOptions are the optional
// parameters of [GetAllAssetAdministrationShellDescriptors].
type GetAllAssetAdministrationShellDescriptorsOptions struct {
	// AssetKind selects only the descriptors of the assets of this kind.
	AssetKind *types.AssetKind

	// AssetType selects only the descriptors of the assets of this type. It is
	// an identifier, which the client encodes in base64url.
	AssetType *string

	// AssetIDs selects only the descriptors with all these specific asset IDs.
	AssetIDs []types.ISpecificAssetID

	// CreatedFrom selects only the descriptors created at or after this time.
	CreatedFrom *time.Time

	// UpdatedFrom selects only the descriptors updated at or after this time.
	UpdatedFrom *time.Time

	// Limit is the maximum number of the descriptors in the page.
	Limit *int

	// Cursor is where to continue the listing from.
	Cursor *string
}

// GetAllAssetAdministrationShellDescriptors lists a page of the descriptors
// of the Asset Administration Shells in the registry.
//
// The filters are combined with "and". Follow the pages with [client.All].
//
// Implements GetAllAssetAdministrationShellDescriptors: GET /shell-descriptors
func GetAllAssetAdministrationShellDescriptors(
	ctx context.Context,
	server client.Server,
	options *GetAllAssetAdministrationShellDescriptorsOptions,
) (types.IGetAssetAdministrationShellDescriptorsResult, error) {
	request, err := buildGetAllAssetAdministrationShellDescriptors(ctx, server.BaseURL, options)
	if err != nil {
		return nil, err
	}

	response, err := exchange.Do(server, request)
	if err != nil {
		return nil, err
	}

	return parseGetAllAssetAdministrationShellDescriptors(response)
}

func buildGetAllAssetAdministrationShellDescriptors(
	ctx context.Context, baseURL string, options *GetAllAssetAdministrationShellDescriptorsOptions,
) (*http.Request, error) {
	if options == nil {
		options = &GetAllAssetAdministrationShellDescriptorsOptions{}
	}
	q, err := shellDescriptorsQuery(options)
	if err != nil {
		return nil, err
	}
	return jsonbody.NewRequest(
		ctx, http.MethodGet, exchange.URL(baseURL, "/shell-descriptors", q.Encode()), nil,
	)
}

func parseGetAllAssetAdministrationShellDescriptors(response *http.Response) (types.IGetAssetAdministrationShellDescriptorsResult, error) {
	if err := exchange.Expect(response, http.StatusOK); err != nil {
		return nil, err
	}
	return jsonbody.ParsePage(response, jsonization.GetAssetAdministrationShellDescriptorsResultFromJsonable)
}

// PostAssetAdministrationShellDescriptor registers an Asset Administration
// Shell with a new descriptor, and gives it as stored by the server.
//
// Implements PostAssetAdministrationShellDescriptor: POST /shell-descriptors
func PostAssetAdministrationShellDescriptor(
	ctx context.Context,
	server client.Server,
	assetAdministrationShellDescriptor types.IAssetAdministrationShellDescriptor,
) (types.IAssetAdministrationShellDescriptor, error) {
	request, err := buildPostAssetAdministrationShellDescriptor(ctx, server.BaseURL, assetAdministrationShellDescriptor)
	if err != nil {
		return nil, err
	}

	response, err := exchange.Do(server, request)
	if err != nil {
		return nil, err
	}

	return parsePostAssetAdministrationShellDescriptor(response)
}

func buildPostAssetAdministrationShellDescriptor(
	ctx context.Context, baseURL string, assetAdministrationShellDescriptor types.IAssetAdministrationShellDescriptor,
) (*http.Request, error) {
	if assetAdministrationShellDescriptor == nil {
		return nil, exchange.InvalidArgument("expected a descriptor of an Asset Administration Shell, but got nil")
	}
	return jsonbody.NewDescriptorRequest(
		ctx, http.MethodPost, exchange.URL(baseURL, "/shell-descriptors", ""), assetAdministrationShellDescriptor,
	)
}

func parsePostAssetAdministrationShellDescriptor(response *http.Response) (types.IAssetAdministrationShellDescriptor, error) {
	if err := exchange.Expect(response, http.StatusCreated); err != nil {
		return nil, err
	}
	return jsonbody.Parse(response, jsonization.AssetAdministrationShellDescriptorFromJsonable)
}

// GetAssetAdministrationShellDescriptorByID gets the descriptor of the Asset
// Administration Shell with the given identifier.
//
// Implements GetAssetAdministrationShellDescriptorById: GET /shell-descriptors/{aasIdentifier}
func GetAssetAdministrationShellDescriptorByID(
	ctx context.Context,
	server client.Server,
	aasIdentifier string,
) (types.IAssetAdministrationShellDescriptor, error) {
	request, err := buildGetAssetAdministrationShellDescriptorByID(ctx, server.BaseURL, aasIdentifier)
	if err != nil {
		return nil, err
	}

	response, err := exchange.Do(server, request)
	if err != nil {
		return nil, err
	}

	return parseGetAssetAdministrationShellDescriptorByID(response)
}

func buildGetAssetAdministrationShellDescriptorByID(
	ctx context.Context, baseURL string, aasIdentifier string,
) (*http.Request, error) {
	path, err := shellDescriptorPath(aasIdentifier)
	if err != nil {
		return nil, err
	}
	return jsonbody.NewRequest(ctx, http.MethodGet, exchange.URL(baseURL, path, ""), nil)
}

func parseGetAssetAdministrationShellDescriptorByID(response *http.Response) (types.IAssetAdministrationShellDescriptor, error) {
	if err := exchange.Expect(response, http.StatusOK); err != nil {
		return nil, err
	}
	return jsonbody.Parse(response, jsonization.AssetAdministrationShellDescriptorFromJsonable)
}

// PutAssetAdministrationShellDescriptorByID creates or replaces the
// descriptor of the Asset Administration Shell with the given identifier.
//
// The server responds with the descriptor if it created it, but the function
// does not parse it, since it is the one which was sent.
//
// Implements PutAssetAdministrationShellDescriptorById: PUT /shell-descriptors/{aasIdentifier}
func PutAssetAdministrationShellDescriptorByID(
	ctx context.Context,
	server client.Server,
	aasIdentifier string,
	assetAdministrationShellDescriptor types.IAssetAdministrationShellDescriptor,
) error {
	request, err := buildPutAssetAdministrationShellDescriptorByID(ctx, server.BaseURL, aasIdentifier, assetAdministrationShellDescriptor)
	if err != nil {
		return err
	}

	response, err := exchange.Do(server, request)
	if err != nil {
		return err
	}

	return parsePutAssetAdministrationShellDescriptorByID(response)
}

func buildPutAssetAdministrationShellDescriptorByID(
	ctx context.Context, baseURL string, aasIdentifier string, assetAdministrationShellDescriptor types.IAssetAdministrationShellDescriptor,
) (*http.Request, error) {
	if assetAdministrationShellDescriptor == nil {
		return nil, exchange.InvalidArgument("expected a descriptor of an Asset Administration Shell, but got nil")
	}
	path, err := shellDescriptorPath(aasIdentifier)
	if err != nil {
		return nil, err
	}
	return jsonbody.NewDescriptorRequest(
		ctx, http.MethodPut, exchange.URL(baseURL, path, ""), assetAdministrationShellDescriptor,
	)
}

func parsePutAssetAdministrationShellDescriptorByID(response *http.Response) error {
	return exchange.Expect(response, http.StatusCreated, http.StatusNoContent)
}

// DeleteAssetAdministrationShellDescriptorByID de-registers the Asset
// Administration Shell with the given identifier by deleting its descriptor.
//
// Implements DeleteAssetAdministrationShellDescriptorById: DELETE /shell-descriptors/{aasIdentifier}
func DeleteAssetAdministrationShellDescriptorByID(
	ctx context.Context,
	server client.Server,
	aasIdentifier string,
) error {
	request, err := buildDeleteAssetAdministrationShellDescriptorByID(ctx, server.BaseURL, aasIdentifier)
	if err != nil {
		return err
	}

	response, err := exchange.Do(server, request)
	if err != nil {
		return err
	}

	return parseDeleteAssetAdministrationShellDescriptorByID(response)
}

func buildDeleteAssetAdministrationShellDescriptorByID(
	ctx context.Context, baseURL string, aasIdentifier string,
) (*http.Request, error) {
	path, err := shellDescriptorPath(aasIdentifier)
	if err != nil {
		return nil, err
	}
	return jsonbody.NewRequest(ctx, http.MethodDelete, exchange.URL(baseURL, path, ""), nil)
}

func parseDeleteAssetAdministrationShellDescriptorByID(response *http.Response) error {
	return exchange.Expect(response, http.StatusNoContent)
}
