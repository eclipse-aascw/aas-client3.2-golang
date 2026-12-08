// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package aasregistry

import (
	"context"

	"github.com/eclipse-aascw/aas-client3.2-golang/aasregistry"
	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/internal/check"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

// QueryAssetAdministrationShellDescriptorsOptions are the optional parameters
// of [QueryAssetAdministrationShellDescriptors].
type QueryAssetAdministrationShellDescriptorsOptions = aasregistry.QueryAssetAdministrationShellDescriptorsOptions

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
	c := check.Begin(ctx, server, "aasregistry.QueryAssetAdministrationShellDescriptors")
	o := check.Options(options)
	c.Valid("aQuery", aQuery)
	c.QuerySelect(aQuery, false)
	c.Limit(o.Limit)
	check.Freeze(c, "aQuery", aQuery)
	return check.Do(c, func(s client.Server) (types.IGetAssetAdministrationShellDescriptorsResult, error) {
		return aasregistry.QueryAssetAdministrationShellDescriptors(ctx, s, aQuery, options)
	}, func(x *check.Exchange, got types.IGetAssetAdministrationShellDescriptorsResult) {
		c.GotPage(x, o.Limit, len(got.Result()), got)
	})
}

// QueryAssetAdministrationShellDescriptorIDsOptions are the optional
// parameters of [QueryAssetAdministrationShellDescriptorIDs].
type QueryAssetAdministrationShellDescriptorIDsOptions = aasregistry.QueryAssetAdministrationShellDescriptorIDsOptions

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
	c := check.Begin(ctx, server, "aasregistry.QueryAssetAdministrationShellDescriptorIDs")
	o := check.Options(options)
	c.Valid("aQuery", aQuery)
	c.QuerySelect(aQuery, true)
	c.Limit(o.Limit)
	check.Freeze(c, "aQuery", aQuery)
	return check.Do(c, func(s client.Server) (*client.IDsResult, error) {
		return aasregistry.QueryAssetAdministrationShellDescriptorIDs(ctx, s, aQuery, options)
	}, func(x *check.Exchange, got *client.IDsResult) {
		c.JSON(x)
		c.AreIdentifiers(got.Result())
		c.AtMost(len(got.Result()), o.Limit)
	})
}
