// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package aasxfileserver

import (
	"context"
	"io"
	"net/http"

	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	"github.com/eclipse-aascw/aas-client3.2-golang/internal/exchange"
	"github.com/eclipse-aascw/aas-client3.2-golang/internal/jsonbody"
	"github.com/eclipse-aascw/aas-client3.2-golang/internal/query"
	"github.com/eclipse-aascw/aas-core3.2-golang/jsonization"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

// GetAllAASXPackageIDsOptions are the optional parameters of
// [GetAllAASXPackageIDs].
type GetAllAASXPackageIDsOptions struct {
	// AASID selects only the packages which contain the shell with this
	// identifier.
	AASID *string

	// Limit is the maximum number of the descriptions in the page.
	Limit *int

	// Cursor is where to continue the listing from.
	Cursor *string
}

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
	request, err := buildGetAllAASXPackageIDs(ctx, server.BaseURL, options)
	if err != nil {
		return nil, err
	}

	response, err := exchange.Do(server, request)
	if err != nil {
		return nil, err
	}

	return parseGetAllAASXPackageIDs(response)
}

func buildGetAllAASXPackageIDs(
	ctx context.Context, baseURL string, options *GetAllAASXPackageIDsOptions,
) (*http.Request, error) {
	if options == nil {
		options = &GetAllAASXPackageIDsOptions{}
	}

	var q query.Query
	if options.AASID != nil {
		q.Add("aasId", exchange.EncodeID(*options.AASID))
	}
	q = append(q, query.Page(options.Limit, options.Cursor)...)

	return jsonbody.NewRequest(ctx, http.MethodGet, exchange.URL(baseURL, "/packages", q.Encode()), nil)
}

func parseGetAllAASXPackageIDs(response *http.Response) (types.IGetPackageDescriptionsResult, error) {
	if err := exchange.Expect(response, http.StatusOK); err != nil {
		return nil, err
	}
	return jsonbody.ParsePage(response, jsonization.GetPackageDescriptionsResultFromJsonable)
}

// PostAASXPackageOptions are the optional parameters of [PostAASXPackage].
type PostAASXPackageOptions struct {
	// AASIDs are the identifiers of the shells which the package contains;
	// each is sent as a part aasIds of the multipart body.
	AASIDs []string

	// FileName is the name of the file of the package, sent in the multipart
	// body; if nil, the client sends none.
	FileName *string
}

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
	request, err := buildPostAASXPackage(ctx, server.BaseURL, content, options)
	if err != nil {
		return nil, err
	}

	response, err := exchange.Do(server, request)
	if err != nil {
		return nil, err
	}

	return parsePostAASXPackage(response)
}

func buildPostAASXPackage(
	ctx context.Context, baseURL string, content io.ReadSeeker, options *PostAASXPackageOptions,
) (*http.Request, error) {
	if options == nil {
		options = &PostAASXPackageOptions{}
	}
	return newUploadRequest(
		ctx, http.MethodPost, exchange.URL(baseURL, "/packages", ""),
		content, options.AASIDs, options.FileName,
	)
}

func parsePostAASXPackage(response *http.Response) (types.IPackageDescription, error) {
	if err := exchange.Expect(response, http.StatusCreated); err != nil {
		return nil, err
	}
	return jsonbody.Parse(response, jsonization.PackageDescriptionFromJsonable)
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
	request, err := buildGetAASXByPackageID(ctx, server.BaseURL, packageID)
	if err != nil {
		return nil, err
	}

	return exchange.Download(server, request, http.StatusOK)
}

func buildGetAASXByPackageID(
	ctx context.Context, baseURL string, packageID string,
) (*http.Request, error) {
	path, err := packagePath(packageID)
	if err != nil {
		return nil, err
	}
	request, err := http.NewRequestWithContext(
		ctx, http.MethodGet, exchange.URL(baseURL, path, ""), http.NoBody,
	)
	if err != nil {
		return nil, exchange.InvalidArgument("the request can not be built: %v", err)
	}
	request.Header.Set("Accept", "*/*")
	return request, nil
}

// PutAASXByPackageIDOptions are the optional parameters of
// [PutAASXByPackageID].
type PutAASXByPackageIDOptions struct {
	// AASIDs are the identifiers of the shells which the package contains;
	// each is sent as a part aasIds of the multipart body.
	AASIDs []string

	// FileName is the name of the file of the package, sent in the multipart
	// body; if nil, the client sends none.
	FileName *string
}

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
	request, err := buildPutAASXByPackageID(ctx, server.BaseURL, packageID, content, options)
	if err != nil {
		return err
	}

	response, err := exchange.Do(server, request)
	if err != nil {
		return err
	}

	return parsePutAASXByPackageID(response)
}

func buildPutAASXByPackageID(
	ctx context.Context,
	baseURL string,
	packageID string,
	content io.ReadSeeker,
	options *PutAASXByPackageIDOptions,
) (*http.Request, error) {
	if options == nil {
		options = &PutAASXByPackageIDOptions{}
	}
	path, err := packagePath(packageID)
	if err != nil {
		return nil, err
	}
	return newUploadRequest(
		ctx, http.MethodPut, exchange.URL(baseURL, path, ""),
		content, options.AASIDs, options.FileName,
	)
}

func parsePutAASXByPackageID(response *http.Response) error {
	return exchange.Expect(response, http.StatusCreated, http.StatusNoContent)
}

// DeleteAASXByPackageID deletes the AASX package with the given ID.
//
// Implements DeleteAASXByPackageId: DELETE /packages/{packageId}
func DeleteAASXByPackageID(
	ctx context.Context,
	server client.Server,
	packageID string,
) error {
	request, err := buildDeleteAASXByPackageID(ctx, server.BaseURL, packageID)
	if err != nil {
		return err
	}

	response, err := exchange.Do(server, request)
	if err != nil {
		return err
	}

	return parseDeleteAASXByPackageID(response)
}

func buildDeleteAASXByPackageID(
	ctx context.Context, baseURL string, packageID string,
) (*http.Request, error) {
	path, err := packagePath(packageID)
	if err != nil {
		return nil, err
	}
	return jsonbody.NewRequest(ctx, http.MethodDelete, exchange.URL(baseURL, path, ""), nil)
}

func parseDeleteAASXByPackageID(response *http.Response) error {
	return exchange.Expect(response, http.StatusNoContent)
}
