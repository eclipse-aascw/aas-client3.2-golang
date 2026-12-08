// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package submodelrepository

import (
	"context"

	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	"github.com/eclipse-aascw/aas-client3.2-golang/submodelrepository"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/internal/check"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

// QuerySubmodelsOptions are the optional parameters of [QuerySubmodels].
type QuerySubmodelsOptions = submodelrepository.QuerySubmodelsOptions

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
	c := check.Begin(ctx, server, "submodelrepository.QuerySubmodels")
	o := check.Options(options)
	c.Valid("aQuery", aQuery)
	c.QuerySelect(aQuery, false)
	c.Limit(o.Limit)
	check.Freeze(c, "aQuery", aQuery)
	return check.Do(c, func(s client.Server) (types.IGetSubmodelsResult, error) {
		return submodelrepository.QuerySubmodels(ctx, s, aQuery, options)
	}, func(x *check.Exchange, got types.IGetSubmodelsResult) {
		c.GotPage(x, o.Limit, len(got.Result()), got)
	})
}

// QuerySubmodelIDsOptions are the optional parameters of [QuerySubmodelIDs].
type QuerySubmodelIDsOptions = submodelrepository.QuerySubmodelIDsOptions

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
	c := check.Begin(ctx, server, "submodelrepository.QuerySubmodelIDs")
	o := check.Options(options)
	c.Valid("aQuery", aQuery)
	c.QuerySelect(aQuery, true)
	c.Limit(o.Limit)
	check.Freeze(c, "aQuery", aQuery)
	return check.Do(c, func(s client.Server) (*client.IDsResult, error) {
		return submodelrepository.QuerySubmodelIDs(ctx, s, aQuery, options)
	}, func(x *check.Exchange, got *client.IDsResult) {
		c.JSON(x)
		c.AreIdentifiers(got.Result())
		c.AtMost(len(got.Result()), o.Limit)
	})
}
