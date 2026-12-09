// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

// Package aasrepository implements the operations of the Asset
// Administration Shell Repository API of Part 2, including the operations on
// the submodels through a shell
// (/shells/{aasIdentifier}/submodels/{submodelIdentifier}/…).
//
// Every exported function implements exactly one operation, which the last
// line of its doc comment states, and is named after its operation ID. The
// identifiers of the shells and the submodels are passed as they are; the
// client encodes them in base64url.
//
// For example:
//
//	server := client.Server{BaseURL: "https://example.com/api/v3.2"}
//
//	shell, err := aasrepository.GetAssetAdministrationShellByID(
//		ctx, server, "urn:example:aas:1",
//	)
//	switch {
//	case errors.Is(err, client.ErrNotFound):
//		// …
//	case err != nil:
//		return err
//	}
//
//	element, err := aasrepository.GetSubmodelElementByPath(
//		ctx, server, "urn:example:aas:1", "urn:example:submodel:1", "Motor.Speed", nil,
//	)
package aasrepository

import (
	"time"

	"github.com/eclipse-aascw/aas-client3.2-golang/internal/exchange"
	"github.com/eclipse-aascw/aas-client3.2-golang/internal/query"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

// shellPath gives the path of the Asset Administration Shell with the
// identifier.
func shellPath(aasIdentifier string) (string, error) {
	segment, err := exchange.IDSegment("AAS identifier", aasIdentifier)
	if err != nil {
		return "", err
	}
	return "/shells/" + segment, nil
}

// thumbnailPath gives the path of the thumbnail of the asset of the Asset
// Administration Shell with the identifier.
func thumbnailPath(aasIdentifier string) (string, error) {
	path, err := shellPath(aasIdentifier)
	if err != nil {
		return "", err
	}
	return path + "/asset-information/thumbnail", nil
}

// submodelPath gives the path of the submodel with the identifier through
// the Asset Administration Shell with the identifier.
func submodelPath(aasIdentifier string, submodelIdentifier string) (string, error) {
	path, err := shellPath(aasIdentifier)
	if err != nil {
		return "", err
	}
	segment, err := exchange.IDSegment("submodel identifier", submodelIdentifier)
	if err != nil {
		return "", err
	}
	return path + "/submodels/" + segment, nil
}

// shellsQuery builds the query to filter and page the Asset Administration
// Shells.
//
// The specification repeats the parameter assetIds for every specific asset
// ID, each serialized to JSON and encoded in base64url.
func shellsQuery(
	assetIDs []types.ISpecificAssetID,
	idShort *string,
	createdFrom *time.Time,
	updatedFrom *time.Time,
	limit *int,
	cursor *string,
) (query.Query, error) {
	var q query.Query

	for _, assetID := range assetIDs {
		if assetID == nil {
			return nil, exchange.InvalidArgument("expected a specific asset ID, but got nil")
		}
		encoded, err := query.EncodeInstance(assetID)
		if err != nil {
			return nil, err
		}
		q.Add("assetIds", encoded)
	}

	if idShort != nil {
		q.Add("idShort", *idShort)
	}

	q = append(q, query.TimeRange(createdFrom, updatedFrom)...)
	q = append(q, query.Page(limit, cursor)...)
	return q, nil
}
