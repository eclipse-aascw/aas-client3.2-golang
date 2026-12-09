// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package aasrepository

import (
	"context"
	"net/http"

	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	"github.com/eclipse-aascw/aas-client3.2-golang/internal/exchange"
	"github.com/eclipse-aascw/aas-client3.2-golang/internal/jsonbody"
	"github.com/eclipse-aascw/aas-client3.2-golang/internal/querylanguage"
	"github.com/eclipse-aascw/aas-core3.2-golang/jsonization"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

// QueryAssetAdministrationShellsOptions are the optional parameters of
// [QueryAssetAdministrationShells].
type QueryAssetAdministrationShellsOptions struct {
	// Limit is the maximum number of the shells in the page.
	Limit *int

	// Cursor is where to continue the listing from.
	Cursor *string
}

// QueryAssetAdministrationShells lists a page of the Asset Administration
// Shells in the repository which match the query in the AAS Query Language.
//
// The query must not select the identifiers ("$select": "id"); use
// [QueryAssetAdministrationShellIDs] for that. Both functions implement the
// same operation, but give different results. The filters of the query
// ($filters) may remove parts of the shells, so the shells in the page are
// not necessarily complete.
//
// Implements QueryAssetAdministrationShells: POST /query/shells
func QueryAssetAdministrationShells(
	ctx context.Context,
	server client.Server,
	aQuery types.IQuery,
	options *QueryAssetAdministrationShellsOptions,
) (types.IGetAssetAdministrationShellsResult, error) {
	request, err := buildQueryAssetAdministrationShells(ctx, server.BaseURL, aQuery, options)
	if err != nil {
		return nil, err
	}

	response, err := exchange.Do(server, request)
	if err != nil {
		return nil, err
	}

	return parseQueryAssetAdministrationShells(response)
}

func buildQueryAssetAdministrationShells(
	ctx context.Context,
	baseURL string,
	aQuery types.IQuery,
	options *QueryAssetAdministrationShellsOptions,
) (*http.Request, error) {
	if options == nil {
		options = &QueryAssetAdministrationShellsOptions{}
	}
	if err := querylanguage.CheckSelectsObjects(aQuery, "QueryAssetAdministrationShellIDs"); err != nil {
		return nil, err
	}
	return querylanguage.NewRequest(ctx, baseURL, "/query/shells", aQuery, options.Limit, options.Cursor)
}

func parseQueryAssetAdministrationShells(response *http.Response) (types.IGetAssetAdministrationShellsResult, error) {
	if err := exchange.Expect(response, http.StatusOK); err != nil {
		return nil, err
	}
	// Unlike the other query results, QueryResultAssetAdministrationShell does
	// not require the paging metadata in the OpenAPI.
	return jsonbody.ParseAdapted(
		response,
		querylanguage.PageAdapter("AssetAdministrationShell", false),
		jsonization.GetAssetAdministrationShellsResultFromJsonable,
	)
}

// QueryAssetAdministrationShellIDsOptions are the optional parameters of
// [QueryAssetAdministrationShellIDs].
type QueryAssetAdministrationShellIDsOptions struct {
	// Limit is the maximum number of the identifiers in the page.
	Limit *int

	// Cursor is where to continue the listing from.
	Cursor *string
}

// QueryAssetAdministrationShellIDs lists a page of the identifiers of the
// Asset Administration Shells in the repository which match the query in the
// AAS Query Language.
//
// The query must select the identifiers ("$select": "id"); use
// [QueryAssetAdministrationShells] for the full shells. Both functions
// implement the same operation, but give different results.
//
// Implements QueryAssetAdministrationShells: POST /query/shells
func QueryAssetAdministrationShellIDs(
	ctx context.Context,
	server client.Server,
	aQuery types.IQuery,
	options *QueryAssetAdministrationShellIDsOptions,
) (*client.IDsResult, error) {
	request, err := buildQueryAssetAdministrationShellIDs(ctx, server.BaseURL, aQuery, options)
	if err != nil {
		return nil, err
	}

	response, err := exchange.Do(server, request)
	if err != nil {
		return nil, err
	}

	return parseQueryAssetAdministrationShellIDs(response)
}

func buildQueryAssetAdministrationShellIDs(
	ctx context.Context,
	baseURL string,
	aQuery types.IQuery,
	options *QueryAssetAdministrationShellIDsOptions,
) (*http.Request, error) {
	if options == nil {
		options = &QueryAssetAdministrationShellIDsOptions{}
	}
	if err := querylanguage.CheckSelectsIDs(aQuery, "QueryAssetAdministrationShells"); err != nil {
		return nil, err
	}
	return querylanguage.NewRequest(ctx, baseURL, "/query/shells", aQuery, options.Limit, options.Cursor)
}

func parseQueryAssetAdministrationShellIDs(response *http.Response) (*client.IDsResult, error) {
	if err := exchange.Expect(response, http.StatusOK); err != nil {
		return nil, err
	}
	// Unlike the other query results, QueryResultAssetAdministrationShell does
	// not require the paging metadata in the OpenAPI.
	return jsonbody.ParseAdapted(
		response,
		querylanguage.PageAdapter(querylanguage.IDsResultType, false),
		jsonbody.IDsFromJsonable,
	)
}
