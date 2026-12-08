// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package aasxfileserver

import (
	"context"
	"io"

	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	base "github.com/eclipse-aascw/aas-client3.2-golang/testingclient/aasxfileserver"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/internal/snapshot"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/sequential/internal/effect"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

// GetAllAASXPackageIDsOptions are the optional parameters of
// [GetAllAASXPackageIDs].
type GetAllAASXPackageIDsOptions = base.GetAllAASXPackageIDsOptions

// GetAllAASXPackageIDs lists a page of the descriptions of the AASX packages
// on the server.
//
// A description gives the ID of a package, and the identifiers of the shells
// which it contains. Follow the pages with [client.All].
//
// Implements GetAllAASXPackageIds: GET /packages
func GetAllAASXPackageIDs(
	ctx context.Context,
	server client.Server,
	options *GetAllAASXPackageIDsOptions,
) (types.IGetPackageDescriptionsResult, error) {
	return base.GetAllAASXPackageIDs(ctx, server, options)
}

// PostAASXPackageOptions are the optional parameters of [PostAASXPackage].
type PostAASXPackageOptions = base.PostAASXPackageOptions

// PostAASXPackage uploads a new AASX package, and gives its description with
// the ID which the server assigned.
//
// The client reads content from its current position to the end, and sends
// it with Content-Length and the content type [ContentType]; it records the
// size before sending anything, and checks it again when the request is
// replayed. The users must not use content otherwise during the upload.
//
// Implements PostAASXPackage: POST /packages
//
// The sequential testing client checks that the server gives back the uploaded
// package. The identifier of the new package is known only after the call, so
// a rejected upload is not checked for an effect. It reads content once more
// before the upload, and seeks back.
func PostAASXPackage(
	ctx context.Context,
	server client.Server,
	content io.ReadSeeker,
	options *PostAASXPackageOptions,
) (types.IPackageDescription, error) {
	digest, err := snapshot.Digest(content)
	if err != nil {
		return nil, err
	}
	got, err := base.PostAASXPackage(ctx, server, content, options)
	if err != nil {
		return nil, err
	}
	c := effect.Begin("aasxfileserver.PostAASXPackage")
	c.Ensure(snapshot.HasDigest(effect.Read(c, storedPackage(ctx, server, got.PackageID())), digest),
		"The server gives back the uploaded package")
	if err := c.Result(); err != nil {
		return nil, err
	}
	return got, nil
}

// GetAASXByPackageID downloads the AASX package with the given ID.
//
// The users must close the download. On an error status, the client reads at
// most 1 MiB of the body and gives a [*client.HTTPError] instead.
//
// Implements GetAASXByPackageId: GET /packages/{packageId}
func GetAASXByPackageID(
	ctx context.Context,
	server client.Server,
	packageID string,
) (*client.Download, error) {
	return base.GetAASXByPackageID(ctx, server, packageID)
}

// PutAASXByPackageIDOptions are the optional parameters of
// [PutAASXByPackageID].
type PutAASXByPackageIDOptions = base.PutAASXByPackageIDOptions

// PutAASXByPackageID creates or replaces the AASX package with the given ID.
//
// See [PostAASXPackage] for how the content is sent. The server responds
// with 201 if it created the package, and with 204 if it replaced an existing
// one; the client accepts both, and does not parse the description, since
// the users gave both the ID and the shells.
//
// Implements PutAASXByPackageId: PUT /packages/{packageId}
//
// The sequential testing client checks that the server gives back the uploaded
// package, and answers 201 exactly if the package did not exist before. It reads
// content once more before the upload, and seeks back.
func PutAASXByPackageID(
	ctx context.Context,
	server client.Server,
	packageID string,
	content io.ReadSeeker,
	options *PutAASXByPackageIDOptions,
) error {
	digest, err := snapshot.Digest(content)
	if err != nil {
		return err
	}
	return effect.RunNone(server, "aasxfileserver.PutAASXByPackageID", storedPackage(ctx, server, packageID), func(s client.Server) error {
		return base.PutAASXByPackageID(ctx, s, packageID, content, options)
	}, func(c *effect.Call, before, after snapshot.State[[]byte]) {
		c.Created(before.Exists, "package")
		c.Ensure(snapshot.HasDigest(after, digest), "The server gives back the uploaded package")
	})
}

// DeleteAASXByPackageID deletes the AASX package with the given ID.
//
// Implements DeleteAASXByPackageId: DELETE /packages/{packageId}
//
// The sequential testing client checks that the package is gone.
func DeleteAASXByPackageID(
	ctx context.Context,
	server client.Server,
	packageID string,
) error {
	return effect.RunNone(server, "aasxfileserver.DeleteAASXByPackageID", storedPackage(ctx, server, packageID), func(s client.Server) error {
		return base.DeleteAASXByPackageID(ctx, s, packageID)
	}, func(c *effect.Call, before, after snapshot.State[[]byte]) {
		c.Ensure(!after.Exists, "The deleted package is gone")
	})
}
