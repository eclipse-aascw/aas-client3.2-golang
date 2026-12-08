// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

// Package conceptdescriptionrepository implements the operations of the
// Concept Description Repository API of Part 2.
//
// Every exported function implements exactly one operation, which the last
// line of its doc comment states, and is named after its operation ID. The
// identifiers of the concept descriptions are passed as they are; the client
// encodes them in base64url.
//
// For example:
//
//	server := client.Server{BaseURL: "https://example.com/api/v3.2"}
//
//	aConceptDescription, err := conceptdescriptionrepository.GetConceptDescriptionByID(
//		ctx, server, "urn:example:cd:1",
//	)
//	switch {
//	case errors.Is(err, client.ErrNotFound):
//		// …
//	case err != nil:
//		return err
//	}
package conceptdescriptionrepository

import (
	"github.com/eclipse-aascw/aas-client3.2-golang/internal/exchange"
)

// conceptDescriptionPath gives the path of the concept description with the
// identifier.
func conceptDescriptionPath(cdIdentifier string) (string, error) {
	segment, err := exchange.IDSegment("concept description identifier", cdIdentifier)
	if err != nil {
		return "", err
	}
	return "/concept-descriptions/" + segment, nil
}
