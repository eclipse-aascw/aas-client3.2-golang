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
	"github.com/eclipse-aascw/aas-client3.2-golang/internal/jsonbody"
	"github.com/eclipse-aascw/aas-client3.2-golang/internal/multipart"
	"github.com/eclipse-aascw/aas-core3.2-golang/jsonization"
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
	request, err := buildGetAssetInformation(ctx, server.BaseURL, aasIdentifier)
	if err != nil {
		return nil, err
	}

	response, err := exchange.Do(server, request)
	if err != nil {
		return nil, err
	}

	return parseGetAssetInformation(response)
}

func buildGetAssetInformation(
	ctx context.Context,
	baseURL string,
	aasIdentifier string,
) (*http.Request, error) {
	path, err := shellPath(aasIdentifier)
	if err != nil {
		return nil, err
	}
	return jsonbody.NewRequest(ctx, http.MethodGet, exchange.URL(baseURL, path+"/asset-information", ""), nil)
}

func parseGetAssetInformation(response *http.Response) (types.IAssetInformation, error) {
	if err := exchange.Expect(response, http.StatusOK); err != nil {
		return nil, err
	}
	return jsonbody.Parse(response, jsonization.AssetInformationFromJsonable)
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
	request, err := buildPutAssetInformation(ctx, server.BaseURL, aasIdentifier, assetInformation)
	if err != nil {
		return err
	}

	response, err := exchange.Do(server, request)
	if err != nil {
		return err
	}

	return parsePutAssetInformation(response)
}

func buildPutAssetInformation(
	ctx context.Context,
	baseURL string,
	aasIdentifier string,
	assetInformation types.IAssetInformation,
) (*http.Request, error) {
	if assetInformation == nil {
		return nil, exchange.InvalidArgument("expected the asset information, but got nil")
	}
	path, err := shellPath(aasIdentifier)
	if err != nil {
		return nil, err
	}
	return jsonbody.NewInstanceRequest(ctx, http.MethodPut, exchange.URL(baseURL, path+"/asset-information", ""), assetInformation)
}

func parsePutAssetInformation(response *http.Response) error {
	return exchange.Expect(response, http.StatusNoContent)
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
	request, err := buildGetThumbnail(ctx, server.BaseURL, aasIdentifier)
	if err != nil {
		return nil, err
	}

	return exchange.Download(server, request, http.StatusOK)
}

func buildGetThumbnail(
	ctx context.Context,
	baseURL string,
	aasIdentifier string,
) (*http.Request, error) {
	path, err := thumbnailPath(aasIdentifier)
	if err != nil {
		return nil, err
	}
	request, err := http.NewRequestWithContext(
		ctx, http.MethodGet, exchange.URL(baseURL, path, ""), http.NoBody,
	)
	if err != nil {
		return nil, exchange.InvalidArgument("the request can not be built: %v", err)
	}
	// The servers give the content type of the thumbnail, and the errors in JSON.
	request.Header.Set("Accept", "*/*")
	return request, nil
}

// PutThumbnailOptions are the optional parameters of [PutThumbnail].
type PutThumbnailOptions struct {
	// FileName is the name of the file, sent in the multipart body; if nil,
	// the client sends none.
	FileName *string

	// ContentType is the content type of the thumbnail, such as image/png; if
	// nil, the client sends application/octet-stream.
	ContentType *string
}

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
	request, err := buildPutThumbnail(ctx, server.BaseURL, aasIdentifier, content, options)
	if err != nil {
		return err
	}

	response, err := exchange.Do(server, request)
	if err != nil {
		return err
	}

	return parsePutThumbnail(response)
}

func buildPutThumbnail(
	ctx context.Context,
	baseURL string,
	aasIdentifier string,
	content io.ReadSeeker,
	options *PutThumbnailOptions,
) (*http.Request, error) {
	if options == nil {
		options = &PutThumbnailOptions{}
	}
	path, err := thumbnailPath(aasIdentifier)
	if err != nil {
		return nil, err
	}
	return multipart.NewRequest(
		ctx, http.MethodPut, exchange.URL(baseURL, path, ""),
		multipart.File{Content: content, FileName: options.FileName, ContentType: options.ContentType},
	)
}

func parsePutThumbnail(response *http.Response) error {
	return exchange.Expect(response, http.StatusNoContent)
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
	request, err := buildDeleteThumbnail(ctx, server.BaseURL, aasIdentifier)
	if err != nil {
		return err
	}

	response, err := exchange.Do(server, request)
	if err != nil {
		return err
	}

	return parseDeleteThumbnail(response)
}

func buildDeleteThumbnail(
	ctx context.Context,
	baseURL string,
	aasIdentifier string,
) (*http.Request, error) {
	path, err := thumbnailPath(aasIdentifier)
	if err != nil {
		return nil, err
	}
	return jsonbody.NewRequest(ctx, http.MethodDelete, exchange.URL(baseURL, path, ""), nil)
}

func parseDeleteThumbnail(response *http.Response) error {
	// The OpenAPI gives 204, and still 200 as deprecated.
	return exchange.Expect(response, http.StatusOK, http.StatusNoContent)
}
