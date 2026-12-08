// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

// Package submodelregistry implements the operations of the Submodel
// Registry API of Part 2, and of the Async Bulk Submodel Registry API.
//
// The status and the result of the bulk operations are in the package
// asyncbulk, since both registries share them.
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
//	descriptor, err := submodelregistry.GetSubmodelDescriptorByID(
//		ctx, server, "urn:example:submodel:1",
//	)
//	switch {
//	case errors.Is(err, client.ErrNotFound):
//		// …
//	case err != nil:
//		return err
//	}
package submodelregistry

import "github.com/eclipse-aascw/aas-client3.2-golang/internal/exchange"

// submodelDescriptorPath gives the path of the descriptor of the submodel
// with the identifier.
func submodelDescriptorPath(submodelIdentifier string) (string, error) {
	segment, err := exchange.IDSegment("submodel identifier", submodelIdentifier)
	if err != nil {
		return "", err
	}
	return "/submodel-descriptors/" + segment, nil
}
