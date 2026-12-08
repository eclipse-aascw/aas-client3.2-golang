// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package conceptdescriptionrepository

import (
	"context"

	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	"github.com/eclipse-aascw/aas-client3.2-golang/conceptdescriptionrepository"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/internal/check"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

// QueryConceptDescriptionsOptions are the optional parameters of
// [QueryConceptDescriptions].
type QueryConceptDescriptionsOptions = conceptdescriptionrepository.QueryConceptDescriptionsOptions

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
	c := check.Begin(ctx, server, "conceptdescriptionrepository.QueryConceptDescriptions")
	o := check.Options(options)
	c.Valid("aQuery", aQuery)
	c.QuerySelect(aQuery, false)
	c.Limit(o.Limit)
	check.Freeze(c, "aQuery", aQuery)
	return check.Do(c, func(s client.Server) (types.IGetConceptDescriptionsResult, error) {
		return conceptdescriptionrepository.QueryConceptDescriptions(ctx, s, aQuery, options)
	}, func(x *check.Exchange, got types.IGetConceptDescriptionsResult) {
		c.GotPage(x, o.Limit, len(got.Result()), got)
	})
}

// QueryConceptDescriptionIDsOptions are the optional parameters of
// [QueryConceptDescriptionIDs].
type QueryConceptDescriptionIDsOptions = conceptdescriptionrepository.QueryConceptDescriptionIDsOptions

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
	c := check.Begin(ctx, server, "conceptdescriptionrepository.QueryConceptDescriptionIDs")
	o := check.Options(options)
	c.Valid("aQuery", aQuery)
	c.QuerySelect(aQuery, true)
	c.Limit(o.Limit)
	check.Freeze(c, "aQuery", aQuery)
	return check.Do(c, func(s client.Server) (*client.IDsResult, error) {
		return conceptdescriptionrepository.QueryConceptDescriptionIDs(ctx, s, aQuery, options)
	}, func(x *check.Exchange, got *client.IDsResult) {
		c.JSON(x)
		c.AreIdentifiers(got.Result())
		c.AtMost(len(got.Result()), o.Limit)
	})
}
