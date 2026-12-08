// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package conceptdescriptionrepository

import (
	"context"
	"slices"

	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	"github.com/eclipse-aascw/aas-client3.2-golang/conceptdescriptionrepository"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/internal/check"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

// GetAllConceptDescriptionsOptions are the optional parameters of
// [GetAllConceptDescriptions].
type GetAllConceptDescriptionsOptions = conceptdescriptionrepository.GetAllConceptDescriptionsOptions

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
	c := check.Begin(ctx, server, "conceptdescriptionrepository.GetAllConceptDescriptions")
	o := check.Options(options)
	c.Valid("options.IsCaseOf", o.IsCaseOf)
	c.Valid("options.DataSpecificationRef", o.DataSpecificationRef)
	c.Limit(o.Limit)
	check.Freeze(c, "options.IsCaseOf", o.IsCaseOf)
	check.Freeze(c, "options.DataSpecificationRef", o.DataSpecificationRef)
	return check.Do(c, func(s client.Server) (types.IGetConceptDescriptionsResult, error) {
		return conceptdescriptionrepository.GetAllConceptDescriptions(ctx, s, options)
	}, func(x *check.Exchange, got types.IGetConceptDescriptionsResult) {
		c.GotPage(x, o.Limit, len(got.Result()), got)
		for _, conceptDescription := range got.Result() {
			c.IDShort(o.IDShort, conceptDescription.IDShort())
			c.Ensure(o.IsCaseOf == nil || slices.ContainsFunc(conceptDescription.IsCaseOf(), func(reference types.IReference) bool {
				return check.Same(o.IsCaseOf, reference)
			}), "every concept description must be a case of the requested reference")
			c.Ensure(o.DataSpecificationRef == nil || slices.ContainsFunc(conceptDescription.EmbeddedDataSpecifications(), func(embedded types.IEmbeddedDataSpecification) bool {
				return check.Same(o.DataSpecificationRef, embedded.DataSpecification())
			}), "every concept description must have the requested data specification")
		}
	})
}

// PostConceptDescription creates a new concept description in the
// repository, and gives it as stored by the server.
//
// Implements PostConceptDescription: POST /concept-descriptions
func PostConceptDescription(
	ctx context.Context,
	server client.Server,
	conceptDescription types.IConceptDescription,
) (types.IConceptDescription, error) {
	c := check.Begin(ctx, server, "conceptdescriptionrepository.PostConceptDescription")
	c.Valid("conceptDescription", conceptDescription)
	check.Freeze(c, "conceptDescription", conceptDescription)
	return check.Do(c, func(s client.Server) (types.IConceptDescription, error) {
		return conceptdescriptionrepository.PostConceptDescription(ctx, s, conceptDescription)
	}, func(x *check.Exchange, got types.IConceptDescription) {
		c.JSON(x)
		c.Verifies("concept description", got)
		c.Same("concept description", conceptDescription, got)
	})
}

// GetAllConceptDescriptionsRecentChangesOptions are the optional parameters
// of [GetAllConceptDescriptionsRecentChanges].
type GetAllConceptDescriptionsRecentChangesOptions = conceptdescriptionrepository.GetAllConceptDescriptionsRecentChangesOptions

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
	c := check.Begin(ctx, server, "conceptdescriptionrepository.GetAllConceptDescriptionsRecentChanges")
	o := check.Options(options)
	c.Limit(o.Limit)
	return check.Do(c, func(s client.Server) (types.IGetAllConceptDescriptionsRecentChangesResult, error) {
		return conceptdescriptionrepository.GetAllConceptDescriptionsRecentChanges(ctx, s, options)
	}, func(x *check.Exchange, got types.IGetAllConceptDescriptionsRecentChangesResult) {
		c.GotPage(x, o.Limit, len(got.Result()), got)
		for _, change := range got.Result() {
			c.ChangedFrom(change.CreatedAt(), change.UpdatedAt(), o.CreatedFrom, o.UpdatedFrom)
		}
	})
}
