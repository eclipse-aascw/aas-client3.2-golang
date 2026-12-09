// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

// Package aasregistry implements the operations of the Asset Administration
// Shell Registry API of Part 2, and of the Async Bulk Asset Administration
// Shell Registry API.
//
// The status and the result of the bulk operations are in the package
// asyncbulk, since both registries share them.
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
//	descriptor, err := aasregistry.GetAssetAdministrationShellDescriptorByID(
//		ctx, server, "urn:example:aas:1",
//	)
//	switch {
//	case errors.Is(err, client.ErrNotFound):
//		// …
//	case err != nil:
//		return err
//	}
package aasregistry

import (
	"github.com/eclipse-aascw/aas-client3.2-golang/internal/exchange"
	"github.com/eclipse-aascw/aas-client3.2-golang/internal/jsonbody"
	"github.com/eclipse-aascw/aas-client3.2-golang/internal/query"
	"github.com/eclipse-aascw/aas-core3.2-golang/stringification"
)

// shellDescriptorPath gives the path of the descriptor of the shell with the
// identifier.
func shellDescriptorPath(aasIdentifier string) (string, error) {
	segment, err := exchange.IDSegment("AAS identifier", aasIdentifier)
	if err != nil {
		return "", err
	}
	return "/shell-descriptors/" + segment, nil
}

// submodelDescriptorsPath gives the path of the submodel descriptors in the
// descriptor of the shell with the identifier.
func submodelDescriptorsPath(aasIdentifier string) (string, error) {
	path, err := shellDescriptorPath(aasIdentifier)
	if err != nil {
		return "", err
	}
	return path + "/submodel-descriptors", nil
}

// submodelDescriptorPath gives the path of the submodel descriptor through
// the descriptor of the shell.
func submodelDescriptorPath(aasIdentifier string, submodelIdentifier string) (string, error) {
	path, err := submodelDescriptorsPath(aasIdentifier)
	if err != nil {
		return "", err
	}
	segment, err := exchange.IDSegment("submodel identifier", submodelIdentifier)
	if err != nil {
		return "", err
	}
	return path + "/" + segment, nil
}

// shellDescriptorsQuery builds the query to filter and page the descriptors
// of the shells.
//
// The asset type is an identifier, which the specification encodes in
// base64url as the identifiers in the paths. The specific asset IDs are
// repeated as the parameter assetIds, each serialized to JSON and encoded in
// base64url.
func shellDescriptorsQuery(options *GetAllAssetAdministrationShellDescriptorsOptions) (query.Query, error) {
	var q query.Query

	if options.AssetKind != nil {
		assetKind, ok := stringification.AssetKindToString(*options.AssetKind)
		if !ok {
			return nil, exchange.InvalidArgument("invalid asset kind: %d", *options.AssetKind)
		}
		q.Add("assetKind", assetKind)
	}

	if options.AssetType != nil {
		q.Add("assetType", exchange.EncodeID(*options.AssetType))
	}

	if err := jsonbody.CheckItems(options.AssetIDs, "specific asset ID"); err != nil {
		return nil, err
	}
	for _, assetID := range options.AssetIDs {
		encoded, err := query.EncodeInstance(assetID)
		if err != nil {
			return nil, err
		}
		q.Add("assetIds", encoded)
	}

	q = append(q, query.TimeRange(options.CreatedFrom, options.UpdatedFrom)...)
	q = append(q, query.Page(options.Limit, options.Cursor)...)
	return q, nil
}
