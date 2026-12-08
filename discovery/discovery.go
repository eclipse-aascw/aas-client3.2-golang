// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

// Package discovery implements the operations of the Asset Administration
// Shell Basic Discovery API of Part 2.
//
// The discovery links the identifiers of the Asset Administration Shells to
// the IDs of their assets: the global asset ID, given as the specific asset
// ID with the name "globalAssetId" (Constraint AASd-116), and the other
// specific asset IDs.
//
// Every exported function implements exactly one operation, which the last
// line of its doc comment states, and is named after its operation ID. The
// identifiers of the shells are passed as they are; the client encodes them
// in base64url.
//
// For example:
//
//	server := client.Server{BaseURL: "https://example.com/api/v3.2"}
//
//	page, err := discovery.SearchAllAssetAdministrationShellIDsByAssetLink(
//		ctx, server,
//		[]types.IAssetLink{types.NewAssetLink("globalAssetId", "urn:example:asset:1")},
//		nil,
//	)
//	if err != nil {
//		return err
//	}
//	for _, aasIdentifier := range page.Result() {
//		fmt.Println(aasIdentifier)
//	}
package discovery

import (
	"fmt"

	"github.com/eclipse-aascw/aas-client3.2-golang/internal/exchange"
	"github.com/eclipse-aascw/aas-core3.2-golang/jsonization"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

// assetLinksPath gives the path of the asset links of the shell with the
// identifier.
func assetLinksPath(aasIdentifier string) (string, error) {
	segment, err := exchange.IDSegment("AAS identifier", aasIdentifier)
	if err != nil {
		return "", err
	}
	return "/lookup/shells/" + segment, nil
}

// specificAssetIDsFromJsonable parses a bare JSON array of specific asset
// IDs, which aas-core3.2 does not parse on its own.
func specificAssetIDsFromJsonable(jsonable any) ([]types.ISpecificAssetID, error) {
	items, ok := jsonable.([]any)
	if !ok {
		return nil, fmt.Errorf("expected a JSON array of specific asset IDs, but got %T", jsonable)
	}

	result := make([]types.ISpecificAssetID, len(items))
	for i, item := range items {
		specificAssetID, err := jsonization.SpecificAssetIDFromJsonable(item)
		if err != nil {
			return nil, fmt.Errorf("invalid specific asset ID at index %d: %w", i, err)
		}
		result[i] = specificAssetID
	}
	return result, nil
}
