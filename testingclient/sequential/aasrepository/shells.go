// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package aasrepository

import (
	"context"

	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	base "github.com/eclipse-aascw/aas-client3.2-golang/testingclient/aasrepository"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/internal/snapshot"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/sequential/internal/effect"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

// GetAllAssetAdministrationShellsOptions are the optional parameters of
// [GetAllAssetAdministrationShells].
type GetAllAssetAdministrationShellsOptions = base.GetAllAssetAdministrationShellsOptions

// GetAllAssetAdministrationShells lists a page of the Asset Administration
// Shells in the repository.
//
// The operation covers GetAllAssetAdministrationShellsByAssetId and
// GetAllAssetAdministrationShellsByIdShort of Part 2 as well; the filters
// are combined with "and". Follow the pages with [client.All].
//
// Implements GetAllAssetAdministrationShells: GET /shells
func GetAllAssetAdministrationShells(
	ctx context.Context,
	server client.Server,
	options *GetAllAssetAdministrationShellsOptions,
) (types.IGetAssetAdministrationShellsResult, error) {
	return base.GetAllAssetAdministrationShells(ctx, server, options)
}

// PostAssetAdministrationShell creates a new Asset Administration Shell in
// the repository, and gives it as stored by the server.
//
// Implements PostAssetAdministrationShell: POST /shells
//
// The sequential testing client checks that the server stores the shell as sent.
func PostAssetAdministrationShell(
	ctx context.Context,
	server client.Server,
	assetAdministrationShell types.IAssetAdministrationShell,
) (types.IAssetAdministrationShell, error) {
	return effect.Run(server, "aasrepository.PostAssetAdministrationShell", storedShell(ctx, server, effect.ID(assetAdministrationShell)), func(s client.Server) (types.IAssetAdministrationShell, error) {
		return base.PostAssetAdministrationShell(ctx, s, assetAdministrationShell)
	}, func(c *effect.Call, got types.IAssetAdministrationShell, before, after snapshot.State[types.IAssetAdministrationShell]) {
		c.Ensure(snapshot.Same(assetAdministrationShell, after.Value), "The server stores the shell as sent")
	})
}

// GetAllAssetAdministrationShellsReferenceOptions are the optional parameters of
// [GetAllAssetAdministrationShellsReference].
type GetAllAssetAdministrationShellsReferenceOptions = base.GetAllAssetAdministrationShellsReferenceOptions

// GetAllAssetAdministrationShellsReference lists a page of the references to
// the Asset Administration Shells in the repository.
//
// Implements GetAllAssetAdministrationShells-Reference: GET /shells/$reference
func GetAllAssetAdministrationShellsReference(
	ctx context.Context,
	server client.Server,
	options *GetAllAssetAdministrationShellsReferenceOptions,
) (types.IGetReferencesResult, error) {
	return base.GetAllAssetAdministrationShellsReference(ctx, server, options)
}

// GetAllAssetAdministrationShellsRecentChangesOptions are the optional parameters of
// [GetAllAssetAdministrationShellsRecentChanges].
type GetAllAssetAdministrationShellsRecentChangesOptions = base.GetAllAssetAdministrationShellsRecentChangesOptions

// GetAllAssetAdministrationShellsRecentChanges lists a page of the changes of
// the Asset Administration Shells in the repository.
//
// A change gives only the identifier of a shell, the IDs of its asset, and
// when it was created and last updated; get the shells themselves with
// [GetAssetAdministrationShellByID].
//
// The filters are combined with "and", except CreatedFrom and UpdatedFrom,
// which are combined with "or": a shell is listed if it was created at or
// after CreatedFrom, or updated at or after UpdatedFrom. The times are
// createdAt and updatedAt of the administrative information as the users
// wrote them; the servers do not set them, so a shell without them is not
// listed. The operation is experimental in Part 2 V3.2.
//
// Implements GetAllAssetAdministrationShellsRecentChanges: GET /shells/$recent-changes
func GetAllAssetAdministrationShellsRecentChanges(
	ctx context.Context,
	server client.Server,
	options *GetAllAssetAdministrationShellsRecentChangesOptions,
) (types.IGetAllAssetAdministrationShellsRecentChangesResult, error) {
	return base.GetAllAssetAdministrationShellsRecentChanges(ctx, server, options)
}
