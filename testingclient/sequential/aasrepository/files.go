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
	return base.GetFileByPath(ctx, server, aasIdentifier, submodelIdentifier, idShortPath)
}

// PutFileByPathOptions are the optional parameters of [PutFileByPath].
type PutFileByPathOptions = base.PutFileByPathOptions

// PutFileByPath uploads the content of the file element at the ID-short path.
//
// The client reads content from its current position to the end, and sends
// it with Content-Length; it records the size before sending anything, and
// checks it again when the request is replayed. The users must not use
// content otherwise during the upload.
//
// Implements PutFileByPath_AasRepository: PUT /shells/{aasIdentifier}/submodels/{submodelIdentifier}/submodel-elements/{idShortPath}/attachment
//
// The sequential testing client checks that the server gives back the uploaded
// content, and changes at most the path and the content type of the file element.
// It reads content once more before the upload, and seeks back.
func PutFileByPath(
	ctx context.Context,
	server client.Server,
	aasIdentifier string,
	submodelIdentifier string,
	idShortPath string,
	content io.ReadSeeker,
	options *PutFileByPathOptions,
) error {
	digest, err := snapshot.Digest(content)
	if err != nil {
		return err
	}
	return effect.RunNone(server, "aasrepository.PutFileByPath", storedSubmodel(ctx, server, aasIdentifier, submodelIdentifier), func(s client.Server) error {
		return base.PutFileByPath(ctx, s, aasIdentifier, submodelIdentifier, idShortPath, content, options)
	}, func(c *effect.Call, before, after snapshot.State[types.ISubmodel]) {
		c.Ensure(snapshot.ChangedOnlyIn(before.Value, after.Value, idShortPath, "value", "contentType"),
			"The upload changes at most the path and the content type of the file element")
		c.Ensure(snapshot.HasDigest(effect.Read(c, storedFile(ctx, server, aasIdentifier, submodelIdentifier, idShortPath)), digest), "The server gives back the uploaded content")
	})
}

// DeleteFileByPath deletes the content of the file element at the ID-short
// path.
//
// Implements DeleteFileByPath_AasRepository: DELETE /shells/{aasIdentifier}/submodels/{submodelIdentifier}/submodel-elements/{idShortPath}/attachment
//
// The sequential testing client checks that the file is gone, and that at most the
// path and the content type of the file element changed.
func DeleteFileByPath(
	ctx context.Context,
	server client.Server,
	aasIdentifier string,
	submodelIdentifier string,
	idShortPath string,
) error {
	return effect.RunNone(server, "aasrepository.DeleteFileByPath", storedSubmodel(ctx, server, aasIdentifier, submodelIdentifier), func(s client.Server) error {
		return base.DeleteFileByPath(ctx, s, aasIdentifier, submodelIdentifier, idShortPath)
	}, func(c *effect.Call, before, after snapshot.State[types.ISubmodel]) {
		c.Ensure(snapshot.ChangedOnlyIn(before.Value, after.Value, idShortPath, "value", "contentType"),
			"The deletion changes at most the path and the content type of the file element")
		c.Ensure(!effect.Read(c, storedFile(ctx, server, aasIdentifier, submodelIdentifier, idShortPath)).Exists, "The deleted file is gone")
	})
}
