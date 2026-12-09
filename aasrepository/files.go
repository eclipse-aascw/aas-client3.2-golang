// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package aasrepository

import (
	"context"
	"io"
	"net/http"

	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	"github.com/eclipse-aascw/aas-client3.2-golang/internal/exchange"
	"github.com/eclipse-aascw/aas-client3.2-golang/internal/submodelops"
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
	request, err := buildGetFileByPath(ctx, server.BaseURL, aasIdentifier, submodelIdentifier, idShortPath)
	if err != nil {
		return nil, err
	}

	return submodelops.GetFileByPath(server, request)
}

func buildGetFileByPath(
	ctx context.Context,
	baseURL string,
	aasIdentifier string,
	submodelIdentifier string,
	idShortPath string,
) (*http.Request, error) {
	path, err := submodelPath(aasIdentifier, submodelIdentifier)
	if err != nil {
		return nil, err
	}
	return submodelops.BuildGetFileByPath(ctx, baseURL, path, idShortPath)
}

// PutFileByPathOptions are the optional parameters of [PutFileByPath].
type PutFileByPathOptions struct {
	// FileName is the name of the file, sent in the multipart body; if nil,
	// the client sends none.
	FileName *string

	// ContentType is the content type of the file; if nil, the client sends
	// application/octet-stream.
	ContentType *string
}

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
	request, err := buildPutFileByPath(ctx, server.BaseURL, aasIdentifier, submodelIdentifier, idShortPath, content, options)
	if err != nil {
		return err
	}

	response, err := exchange.Do(server, request)
	if err != nil {
		return err
	}

	return parsePutFileByPath(response)
}

func buildPutFileByPath(
	ctx context.Context,
	baseURL string,
	aasIdentifier string,
	submodelIdentifier string,
	idShortPath string,
	content io.ReadSeeker,
	options *PutFileByPathOptions,
) (*http.Request, error) {
	if options == nil {
		options = &PutFileByPathOptions{}
	}
	path, err := submodelPath(aasIdentifier, submodelIdentifier)
	if err != nil {
		return nil, err
	}
	return submodelops.BuildPutFileByPath(ctx, baseURL, path, idShortPath, content, options.FileName, options.ContentType)
}

func parsePutFileByPath(response *http.Response) error {
	return submodelops.ParsePutFileByPath(response)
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
	request, err := buildDeleteFileByPath(ctx, server.BaseURL, aasIdentifier, submodelIdentifier, idShortPath)
	if err != nil {
		return err
	}

	response, err := exchange.Do(server, request)
	if err != nil {
		return err
	}

	return parseDeleteFileByPath(response)
}

func buildDeleteFileByPath(
	ctx context.Context,
	baseURL string,
	aasIdentifier string,
	submodelIdentifier string,
	idShortPath string,
) (*http.Request, error) {
	path, err := submodelPath(aasIdentifier, submodelIdentifier)
	if err != nil {
		return nil, err
	}
	return submodelops.BuildDeleteFileByPath(ctx, baseURL, path, idShortPath)
}

func parseDeleteFileByPath(response *http.Response) error {
	return submodelops.ParseDeleteFileByPath(response)
}
