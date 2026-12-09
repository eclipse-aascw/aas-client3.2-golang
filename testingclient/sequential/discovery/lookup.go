// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package discovery

import (
	"context"

	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	base "github.com/eclipse-aascw/aas-client3.2-golang/testingclient/discovery"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/internal/check"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/internal/snapshot"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/sequential/internal/effect"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

// GetAllAssetAdministrationShellIDsByAssetLinkOptions are the optional
// parameters of [GetAllAssetAdministrationShellIDsByAssetLink].
type GetAllAssetAdministrationShellIDsByAssetLinkOptions = base.GetAllAssetAdministrationShellIDsByAssetLinkOptions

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
	return base.GetAllAssetAdministrationShellIDsByAssetLink(ctx, server, options)
}

// SearchAllAssetAdministrationShellIDsByAssetLinkOptions are the optional
// parameters of [SearchAllAssetAdministrationShellIDsByAssetLink].
type SearchAllAssetAdministrationShellIDsByAssetLinkOptions = base.SearchAllAssetAdministrationShellIDsByAssetLinkOptions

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
	return base.SearchAllAssetAdministrationShellIDsByAssetLink(ctx, server, assetLinks, options)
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
	return base.GetAllAssetLinksByID(ctx, server, aasIdentifier)
}

// PostAllAssetLinksByID creates or replaces all the asset IDs linked to the
// shell with the given identifier, and gives them as stored by the server.
//
// Give the global asset ID as the specific asset ID with the name
// "globalAssetId", and without an external subject ID, which Part 2 forbids
// for it. The server ignores the semantic IDs of the specific asset IDs.
//
// Implements PostAllAssetLinksById: POST /lookup/shells/{aasIdentifier}
//
// The sequential testing client checks that the server gives back exactly the
// sent asset links.
func PostAllAssetLinksByID(
	ctx context.Context,
	server client.Server,
	aasIdentifier string,
	specificAssetIDs []types.ISpecificAssetID,
) ([]types.ISpecificAssetID, error) {
	return effect.Run(server, "discovery.PostAllAssetLinksByID", storedLinks(ctx, server, aasIdentifier), func(s client.Server) ([]types.ISpecificAssetID, error) {
		return base.PostAllAssetLinksByID(ctx, s, aasIdentifier, specificAssetIDs)
	}, func(c *effect.Call, got []types.ISpecificAssetID, before, after snapshot.State[[]types.ISpecificAssetID]) {
		c.Ensure(after.Exists && check.SameAssetLinks(specificAssetIDs, after.Value),
			"Part 2 creates or replaces all the asset links of the shell, so the server gives back exactly the sent ones")
	})
}

// DeleteAllAssetLinksByID deletes all the asset IDs linked to the shell with
// the given identifier.
//
// Implements DeleteAllAssetLinksById: DELETE /lookup/shells/{aasIdentifier}
//
// The sequential testing client checks that the asset links are gone.
func DeleteAllAssetLinksByID(
	ctx context.Context,
	server client.Server,
	aasIdentifier string,
) error {
	return effect.RunNone(server, "discovery.DeleteAllAssetLinksByID", storedLinks(ctx, server, aasIdentifier), func(s client.Server) error {
		return base.DeleteAllAssetLinksByID(ctx, s, aasIdentifier)
	}, func(c *effect.Call, before, after snapshot.State[[]types.ISpecificAssetID]) {
		c.Ensure(!after.Exists || len(after.Value) == 0,
			"The deleted asset links are gone; Part 2 does not say whether reading them afterwards gives 404 or no links, so both are accepted")
	})
}
