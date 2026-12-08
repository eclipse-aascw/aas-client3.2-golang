// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package aasregistry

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

// QueryAssetAdministrationShellDescriptorsOptions are the optional parameters
// of [QueryAssetAdministrationShellDescriptors].
type QueryAssetAdministrationShellDescriptorsOptions struct {
	// Limit is the maximum number of the descriptors of the Asset Administration
	// Shells in the registry in the page.
	Limit *int

	// Cursor is where to continue the listing from.
	Cursor *string
}

// QueryAssetAdministrationShellDescriptors lists a page of the descriptors of
// the Asset Administration Shells in the registry which match the query in
// the AAS Query Language.
//
// The query must not select the identifiers ("$select": "id"); use
// [QueryAssetAdministrationShellDescriptorIDs] for that. Both functions
// implement the same operation, but give different results.
//
// Implements QueryAssetAdministrationShellDescriptors: POST /query/shell-descriptors
func QueryAssetAdministrationShellDescriptors(
	ctx context.Context,
	server client.Server,
	aQuery types.IQuery,
	options *QueryAssetAdministrationShellDescriptorsOptions,
) (types.IGetAssetAdministrationShellDescriptorsResult, error) {
	request, err := buildQueryAssetAdministrationShellDescriptors(ctx, server.BaseURL, aQuery, options)
	if err != nil {
		return nil, err
	}

	response, err := exchange.Do(server, request)
	if err != nil {
		return nil, err
	}

	return parseQueryAssetAdministrationShellDescriptors(response)
}

func buildQueryAssetAdministrationShellDescriptors(
	ctx context.Context, baseURL string, aQuery types.IQuery, options *QueryAssetAdministrationShellDescriptorsOptions,
) (*http.Request, error) {
	if options == nil {
		options = &QueryAssetAdministrationShellDescriptorsOptions{}
	}
	if err := querylanguage.CheckSelectsObjects(aQuery, "QueryAssetAdministrationShellDescriptorIDs"); err != nil {
		return nil, err
	}
	return querylanguage.NewRequest(ctx, baseURL, "/query/shell-descriptors", aQuery, options.Limit, options.Cursor)
}

func parseQueryAssetAdministrationShellDescriptors(response *http.Response) (types.IGetAssetAdministrationShellDescriptorsResult, error) {
	if err := exchange.Expect(response, http.StatusOK); err != nil {
		return nil, err
	}
	return jsonbody.ParseAdapted(
		response,
		querylanguage.PageAdapter("AssetAdministrationShellDescriptor", true),
		jsonization.GetAssetAdministrationShellDescriptorsResultFromJsonable,
	)
}

// QueryAssetAdministrationShellDescriptorIDsOptions are the optional
// parameters of [QueryAssetAdministrationShellDescriptorIDs].
type QueryAssetAdministrationShellDescriptorIDsOptions struct {
	// Limit is the maximum number of the identifiers in the page.
	Limit *int

	// Cursor is where to continue the listing from.
	Cursor *string
}

// QueryAssetAdministrationShellDescriptorIDs lists a page of the identifiers
// of the Asset Administration Shells whose descriptors in the registry match
// the query in the AAS Query Language.
//
// The query must select the identifiers ("$select": "id"); use
// [QueryAssetAdministrationShellDescriptors] for the full descriptors. Both
// functions implement the same operation, but give different results.
//
// Implements QueryAssetAdministrationShellDescriptors: POST /query/shell-descriptors
func QueryAssetAdministrationShellDescriptorIDs(
	ctx context.Context,
	server client.Server,
	aQuery types.IQuery,
	options *QueryAssetAdministrationShellDescriptorIDsOptions,
) (*client.IDsResult, error) {
	request, err := buildQueryAssetAdministrationShellDescriptorIDs(ctx, server.BaseURL, aQuery, options)
	if err != nil {
		return nil, err
	}

	response, err := exchange.Do(server, request)
	if err != nil {
		return nil, err
	}

	return parseQueryAssetAdministrationShellDescriptorIDs(response)
}

func buildQueryAssetAdministrationShellDescriptorIDs(
	ctx context.Context, baseURL string, aQuery types.IQuery, options *QueryAssetAdministrationShellDescriptorIDsOptions,
) (*http.Request, error) {
	if options == nil {
		options = &QueryAssetAdministrationShellDescriptorIDsOptions{}
	}
	if err := querylanguage.CheckSelectsIDs(aQuery, "QueryAssetAdministrationShellDescriptors"); err != nil {
		return nil, err
	}
	return querylanguage.NewRequest(ctx, baseURL, "/query/shell-descriptors", aQuery, options.Limit, options.Cursor)
}

func parseQueryAssetAdministrationShellDescriptorIDs(response *http.Response) (*client.IDsResult, error) {
	if err := exchange.Expect(response, http.StatusOK); err != nil {
		return nil, err
	}
	return jsonbody.ParseAdapted(
		response,
		querylanguage.PageAdapter(querylanguage.IDsResultType, true),
		jsonbody.IDsFromJsonable,
	)
}
