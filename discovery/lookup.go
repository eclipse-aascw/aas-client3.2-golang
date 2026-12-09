// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package discovery

import (
	"context"
	"net/http"

	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	"github.com/eclipse-aascw/aas-client3.2-golang/internal/exchange"
	"github.com/eclipse-aascw/aas-client3.2-golang/internal/jsonbody"
	"github.com/eclipse-aascw/aas-client3.2-golang/internal/query"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

// GetAllAssetAdministrationShellIDsByAssetLinkOptions are the optional
// parameters of [GetAllAssetAdministrationShellIDsByAssetLink].
type GetAllAssetAdministrationShellIDsByAssetLinkOptions struct {
	// AssetIDs selects only the shells linked to all these asset IDs. Give
	// the global asset ID as a specific asset ID with the name
	// "globalAssetId".
	AssetIDs []types.ISpecificAssetID

	// Limit is the maximum number of the identifiers in the page.
	Limit *int

	// Cursor is where to continue the listing from.
	Cursor *string
}

// GetAllAssetAdministrationShellIDsByAssetLink lists a page of the
// identifiers of the shells linked to all the given asset IDs.
//
// The asset IDs are sent in the query, each serialized to JSON and encoded in
// base64url. [SearchAllAssetAdministrationShellIDsByAssetLink] does the same
// search with the links in the body, so that also many links fit, and is
// preferred, since the OpenAPI marks this operation as deprecated. Follow the
// pages with [client.All].
//
// Implements GetAllAssetAdministrationShellIdsByAssetLink: GET /lookup/shells
func GetAllAssetAdministrationShellIDsByAssetLink(
	ctx context.Context,
	server client.Server,
	options *GetAllAssetAdministrationShellIDsByAssetLinkOptions,
) (*client.IDsResult, error) {
	request, err := buildGetAllAssetAdministrationShellIDsByAssetLink(ctx, server.BaseURL, options)
	if err != nil {
		return nil, err
	}

	response, err := exchange.Do(server, request)
	if err != nil {
		return nil, err
	}

	return parseGetAllAssetAdministrationShellIDsByAssetLink(response)
}

func buildGetAllAssetAdministrationShellIDsByAssetLink(
	ctx context.Context, baseURL string, options *GetAllAssetAdministrationShellIDsByAssetLinkOptions,
) (*http.Request, error) {
	if options == nil {
		options = &GetAllAssetAdministrationShellIDsByAssetLinkOptions{}
	}

	if err := jsonbody.CheckItems(options.AssetIDs, "specific asset ID"); err != nil {
		return nil, err
	}

	var q query.Query
	for _, assetID := range options.AssetIDs {
		encoded, err := query.EncodeInstance(assetID)
		if err != nil {
			return nil, err
		}
		q.Add("assetIds", encoded)
	}
	q = append(q, query.Page(options.Limit, options.Cursor)...)

	return jsonbody.NewRequest(
		ctx, http.MethodGet, exchange.URL(baseURL, "/lookup/shells", q.Encode()), nil,
	)
}

func parseGetAllAssetAdministrationShellIDsByAssetLink(response *http.Response) (*client.IDsResult, error) {
	if err := exchange.Expect(response, http.StatusOK); err != nil {
		return nil, err
	}
	return jsonbody.ParsePage(response, jsonbody.IDsFromJsonable)
}

// SearchAllAssetAdministrationShellIDsByAssetLinkOptions are the optional
// parameters of [SearchAllAssetAdministrationShellIDsByAssetLink].
type SearchAllAssetAdministrationShellIDsByAssetLinkOptions struct {
	// Limit is the maximum number of the identifiers in the page.
	Limit *int

	// Cursor is where to continue the listing from.
	Cursor *string
}

// SearchAllAssetAdministrationShellIDsByAssetLink lists a page of the
// identifiers of the shells linked to all the asset links.
//
// This is the same search as [GetAllAssetAdministrationShellIDsByAssetLink],
// but with the asset links in the body instead of the query, so that also
// many links fit. Give the global asset ID as an asset link with the name
// "globalAssetId". Follow the pages with [client.All].
//
// Implements SearchAllAssetAdministrationShellIdsByAssetLink: POST /lookup/shellsByAssetLink
func SearchAllAssetAdministrationShellIDsByAssetLink(
	ctx context.Context,
	server client.Server,
	assetLinks []types.IAssetLink,
	options *SearchAllAssetAdministrationShellIDsByAssetLinkOptions,
) (*client.IDsResult, error) {
	request, err := buildSearchAllAssetAdministrationShellIDsByAssetLink(ctx, server.BaseURL, assetLinks, options)
	if err != nil {
		return nil, err
	}

	response, err := exchange.Do(server, request)
	if err != nil {
		return nil, err
	}

	return parseSearchAllAssetAdministrationShellIDsByAssetLink(response)
}

func buildSearchAllAssetAdministrationShellIDsByAssetLink(
	ctx context.Context,
	baseURL string,
	assetLinks []types.IAssetLink,
	options *SearchAllAssetAdministrationShellIDsByAssetLinkOptions,
) (*http.Request, error) {
	if options == nil {
		options = &SearchAllAssetAdministrationShellIDsByAssetLinkOptions{}
	}
	return jsonbody.NewArrayRequest(
		ctx, http.MethodPost,
		exchange.URL(baseURL, "/lookup/shellsByAssetLink", query.Page(options.Limit, options.Cursor).Encode()),
		assetLinks, "asset link",
	)
}

func parseSearchAllAssetAdministrationShellIDsByAssetLink(response *http.Response) (*client.IDsResult, error) {
	if err := exchange.Expect(response, http.StatusOK); err != nil {
		return nil, err
	}
	return jsonbody.ParsePage(response, jsonbody.IDsFromJsonable)
}

// GetAllAssetLinksByID gets the asset IDs linked to the shell with the given
// identifier.
//
// The global asset ID is given as the specific asset ID with the name
// "globalAssetId".
//
// Implements GetAllAssetLinksById: GET /lookup/shells/{aasIdentifier}
func GetAllAssetLinksByID(
	ctx context.Context,
	server client.Server,
	aasIdentifier string,
) ([]types.ISpecificAssetID, error) {
	request, err := buildGetAllAssetLinksByID(ctx, server.BaseURL, aasIdentifier)
	if err != nil {
		return nil, err
	}

	response, err := exchange.Do(server, request)
	if err != nil {
		return nil, err
	}

	return parseGetAllAssetLinksByID(response)
}

func buildGetAllAssetLinksByID(ctx context.Context, baseURL string, aasIdentifier string) (*http.Request, error) {
	path, err := assetLinksPath(aasIdentifier)
	if err != nil {
		return nil, err
	}
	return jsonbody.NewRequest(
		ctx, http.MethodGet, exchange.URL(baseURL, path, ""), nil,
	)
}

func parseGetAllAssetLinksByID(response *http.Response) ([]types.ISpecificAssetID, error) {
	if err := exchange.Expect(response, http.StatusOK); err != nil {
		return nil, err
	}
	return jsonbody.Parse(response, specificAssetIDsFromJsonable)
}

// PostAllAssetLinksByID creates or replaces all the asset IDs linked to the
// shell with the given identifier, and gives them as stored by the server.
//
// Give the global asset ID as the specific asset ID with the name
// "globalAssetId", and without an external subject ID, which Part 2 forbids
// for it. The server ignores the semantic IDs of the specific asset IDs.
//
// Implements PostAllAssetLinksById: POST /lookup/shells/{aasIdentifier}
func PostAllAssetLinksByID(
	ctx context.Context,
	server client.Server,
	aasIdentifier string,
	specificAssetIDs []types.ISpecificAssetID,
) ([]types.ISpecificAssetID, error) {
	request, err := buildPostAllAssetLinksByID(ctx, server.BaseURL, aasIdentifier, specificAssetIDs)
	if err != nil {
		return nil, err
	}

	response, err := exchange.Do(server, request)
	if err != nil {
		return nil, err
	}

	return parsePostAllAssetLinksByID(response)
}

func buildPostAllAssetLinksByID(
	ctx context.Context, baseURL string, aasIdentifier string, specificAssetIDs []types.ISpecificAssetID,
) (*http.Request, error) {
	path, err := assetLinksPath(aasIdentifier)
	if err != nil {
		return nil, err
	}
	return jsonbody.NewArrayRequest(
		ctx, http.MethodPost, exchange.URL(baseURL, path, ""),
		specificAssetIDs, "specific asset ID",
	)
}

func parsePostAllAssetLinksByID(response *http.Response) ([]types.ISpecificAssetID, error) {
	if err := exchange.Expect(response, http.StatusCreated); err != nil {
		return nil, err
	}
	return jsonbody.Parse(response, specificAssetIDsFromJsonable)
}

// DeleteAllAssetLinksByID deletes all the asset IDs linked to the shell with
// the given identifier.
//
// Implements DeleteAllAssetLinksById: DELETE /lookup/shells/{aasIdentifier}
func DeleteAllAssetLinksByID(
	ctx context.Context,
	server client.Server,
	aasIdentifier string,
) error {
	request, err := buildDeleteAllAssetLinksByID(ctx, server.BaseURL, aasIdentifier)
	if err != nil {
		return err
	}

	response, err := exchange.Do(server, request)
	if err != nil {
		return err
	}

	return parseDeleteAllAssetLinksByID(response)
}

func buildDeleteAllAssetLinksByID(ctx context.Context, baseURL string, aasIdentifier string) (*http.Request, error) {
	path, err := assetLinksPath(aasIdentifier)
	if err != nil {
		return nil, err
	}
	return jsonbody.NewRequest(
		ctx, http.MethodDelete, exchange.URL(baseURL, path, ""), nil,
	)
}

func parseDeleteAllAssetLinksByID(response *http.Response) error {
	return exchange.Expect(response, http.StatusNoContent)
}
