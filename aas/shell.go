// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package aas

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

// GetAssetAdministrationShell gets the Asset Administration Shell.
//
// Implements GetAssetAdministrationShell: GET /aas
func GetAssetAdministrationShell(
	ctx context.Context,
	server client.Server,
) (types.IAssetAdministrationShell, error) {
	request, err := buildGetAssetAdministrationShell(ctx, server.BaseURL)
	if err != nil {
		return nil, err
	}

	response, err := exchange.Do(server, request)
	if err != nil {
		return nil, err
	}

	return parseGetAssetAdministrationShell(response)
}

func buildGetAssetAdministrationShell(ctx context.Context, baseURL string) (*http.Request, error) {
	return jsonbody.NewRequest(ctx, http.MethodGet, exchange.URL(baseURL, shellPath, ""), nil)
}

func parseGetAssetAdministrationShell(response *http.Response) (types.IAssetAdministrationShell, error) {
	if err := exchange.Expect(response, http.StatusOK); err != nil {
		return nil, err
	}
	return jsonbody.Parse(response, jsonization.AssetAdministrationShellFromJsonable)
}

// PutAssetAdministrationShell creates or replaces the Asset Administration
// Shell.
//
// Implements PutAssetAdministrationShell: PUT /aas
func PutAssetAdministrationShell(
	ctx context.Context,
	server client.Server,
	assetAdministrationShell types.IAssetAdministrationShell,
) error {
	request, err := buildPutAssetAdministrationShell(ctx, server.BaseURL, assetAdministrationShell)
	if err != nil {
		return err
	}

	response, err := exchange.Do(server, request)
	if err != nil {
		return err
	}

	return parsePutAssetAdministrationShell(response)
}

func buildPutAssetAdministrationShell(
	ctx context.Context, baseURL string, assetAdministrationShell types.IAssetAdministrationShell,
) (*http.Request, error) {
	if assetAdministrationShell == nil {
		return nil, exchange.InvalidArgument("expected an Asset Administration Shell, but got nil")
	}
	return jsonbody.NewInstanceRequest(
		ctx, http.MethodPut, exchange.URL(baseURL, shellPath, ""), assetAdministrationShell,
	)
}

// parsePutAssetAdministrationShell parses the response of
// PutAssetAdministrationShell.
//
// The server responds with 201 and the shell if it created the shell, or with
// 204 if it updated an existing one. The shell is not parsed, since it is the
// one which the users sent.
func parsePutAssetAdministrationShell(response *http.Response) error {
	return exchange.Expect(response, http.StatusCreated, http.StatusNoContent)
}

// GetAssetAdministrationShellReference gets a reference to the Asset
// Administration Shell.
//
// Implements GetAssetAdministrationShell-Reference: GET /aas/$reference
func GetAssetAdministrationShellReference(
	ctx context.Context,
	server client.Server,
) (types.IReference, error) {
	request, err := buildGetAssetAdministrationShellReference(ctx, server.BaseURL)
	if err != nil {
		return nil, err
	}

	response, err := exchange.Do(server, request)
	if err != nil {
		return nil, err
	}

	return parseGetAssetAdministrationShellReference(response)
}

func buildGetAssetAdministrationShellReference(ctx context.Context, baseURL string) (*http.Request, error) {
	return jsonbody.NewRequest(
		ctx, http.MethodGet, exchange.URL(baseURL, shellPath+"/$reference", ""), nil,
	)
}

func parseGetAssetAdministrationShellReference(response *http.Response) (types.IReference, error) {
	if err := exchange.Expect(response, http.StatusOK); err != nil {
		return nil, err
	}
	return jsonbody.Parse(response, jsonization.ReferenceFromJsonable)
}

// GetAssetInformation gets the asset information of the Asset Administration
// Shell.
//
// Implements GetAssetInformation: GET /aas/asset-information
func GetAssetInformation(
	ctx context.Context,
	server client.Server,
) (types.IAssetInformation, error) {
	request, err := buildGetAssetInformation(ctx, server.BaseURL)
	if err != nil {
		return nil, err
	}

	response, err := exchange.Do(server, request)
	if err != nil {
		return nil, err
	}

	return parseGetAssetInformation(response)
}

func buildGetAssetInformation(ctx context.Context, baseURL string) (*http.Request, error) {
	return jsonbody.NewRequest(
		ctx, http.MethodGet, exchange.URL(baseURL, shellPath+"/asset-information", ""), nil,
	)
}

func parseGetAssetInformation(response *http.Response) (types.IAssetInformation, error) {
	if err := exchange.Expect(response, http.StatusOK); err != nil {
		return nil, err
	}
	return jsonbody.Parse(response, jsonization.AssetInformationFromJsonable)
}

// PutAssetInformation replaces the asset information of the Asset
// Administration Shell.
//
// Implements PutAssetInformation: PUT /aas/asset-information
func PutAssetInformation(
	ctx context.Context,
	server client.Server,
	assetInformation types.IAssetInformation,
) error {
	request, err := buildPutAssetInformation(ctx, server.BaseURL, assetInformation)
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
	ctx context.Context, baseURL string, assetInformation types.IAssetInformation,
) (*http.Request, error) {
	if assetInformation == nil {
		return nil, exchange.InvalidArgument("expected the asset information, but got nil")
	}
	return jsonbody.NewInstanceRequest(
		ctx, http.MethodPut, exchange.URL(baseURL, shellPath+"/asset-information", ""), assetInformation,
	)
}

func parsePutAssetInformation(response *http.Response) error {
	return exchange.Expect(response, http.StatusNoContent)
}

// GetThumbnail downloads the thumbnail of the asset of the Asset
// Administration Shell.
//
// The users must close the download. On an error status, the client reads at
// most 1 MiB of the body and gives a [*client.HTTPError] instead; an error
// matching [client.ErrNotFound] means that there is no such shell, or that it
// has no thumbnail. If the thumbnail refers to an external resource, the
// server may redirect to it, which the *http.Client of the server follows by
// its own policy.
//
// Implements GetThumbnail: GET /aas/asset-information/thumbnail
func GetThumbnail(
	ctx context.Context,
	server client.Server,
) (*client.Download, error) {
	request, err := buildGetThumbnail(ctx, server.BaseURL)
	if err != nil {
		return nil, err
	}

	return exchange.Download(server, request, http.StatusOK)
}

// buildGetThumbnail builds the request of GetThumbnail. It accepts anything,
// since the servers give the content type of the thumbnail, and the errors in
// JSON.
func buildGetThumbnail(ctx context.Context, baseURL string) (*http.Request, error) {
	request, err := http.NewRequestWithContext(
		ctx, http.MethodGet, exchange.URL(baseURL, thumbnailPath, ""), http.NoBody,
	)
	if err != nil {
		return nil, exchange.InvalidArgument("the request can not be built: %v", err)
	}
	request.Header.Set("Accept", "*/*")
	return request, nil
}

// PutThumbnailOptions are the optional parameters of [PutThumbnail].
type PutThumbnailOptions struct {
	// FileName is the name of the file, such as thumbnail.png, sent in the
	// multipart body; if nil, the client sends none.
	FileName *string

	// ContentType is the content type of the thumbnail, such as image/png; if
	// nil, the client sends application/octet-stream. The servers may take it
	// as the new content type of the thumbnail.
	ContentType *string
}

// PutThumbnail uploads the thumbnail of the asset of the Asset Administration
// Shell.
//
// The client reads content from its current position to the end, and sends
// it with Content-Length; it records the size before sending anything, and
// checks it again when the request is replayed. The users must not use
// content otherwise during the upload.
//
// Implements PutThumbnail: PUT /aas/asset-information/thumbnail
func PutThumbnail(
	ctx context.Context,
	server client.Server,
	content io.ReadSeeker,
	options *PutThumbnailOptions,
) error {
	request, err := buildPutThumbnail(ctx, server.BaseURL, content, options)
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
	ctx context.Context, baseURL string, content io.ReadSeeker, options *PutThumbnailOptions,
) (*http.Request, error) {
	if options == nil {
		options = &PutThumbnailOptions{}
	}
	return multipart.NewRequest(
		ctx, http.MethodPut, exchange.URL(baseURL, thumbnailPath, ""),
		multipart.File{Content: content, FileName: options.FileName, ContentType: options.ContentType},
	)
}

func parsePutThumbnail(response *http.Response) error {
	return exchange.Expect(response, http.StatusNoContent)
}

// DeleteThumbnail deletes the thumbnail of the asset of the Asset
// Administration Shell.
//
// Implements DeleteThumbnail: DELETE /aas/asset-information/thumbnail
func DeleteThumbnail(
	ctx context.Context,
	server client.Server,
) error {
	request, err := buildDeleteThumbnail(ctx, server.BaseURL)
	if err != nil {
		return err
	}

	response, err := exchange.Do(server, request)
	if err != nil {
		return err
	}

	return parseDeleteThumbnail(response)
}

func buildDeleteThumbnail(ctx context.Context, baseURL string) (*http.Request, error) {
	return jsonbody.NewRequest(ctx, http.MethodDelete, exchange.URL(baseURL, thumbnailPath, ""), nil)
}

// parseDeleteThumbnail parses the response of DeleteThumbnail. The OpenAPI
// gives 204, and still 200 as deprecated.
func parseDeleteThumbnail(response *http.Response) error {
	return exchange.Expect(response, http.StatusOK, http.StatusNoContent)
}
