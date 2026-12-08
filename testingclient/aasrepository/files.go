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
)

// GetFileByPath downloads the content of the file or blob element at the
// ID-short path.
//
// The users must close the download. On an error status, the client reads at
// most 1 MiB of the body and gives a [*client.HTTPError] instead.
//
// Implements GetFileByPath_AasRepository: GET /shells/{aasIdentifier}/submodels/{submodelIdentifier}/submodel-elements/{idShortPath}/attachment
func GetFileByPath(
	ctx context.Context,
	server client.Server,
	aasIdentifier string,
	submodelIdentifier string,
	idShortPath string,
) (*client.Download, error) {
	c := check.Begin(ctx, server, "aasrepository.GetFileByPath")
	c.Download()
	c.Identifier("aasIdentifier", aasIdentifier)
	c.Identifier("submodelIdentifier", submodelIdentifier)
	c.Identifier("idShortPath", idShortPath)
	return check.Do(c, func(s client.Server) (*client.Download, error) {
		return aasrepository.GetFileByPath(ctx, s, aasIdentifier, submodelIdentifier, idShortPath)
	}, func(x *check.Exchange, got *client.Download) {
		c.DownloadOf(got.ContentType, "")
	})
}

// PutFileByPathOptions are the optional parameters of [PutFileByPath].
type PutFileByPathOptions = aasrepository.PutFileByPathOptions

// PutFileByPath uploads the content of the file element at the ID-short path.
//
// The client reads content from its current position to the end, and sends
// it with Content-Length; it records the size before sending anything, and
// checks it again when the request is replayed. The users must not use
// content otherwise during the upload.
//
// Implements PutFileByPath_AasRepository: PUT /shells/{aasIdentifier}/submodels/{submodelIdentifier}/submodel-elements/{idShortPath}/attachment
func PutFileByPath(
	ctx context.Context,
	server client.Server,
	aasIdentifier string,
	submodelIdentifier string,
	idShortPath string,
	content io.ReadSeeker,
	options *PutFileByPathOptions,
) error {
	c := check.Begin(ctx, server, "aasrepository.PutFileByPath")
	c.Identifier("aasIdentifier", aasIdentifier)
	c.Identifier("submodelIdentifier", submodelIdentifier)
	c.Identifier("idShortPath", idShortPath)
	return check.DoNone(c, func(s client.Server) error {
		return aasrepository.PutFileByPath(ctx, s, aasIdentifier, submodelIdentifier, idShortPath, content, options)
	}, nil)
}

// DeleteFileByPath deletes the content of the file element at the ID-short
// path.
//
// Implements DeleteFileByPath_AasRepository: DELETE /shells/{aasIdentifier}/submodels/{submodelIdentifier}/submodel-elements/{idShortPath}/attachment
func DeleteFileByPath(
	ctx context.Context,
	server client.Server,
	aasIdentifier string,
	submodelIdentifier string,
	idShortPath string,
) error {
	c := check.Begin(ctx, server, "aasrepository.DeleteFileByPath")
	c.Identifier("aasIdentifier", aasIdentifier)
	c.Identifier("submodelIdentifier", submodelIdentifier)
	c.Identifier("idShortPath", idShortPath)
	return check.DoNone(c, func(s client.Server) error {
		return aasrepository.DeleteFileByPath(ctx, s, aasIdentifier, submodelIdentifier, idShortPath)
	}, nil)
}
