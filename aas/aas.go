// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

// Package aas implements the operations of the Asset Administration Shell
// API of Part 2, the interface of a single Asset Administration Shell.
//
// Every exported function implements exactly one operation, which the last
// line of its doc comment states, and is named after its operation ID. The
// identifiers of the submodels are passed as they are; the client encodes
// them in base64url.
//
// The paths are relative to the endpoint of the shell, as a registry lists it
// in protocolInformation.href of a descriptor with the interface AAS-3.2: the
// base URL of the [client.Server] is the endpoint itself, and the paths are
// appended without the prefix /aas of the OpenAPI. For example,
// GetAssetInformation (GET /aas/asset-information) is
// GET {endpoint}/asset-information. Part 2 has the clients use the endpoint
// from the registry as it is, so a shell served by a repository, at
// /shells/{aasIdentifier}, is accessed the same way.
//
// For example:
//
//	server := client.Server{
//		BaseURL: "https://example.com/api/v3.2/shells/dXJuOmV4YW1wbGU6YWFzOjE",
//	}
//
//	assetInformation, err := aas.GetAssetInformation(ctx, server)
//	switch {
//	case errors.Is(err, client.ErrNotFound):
//		// …
//	case err != nil:
//		return err
//	}
package aas

import (
	"github.com/eclipse-aascw/aas-client3.2-golang/internal/exchange"
)

// shellPath is the path of the shell relative to its endpoint, which is the
// shell itself.
const shellPath = ""

// thumbnailPath is the path of the thumbnail relative to the endpoint of the
// shell.
const thumbnailPath = shellPath + "/asset-information/thumbnail"

// submodelPath gives the path of the submodel with the identifier through the
// shell, relative to its endpoint.
func submodelPath(submodelIdentifier string) (string, error) {
	segment, err := exchange.IDSegment("submodel identifier", submodelIdentifier)
	if err != nil {
		return "", err
	}
	return shellPath + "/submodels/" + segment, nil
}
