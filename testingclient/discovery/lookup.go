// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package discovery

import (
	"context"

	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	"github.com/eclipse-aascw/aas-client3.2-golang/discovery"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/internal/check"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

// GetAllAssetAdministrationShellIDsByAssetLinkOptions are the optional
// parameters of [GetAllAssetAdministrationShellIDsByAssetLink].
type GetAllAssetAdministrationShellIDsByAssetLinkOptions = discovery.GetAllAssetAdministrationShellIDsByAssetLinkOptions

// GetAllAssetAdministrationShellIDsByAssetLink lists a page of the
// identifiers of the shells linked to all the given asset IDs.
//
// The asset IDs are sent in the query, each serialized to JSON and encoded in
// base64url. [SearchAllAssetAdministrationShellIDsByAssetLink] does the same
// search with the links in the body, so that also many links fit, and is
// preferred, since the OpenAPI marks this operation as deprecated. Follow the
// pages with [client.All].
//
// Implements GetAllAssetAdministrationShellIdsByAssetLink: GET /lookup/shells
func GetAllAssetAdministrationShellIDsByAssetLink(
	ctx context.Context,
	server client.Server,
	options *GetAllAssetAdministrationShellIDsByAssetLinkOptions,
) (*client.IDsResult, error) {
	c := check.Begin(ctx, server, "discovery.GetAllAssetAdministrationShellIDsByAssetLink")
	o := check.Options(options)
	for _, assetID := range o.AssetIDs {
		c.Valid("options.AssetIDs", assetID)
	}
	c.Limit(o.Limit)
	check.Freeze(c, "options.AssetIDs", o.AssetIDs...)
	return check.Do(c, func(s client.Server) (*client.IDsResult, error) {
		return discovery.GetAllAssetAdministrationShellIDsByAssetLink(ctx, s, options)
	}, func(x *check.Exchange, got *client.IDsResult) {
		c.JSON(x)
		c.AreIdentifiers(got.Result())
		c.AtMost(len(got.Result()), o.Limit)
	})
}

// SearchAllAssetAdministrationShellIDsByAssetLinkOptions are the optional
// parameters of [SearchAllAssetAdministrationShellIDsByAssetLink].
type SearchAllAssetAdministrationShellIDsByAssetLinkOptions = discovery.SearchAllAssetAdministrationShellIDsByAssetLinkOptions

// SearchAllAssetAdministrationShellIDsByAssetLink lists a page of the
// identifiers of the shells linked to all the asset links.
//
// This is the same search as [GetAllAssetAdministrationShellIDsByAssetLink],
// but with the asset links in the body instead of the query, so that also
// many links fit. Give the global asset ID as an asset link with the name
// "globalAssetId". Follow the pages with [client.All].
//
// Implements SearchAllAssetAdministrationShellIdsByAssetLink: POST /lookup/shellsByAssetLink
func SearchAllAssetAdministrationShellIDsByAssetLink(
	ctx context.Context,
	server client.Server,
	assetLinks []types.IAssetLink,
	options *SearchAllAssetAdministrationShellIDsByAssetLinkOptions,
) (*client.IDsResult, error) {
	c := check.Begin(ctx, server, "discovery.SearchAllAssetAdministrationShellIDsByAssetLink")
	o := check.Options(options)
	for _, assetLink := range assetLinks {
		c.Valid("assetLinks", assetLink)
	}
	c.Limit(o.Limit)
	check.Freeze(c, "assetLinks", assetLinks...)
	return check.Do(c, func(s client.Server) (*client.IDsResult, error) {
		return discovery.SearchAllAssetAdministrationShellIDsByAssetLink(ctx, s, assetLinks, options)
	}, func(x *check.Exchange, got *client.IDsResult) {
		c.JSON(x)
		c.AreIdentifiers(got.Result())
		c.AtMost(len(got.Result()), o.Limit)
	})
}

// GetAllAssetLinksByID gets the asset IDs linked to the shell with the given
// identifier.
//
// The global asset ID is given as the specific asset ID with the name
// "globalAssetId".
//
// Implements GetAllAssetLinksById: GET /lookup/shells/{aasIdentifier}
func GetAllAssetLinksByID(
	ctx context.Context,
	server client.Server,
	aasIdentifier string,
) ([]types.ISpecificAssetID, error) {
	c := check.Begin(ctx, server, "discovery.GetAllAssetLinksByID")
	c.Identifier("aasIdentifier", aasIdentifier)
	return check.Do(c, func(s client.Server) ([]types.ISpecificAssetID, error) {
		return discovery.GetAllAssetLinksByID(ctx, s, aasIdentifier)
	}, func(x *check.Exchange, got []types.ISpecificAssetID) {
		c.JSON(x)
		for _, assetID := range got {
			c.Verifies("specific asset ID", assetID)
		}
	})
}

// PostAllAssetLinksByID creates or replaces all the asset IDs linked to the
// shell with the given identifier, and gives them as stored by the server.
//
// Give the global asset ID as the specific asset ID with the name
// "globalAssetId", and without an external subject ID, which Part 2 forbids
// for it. The server ignores the semantic IDs of the specific asset IDs.
//
// Implements PostAllAssetLinksById: POST /lookup/shells/{aasIdentifier}
func PostAllAssetLinksByID(
	ctx context.Context,
	server client.Server,
	aasIdentifier string,
	specificAssetIDs []types.ISpecificAssetID,
) ([]types.ISpecificAssetID, error) {
	c := check.Begin(ctx, server, "discovery.PostAllAssetLinksByID")
	c.Identifier("aasIdentifier", aasIdentifier)
	c.WithoutLocationOn201()
	c.Require(len(specificAssetIDs) > 0, "the argument specificAssetIDs must hold at least one specific asset ID")
	for _, assetID := range specificAssetIDs {
		c.Valid("specificAssetIDs", assetID)
	}
	c.GlobalAssetIDsWithoutExternalSubjectID(specificAssetIDs)
	check.Freeze(c, "specificAssetIDs", specificAssetIDs...)
	return check.Do(c, func(s client.Server) ([]types.ISpecificAssetID, error) {
		return discovery.PostAllAssetLinksByID(ctx, s, aasIdentifier, specificAssetIDs)
	}, func(x *check.Exchange, got []types.ISpecificAssetID) {
		c.JSON(x)
		for _, assetID := range got {
			c.Verifies("specific asset ID", assetID)
		}
		c.Ensure(check.SameAssetLinks(specificAssetIDs, got), "the server must give the links as they were sent")
	})
}

// DeleteAllAssetLinksByID deletes all the asset IDs linked to the shell with
// the given identifier.
//
// Implements DeleteAllAssetLinksById: DELETE /lookup/shells/{aasIdentifier}
func DeleteAllAssetLinksByID(
	ctx context.Context,
	server client.Server,
	aasIdentifier string,
) error {
	c := check.Begin(ctx, server, "discovery.DeleteAllAssetLinksByID")
	c.Identifier("aasIdentifier", aasIdentifier)
	return check.DoNone(c, func(s client.Server) error {
		return discovery.DeleteAllAssetLinksByID(ctx, s, aasIdentifier)
	}, nil)
}
