// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

// Package submodelrepository implements the operations of the Submodel
// Repository API of Part 2.
//
// Every exported function implements exactly one operation, which the last
// line of its doc comment states, and is named after its operation ID. The
// identifiers of the submodels are passed as they are; the client encodes
// them in base64url.
//
// For example:
//
//	server := client.Server{BaseURL: "https://example.com/api/v3.2"}
//
//	aSubmodel, err := submodelrepository.GetSubmodelByID(
//		ctx, server, "urn:example:submodel:1", nil,
//	)
//	switch {
//	case errors.Is(err, client.ErrNotFound):
//		// …
//	case err != nil:
//		return err
//	}
package submodelrepository

import (
	"time"

	"github.com/eclipse-aascw/aas-client3.2-golang/internal/exchange"
	"github.com/eclipse-aascw/aas-client3.2-golang/internal/query"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

// submodelPath gives the path of the submodel with the identifier.
func submodelPath(submodelIdentifier string) (string, error) {
	segment, err := exchange.IDSegment("submodel identifier", submodelIdentifier)
	if err != nil {
		return "", err
	}
	return "/submodels/" + segment, nil
}

// submodelsQuery builds the query to filter and page the submodels.
//
// The semantic ID is serialized to JSON and encoded in base64url, as the
// prose of the specification requires; its operation table and its OpenAPI
// speak, in contrast, of "the value of the semantic ID". We follow the prose,
// as Eclipse BaSyx Go components and the Python client do.
func submodelsQuery(
	semanticID types.IReference,
	idShort *string,
	createdFrom *time.Time,
	updatedFrom *time.Time,
	limit *int,
	cursor *string,
) (query.Query, error) {
	var q query.Query

	if semanticID != nil {
		encoded, err := query.EncodeInstance(semanticID)
		if err != nil {
			return nil, err
		}
		q.Add("semanticId", encoded)
	}

	if idShort != nil {
		q.Add("idShort", *idShort)
	}

	q = append(q, query.TimeRange(createdFrom, updatedFrom)...)
	q = append(q, query.Page(limit, cursor)...)
	return q, nil
}
