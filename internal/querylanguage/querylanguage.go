// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

// Package querylanguage sends the queries in the AAS Query Language, and
// parses their results.
//
// The query is sent as the JSON body of a POST, and the result is a page of
// either the full objects or their identifiers, depending on "$select": "id"
// in the query. Each operation is therefore implemented by two functions,
// one for each kind of the result, and each refuses a query which selects
// the other kind.
package querylanguage

import (
	"context"
	"fmt"
	"net/http"

	"github.com/eclipse-aascw/aas-client3.2-golang/internal/exchange"
	"github.com/eclipse-aascw/aas-client3.2-golang/internal/jsonbody"
	"github.com/eclipse-aascw/aas-client3.2-golang/internal/query"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

// IDsResultType is the result type in the paging metadata of the pages of
// the identifiers.
const IDsResultType = "Identifier"

// NewRequest builds the request which sends the query to path.
//
// A query which can not be serialized to JSON, such as one with a number
// literal which is not finite, gives an error matching
// client.ErrInvalidArgument.
func NewRequest(
	ctx context.Context,
	baseURL string,
	path string,
	aQuery types.IQuery,
	limit *int,
	cursor *string,
) (*http.Request, error) {
	if aQuery == nil {
		return nil, exchange.InvalidArgument("expected a query, but got nil")
	}

	return jsonbody.NewInstanceRequest(
		ctx,
		http.MethodPost,
		exchange.URL(baseURL, path, query.Page(limit, cursor).Encode()),
		aQuery,
	)
}

// CheckSelectsObjects checks that the query selects the full objects;
// idsFunction names the function which gives the identifiers instead.
func CheckSelectsObjects(aQuery types.IQuery, idsFunction string) error {
	if aQuery != nil && aQuery.Select() != nil {
		return exchange.InvalidArgument(
			"expected a query without $select, since it gives the full objects, "+
				"but got $select; use %s instead", idsFunction,
		)
	}
	return nil
}

// CheckSelectsIDs checks that the query selects the identifiers;
// objectsFunction names the function which gives the full objects instead.
func CheckSelectsIDs(aQuery types.IQuery, objectsFunction string) error {
	if aQuery != nil && (aQuery.Select() == nil || *aQuery.Select() != types.QuerySelectID) {
		return exchange.InvalidArgument(
			"expected a query with $select \"id\", since it gives the identifiers, "+
				"but got none; use %s instead", objectsFunction,
		)
	}
	return nil
}

// PageAdapter gives the adaptation of a parsed query result for
// aas-core3.2, to be passed to jsonbody.ParseAdapted.
//
// The OpenAPI adds resultType to the paging metadata of the query results,
// such as "Submodel" or "Identifier", which aas-core3.2 does not know. The
// adaptation checks that it equals resultType, if given, and removes it.
// The OpenAPI requires the paging metadata in all the query results except
// QueryResultAssetAdministrationShell; if not pagingMetadataRequired and it
// is missing, the adaptation inserts an empty one, which means "no cursor".
func PageAdapter(resultType string, pagingMetadataRequired bool) func(jsonable any) error {
	return func(jsonable any) error {
		// NOTE: We leave everything which is not a page as it is, so that the
		// de-serialization reports it.
		object, ok := jsonable.(map[string]any)
		if !ok {
			return nil
		}

		pagingMetadata, ok := object["paging_metadata"]
		if !ok {
			if !pagingMetadataRequired {
				object["paging_metadata"] = map[string]any{}
			}
			return nil
		}

		pagingObject, ok := pagingMetadata.(map[string]any)
		if !ok {
			return nil
		}

		got, ok := pagingObject["resultType"]
		if !ok {
			return nil
		}
		delete(pagingObject, "resultType")

		if got != resultType {
			return fmt.Errorf(
				"expected the resultType %q in the paging metadata, but got: %v",
				resultType, got,
			)
		}
		return nil
	}
}
