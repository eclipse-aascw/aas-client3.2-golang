// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package conceptdescriptionrepository

import (
	"context"

	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	"github.com/eclipse-aascw/aas-client3.2-golang/conceptdescriptionrepository"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/internal/check"
	"github.com/eclipse-aascw/aas-core3.2-golang/jsonization"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

// GetConceptDescriptionByID gets the concept description with the given
// identifier.
//
// Implements GetConceptDescriptionById: GET /concept-descriptions/{cdIdentifier}
func GetConceptDescriptionByID(
	ctx context.Context,
	server client.Server,
	cdIdentifier string,
) (types.IConceptDescription, error) {
	c := check.Begin(ctx, server, "conceptdescriptionrepository.GetConceptDescriptionByID")
	c.Identifier("cdIdentifier", cdIdentifier)
	return check.Do(c, func(s client.Server) (types.IConceptDescription, error) {
		return conceptdescriptionrepository.GetConceptDescriptionByID(ctx, s, cdIdentifier)
	}, func(x *check.Exchange, got types.IConceptDescription) {
		c.JSON(x)
		c.Verifies("concept description", got)
		c.ID("concept description", got.ID(), cdIdentifier)
	})
}

// PutConceptDescriptionByID creates or replaces the concept description with
// the given identifier.
//
// The server responds with 201 if it created the concept description, and
// with 204 if it replaced an existing one; the client accepts both, and does
// not parse the concept description, since it is the one the users sent.
//
// Implements PutConceptDescriptionById: PUT /concept-descriptions/{cdIdentifier}
func PutConceptDescriptionByID(
	ctx context.Context,
	server client.Server,
	cdIdentifier string,
	conceptDescription types.IConceptDescription,
) error {
	c := check.Begin(ctx, server, "conceptdescriptionrepository.PutConceptDescriptionByID")
	c.Identifier("cdIdentifier", cdIdentifier)
	c.Valid("conceptDescription", conceptDescription)
	c.IdentifierOf("conceptDescription", conceptDescription, cdIdentifier)
	check.Freeze(c, "conceptDescription", conceptDescription)
	return check.DoNone(c, func(s client.Server) error {
		return conceptdescriptionrepository.PutConceptDescriptionByID(ctx, s, cdIdentifier, conceptDescription)
	}, func(x *check.Exchange) {
		check.BodySameOn201(c, x, "concept description", jsonization.ConceptDescriptionFromJsonable, conceptDescription)
	})
}

// DeleteConceptDescriptionByID deletes the concept description with the
// given identifier.
//
// Implements DeleteConceptDescriptionById: DELETE /concept-descriptions/{cdIdentifier}
func DeleteConceptDescriptionByID(
	ctx context.Context,
	server client.Server,
	cdIdentifier string,
) error {
	c := check.Begin(ctx, server, "conceptdescriptionrepository.DeleteConceptDescriptionByID")
	c.Identifier("cdIdentifier", cdIdentifier)
	return check.DoNone(c, func(s client.Server) error {
		return conceptdescriptionrepository.DeleteConceptDescriptionByID(ctx, s, cdIdentifier)
	}, nil)
}

// GetConceptDescriptionByIDSigned gets the concept description with the
// given identifier, signed by the server.
//
// The concept description is the payload of a JSON Web Signature (JWS,
// RFC 7515) in the compact serialization, signed with RS256, with the
// certificate chain of the signing key in the header x5c. The client does not
// verify the signature, since only the users know which certificates they
// trust. Verify it with a JWS library, and parse the verified payload with
// jsonization.ConceptDescriptionFromJsonable.
//
// Implements GetConceptDescriptionByIdSigned: GET /concept-descriptions/{cdIdentifier}/$signed
func GetConceptDescriptionByIDSigned(
	ctx context.Context,
	server client.Server,
	cdIdentifier string,
) (string, error) {
	c := check.Begin(ctx, server, "conceptdescriptionrepository.GetConceptDescriptionByIDSigned")
	c.Identifier("cdIdentifier", cdIdentifier)
	return check.Do(c, func(s client.Server) (string, error) {
		return conceptdescriptionrepository.GetConceptDescriptionByIDSigned(ctx, s, cdIdentifier)
	}, func(x *check.Exchange, got string) {
		check.Signed(c, x, got, jsonization.ConceptDescriptionFromJsonable, cdIdentifier)
	})
}
