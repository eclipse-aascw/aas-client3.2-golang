// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package submodelregistry

import (
	"context"

	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	base "github.com/eclipse-aascw/aas-client3.2-golang/testingclient/submodelregistry"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

// QuerySubmodelDescriptorsOptions are the optional parameters of
// [QuerySubmodelDescriptors].
type QuerySubmodelDescriptorsOptions = base.QuerySubmodelDescriptorsOptions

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
	return base.QuerySubmodelDescriptors(ctx, server, aQuery, options)
}

// QuerySubmodelDescriptorIDsOptions are the optional parameters of
// [QuerySubmodelDescriptorIDs].
type QuerySubmodelDescriptorIDsOptions = base.QuerySubmodelDescriptorIDsOptions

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
	return base.QuerySubmodelDescriptorIDs(ctx, server, aQuery, options)
}
