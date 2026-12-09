// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package aasrepository

import (
	"context"

	"github.com/eclipse-aascw/aas-client3.2-golang/aasrepository"
	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/internal/check"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

// QueryAssetAdministrationShellsOptions are the optional parameters of
// [QueryAssetAdministrationShells].
type QueryAssetAdministrationShellsOptions = aasrepository.QueryAssetAdministrationShellsOptions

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
	c := check.Begin(ctx, server, "aasrepository.QueryAssetAdministrationShells")
	o := check.Options(options)
	c.Valid("aQuery", aQuery)
	c.QuerySelect(aQuery, false)
	c.Limit(o.Limit)
	check.Freeze(c, "aQuery", aQuery)
	return check.Do(c, func(s client.Server) (types.IGetAssetAdministrationShellsResult, error) {
		return aasrepository.QueryAssetAdministrationShells(ctx, s, aQuery, options)
	}, func(x *check.Exchange, got types.IGetAssetAdministrationShellsResult) {
		c.GotPage(x, o.Limit, len(got.Result()), got)
	})
}

// QueryAssetAdministrationShellIDsOptions are the optional parameters of
// [QueryAssetAdministrationShellIDs].
type QueryAssetAdministrationShellIDsOptions = aasrepository.QueryAssetAdministrationShellIDsOptions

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
	c := check.Begin(ctx, server, "aasrepository.QueryAssetAdministrationShellIDs")
	o := check.Options(options)
	c.Valid("aQuery", aQuery)
	c.QuerySelect(aQuery, true)
	c.Limit(o.Limit)
	check.Freeze(c, "aQuery", aQuery)
	return check.Do(c, func(s client.Server) (*client.IDsResult, error) {
		return aasrepository.QueryAssetAdministrationShellIDs(ctx, s, aQuery, options)
	}, func(x *check.Exchange, got *client.IDsResult) {
		c.JSON(x)
		c.AreIdentifiers(got.Result())
		c.AtMost(len(got.Result()), o.Limit)
	})
}
