// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package aasrepository

import (
	"context"

	"github.com/eclipse-aascw/aas-client3.2-golang/aasrepository"
	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/internal/check"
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
	c := check.Begin(ctx, server, "aasrepository.GetAssetAdministrationShellByID")
	c.Identifier("aasIdentifier", aasIdentifier)
	return check.Do(c, func(s client.Server) (types.IAssetAdministrationShell, error) {
		return aasrepository.GetAssetAdministrationShellByID(ctx, s, aasIdentifier)
	}, func(x *check.Exchange, got types.IAssetAdministrationShell) {
		c.JSON(x)
		c.Verifies("shell", got)
		c.ID("shell", got.ID(), aasIdentifier)
	})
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
	c := check.Begin(ctx, server, "aasrepository.PutAssetAdministrationShellByID")
	c.Identifier("aasIdentifier", aasIdentifier)
	c.Valid("assetAdministrationShell", assetAdministrationShell)
	c.IdentifierOf("assetAdministrationShell", assetAdministrationShell, aasIdentifier)
	check.Freeze(c, "assetAdministrationShell", assetAdministrationShell)
	return check.DoNone(c, func(s client.Server) error {
		return aasrepository.PutAssetAdministrationShellByID(ctx, s, aasIdentifier, assetAdministrationShell)
	}, func(x *check.Exchange) {
		check.BodySameOn201(c, x, "shell", jsonization.AssetAdministrationShellFromJsonable, assetAdministrationShell)
	})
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
	c := check.Begin(ctx, server, "aasrepository.DeleteAssetAdministrationShellByID")
	c.Identifier("aasIdentifier", aasIdentifier)
	return check.DoNone(c, func(s client.Server) error {
		return aasrepository.DeleteAssetAdministrationShellByID(ctx, s, aasIdentifier)
	}, nil)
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
	c := check.Begin(ctx, server, "aasrepository.GetAssetAdministrationShellByIDReference")
	c.Identifier("aasIdentifier", aasIdentifier)
	return check.Do(c, func(s client.Server) (types.IReference, error) {
		return aasrepository.GetAssetAdministrationShellByIDReference(ctx, s, aasIdentifier)
	}, func(x *check.Exchange, got types.IReference) {
		c.JSON(x)
		c.Verifies("reference", got)
		c.ModelReferenceTo(got, types.KeyTypesAssetAdministrationShell, &aasIdentifier)
	})
}

// GetAssetAdministrationShellVersionByIDAndDateOptions are the optional parameters of
// [GetAssetAdministrationShellVersionByIDAndDate].
type GetAssetAdministrationShellVersionByIDAndDateOptions = aasrepository.GetAssetAdministrationShellVersionByIDAndDateOptions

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
	c := check.Begin(ctx, server, "aasrepository.GetAssetAdministrationShellVersionByIDAndDate")
	c.Identifier("aasIdentifier", aasIdentifier)
	return check.Do(c, func(s client.Server) (types.IAssetAdministrationShell, error) {
		return aasrepository.GetAssetAdministrationShellVersionByIDAndDate(ctx, s, aasIdentifier, options)
	}, func(x *check.Exchange, got types.IAssetAdministrationShell) {
		c.JSON(x)
		c.Verifies("shell", got)
		c.ID("shell", got.ID(), aasIdentifier)
	})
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
	c := check.Begin(ctx, server, "aasrepository.GetAssetAdministrationShellByIDSigned")
	c.Identifier("aasIdentifier", aasIdentifier)
	return check.Do(c, func(s client.Server) (string, error) {
		return aasrepository.GetAssetAdministrationShellByIDSigned(ctx, s, aasIdentifier)
	}, func(x *check.Exchange, got string) {
		check.Signed(c, x, got, jsonization.AssetAdministrationShellFromJsonable, aasIdentifier)
	})
}
