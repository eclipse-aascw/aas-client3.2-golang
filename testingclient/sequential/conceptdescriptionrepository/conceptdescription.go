// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package conceptdescriptionrepository

import (
	"context"

	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	base "github.com/eclipse-aascw/aas-client3.2-golang/testingclient/conceptdescriptionrepository"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/internal/snapshot"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/sequential/internal/effect"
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
	return base.GetConceptDescriptionByID(ctx, server, cdIdentifier)
}

// PutConceptDescriptionByID creates or replaces the concept description with
// the given identifier.
//
// The server responds with 201 if it created the concept description, and
// with 204 if it replaced an existing one; the client accepts both, and does
// not parse the concept description, since it is the one the users sent.
//
// Implements PutConceptDescriptionById: PUT /concept-descriptions/{cdIdentifier}
//
// The sequential testing client checks that the server stores the concept
// description as sent, and answers 201 exactly if it did not exist before.
func PutConceptDescriptionByID(
	ctx context.Context,
	server client.Server,
	cdIdentifier string,
	conceptDescription types.IConceptDescription,
) error {
	return effect.RunNone(server, "conceptdescriptionrepository.PutConceptDescriptionByID", storedConceptDescription(ctx, server, cdIdentifier), func(s client.Server) error {
		return base.PutConceptDescriptionByID(ctx, s, cdIdentifier, conceptDescription)
	}, func(c *effect.Call, before, after snapshot.State[types.IConceptDescription]) {
		c.Created(before.Exists, "concept description")
		c.Ensure(snapshot.Same(conceptDescription, after.Value), "The server stores the concept description as sent")
	})
}

// DeleteConceptDescriptionByID deletes the concept description with the
// given identifier.
//
// Implements DeleteConceptDescriptionById: DELETE /concept-descriptions/{cdIdentifier}
//
// The sequential testing client checks that the concept description is gone.
func DeleteConceptDescriptionByID(
	ctx context.Context,
	server client.Server,
	cdIdentifier string,
) error {
	return effect.RunNone(server, "conceptdescriptionrepository.DeleteConceptDescriptionByID", storedConceptDescription(ctx, server, cdIdentifier), func(s client.Server) error {
		return base.DeleteConceptDescriptionByID(ctx, s, cdIdentifier)
	}, func(c *effect.Call, before, after snapshot.State[types.IConceptDescription]) {
		c.Ensure(!after.Exists, "The deleted concept description is gone")
	})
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
	return base.GetConceptDescriptionByIDSigned(ctx, server, cdIdentifier)
}
