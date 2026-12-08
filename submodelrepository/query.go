// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package submodelrepository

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

// QuerySubmodelsOptions are the optional parameters of [QuerySubmodels].
type QuerySubmodelsOptions struct {
	// Limit is the maximum number of the submodels in the page.
	Limit *int

	// Cursor is where to continue the listing from.
	Cursor *string
}

// QuerySubmodels lists a page of the submodels in the repository which match
// the query in the AAS Query Language.
//
// The query must not select the identifiers ("$select": "id"); use
// [QuerySubmodelIDs] for that. Both functions implement the same operation,
// but give different results. The filters of the query ($filters) may remove
// parts of the submodels, so the submodels in the page are not necessarily
// complete.
//
// Implements QuerySubmodels: POST /query/submodels
func QuerySubmodels(
	ctx context.Context,
	server client.Server,
	aQuery types.IQuery,
	options *QuerySubmodelsOptions,
) (types.IGetSubmodelsResult, error) {
	request, err := buildQuerySubmodels(ctx, server.BaseURL, aQuery, options)
	if err != nil {
		return nil, err
	}

	response, err := exchange.Do(server, request)
	if err != nil {
		return nil, err
	}

	return parseQuerySubmodels(response)
}

func buildQuerySubmodels(
	ctx context.Context, baseURL string, aQuery types.IQuery, options *QuerySubmodelsOptions,
) (*http.Request, error) {
	if options == nil {
		options = &QuerySubmodelsOptions{}
	}
	if err := querylanguage.CheckSelectsObjects(aQuery, "QuerySubmodelIDs"); err != nil {
		return nil, err
	}
	return querylanguage.NewRequest(
		ctx, baseURL, "/query/submodels", aQuery, options.Limit, options.Cursor,
	)
}

func parseQuerySubmodels(response *http.Response) (types.IGetSubmodelsResult, error) {
	if err := exchange.Expect(response, http.StatusOK); err != nil {
		return nil, err
	}
	return jsonbody.ParseAdapted(
		response,
		querylanguage.PageAdapter("Submodel", true),
		jsonization.GetSubmodelsResultFromJsonable,
	)
}

// QuerySubmodelIDsOptions are the optional parameters of [QuerySubmodelIDs].
type QuerySubmodelIDsOptions struct {
	// Limit is the maximum number of the identifiers in the page.
	Limit *int

	// Cursor is where to continue the listing from.
	Cursor *string
}

// QuerySubmodelIDs lists a page of the identifiers of the submodels in the
// repository which match the query in the AAS Query Language.
//
// The query must select the identifiers ("$select": "id"); use
// [QuerySubmodels] for the full submodels. Both functions implement the same
// operation, but give different results.
//
// Implements QuerySubmodels: POST /query/submodels
func QuerySubmodelIDs(
	ctx context.Context,
	server client.Server,
	aQuery types.IQuery,
	options *QuerySubmodelIDsOptions,
) (*client.IDsResult, error) {
	request, err := buildQuerySubmodelIDs(ctx, server.BaseURL, aQuery, options)
	if err != nil {
		return nil, err
	}

	response, err := exchange.Do(server, request)
	if err != nil {
		return nil, err
	}

	return parseQuerySubmodelIDs(response)
}

func buildQuerySubmodelIDs(
	ctx context.Context, baseURL string, aQuery types.IQuery, options *QuerySubmodelIDsOptions,
) (*http.Request, error) {
	if options == nil {
		options = &QuerySubmodelIDsOptions{}
	}
	if err := querylanguage.CheckSelectsIDs(aQuery, "QuerySubmodels"); err != nil {
		return nil, err
	}
	return querylanguage.NewRequest(
		ctx, baseURL, "/query/submodels", aQuery, options.Limit, options.Cursor,
	)
}

func parseQuerySubmodelIDs(response *http.Response) (*client.IDsResult, error) {
	if err := exchange.Expect(response, http.StatusOK); err != nil {
		return nil, err
	}
	return jsonbody.ParseAdapted(
		response,
		querylanguage.PageAdapter(querylanguage.IDsResultType, true),
		jsonbody.IDsFromJsonable,
	)
}
