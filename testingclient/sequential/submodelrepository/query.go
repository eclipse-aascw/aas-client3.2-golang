// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package submodelrepository

import (
	"context"

	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	base "github.com/eclipse-aascw/aas-client3.2-golang/testingclient/submodelrepository"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

// QuerySubmodelsOptions are the optional parameters of [QuerySubmodels].
type QuerySubmodelsOptions = base.QuerySubmodelsOptions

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
	return base.QuerySubmodels(ctx, server, aQuery, options)
}

// QuerySubmodelIDsOptions are the optional parameters of [QuerySubmodelIDs].
type QuerySubmodelIDsOptions = base.QuerySubmodelIDsOptions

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
	return base.QuerySubmodelIDs(ctx, server, aQuery, options)
}
