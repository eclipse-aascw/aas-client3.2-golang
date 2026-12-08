// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package aasregistry

import (
	"context"

	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	base "github.com/eclipse-aascw/aas-client3.2-golang/testingclient/aasregistry"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

// QueryAssetAdministrationShellDescriptorsOptions are the optional parameters
// of [QueryAssetAdministrationShellDescriptors].
type QueryAssetAdministrationShellDescriptorsOptions = base.QueryAssetAdministrationShellDescriptorsOptions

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
	return base.QueryAssetAdministrationShellDescriptors(ctx, server, aQuery, options)
}

// QueryAssetAdministrationShellDescriptorIDsOptions are the optional
// parameters of [QueryAssetAdministrationShellDescriptorIDs].
type QueryAssetAdministrationShellDescriptorIDsOptions = base.QueryAssetAdministrationShellDescriptorIDsOptions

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
	return base.QueryAssetAdministrationShellDescriptorIDs(ctx, server, aQuery, options)
}
