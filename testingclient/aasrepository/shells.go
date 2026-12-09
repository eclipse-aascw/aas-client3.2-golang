// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package aasrepository

import (
	"context"

	"github.com/eclipse-aascw/aas-client3.2-golang/aasrepository"
	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/internal/check"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

// GetAllAssetAdministrationShellsOptions are the optional parameters of
// [GetAllAssetAdministrationShells].
type GetAllAssetAdministrationShellsOptions = aasrepository.GetAllAssetAdministrationShellsOptions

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
	c := check.Begin(ctx, server, "aasrepository.GetAllAssetAdministrationShells")
	o := check.Options(options)
	for _, assetID := range o.AssetIDs {
		c.Valid("options.AssetIDs", assetID)
	}
	c.Limit(o.Limit)
	check.Freeze(c, "options.AssetIDs", o.AssetIDs...)
	return check.Do(c, func(s client.Server) (types.IGetAssetAdministrationShellsResult, error) {
		return aasrepository.GetAllAssetAdministrationShells(ctx, s, options)
	}, func(x *check.Exchange, got types.IGetAssetAdministrationShellsResult) {
		c.GotPage(x, o.Limit, len(got.Result()), got)
		for _, shell := range got.Result() {
			c.IDShort(o.IDShort, shell.IDShort())
		}
	})
}

// PostAssetAdministrationShell creates a new Asset Administration Shell in
// the repository, and gives it as stored by the server.
//
// Implements PostAssetAdministrationShell: POST /shells
func PostAssetAdministrationShell(
	ctx context.Context,
	server client.Server,
	assetAdministrationShell types.IAssetAdministrationShell,
) (types.IAssetAdministrationShell, error) {
	c := check.Begin(ctx, server, "aasrepository.PostAssetAdministrationShell")
	c.Valid("assetAdministrationShell", assetAdministrationShell)
	check.Freeze(c, "assetAdministrationShell", assetAdministrationShell)
	return check.Do(c, func(s client.Server) (types.IAssetAdministrationShell, error) {
		return aasrepository.PostAssetAdministrationShell(ctx, s, assetAdministrationShell)
	}, func(x *check.Exchange, got types.IAssetAdministrationShell) {
		c.JSON(x)
		c.Verifies("shell", got)
		c.Same("shell", assetAdministrationShell, got)
	})
}

// GetAllAssetAdministrationShellsReferenceOptions are the optional parameters of
// [GetAllAssetAdministrationShellsReference].
type GetAllAssetAdministrationShellsReferenceOptions = aasrepository.GetAllAssetAdministrationShellsReferenceOptions

// GetAllAssetAdministrationShellsReference lists a page of the references to
// the Asset Administration Shells in the repository.
//
// Implements GetAllAssetAdministrationShells-Reference: GET /shells/$reference
func GetAllAssetAdministrationShellsReference(
	ctx context.Context,
	server client.Server,
	options *GetAllAssetAdministrationShellsReferenceOptions,
) (types.IGetReferencesResult, error) {
	c := check.Begin(ctx, server, "aasrepository.GetAllAssetAdministrationShellsReference")
	o := check.Options(options)
	for _, assetID := range o.AssetIDs {
		c.Valid("options.AssetIDs", assetID)
	}
	c.Limit(o.Limit)
	check.Freeze(c, "options.AssetIDs", o.AssetIDs...)
	return check.Do(c, func(s client.Server) (types.IGetReferencesResult, error) {
		return aasrepository.GetAllAssetAdministrationShellsReference(ctx, s, options)
	}, func(x *check.Exchange, got types.IGetReferencesResult) {
		c.GotPage(x, o.Limit, len(got.Result()), got)
		for _, reference := range got.Result() {
			c.Ensure(reference.Type() == types.ReferenceTypesModelReference, "each reference must be a model reference")
		}
	})
}

// GetAllAssetAdministrationShellsRecentChangesOptions are the optional parameters of
// [GetAllAssetAdministrationShellsRecentChanges].
type GetAllAssetAdministrationShellsRecentChangesOptions = aasrepository.GetAllAssetAdministrationShellsRecentChangesOptions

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
	c := check.Begin(ctx, server, "aasrepository.GetAllAssetAdministrationShellsRecentChanges")
	o := check.Options(options)
	for _, assetID := range o.AssetIDs {
		c.Valid("options.AssetIDs", assetID)
	}
	c.Limit(o.Limit)
	check.Freeze(c, "options.AssetIDs", o.AssetIDs...)
	return check.Do(c, func(s client.Server) (types.IGetAllAssetAdministrationShellsRecentChangesResult, error) {
		return aasrepository.GetAllAssetAdministrationShellsRecentChanges(ctx, s, options)
	}, func(x *check.Exchange, got types.IGetAllAssetAdministrationShellsRecentChangesResult) {
		c.GotPage(x, o.Limit, len(got.Result()), got)
		for _, change := range got.Result() {
			c.ChangedFrom(change.CreatedAt(), change.UpdatedAt(), o.CreatedFrom, o.UpdatedFrom)
		}
	})
}
