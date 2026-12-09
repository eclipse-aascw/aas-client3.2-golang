// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package submodelrepository

import (
	"context"

	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/internal/snapshot"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/sequential/internal/effect"
	base "github.com/eclipse-aascw/aas-client3.2-golang/testingclient/submodelrepository"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

// GetAllSubmodelsOptions are the optional parameters of [GetAllSubmodels].
type GetAllSubmodelsOptions = base.GetAllSubmodelsOptions

// GetAllSubmodels lists a page of the submodels in the repository.
//
// Follow the pages with [client.All].
//
// Implements GetAllSubmodels: GET /submodels
func GetAllSubmodels(
	ctx context.Context,
	server client.Server,
	options *GetAllSubmodelsOptions,
) (types.IGetSubmodelsResult, error) {
	return base.GetAllSubmodels(ctx, server, options)
}

// PostSubmodel creates a new submodel in the repository, and gives it as
// stored by the server.
//
// Implements PostSubmodel: POST /submodels
//
// The sequential testing client checks that the server stores the submodel as
// sent.
func PostSubmodel(
	ctx context.Context,
	server client.Server,
	submodel types.ISubmodel,
) (types.ISubmodel, error) {
	return effect.Run(server, "submodelrepository.PostSubmodel", storedSubmodel(ctx, server, effect.ID(submodel)), func(s client.Server) (types.ISubmodel, error) {
		return base.PostSubmodel(ctx, s, submodel)
	}, func(c *effect.Call, got types.ISubmodel, before, after snapshot.State[types.ISubmodel]) {
		c.Ensure(snapshot.Same(submodel, after.Value), "The server stores the submodel as sent")
	})
}

// GetAllSubmodelsMetadataOptions are the optional parameters of
// [GetAllSubmodelsMetadata].
type GetAllSubmodelsMetadataOptions = base.GetAllSubmodelsMetadataOptions

// GetAllSubmodelsMetadata lists a page of the metadata of the submodels in
// the repository.
//
// Implements GetAllSubmodels-Metadata: GET /submodels/$metadata
func GetAllSubmodelsMetadata(
	ctx context.Context,
	server client.Server,
	options *GetAllSubmodelsMetadataOptions,
) (types.IGetSubmodelsMetadataResult, error) {
	return base.GetAllSubmodelsMetadata(ctx, server, options)
}

// GetAllSubmodelsReferenceOptions are the optional parameters of
// [GetAllSubmodelsReference].
type GetAllSubmodelsReferenceOptions = base.GetAllSubmodelsReferenceOptions

// GetAllSubmodelsReference lists a page of the references to the submodels
// in the repository.
//
// This is not to be confused with aasrepository.GetAllSubmodelReferences,
// which lists the submodel references of an Asset Administration Shell.
//
// Implements GetAllSubmodels-Reference: GET /submodels/$reference
func GetAllSubmodelsReference(
	ctx context.Context,
	server client.Server,
	options *GetAllSubmodelsReferenceOptions,
) (types.IGetReferencesResult, error) {
	return base.GetAllSubmodelsReference(ctx, server, options)
}

// GetAllSubmodelsValueOnlyOptions are the optional parameters of
// [GetAllSubmodelsValueOnly].
type GetAllSubmodelsValueOnlyOptions = base.GetAllSubmodelsValueOnlyOptions

// GetAllSubmodelsValueOnly lists a page of the values of the submodels in the
// repository.
//
// Each item of the page is the ValueOnly serialization of a submodel, a JSON
// object keyed by the ID-shorts of its elements. The ValueOnly serialization
// carries no identifier, so the items can not be told apart by their
// submodels; filter by IDShort or SemanticID to narrow the page down.
//
// Implements GetAllSubmodels-ValueOnly: GET /submodels/$value
func GetAllSubmodelsValueOnly(
	ctx context.Context,
	server client.Server,
	options *GetAllSubmodelsValueOnlyOptions,
) (types.IGetSubmodelsValueResult, error) {
	return base.GetAllSubmodelsValueOnly(ctx, server, options)
}

// GetAllSubmodelsPathOptions are the optional parameters of
// [GetAllSubmodelsPath].
type GetAllSubmodelsPathOptions = base.GetAllSubmodelsPathOptions

// GetAllSubmodelsPath lists a page of the ID-short paths of the elements of
// the submodels in the repository.
//
// Part 2 gives a single flat page of paths for all the matching submodels.
// The paths carry no identifier of their submodels, so filter by IDShort or
// SemanticID, or get the paths of a single submodel with
// [GetSubmodelByIDPath].
//
// Implements GetAllSubmodels-Path: GET /submodels/$path
func GetAllSubmodelsPath(
	ctx context.Context,
	server client.Server,
	options *GetAllSubmodelsPathOptions,
) (types.IGetPathItemsResult, error) {
	return base.GetAllSubmodelsPath(ctx, server, options)
}

// GetAllSubmodelsRecentChangesOptions are the optional parameters of
// [GetAllSubmodelsRecentChanges].
type GetAllSubmodelsRecentChangesOptions = base.GetAllSubmodelsRecentChangesOptions

// GetAllSubmodelsRecentChanges lists a page of the changes of the submodels
// in the repository.
//
// A change gives only the identifier of a submodel, its semantic IDs, and
// when it was created and last updated; get the submodels themselves with
// [GetSubmodelByID].
//
// The filters are combined with "and", except CreatedFrom and UpdatedFrom,
// which are combined with "or": a submodel is listed if it was created at or
// after CreatedFrom, or updated at or after UpdatedFrom. The times are
// createdAt and updatedAt of the administrative information as the users
// wrote them; the servers do not set them, so a submodel without them is not
// listed. The operation is experimental in Part 2 V3.2.
//
// Implements GetAllSubmodelsRecentChanges: GET /submodels/$recent-changes
func GetAllSubmodelsRecentChanges(
	ctx context.Context,
	server client.Server,
	options *GetAllSubmodelsRecentChangesOptions,
) (types.IGetAllSubmodelsRecentChangesResult, error) {
	return base.GetAllSubmodelsRecentChanges(ctx, server, options)
}
