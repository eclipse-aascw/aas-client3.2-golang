// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package aas

import (
	"context"
	"io"

	"github.com/eclipse-aascw/aas-client3.2-golang/aas"
	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/internal/check"
	"github.com/eclipse-aascw/aas-core3.2-golang/jsonization"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

// GetAssetAdministrationShell gets the Asset Administration Shell.
//
// Implements GetAssetAdministrationShell: GET /aas
func GetAssetAdministrationShell(
	ctx context.Context,
	server client.Server,
) (types.IAssetAdministrationShell, error) {
	c := check.Begin(ctx, server, "aas.GetAssetAdministrationShell")
	return check.Do(c, func(s client.Server) (types.IAssetAdministrationShell, error) {
		return aas.GetAssetAdministrationShell(ctx, s)
	}, func(x *check.Exchange, got types.IAssetAdministrationShell) {
		c.JSON(x)
		c.Verifies("shell", got)
	})
}

// PutAssetAdministrationShell creates or replaces the Asset Administration
// Shell.
//
// Implements PutAssetAdministrationShell: PUT /aas
func PutAssetAdministrationShell(
	ctx context.Context,
	server client.Server,
	assetAdministrationShell types.IAssetAdministrationShell,
) error {
	c := check.Begin(ctx, server, "aas.PutAssetAdministrationShell")
	c.Valid("assetAdministrationShell", assetAdministrationShell)
	check.Freeze(c, "assetAdministrationShell", assetAdministrationShell)
	c.WithoutLocationOn201()
	return check.DoNone(c, func(s client.Server) error {
		return aas.PutAssetAdministrationShell(ctx, s, assetAdministrationShell)
	}, func(x *check.Exchange) {
		check.BodySameOn201(c, x, "shell", jsonization.AssetAdministrationShellFromJsonable, assetAdministrationShell)
	})
}

// GetAssetAdministrationShellReference gets a reference to the Asset
// Administration Shell.
//
// Implements GetAssetAdministrationShell-Reference: GET /aas/$reference
func GetAssetAdministrationShellReference(
	ctx context.Context,
	server client.Server,
) (types.IReference, error) {
	c := check.Begin(ctx, server, "aas.GetAssetAdministrationShellReference")
	return check.Do(c, func(s client.Server) (types.IReference, error) {
		return aas.GetAssetAdministrationShellReference(ctx, s)
	}, func(x *check.Exchange, got types.IReference) {
		c.JSON(x)
		c.Verifies("reference", got)
		c.ModelReferenceTo(got, types.KeyTypesAssetAdministrationShell, nil)
	})
}

// GetAssetInformation gets the asset information of the Asset Administration
// Shell.
//
// Implements GetAssetInformation: GET /aas/asset-information
func GetAssetInformation(
	ctx context.Context,
	server client.Server,
) (types.IAssetInformation, error) {
	c := check.Begin(ctx, server, "aas.GetAssetInformation")
	return check.Do(c, func(s client.Server) (types.IAssetInformation, error) {
		return aas.GetAssetInformation(ctx, s)
	}, func(x *check.Exchange, got types.IAssetInformation) {
		c.JSON(x)
		c.Verifies("asset information", got)
	})
}

// PutAssetInformation replaces the asset information of the Asset
// Administration Shell.
//
// Implements PutAssetInformation: PUT /aas/asset-information
func PutAssetInformation(
	ctx context.Context,
	server client.Server,
	assetInformation types.IAssetInformation,
) error {
	c := check.Begin(ctx, server, "aas.PutAssetInformation")
	c.Valid("assetInformation", assetInformation)
	check.Freeze(c, "assetInformation", assetInformation)
	return check.DoNone(c, func(s client.Server) error {
		return aas.PutAssetInformation(ctx, s, assetInformation)
	}, nil)
}

// GetThumbnail downloads the thumbnail of the asset of the Asset
// Administration Shell.
//
// The users must close the download. On an error status, the client reads at
// most 1 MiB of the body and gives a [*client.HTTPError] instead; an error
// matching [client.ErrNotFound] means that there is no such shell, or that it
// has no thumbnail. If the thumbnail refers to an external resource, the
// server may redirect to it, which the *http.Client of the server follows by
// its own policy.
//
// Implements GetThumbnail: GET /aas/asset-information/thumbnail
func GetThumbnail(
	ctx context.Context,
	server client.Server,
) (*client.Download, error) {
	c := check.Begin(ctx, server, "aas.GetThumbnail")
	c.Download()
	return check.Do(c, func(s client.Server) (*client.Download, error) {
		return aas.GetThumbnail(ctx, s)
	}, func(x *check.Exchange, got *client.Download) {
		c.DownloadOf(got.ContentType, "")
	})
}

// PutThumbnailOptions are the optional parameters of [PutThumbnail].
type PutThumbnailOptions = aas.PutThumbnailOptions

// PutThumbnail uploads the thumbnail of the asset of the Asset Administration
// Shell.
//
// The client reads content from its current position to the end, and sends
// it with Content-Length; it records the size before sending anything, and
// checks it again when the request is replayed. The users must not use
// content otherwise during the upload.
//
// Implements PutThumbnail: PUT /aas/asset-information/thumbnail
func PutThumbnail(
	ctx context.Context,
	server client.Server,
	content io.ReadSeeker,
	options *PutThumbnailOptions,
) error {
	c := check.Begin(ctx, server, "aas.PutThumbnail")
	return check.DoNone(c, func(s client.Server) error {
		return aas.PutThumbnail(ctx, s, content, options)
	}, nil)
}

// DeleteThumbnail deletes the thumbnail of the asset of the Asset
// Administration Shell.
//
// Implements DeleteThumbnail: DELETE /aas/asset-information/thumbnail
func DeleteThumbnail(
	ctx context.Context,
	server client.Server,
) error {
	c := check.Begin(ctx, server, "aas.DeleteThumbnail")
	return check.DoNone(c, func(s client.Server) error {
		return aas.DeleteThumbnail(ctx, s)
	}, nil)
}
