// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package aasrepository

import (
	"context"
	"io"

	"github.com/eclipse-aascw/aas-client3.2-golang/aasrepository"
	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/internal/check"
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
	c := check.Begin(ctx, server, "aasrepository.GetAssetInformation")
	c.Identifier("aasIdentifier", aasIdentifier)
	return check.Do(c, func(s client.Server) (types.IAssetInformation, error) {
		return aasrepository.GetAssetInformation(ctx, s, aasIdentifier)
	}, func(x *check.Exchange, got types.IAssetInformation) {
		c.JSON(x)
		c.Verifies("asset information", got)
	})
}

// PutAssetInformation replaces the asset information of the Asset
// Administration Shell with the given identifier.
//
// Implements PutAssetInformation_AasRepository: PUT /shells/{aasIdentifier}/asset-information
func PutAssetInformation(
	ctx context.Context,
	server client.Server,
	aasIdentifier string,
	assetInformation types.IAssetInformation,
) error {
	c := check.Begin(ctx, server, "aasrepository.PutAssetInformation")
	c.Identifier("aasIdentifier", aasIdentifier)
	c.Valid("assetInformation", assetInformation)
	check.Freeze(c, "assetInformation", assetInformation)
	return check.DoNone(c, func(s client.Server) error {
		return aasrepository.PutAssetInformation(ctx, s, aasIdentifier, assetInformation)
	}, nil)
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
	c := check.Begin(ctx, server, "aasrepository.GetThumbnail")
	c.Download()
	c.Identifier("aasIdentifier", aasIdentifier)
	return check.Do(c, func(s client.Server) (*client.Download, error) {
		return aasrepository.GetThumbnail(ctx, s, aasIdentifier)
	}, func(x *check.Exchange, got *client.Download) {
		c.DownloadOf(got.ContentType, "")
	})
}

// PutThumbnailOptions are the optional parameters of [PutThumbnail].
type PutThumbnailOptions = aasrepository.PutThumbnailOptions

// PutThumbnail uploads the thumbnail of the asset of the Asset Administration
// Shell with the given identifier.
//
// The client reads content from its current position to the end, and sends
// it with Content-Length; it records the size before sending anything, and
// checks it again when the request is replayed. The users must not use
// content otherwise during the upload.
//
// Implements PutThumbnail_AasRepository: PUT /shells/{aasIdentifier}/asset-information/thumbnail
func PutThumbnail(
	ctx context.Context,
	server client.Server,
	aasIdentifier string,
	content io.ReadSeeker,
	options *PutThumbnailOptions,
) error {
	c := check.Begin(ctx, server, "aasrepository.PutThumbnail")
	c.Identifier("aasIdentifier", aasIdentifier)
	return check.DoNone(c, func(s client.Server) error {
		return aasrepository.PutThumbnail(ctx, s, aasIdentifier, content, options)
	}, nil)
}

// DeleteThumbnail deletes the thumbnail of the asset of the Asset
// Administration Shell with the given identifier.
//
// Implements DeleteThumbnail_AasRepository: DELETE /shells/{aasIdentifier}/asset-information/thumbnail
func DeleteThumbnail(
	ctx context.Context,
	server client.Server,
	aasIdentifier string,
) error {
	c := check.Begin(ctx, server, "aasrepository.DeleteThumbnail")
	c.Identifier("aasIdentifier", aasIdentifier)
	return check.DoNone(c, func(s client.Server) error {
		return aasrepository.DeleteThumbnail(ctx, s, aasIdentifier)
	}, nil)
}
