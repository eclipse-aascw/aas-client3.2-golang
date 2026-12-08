// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package submodelregistry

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

// QuerySubmodelDescriptorsOptions are the optional parameters of
// [QuerySubmodelDescriptors].
type QuerySubmodelDescriptorsOptions struct {
	// Limit is the maximum number of the submodel descriptors in the registry in
	// the page.
	Limit *int

	// Cursor is where to continue the listing from.
	Cursor *string
}

// QuerySubmodelDescriptors lists a page of the submodel descriptors in the
// registry which match the query in the AAS Query Language.
//
// The query must not select the identifiers ("$select": "id"); use
// [QuerySubmodelDescriptorIDs] for that. Both functions implement the same
// operation, but give different results.
//
// Implements QuerySubmodelDescriptors: POST /query/submodel-descriptors
func QuerySubmodelDescriptors(
	ctx context.Context,
	server client.Server,
	aQuery types.IQuery,
	options *QuerySubmodelDescriptorsOptions,
) (types.IGetSubmodelDescriptorsResult, error) {
	request, err := buildQuerySubmodelDescriptors(ctx, server.BaseURL, aQuery, options)
	if err != nil {
		return nil, err
	}

	response, err := exchange.Do(server, request)
	if err != nil {
		return nil, err
	}

	return parseQuerySubmodelDescriptors(response)
}

func buildQuerySubmodelDescriptors(
	ctx context.Context, baseURL string, aQuery types.IQuery, options *QuerySubmodelDescriptorsOptions,
) (*http.Request, error) {
	if options == nil {
		options = &QuerySubmodelDescriptorsOptions{}
	}
	if err := querylanguage.CheckSelectsObjects(aQuery, "QuerySubmodelDescriptorIDs"); err != nil {
		return nil, err
	}
	return querylanguage.NewRequest(ctx, baseURL, "/query/submodel-descriptors", aQuery, options.Limit, options.Cursor)
}

func parseQuerySubmodelDescriptors(response *http.Response) (types.IGetSubmodelDescriptorsResult, error) {
	if err := exchange.Expect(response, http.StatusOK); err != nil {
		return nil, err
	}
	return jsonbody.ParseAdapted(
		response,
		querylanguage.PageAdapter("SubmodelDescriptor", true),
		jsonization.GetSubmodelDescriptorsResultFromJsonable,
	)
}

// QuerySubmodelDescriptorIDsOptions are the optional parameters of
// [QuerySubmodelDescriptorIDs].
type QuerySubmodelDescriptorIDsOptions struct {
	// Limit is the maximum number of the identifiers in the page.
	Limit *int

	// Cursor is where to continue the listing from.
	Cursor *string
}

// QuerySubmodelDescriptorIDs lists a page of the identifiers of the submodels
// whose descriptors in the registry match the query in the AAS Query
// Language.
//
// The query must select the identifiers ("$select": "id"); use
// [QuerySubmodelDescriptors] for the full descriptors. Both functions
// implement the same operation, but give different results.
//
// Implements QuerySubmodelDescriptors: POST /query/submodel-descriptors
func QuerySubmodelDescriptorIDs(
	ctx context.Context,
	server client.Server,
	aQuery types.IQuery,
	options *QuerySubmodelDescriptorIDsOptions,
) (*client.IDsResult, error) {
	request, err := buildQuerySubmodelDescriptorIDs(ctx, server.BaseURL, aQuery, options)
	if err != nil {
		return nil, err
	}

	response, err := exchange.Do(server, request)
	if err != nil {
		return nil, err
	}

	return parseQuerySubmodelDescriptorIDs(response)
}

func buildQuerySubmodelDescriptorIDs(
	ctx context.Context, baseURL string, aQuery types.IQuery, options *QuerySubmodelDescriptorIDsOptions,
) (*http.Request, error) {
	if options == nil {
		options = &QuerySubmodelDescriptorIDsOptions{}
	}
	if err := querylanguage.CheckSelectsIDs(aQuery, "QuerySubmodelDescriptors"); err != nil {
		return nil, err
	}
	return querylanguage.NewRequest(ctx, baseURL, "/query/submodel-descriptors", aQuery, options.Limit, options.Cursor)
}

func parseQuerySubmodelDescriptorIDs(response *http.Response) (*client.IDsResult, error) {
	if err := exchange.Expect(response, http.StatusOK); err != nil {
		return nil, err
	}
	return jsonbody.ParseAdapted(
		response,
		querylanguage.PageAdapter(querylanguage.IDsResultType, true),
		jsonbody.IDsFromJsonable,
	)
}
