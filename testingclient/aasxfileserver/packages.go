// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package aasxfileserver

import (
	"context"
	"io"
	"slices"

	"github.com/eclipse-aascw/aas-client3.2-golang/aasxfileserver"
	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/internal/check"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

// GetAllAASXPackageIDsOptions are the optional parameters of
// [GetAllAASXPackageIDs].
type GetAllAASXPackageIDsOptions = aasxfileserver.GetAllAASXPackageIDsOptions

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
	c := check.Begin(ctx, server, "aasxfileserver.GetAllAASXPackageIDs")
	o := check.Options(options)
	if o.AASID != nil {
		c.Identifiers("options.AASID", *o.AASID)
	}
	c.Limit(o.Limit)
	return check.Do(c, func(s client.Server) (types.IGetPackageDescriptionsResult, error) {
		return aasxfileserver.GetAllAASXPackageIDs(ctx, s, options)
	}, func(x *check.Exchange, got types.IGetPackageDescriptionsResult) {
		c.GotPage(x, o.Limit, len(got.Result()), got)
		for _, description := range got.Result() {
			if o.AASID != nil && description.AASIDs() != nil {
				c.Ensure(slices.Contains(description.AASIDs(), *o.AASID), "every package must contain the requested shell %q", *o.AASID)
			}
		}
	})
}

// PostAASXPackageOptions are the optional parameters of [PostAASXPackage].
type PostAASXPackageOptions = aasxfileserver.PostAASXPackageOptions

// PostAASXPackage uploads a new AASX package, and gives its description with
// the ID which the server assigned.
//
// The client reads content from its current position to the end, and sends
// it with Content-Length and the content type [ContentType]; it records the
// size before sending anything, and checks it again when the request is
// replayed. The users must not use content otherwise during the upload.
//
// Implements PostAASXPackage: POST /packages
func PostAASXPackage(
	ctx context.Context,
	server client.Server,
	content io.ReadSeeker,
	options *PostAASXPackageOptions,
) (types.IPackageDescription, error) {
	c := check.Begin(ctx, server, "aasxfileserver.PostAASXPackage")
	o := check.Options(options)
	c.Identifiers("options.AASIDs", o.AASIDs...)
	return check.Do(c, func(s client.Server) (types.IPackageDescription, error) {
		return aasxfileserver.PostAASXPackage(ctx, s, content, options)
	}, func(x *check.Exchange, got types.IPackageDescription) {
		c.JSON(x)
		c.Verifies("package description", got)
		c.Ensure(got.PackageID() != "", "the server must assign an ID to the new package")
		c.Ensure(o.AASIDs == nil || check.SameItems(o.AASIDs, got.AASIDs()),
			"the package description must list the shells %q, but lists %q", o.AASIDs, got.AASIDs())
	})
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
	c := check.Begin(ctx, server, "aasxfileserver.GetAASXByPackageID")
	c.Download()
	c.Identifier("packageID", packageID)
	return check.Do(c, func(s client.Server) (*client.Download, error) {
		return aasxfileserver.GetAASXByPackageID(ctx, s, packageID)
	}, func(x *check.Exchange, got *client.Download) {
		c.DownloadOf(got.ContentType, aasxfileserver.ContentType)
	})
}

// PutAASXByPackageIDOptions are the optional parameters of
// [PutAASXByPackageID].
type PutAASXByPackageIDOptions = aasxfileserver.PutAASXByPackageIDOptions

// PutAASXByPackageID creates or replaces the AASX package with the given ID.
//
// See [PostAASXPackage] for how the content is sent. The server responds
// with 201 if it created the package, and with 204 if it replaced an existing
// one; the client accepts both, and does not parse the description, since
// the users gave both the ID and the shells.
//
// Implements PutAASXByPackageId: PUT /packages/{packageId}
func PutAASXByPackageID(
	ctx context.Context,
	server client.Server,
	packageID string,
	content io.ReadSeeker,
	options *PutAASXByPackageIDOptions,
) error {
	c := check.Begin(ctx, server, "aasxfileserver.PutAASXByPackageID")
	o := check.Options(options)
	c.Identifier("packageID", packageID)
	c.Identifiers("options.AASIDs", o.AASIDs...)
	return check.DoNone(c, func(s client.Server) error {
		return aasxfileserver.PutAASXByPackageID(ctx, s, packageID, content, options)
	}, nil)
}

// DeleteAASXByPackageID deletes the AASX package with the given ID.
//
// Implements DeleteAASXByPackageId: DELETE /packages/{packageId}
func DeleteAASXByPackageID(
	ctx context.Context,
	server client.Server,
	packageID string,
) error {
	c := check.Begin(ctx, server, "aasxfileserver.DeleteAASXByPackageID")
	c.Identifier("packageID", packageID)
	return check.DoNone(c, func(s client.Server) error {
		return aasxfileserver.DeleteAASXByPackageID(ctx, s, packageID)
	}, nil)
}
