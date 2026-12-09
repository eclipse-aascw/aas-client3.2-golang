// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package aasrepository

import (
	"context"

	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	base "github.com/eclipse-aascw/aas-client3.2-golang/testingclient/aasrepository"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

// QueryAssetAdministrationShellsOptions are the optional parameters of
// [QueryAssetAdministrationShells].
type QueryAssetAdministrationShellsOptions = base.QueryAssetAdministrationShellsOptions

// QueryAssetAdministrationShells lists a page of the Asset Administration
// Shells in the repository which match the query in the AAS Query Language.
//
// The query must not select the identifiers ("$select": "id"); use
// [QueryAssetAdministrationShellIDs] for that. Both functions implement the
// same operation, but give different results. The filters of the query
// ($filters) may remove parts of the shells, so the shells in the page are
// not necessarily complete.
//
// Implements QueryAssetAdministrationShells: POST /query/shells
func QueryAssetAdministrationShells(
	ctx context.Context,
	server client.Server,
	aQuery types.IQuery,
	options *QueryAssetAdministrationShellsOptions,
) (types.IGetAssetAdministrationShellsResult, error) {
	return base.QueryAssetAdministrationShells(ctx, server, aQuery, options)
}

// QueryAssetAdministrationShellIDsOptions are the optional parameters of
// [QueryAssetAdministrationShellIDs].
type QueryAssetAdministrationShellIDsOptions = base.QueryAssetAdministrationShellIDsOptions

// QueryAssetAdministrationShellIDs lists a page of the identifiers of the
// Asset Administration Shells in the repository which match the query in the
// AAS Query Language.
//
// The query must select the identifiers ("$select": "id"); use
// [QueryAssetAdministrationShells] for the full shells. Both functions
// implement the same operation, but give different results.
//
// Implements QueryAssetAdministrationShells: POST /query/shells
func QueryAssetAdministrationShellIDs(
	ctx context.Context,
	server client.Server,
	aQuery types.IQuery,
	options *QueryAssetAdministrationShellIDsOptions,
) (*client.IDsResult, error) {
	return base.QueryAssetAdministrationShellIDs(ctx, server, aQuery, options)
}
