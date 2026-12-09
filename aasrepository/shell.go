// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package aasrepository

import (
	"context"
	"net/http"
	"time"

	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	"github.com/eclipse-aascw/aas-client3.2-golang/internal/exchange"
	"github.com/eclipse-aascw/aas-client3.2-golang/internal/jsonbody"
	"github.com/eclipse-aascw/aas-client3.2-golang/internal/query"
	"github.com/eclipse-aascw/aas-client3.2-golang/internal/signed"
	"github.com/eclipse-aascw/aas-core3.2-golang/jsonization"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

// GetAssetAdministrationShellByID gets the Asset Administration Shell with
// the given identifier.
//
// Implements GetAssetAdministrationShellById: GET /shells/{aasIdentifier}
func GetAssetAdministrationShellByID(
	ctx context.Context,
	server client.Server,
	aasIdentifier string,
) (types.IAssetAdministrationShell, error) {
	request, err := buildGetAssetAdministrationShellByID(ctx, server.BaseURL, aasIdentifier)
	if err != nil {
		return nil, err
	}

	response, err := exchange.Do(server, request)
	if err != nil {
		return nil, err
	}

	return parseGetAssetAdministrationShellByID(response)
}

func buildGetAssetAdministrationShellByID(
	ctx context.Context,
	baseURL string,
	aasIdentifier string,
) (*http.Request, error) {
	path, err := shellPath(aasIdentifier)
	if err != nil {
		return nil, err
	}
	return jsonbody.NewRequest(ctx, http.MethodGet, exchange.URL(baseURL, path, ""), nil)
}

func parseGetAssetAdministrationShellByID(response *http.Response) (types.IAssetAdministrationShell, error) {
	if err := exchange.Expect(response, http.StatusOK); err != nil {
		return nil, err
	}
	return jsonbody.Parse(response, jsonization.AssetAdministrationShellFromJsonable)
}

// PutAssetAdministrationShellByID replaces the Asset Administration Shell
// with the given identifier, or creates it if there is none.
//
// Implements PutAssetAdministrationShellById: PUT /shells/{aasIdentifier}
func PutAssetAdministrationShellByID(
	ctx context.Context,
	server client.Server,
	aasIdentifier string,
	assetAdministrationShell types.IAssetAdministrationShell,
) error {
	request, err := buildPutAssetAdministrationShellByID(ctx, server.BaseURL, aasIdentifier, assetAdministrationShell)
	if err != nil {
		return err
	}

	response, err := exchange.Do(server, request)
	if err != nil {
		return err
	}

	return parsePutAssetAdministrationShellByID(response)
}

func buildPutAssetAdministrationShellByID(
	ctx context.Context,
	baseURL string,
	aasIdentifier string,
	assetAdministrationShell types.IAssetAdministrationShell,
) (*http.Request, error) {
	if assetAdministrationShell == nil {
		return nil, exchange.InvalidArgument("expected an Asset Administration Shell, but got nil")
	}
	path, err := shellPath(aasIdentifier)
	if err != nil {
		return nil, err
	}
	return jsonbody.NewInstanceRequest(ctx, http.MethodPut, exchange.URL(baseURL, path, ""), assetAdministrationShell)
}

func parsePutAssetAdministrationShellByID(response *http.Response) error {
	// The server responds with 201 and the shell if it created the shell, or
	// with 204 if it updated an existing one. The shell is not parsed, since it
	// is the one which the users sent.
	return exchange.Expect(response, http.StatusCreated, http.StatusNoContent)
}

// DeleteAssetAdministrationShellByID deletes the Asset Administration Shell
// with the given identifier.
//
// Implements DeleteAssetAdministrationShellById: DELETE /shells/{aasIdentifier}
func DeleteAssetAdministrationShellByID(
	ctx context.Context,
	server client.Server,
	aasIdentifier string,
) error {
	request, err := buildDeleteAssetAdministrationShellByID(ctx, server.BaseURL, aasIdentifier)
	if err != nil {
		return err
	}

	response, err := exchange.Do(server, request)
	if err != nil {
		return err
	}

	return parseDeleteAssetAdministrationShellByID(response)
}

func buildDeleteAssetAdministrationShellByID(
	ctx context.Context,
	baseURL string,
	aasIdentifier string,
) (*http.Request, error) {
	path, err := shellPath(aasIdentifier)
	if err != nil {
		return nil, err
	}
	return jsonbody.NewRequest(ctx, http.MethodDelete, exchange.URL(baseURL, path, ""), nil)
}

func parseDeleteAssetAdministrationShellByID(response *http.Response) error {
	return exchange.Expect(response, http.StatusNoContent)
}

// GetAssetAdministrationShellByIDReference gets a reference to the Asset
// Administration Shell with the given identifier.
//
// Implements GetAssetAdministrationShellById-Reference_AasRepository: GET /shells/{aasIdentifier}/$reference
func GetAssetAdministrationShellByIDReference(
	ctx context.Context,
	server client.Server,
	aasIdentifier string,
) (types.IReference, error) {
	request, err := buildGetAssetAdministrationShellByIDReference(ctx, server.BaseURL, aasIdentifier)
	if err != nil {
		return nil, err
	}

	response, err := exchange.Do(server, request)
	if err != nil {
		return nil, err
	}

	return parseGetAssetAdministrationShellByIDReference(response)
}

func buildGetAssetAdministrationShellByIDReference(
	ctx context.Context,
	baseURL string,
	aasIdentifier string,
) (*http.Request, error) {
	path, err := shellPath(aasIdentifier)
	if err != nil {
		return nil, err
	}
	return jsonbody.NewRequest(ctx, http.MethodGet, exchange.URL(baseURL, path+"/$reference", ""), nil)
}

func parseGetAssetAdministrationShellByIDReference(response *http.Response) (types.IReference, error) {
	if err := exchange.Expect(response, http.StatusOK); err != nil {
		return nil, err
	}
	return jsonbody.Parse(response, jsonization.ReferenceFromJsonable)
}

// GetAssetAdministrationShellVersionByIDAndDateOptions are the optional parameters of
// [GetAssetAdministrationShellVersionByIDAndDate].
type GetAssetAdministrationShellVersionByIDAndDateOptions struct {
	// Date is the point in time; if nil, the server gives the latest version.
	Date *time.Time
}

// GetAssetAdministrationShellVersionByIDAndDate gets the version of the Asset
// Administration Shell which was valid at the given point in time.
//
// The version is not the attribute version of the administrative
// information, but the state of the shell as stored by the server; which
// changes make a new version is up to the server. An error matching
// [client.ErrNotFound] means that there was no such shell at that point in
// time.
//
// Implements GetAssetAdministrationShellVersionByIdAndDate: GET /shells/{aasIdentifier}/$history
func GetAssetAdministrationShellVersionByIDAndDate(
	ctx context.Context,
	server client.Server,
	aasIdentifier string,
	options *GetAssetAdministrationShellVersionByIDAndDateOptions,
) (types.IAssetAdministrationShell, error) {
	request, err := buildGetAssetAdministrationShellVersionByIDAndDate(ctx, server.BaseURL, aasIdentifier, options)
	if err != nil {
		return nil, err
	}

	response, err := exchange.Do(server, request)
	if err != nil {
		return nil, err
	}

	return parseGetAssetAdministrationShellVersionByIDAndDate(response)
}

func buildGetAssetAdministrationShellVersionByIDAndDate(
	ctx context.Context,
	baseURL string,
	aasIdentifier string,
	options *GetAssetAdministrationShellVersionByIDAndDateOptions,
) (*http.Request, error) {
	if options == nil {
		options = &GetAssetAdministrationShellVersionByIDAndDateOptions{}
	}
	path, err := shellPath(aasIdentifier)
	if err != nil {
		return nil, err
	}
	return jsonbody.NewRequest(ctx, http.MethodGet, exchange.URL(baseURL, path+"/$history", query.Date(options.Date).Encode()), nil)
}

func parseGetAssetAdministrationShellVersionByIDAndDate(response *http.Response) (types.IAssetAdministrationShell, error) {
	if err := exchange.Expect(response, http.StatusOK); err != nil {
		return nil, err
	}
	return jsonbody.Parse(response, jsonization.AssetAdministrationShellFromJsonable)
}

// GetAssetAdministrationShellByIDSigned gets the Asset Administration Shell
// with the given identifier, signed by the server.
//
// The shell is the payload of a JSON Web Signature (JWS, RFC 7515), signed
// with RS256, with the certificate chain of the signing key in the header
// x5c. The client gives the JWS in the compact serialization and does not
// verify the signature, since only the users know which certificates they
// trust. Verify it with a JWS library, and parse the verified payload with
// jsonization.AssetAdministrationShellFromJsonable.
//
// Implements GetAssetAdministrationShellByIdSigned: GET /shells/{aasIdentifier}/$signed
func GetAssetAdministrationShellByIDSigned(
	ctx context.Context,
	server client.Server,
	aasIdentifier string,
) (string, error) {
	request, err := buildGetAssetAdministrationShellByIDSigned(ctx, server.BaseURL, aasIdentifier)
	if err != nil {
		return "", err
	}

	response, err := exchange.Do(server, request)
	if err != nil {
		return "", err
	}

	return parseGetAssetAdministrationShellByIDSigned(response)
}

func buildGetAssetAdministrationShellByIDSigned(
	ctx context.Context,
	baseURL string,
	aasIdentifier string,
) (*http.Request, error) {
	path, err := shellPath(aasIdentifier)
	if err != nil {
		return nil, err
	}
	return signed.NewRequest(ctx, exchange.URL(baseURL, path+"/$signed", ""))
}

func parseGetAssetAdministrationShellByIDSigned(response *http.Response) (string, error) {
	return signed.Parse(response)
}
