// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package aasrepository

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

// GetAllAssetAdministrationShellsOptions are the optional parameters of
// [GetAllAssetAdministrationShells].
type GetAllAssetAdministrationShellsOptions struct {
	// AssetIDs selects only the shells with all these specific asset IDs.
	AssetIDs []types.ISpecificAssetID

	// IDShort selects only the shells with this ID-short.
	IDShort *string

	// CreatedFrom selects only the shells created at or after this time.
	CreatedFrom *time.Time

	// UpdatedFrom selects only the shells updated at or after this time.
	UpdatedFrom *time.Time

	// Limit is the maximum number of the shells in the page.
	Limit *int

	// Cursor is where to continue the listing from.
	Cursor *string
}

// GetAllAssetAdministrationShells lists a page of the Asset Administration
// Shells in the repository.
//
// The operation covers GetAllAssetAdministrationShellsByAssetId and
// GetAllAssetAdministrationShellsByIdShort of Part 2 as well; the filters
// are combined with "and". Follow the pages with [client.All].
//
// Implements GetAllAssetAdministrationShells: GET /shells
func GetAllAssetAdministrationShells(
	ctx context.Context,
	server client.Server,
	options *GetAllAssetAdministrationShellsOptions,
) (types.IGetAssetAdministrationShellsResult, error) {
	request, err := buildGetAllAssetAdministrationShells(ctx, server.BaseURL, options)
	if err != nil {
		return nil, err
	}

	response, err := exchange.Do(server, request)
	if err != nil {
		return nil, err
	}

	return parseGetAllAssetAdministrationShells(response)
}

func buildGetAllAssetAdministrationShells(
	ctx context.Context,
	baseURL string,
	options *GetAllAssetAdministrationShellsOptions,
) (*http.Request, error) {
	if options == nil {
		options = &GetAllAssetAdministrationShellsOptions{}
	}
	q, err := shellsQuery(
		options.AssetIDs, options.IDShort, options.CreatedFrom, options.UpdatedFrom,
		options.Limit, options.Cursor,
	)
	if err != nil {
		return nil, err
	}
	return jsonbody.NewRequest(ctx, http.MethodGet, exchange.URL(baseURL, "/shells", q.Encode()), nil)
}

func parseGetAllAssetAdministrationShells(response *http.Response) (types.IGetAssetAdministrationShellsResult, error) {
	if err := exchange.Expect(response, http.StatusOK); err != nil {
		return nil, err
	}
	return jsonbody.ParsePage(response, jsonization.GetAssetAdministrationShellsResultFromJsonable)
}

// PostAssetAdministrationShell creates a new Asset Administration Shell in
// the repository, and gives it as stored by the server.
//
// Implements PostAssetAdministrationShell: POST /shells
func PostAssetAdministrationShell(
	ctx context.Context,
	server client.Server,
	assetAdministrationShell types.IAssetAdministrationShell,
) (types.IAssetAdministrationShell, error) {
	request, err := buildPostAssetAdministrationShell(ctx, server.BaseURL, assetAdministrationShell)
	if err != nil {
		return nil, err
	}

	response, err := exchange.Do(server, request)
	if err != nil {
		return nil, err
	}

	return parsePostAssetAdministrationShell(response)
}

func buildPostAssetAdministrationShell(
	ctx context.Context,
	baseURL string,
	assetAdministrationShell types.IAssetAdministrationShell,
) (*http.Request, error) {
	if assetAdministrationShell == nil {
		return nil, exchange.InvalidArgument("expected an Asset Administration Shell, but got nil")
	}
	return jsonbody.NewInstanceRequest(ctx, http.MethodPost, exchange.URL(baseURL, "/shells", ""), assetAdministrationShell)
}

func parsePostAssetAdministrationShell(response *http.Response) (types.IAssetAdministrationShell, error) {
	if err := exchange.Expect(response, http.StatusCreated); err != nil {
		return nil, err
	}
	return jsonbody.Parse(response, jsonization.AssetAdministrationShellFromJsonable)
}

// GetAllAssetAdministrationShellsReferenceOptions are the optional parameters of
// [GetAllAssetAdministrationShellsReference].
type GetAllAssetAdministrationShellsReferenceOptions struct {
	// AssetIDs selects only the shells with all these specific asset IDs.
	AssetIDs []types.ISpecificAssetID

	// IDShort selects only the shells with this ID-short.
	IDShort *string

	// CreatedFrom selects only the shells created at or after this time.
	CreatedFrom *time.Time

	// UpdatedFrom selects only the shells updated at or after this time.
	UpdatedFrom *time.Time

	// Limit is the maximum number of the references in the page.
	Limit *int

	// Cursor is where to continue the listing from.
	Cursor *string
}

// GetAllAssetAdministrationShellsReference lists a page of the references to
// the Asset Administration Shells in the repository.
//
// Implements GetAllAssetAdministrationShells-Reference: GET /shells/$reference
func GetAllAssetAdministrationShellsReference(
	ctx context.Context,
	server client.Server,
	options *GetAllAssetAdministrationShellsReferenceOptions,
) (types.IGetReferencesResult, error) {
	request, err := buildGetAllAssetAdministrationShellsReference(ctx, server.BaseURL, options)
	if err != nil {
		return nil, err
	}

	response, err := exchange.Do(server, request)
	if err != nil {
		return nil, err
	}

	return parseGetAllAssetAdministrationShellsReference(response)
}

func buildGetAllAssetAdministrationShellsReference(
	ctx context.Context,
	baseURL string,
	options *GetAllAssetAdministrationShellsReferenceOptions,
) (*http.Request, error) {
	if options == nil {
		options = &GetAllAssetAdministrationShellsReferenceOptions{}
	}
	q, err := shellsQuery(
		options.AssetIDs, options.IDShort, options.CreatedFrom, options.UpdatedFrom,
		options.Limit, options.Cursor,
	)
	if err != nil {
		return nil, err
	}
	return jsonbody.NewRequest(ctx, http.MethodGet, exchange.URL(baseURL, "/shells/$reference", q.Encode()), nil)
}

func parseGetAllAssetAdministrationShellsReference(response *http.Response) (types.IGetReferencesResult, error) {
	if err := exchange.Expect(response, http.StatusOK); err != nil {
		return nil, err
	}
	return jsonbody.ParsePage(response, jsonization.GetReferencesResultFromJsonable)
}

// GetAllAssetAdministrationShellsRecentChangesOptions are the optional parameters of
// [GetAllAssetAdministrationShellsRecentChanges].
type GetAllAssetAdministrationShellsRecentChangesOptions struct {
	// AssetIDs selects only the shells with all these specific asset IDs.
	AssetIDs []types.ISpecificAssetID

	// IDShort selects only the shells with this ID-short.
	IDShort *string

	// CreatedFrom selects the shells created at or after this time; it is
	// combined with UpdatedFrom by "or".
	CreatedFrom *time.Time

	// UpdatedFrom selects the shells updated at or after this time; it is
	// combined with CreatedFrom by "or".
	UpdatedFrom *time.Time

	// Limit is the maximum number of the changes in the page.
	Limit *int

	// Cursor is where to continue the listing from.
	Cursor *string
}

// GetAllAssetAdministrationShellsRecentChanges lists a page of the changes of
// the Asset Administration Shells in the repository.
//
// A change gives only the identifier of a shell, the IDs of its asset, and
// when it was created and last updated; get the shells themselves with
// [GetAssetAdministrationShellByID].
//
// The filters are combined with "and", except CreatedFrom and UpdatedFrom,
// which are combined with "or": a shell is listed if it was created at or
// after CreatedFrom, or updated at or after UpdatedFrom. The times are
// createdAt and updatedAt of the administrative information as the users
// wrote them; the servers do not set them, so a shell without them is not
// listed. The operation is experimental in Part 2 V3.2.
//
// Implements GetAllAssetAdministrationShellsRecentChanges: GET /shells/$recent-changes
func GetAllAssetAdministrationShellsRecentChanges(
	ctx context.Context,
	server client.Server,
	options *GetAllAssetAdministrationShellsRecentChangesOptions,
) (types.IGetAllAssetAdministrationShellsRecentChangesResult, error) {
	request, err := buildGetAllAssetAdministrationShellsRecentChanges(ctx, server.BaseURL, options)
	if err != nil {
		return nil, err
	}

	response, err := exchange.Do(server, request)
	if err != nil {
		return nil, err
	}

	return parseGetAllAssetAdministrationShellsRecentChanges(response)
}

func buildGetAllAssetAdministrationShellsRecentChanges(
	ctx context.Context,
	baseURL string,
	options *GetAllAssetAdministrationShellsRecentChangesOptions,
) (*http.Request, error) {
	if options == nil {
		options = &GetAllAssetAdministrationShellsRecentChangesOptions{}
	}
	q, err := shellsQuery(
		options.AssetIDs, options.IDShort, options.CreatedFrom, options.UpdatedFrom,
		options.Limit, options.Cursor,
	)
	if err != nil {
		return nil, err
	}
	return jsonbody.NewRequest(ctx, http.MethodGet, exchange.URL(baseURL, "/shells/$recent-changes", q.Encode()), nil)
}

func parseGetAllAssetAdministrationShellsRecentChanges(response *http.Response) (types.IGetAllAssetAdministrationShellsRecentChangesResult, error) {
	if err := exchange.Expect(response, http.StatusOK); err != nil {
		return nil, err
	}
	return jsonbody.ParsePage(response, jsonization.GetAllAssetAdministrationShellsRecentChangesResultFromJsonable)
}
