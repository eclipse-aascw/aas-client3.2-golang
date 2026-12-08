// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package submodelregistry

import (
	"context"

	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	"github.com/eclipse-aascw/aas-client3.2-golang/submodelregistry"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/internal/check"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

// QuerySubmodelDescriptorsOptions are the optional parameters of
// [QuerySubmodelDescriptors].
type QuerySubmodelDescriptorsOptions = submodelregistry.QuerySubmodelDescriptorsOptions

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
	c := check.Begin(ctx, server, "submodelregistry.QuerySubmodelDescriptors")
	o := check.Options(options)
	c.Valid("aQuery", aQuery)
	c.QuerySelect(aQuery, false)
	c.Limit(o.Limit)
	check.Freeze(c, "aQuery", aQuery)
	return check.Do(c, func(s client.Server) (types.IGetSubmodelDescriptorsResult, error) {
		return submodelregistry.QuerySubmodelDescriptors(ctx, s, aQuery, options)
	}, func(x *check.Exchange, got types.IGetSubmodelDescriptorsResult) {
		c.GotPage(x, o.Limit, len(got.Result()), got)
	})
}

// QuerySubmodelDescriptorIDsOptions are the optional parameters of
// [QuerySubmodelDescriptorIDs].
type QuerySubmodelDescriptorIDsOptions = submodelregistry.QuerySubmodelDescriptorIDsOptions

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
	c := check.Begin(ctx, server, "submodelregistry.QuerySubmodelDescriptorIDs")
	o := check.Options(options)
	c.Valid("aQuery", aQuery)
	c.QuerySelect(aQuery, true)
	c.Limit(o.Limit)
	check.Freeze(c, "aQuery", aQuery)
	return check.Do(c, func(s client.Server) (*client.IDsResult, error) {
		return submodelregistry.QuerySubmodelDescriptorIDs(ctx, s, aQuery, options)
	}, func(x *check.Exchange, got *client.IDsResult) {
		c.JSON(x)
		c.AreIdentifiers(got.Result())
		c.AtMost(len(got.Result()), o.Limit)
	})
}
