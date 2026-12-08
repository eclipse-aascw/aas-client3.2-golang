// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package aas

import (
	"context"
	"io"

	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	base "github.com/eclipse-aascw/aas-client3.2-golang/testingclient/aas"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/internal/snapshot"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/sequential/internal/effect"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

// GetAssetAdministrationShell gets the Asset Administration Shell.
//
// Implements GetAssetAdministrationShell: GET /aas
func GetAssetAdministrationShell(
	ctx context.Context,
	server client.Server,
) (types.IAssetAdministrationShell, error) {
	return base.GetAssetAdministrationShell(ctx, server)
}

// PutAssetAdministrationShell creates or replaces the Asset Administration
// Shell.
//
// Implements PutAssetAdministrationShell: PUT /aas
//
// The sequential testing client checks that the server stores the shell as sent,
// and answers 201 exactly if the shell did not exist before.
func PutAssetAdministrationShell(
	ctx context.Context,
	server client.Server,
	assetAdministrationShell types.IAssetAdministrationShell,
) error {
	return effect.RunNone(server, "aas.PutAssetAdministrationShell", storedShell(ctx, server), func(s client.Server) error {
		return base.PutAssetAdministrationShell(ctx, s, assetAdministrationShell)
	}, func(c *effect.Call, before, after snapshot.State[types.IAssetAdministrationShell]) {
		c.Created(before.Exists, "shell")
		c.Ensure(snapshot.Same(assetAdministrationShell, after.Value), "The server stores the shell as sent")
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
	return base.GetAssetAdministrationShellReference(ctx, server)
}

// GetAssetInformation gets the asset information of the Asset Administration
// Shell.
//
// Implements GetAssetInformation: GET /aas/asset-information
func GetAssetInformation(
	ctx context.Context,
	server client.Server,
) (types.IAssetInformation, error) {
	return base.GetAssetInformation(ctx, server)
}

// PutAssetInformation replaces the asset information of the Asset
// Administration Shell.
//
// Implements PutAssetInformation: PUT /aas/asset-information
//
// The sequential testing client checks that the server replaces the asset
// information, and leaves the rest of the shell as it was.
func PutAssetInformation(
	ctx context.Context,
	server client.Server,
	assetInformation types.IAssetInformation,
) error {
	return effect.RunNone(server, "aas.PutAssetInformation", storedShell(ctx, server), func(s client.Server) error {
		return base.PutAssetInformation(ctx, s, assetInformation)
	}, func(c *effect.Call, before, after snapshot.State[types.IAssetAdministrationShell]) {
		c.Ensure(after.Exists && snapshot.Same(assetInformation, after.Value.AssetInformation()) &&
			snapshot.SameExcept(before.Value, after.Value, "assetInformation"),
			"The server replaces the asset information, and leaves the rest of the shell as it was")
	})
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
	return base.GetThumbnail(ctx, server)
}

// PutThumbnailOptions are the optional parameters of [PutThumbnail].
type PutThumbnailOptions = base.PutThumbnailOptions

// PutThumbnail uploads the thumbnail of the asset of the Asset Administration
// Shell.
//
// The client reads content from its current position to the end, and sends
// it with Content-Length; it records the size before sending anything, and
// checks it again when the request is replayed. The users must not use
// content otherwise during the upload.
//
// Implements PutThumbnail: PUT /aas/asset-information/thumbnail
//
// The sequential testing client checks that the server gives back the uploaded
// thumbnail, and changes at most the default thumbnail of the shell. It reads
// content once more before the upload, and seeks back.
func PutThumbnail(
	ctx context.Context,
	server client.Server,
	content io.ReadSeeker,
	options *PutThumbnailOptions,
) error {
	digest, err := snapshot.Digest(content)
	if err != nil {
		return err
	}
	return effect.RunNone(server, "aas.PutThumbnail", storedShell(ctx, server), func(s client.Server) error {
		return base.PutThumbnail(ctx, s, content, options)
	}, func(c *effect.Call, before, after snapshot.State[types.IAssetAdministrationShell]) {
		c.Ensure(onlyTheThumbnailChanged(before.Value, after.Value), "The upload changes at most the default thumbnail of the shell")
		c.Ensure(snapshot.HasDigest(effect.Read(c, storedThumbnail(ctx, server)), digest), "The server gives back the uploaded thumbnail")
	})
}

// DeleteThumbnail deletes the thumbnail of the asset of the Asset
// Administration Shell.
//
// Implements DeleteThumbnail: DELETE /aas/asset-information/thumbnail
//
// The sequential testing client checks that the thumbnail is gone, and that at
// most the default thumbnail of the shell changed.
func DeleteThumbnail(
	ctx context.Context,
	server client.Server,
) error {
	return effect.RunNone(server, "aas.DeleteThumbnail", storedShell(ctx, server), func(s client.Server) error {
		return base.DeleteThumbnail(ctx, s)
	}, func(c *effect.Call, before, after snapshot.State[types.IAssetAdministrationShell]) {
		c.Ensure(onlyTheThumbnailChanged(before.Value, after.Value), "The deletion changes at most the default thumbnail of the shell")
		c.Ensure(!effect.Read(c, storedThumbnail(ctx, server)).Exists, "The deleted thumbnail is gone")
	})
}
