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
)

// GetFileByPath downloads the content of the file or blob element at the
// ID-short path.
//
// The users must close the download. On an error status, the client reads at
// most 1 MiB of the body and gives a [*client.HTTPError] instead.
//
// Implements GetFileByPath_AAS: GET /aas/submodels/{submodelIdentifier}/submodel-elements/{idShortPath}/attachment
func GetFileByPath(
	ctx context.Context,
	server client.Server,
	submodelIdentifier string,
	idShortPath string,
) (*client.Download, error) {
	c := check.Begin(ctx, server, "aas.GetFileByPath")
	c.Download()
	c.Identifier("submodelIdentifier", submodelIdentifier)
	c.Identifier("idShortPath", idShortPath)
	return check.Do(c, func(s client.Server) (*client.Download, error) {
		return aas.GetFileByPath(ctx, s, submodelIdentifier, idShortPath)
	}, func(x *check.Exchange, got *client.Download) {
		c.DownloadOf(got.ContentType, "")
	})
}

// PutFileByPathOptions are the optional parameters of [PutFileByPath].
type PutFileByPathOptions = aas.PutFileByPathOptions

// PutFileByPath uploads the content of the file element at the ID-short
// path.
//
// The client reads content from its current position to the end, and sends
// it with Content-Length; it records the size before sending anything, and
// checks it again when the request is replayed. The users must not use
// content otherwise during the upload.
//
// Implements PutFileByPath_AAS: PUT /aas/submodels/{submodelIdentifier}/submodel-elements/{idShortPath}/attachment
func PutFileByPath(
	ctx context.Context,
	server client.Server,
	submodelIdentifier string,
	idShortPath string,
	content io.ReadSeeker,
	options *PutFileByPathOptions,
) error {
	c := check.Begin(ctx, server, "aas.PutFileByPath")
	c.Identifier("submodelIdentifier", submodelIdentifier)
	c.Identifier("idShortPath", idShortPath)
	return check.DoNone(c, func(s client.Server) error {
		return aas.PutFileByPath(ctx, s, submodelIdentifier, idShortPath, content, options)
	}, nil)
}

// DeleteFileByPath deletes the content of the file element at the ID-short
// path.
//
// Implements DeleteFileByPath_AAS: DELETE /aas/submodels/{submodelIdentifier}/submodel-elements/{idShortPath}/attachment
func DeleteFileByPath(
	ctx context.Context,
	server client.Server,
	submodelIdentifier string,
	idShortPath string,
) error {
	c := check.Begin(ctx, server, "aas.DeleteFileByPath")
	c.Identifier("submodelIdentifier", submodelIdentifier)
	c.Identifier("idShortPath", idShortPath)
	return check.DoNone(c, func(s client.Server) error {
		return aas.DeleteFileByPath(ctx, s, submodelIdentifier, idShortPath)
	}, nil)
}
