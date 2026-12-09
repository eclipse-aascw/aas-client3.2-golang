// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package conceptdescriptionrepository

import (
	"context"

	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	base "github.com/eclipse-aascw/aas-client3.2-golang/testingclient/conceptdescriptionrepository"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

// QueryConceptDescriptionsOptions are the optional parameters of
// [QueryConceptDescriptions].
type QueryConceptDescriptionsOptions = base.QueryConceptDescriptionsOptions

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
	return base.QueryConceptDescriptions(ctx, server, aQuery, options)
}

// QueryConceptDescriptionIDsOptions are the optional parameters of
// [QueryConceptDescriptionIDs].
type QueryConceptDescriptionIDsOptions = base.QueryConceptDescriptionIDsOptions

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
	return base.QueryConceptDescriptionIDs(ctx, server, aQuery, options)
}
