// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package submodel

import (
	"context"
	"io"

	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	"github.com/eclipse-aascw/aas-client3.2-golang/submodel"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/internal/check"
)

// GetFileByPath downloads the content of the file or blob element at the
// ID-short path.
//
// The users must close the download. On an error status, the client reads at
// most 1 MiB of the body and gives a [*client.HTTPError] instead.
//
// Implements GetFileByPath: GET /submodel/submodel-elements/{idShortPath}/attachment
func GetFileByPath(
	ctx context.Context,
	server client.Server,
	idShortPath string,
) (*client.Download, error) {
	c := check.Begin(ctx, server, "submodel.GetFileByPath")
	c.Download()
	c.Identifier("idShortPath", idShortPath)
	return check.Do(c, func(s client.Server) (*client.Download, error) {
		return submodel.GetFileByPath(ctx, s, idShortPath)
	}, func(x *check.Exchange, got *client.Download) {
		c.DownloadOf(got.ContentType, "")
	})
}

// PutFileByPathOptions are the optional parameters of [PutFileByPath].
type PutFileByPathOptions = submodel.PutFileByPathOptions

// PutFileByPath uploads the content of the file element at the ID-short
// path.
//
// The client reads content from its current position to the end, and sends
// it with Content-Length; it records the size before sending anything, and
// checks it again when the request is replayed. The users must not use
// content otherwise during the upload.
//
// Implements PutFileByPath: PUT /submodel/submodel-elements/{idShortPath}/attachment
func PutFileByPath(
	ctx context.Context,
	server client.Server,
	idShortPath string,
	content io.ReadSeeker,
	options *PutFileByPathOptions,
) error {
	c := check.Begin(ctx, server, "submodel.PutFileByPath")
	c.Identifier("idShortPath", idShortPath)
	return check.DoNone(c, func(s client.Server) error {
		return submodel.PutFileByPath(ctx, s, idShortPath, content, options)
	}, nil)
}

// DeleteFileByPath deletes the content of the file element at the ID-short
// path.
//
// Implements DeleteFileByPath: DELETE /submodel/submodel-elements/{idShortPath}/attachment
func DeleteFileByPath(
	ctx context.Context,
	server client.Server,
	idShortPath string,
) error {
	c := check.Begin(ctx, server, "submodel.DeleteFileByPath")
	c.Identifier("idShortPath", idShortPath)
	return check.DoNone(c, func(s client.Server) error {
		return submodel.DeleteFileByPath(ctx, s, idShortPath)
	}, nil)
}
