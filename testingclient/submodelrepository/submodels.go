// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package submodelrepository

import (
	"context"

	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	"github.com/eclipse-aascw/aas-client3.2-golang/submodelrepository"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/internal/check"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

// GetAllSubmodelsOptions are the optional parameters of [GetAllSubmodels].
type GetAllSubmodelsOptions = submodelrepository.GetAllSubmodelsOptions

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
	c := check.Begin(ctx, server, "submodelrepository.GetAllSubmodels")
	o := check.Options(options)
	c.Valid("options.SemanticID", o.SemanticID)
	c.Limit(o.Limit)
	check.Freeze(c, "options.SemanticID", o.SemanticID)
	return check.Do(c, func(s client.Server) (types.IGetSubmodelsResult, error) {
		return submodelrepository.GetAllSubmodels(ctx, s, options)
	}, func(x *check.Exchange, got types.IGetSubmodelsResult) {
		c.GotPage(x, o.Limit, len(got.Result()), got)
		c.BlobValuesOmitted(o.Extent, got)
		for _, submodel := range got.Result() {
			c.IDShort(o.IDShort, submodel.IDShort())
			c.SemanticID(o.SemanticID, submodel.SemanticID(), submodel.SupplementalSemanticIDs())
			c.RespectsLevel(o.Level, submodel)
		}
	})
}

// PostSubmodel creates a new submodel in the repository, and gives it as
// stored by the server.
//
// Implements PostSubmodel: POST /submodels
func PostSubmodel(
	ctx context.Context,
	server client.Server,
	submodel types.ISubmodel,
) (types.ISubmodel, error) {
	c := check.Begin(ctx, server, "submodelrepository.PostSubmodel")
	c.Valid("submodel", submodel)
	check.Freeze(c, "submodel", submodel)
	return check.Do(c, func(s client.Server) (types.ISubmodel, error) {
		return submodelrepository.PostSubmodel(ctx, s, submodel)
	}, func(x *check.Exchange, got types.ISubmodel) {
		c.JSON(x)
		c.Verifies("submodel", got)
		c.Same("submodel", submodel, got)
	})
}

// GetAllSubmodelsMetadataOptions are the optional parameters of
// [GetAllSubmodelsMetadata].
type GetAllSubmodelsMetadataOptions = submodelrepository.GetAllSubmodelsMetadataOptions

// GetAllSubmodelsMetadata lists a page of the metadata of the submodels in
// the repository.
//
// Implements GetAllSubmodels-Metadata: GET /submodels/$metadata
func GetAllSubmodelsMetadata(
	ctx context.Context,
	server client.Server,
	options *GetAllSubmodelsMetadataOptions,
) (types.IGetSubmodelsMetadataResult, error) {
	c := check.Begin(ctx, server, "submodelrepository.GetAllSubmodelsMetadata")
	o := check.Options(options)
	c.Valid("options.SemanticID", o.SemanticID)
	c.Limit(o.Limit)
	check.Freeze(c, "options.SemanticID", o.SemanticID)
	return check.Do(c, func(s client.Server) (types.IGetSubmodelsMetadataResult, error) {
		return submodelrepository.GetAllSubmodelsMetadata(ctx, s, options)
	}, func(x *check.Exchange, got types.IGetSubmodelsMetadataResult) {
		c.GotPage(x, o.Limit, len(got.Result()), got)
		for _, metadata := range got.Result() {
			c.IDShort(o.IDShort, metadata.IDShort())
			c.SemanticID(o.SemanticID, metadata.SemanticID(), metadata.SupplementalSemanticIDs())
		}
	})
}

// GetAllSubmodelsReferenceOptions are the optional parameters of
// [GetAllSubmodelsReference].
type GetAllSubmodelsReferenceOptions = submodelrepository.GetAllSubmodelsReferenceOptions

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
	c := check.Begin(ctx, server, "submodelrepository.GetAllSubmodelsReference")
	o := check.Options(options)
	c.Valid("options.SemanticID", o.SemanticID)
	c.Limit(o.Limit)
	check.Freeze(c, "options.SemanticID", o.SemanticID)
	return check.Do(c, func(s client.Server) (types.IGetReferencesResult, error) {
		return submodelrepository.GetAllSubmodelsReference(ctx, s, options)
	}, func(x *check.Exchange, got types.IGetReferencesResult) {
		c.GotPage(x, o.Limit, len(got.Result()), got)
		for _, reference := range got.Result() {
			c.ModelReferenceTo(reference, types.KeyTypesSubmodel, nil)
		}
	})
}

// GetAllSubmodelsValueOnlyOptions are the optional parameters of
// [GetAllSubmodelsValueOnly].
type GetAllSubmodelsValueOnlyOptions = submodelrepository.GetAllSubmodelsValueOnlyOptions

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
	c := check.Begin(ctx, server, "submodelrepository.GetAllSubmodelsValueOnly")
	o := check.Options(options)
	c.Valid("options.SemanticID", o.SemanticID)
	c.Limit(o.Limit)
	check.Freeze(c, "options.SemanticID", o.SemanticID)
	return check.Do(c, func(s client.Server) (types.IGetSubmodelsValueResult, error) {
		return submodelrepository.GetAllSubmodelsValueOnly(ctx, s, options)
	}, func(x *check.Exchange, got types.IGetSubmodelsValueResult) {
		c.GotPage(x, o.Limit, len(got.Result()), got)
	})
}

// GetAllSubmodelsPathOptions are the optional parameters of
// [GetAllSubmodelsPath].
type GetAllSubmodelsPathOptions = submodelrepository.GetAllSubmodelsPathOptions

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
	c := check.Begin(ctx, server, "submodelrepository.GetAllSubmodelsPath")
	o := check.Options(options)
	c.Valid("options.SemanticID", o.SemanticID)
	c.Limit(o.Limit)
	check.Freeze(c, "options.SemanticID", o.SemanticID)
	return check.Do(c, func(s client.Server) (types.IGetPathItemsResult, error) {
		return submodelrepository.GetAllSubmodelsPath(ctx, s, options)
	}, func(x *check.Exchange, got types.IGetPathItemsResult) {
		c.GotPage(x, o.Limit, len(got.Result()), got)
		c.RespectsLevelOfPaths(o.Level, got.Result(), nil)
	})
}

// GetAllSubmodelsRecentChangesOptions are the optional parameters of
// [GetAllSubmodelsRecentChanges].
type GetAllSubmodelsRecentChangesOptions = submodelrepository.GetAllSubmodelsRecentChangesOptions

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
	c := check.Begin(ctx, server, "submodelrepository.GetAllSubmodelsRecentChanges")
	o := check.Options(options)
	c.Valid("options.SemanticID", o.SemanticID)
	c.Limit(o.Limit)
	check.Freeze(c, "options.SemanticID", o.SemanticID)
	return check.Do(c, func(s client.Server) (types.IGetAllSubmodelsRecentChangesResult, error) {
		return submodelrepository.GetAllSubmodelsRecentChanges(ctx, s, options)
	}, func(x *check.Exchange, got types.IGetAllSubmodelsRecentChangesResult) {
		c.GotPage(x, o.Limit, len(got.Result()), got)
		for _, change := range got.Result() {
			c.SemanticID(o.SemanticID, change.SemanticID(), change.SupplementalSemanticIDs())
			c.ChangedFrom(change.CreatedAt(), change.UpdatedAt(), o.CreatedFrom, o.UpdatedFrom)
		}
	})
}
