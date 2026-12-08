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

// GetAllConceptDescriptionsOptions are the optional parameters of
// [GetAllConceptDescriptions].
type GetAllConceptDescriptionsOptions = base.GetAllConceptDescriptionsOptions

// GetAllConceptDescriptions lists a page of the concept descriptions in the
// repository.
//
// The function also implements GetAllConceptDescriptionsByIdShort,
// GetAllConceptDescriptionsByIsCaseOf and
// GetAllConceptDescriptionsByDataSpecificationReference of Part 2, which
// differ only in the filter; the OpenAPI makes them a single operation. The
// filters are combined with "and". The references are serialized to JSON and
// encoded in base64url, as the prose of Part 2 requires.
//
// Follow the pages with [client.All].
//
// Implements GetAllConceptDescriptions: GET /concept-descriptions
func GetAllConceptDescriptions(
	ctx context.Context,
	server client.Server,
	options *GetAllConceptDescriptionsOptions,
) (types.IGetConceptDescriptionsResult, error) {
	return base.GetAllConceptDescriptions(ctx, server, options)
}

// PostConceptDescription creates a new concept description in the
// repository, and gives it as stored by the server.
//
// Implements PostConceptDescription: POST /concept-descriptions
//
// The sequential testing client checks that the server stores the concept
// description as sent.
func PostConceptDescription(
	ctx context.Context,
	server client.Server,
	conceptDescription types.IConceptDescription,
) (types.IConceptDescription, error) {
	return effect.Run(server, "conceptdescriptionrepository.PostConceptDescription", storedConceptDescription(ctx, server, effect.ID(conceptDescription)), func(s client.Server) (types.IConceptDescription, error) {
		return base.PostConceptDescription(ctx, s, conceptDescription)
	}, func(c *effect.Call, got types.IConceptDescription, before, after snapshot.State[types.IConceptDescription]) {
		c.Ensure(snapshot.Same(conceptDescription, after.Value), "The server stores the concept description as sent")
	})
}

// GetAllConceptDescriptionsRecentChangesOptions are the optional parameters
// of [GetAllConceptDescriptionsRecentChanges].
type GetAllConceptDescriptionsRecentChangesOptions = base.GetAllConceptDescriptionsRecentChangesOptions

// GetAllConceptDescriptionsRecentChanges lists a page of the changes of the
// concept descriptions in the repository.
//
// A change gives only the identifier of a concept description, and when it
// was created and last updated; get the concept descriptions themselves with
// [GetConceptDescriptionByID].
//
// A concept description is listed if it was created at or after
// CreatedFrom, or updated at or after UpdatedFrom. The times are createdAt
// and updatedAt of the administrative information as the users wrote them;
// the servers do not set them, so a concept description without them is not
// listed. The operation is experimental in Part 2 V3.2.
//
// Implements GetAllConceptDescriptionsRecentChanges: GET /concept-descriptions/$recent-changes
func GetAllConceptDescriptionsRecentChanges(
	ctx context.Context,
	server client.Server,
	options *GetAllConceptDescriptionsRecentChangesOptions,
) (types.IGetAllConceptDescriptionsRecentChangesResult, error) {
	return base.GetAllConceptDescriptionsRecentChanges(ctx, server, options)
}
