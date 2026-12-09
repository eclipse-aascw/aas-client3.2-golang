// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package conceptdescriptionrepository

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

// QueryConceptDescriptionsOptions are the optional parameters of
// [QueryConceptDescriptions].
type QueryConceptDescriptionsOptions struct {
	// Limit is the maximum number of the concept descriptions in the page.
	Limit *int

	// Cursor is where to continue the listing from.
	Cursor *string
}

// QueryConceptDescriptions lists a page of the concept descriptions in the
// repository which match the query in the AAS Query Language.
//
// The query must not select the identifiers ("$select": "id"); use
// [QueryConceptDescriptionIDs] for that. Both functions implement the same
// operation, but give different results. The filters of the query ($filters)
// may remove parts of the concept descriptions, so the concept descriptions in
// the page are not necessarily complete.
//
// Implements QueryConceptDescriptions: POST /query/concept-descriptions
func QueryConceptDescriptions(
	ctx context.Context,
	server client.Server,
	aQuery types.IQuery,
	options *QueryConceptDescriptionsOptions,
) (types.IGetConceptDescriptionsResult, error) {
	request, err := buildQueryConceptDescriptions(ctx, server.BaseURL, aQuery, options)
	if err != nil {
		return nil, err
	}

	response, err := exchange.Do(server, request)
	if err != nil {
		return nil, err
	}

	return parseQueryConceptDescriptions(response)
}

func buildQueryConceptDescriptions(
	ctx context.Context, baseURL string, aQuery types.IQuery, options *QueryConceptDescriptionsOptions,
) (*http.Request, error) {
	if options == nil {
		options = &QueryConceptDescriptionsOptions{}
	}
	if err := querylanguage.CheckSelectsObjects(aQuery, "QueryConceptDescriptionIDs"); err != nil {
		return nil, err
	}
	return querylanguage.NewRequest(
		ctx, baseURL, "/query/concept-descriptions", aQuery, options.Limit, options.Cursor,
	)
}

func parseQueryConceptDescriptions(response *http.Response) (types.IGetConceptDescriptionsResult, error) {
	if err := exchange.Expect(response, http.StatusOK); err != nil {
		return nil, err
	}
	return jsonbody.ParseAdapted(
		response,
		querylanguage.PageAdapter("ConceptDescription", true),
		jsonization.GetConceptDescriptionsResultFromJsonable,
	)
}

// QueryConceptDescriptionIDsOptions are the optional parameters of
// [QueryConceptDescriptionIDs].
type QueryConceptDescriptionIDsOptions struct {
	// Limit is the maximum number of the identifiers in the page.
	Limit *int

	// Cursor is where to continue the listing from.
	Cursor *string
}

// QueryConceptDescriptionIDs lists a page of the identifiers of the concept
// descriptions in the repository which match the query in the AAS Query
// Language.
//
// The query must select the identifiers ("$select": "id"); use
// [QueryConceptDescriptions] for the full concept descriptions. Both
// functions implement the same operation, but give different results.
//
// Implements QueryConceptDescriptions: POST /query/concept-descriptions
func QueryConceptDescriptionIDs(
	ctx context.Context,
	server client.Server,
	aQuery types.IQuery,
	options *QueryConceptDescriptionIDsOptions,
) (*client.IDsResult, error) {
	request, err := buildQueryConceptDescriptionIDs(ctx, server.BaseURL, aQuery, options)
	if err != nil {
		return nil, err
	}

	response, err := exchange.Do(server, request)
	if err != nil {
		return nil, err
	}

	return parseQueryConceptDescriptionIDs(response)
}

func buildQueryConceptDescriptionIDs(
	ctx context.Context, baseURL string, aQuery types.IQuery, options *QueryConceptDescriptionIDsOptions,
) (*http.Request, error) {
	if options == nil {
		options = &QueryConceptDescriptionIDsOptions{}
	}
	if err := querylanguage.CheckSelectsIDs(aQuery, "QueryConceptDescriptions"); err != nil {
		return nil, err
	}
	return querylanguage.NewRequest(
		ctx, baseURL, "/query/concept-descriptions", aQuery, options.Limit, options.Cursor,
	)
}

func parseQueryConceptDescriptionIDs(response *http.Response) (*client.IDsResult, error) {
	if err := exchange.Expect(response, http.StatusOK); err != nil {
		return nil, err
	}
	return jsonbody.ParseAdapted(
		response,
		querylanguage.PageAdapter(querylanguage.IDsResultType, true),
		jsonbody.IDsFromJsonable,
	)
}
