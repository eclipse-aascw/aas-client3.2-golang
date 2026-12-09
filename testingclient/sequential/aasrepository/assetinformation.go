// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package aasrepository

import (
	"context"
	"io"

	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	base "github.com/eclipse-aascw/aas-client3.2-golang/testingclient/aasrepository"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/internal/snapshot"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/sequential/internal/effect"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

// GetAssetInformation gets the asset information of the Asset Administration
// Shell with the given identifier.
//
// Implements GetAssetInformation_AasRepository: GET /shells/{aasIdentifier}/asset-information
func GetAssetInformation(
	ctx context.Context,
	server client.Server,
	aasIdentifier string,
) (types.IAssetInformation, error) {
	return base.GetAssetInformation(ctx, server, aasIdentifier)
}

// PutAssetInformation replaces the asset information of the Asset
// Administration Shell with the given identifier.
//
// Implements PutAssetInformation_AasRepository: PUT /shells/{aasIdentifier}/asset-information
//
// The sequential testing client checks that the server replaces the asset
// information, and leaves the rest of the shell as it was.
func PutAssetInformation(
	ctx context.Context,
	server client.Server,
	aasIdentifier string,
	assetInformation types.IAssetInformation,
) error {
	return effect.RunNone(server, "aasrepository.PutAssetInformation", storedShell(ctx, server, aasIdentifier), func(s client.Server) error {
		return base.PutAssetInformation(ctx, s, aasIdentifier, assetInformation)
	}, func(c *effect.Call, before, after snapshot.State[types.IAssetAdministrationShell]) {
		c.Ensure(after.Exists && snapshot.Same(assetInformation, after.Value.AssetInformation()) &&
			snapshot.SameExcept(before.Value, after.Value, "assetInformation"),
			"The server replaces the asset information, and leaves the rest of the shell as it was")
	})
}

// GetThumbnail downloads the thumbnail of the asset of the Asset
// Administration Shell with the given identifier.
//
// The users must close the download. On an error status, the client reads at
// most 1 MiB of the body and gives a [*client.HTTPError] instead; an error
// matching [client.ErrNotFound] means that there is no such shell, or that
// it has no thumbnail. If the thumbnail refers to an external resource, the
// server may redirect to it; the redirect is followed by the policy of the
// HTTP client of the server.
//
// Implements GetThumbnail_AasRepository: GET /shells/{aasIdentifier}/asset-information/thumbnail
func GetThumbnail(
	ctx context.Context,
	server client.Server,
	aasIdentifier string,
) (*client.Download, error) {
	return base.GetThumbnail(ctx, server, aasIdentifier)
}

// PutThumbnailOptions are the optional parameters of [PutThumbnail].
type PutThumbnailOptions = base.PutThumbnailOptions

// PutThumbnail uploads the thumbnail of the asset of the Asset Administration
// Shell with the given identifier.
//
// The client reads content from its current position to the end, and sends
// it with Content-Length; it records the size before sending anything, and
// checks it again when the request is replayed. The users must not use
// content otherwise during the upload.
//
// Implements PutThumbnail_AasRepository: PUT /shells/{aasIdentifier}/asset-information/thumbnail
//
// The sequential testing client checks that the server gives back the uploaded
// thumbnail, and changes at most the default thumbnail of the shell. It reads
// content once more before the upload, and seeks back.
func PutThumbnail(
	ctx context.Context,
	server client.Server,
	aasIdentifier string,
	content io.ReadSeeker,
	options *PutThumbnailOptions,
) error {
	digest, err := snapshot.Digest(content)
	if err != nil {
		return err
	}
	return effect.RunNone(server, "aasrepository.PutThumbnail", storedShell(ctx, server, aasIdentifier), func(s client.Server) error {
		return base.PutThumbnail(ctx, s, aasIdentifier, content, options)
	}, func(c *effect.Call, before, after snapshot.State[types.IAssetAdministrationShell]) {
		c.Ensure(onlyTheThumbnailChanged(before.Value, after.Value), "The upload changes at most the default thumbnail of the shell")
		c.Ensure(snapshot.HasDigest(effect.Read(c, storedThumbnail(ctx, server, aasIdentifier)), digest), "The server gives back the uploaded thumbnail")
	})
}

// DeleteThumbnail deletes the thumbnail of the asset of the Asset
// Administration Shell with the given identifier.
//
// Implements DeleteThumbnail_AasRepository: DELETE /shells/{aasIdentifier}/asset-information/thumbnail
//
// The sequential testing client checks that the thumbnail is gone, and that at
// most the default thumbnail of the shell changed.
func DeleteThumbnail(
	ctx context.Context,
	server client.Server,
	aasIdentifier string,
) error {
	return effect.RunNone(server, "aasrepository.DeleteThumbnail", storedShell(ctx, server, aasIdentifier), func(s client.Server) error {
		return base.DeleteThumbnail(ctx, s, aasIdentifier)
	}, func(c *effect.Call, before, after snapshot.State[types.IAssetAdministrationShell]) {
		c.Ensure(onlyTheThumbnailChanged(before.Value, after.Value), "The deletion changes at most the default thumbnail of the shell")
		c.Ensure(!effect.Read(c, storedThumbnail(ctx, server, aasIdentifier)).Exists, "The deleted thumbnail is gone")
	})
}
