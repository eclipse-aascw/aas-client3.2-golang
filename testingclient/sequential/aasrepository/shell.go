// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package aasrepository

import (
	"context"

	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	base "github.com/eclipse-aascw/aas-client3.2-golang/testingclient/aasrepository"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/internal/snapshot"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/sequential/internal/effect"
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
	return base.GetAssetAdministrationShellByID(ctx, server, aasIdentifier)
}

// PutAssetAdministrationShellByID replaces the Asset Administration Shell
// with the given identifier, or creates it if there is none.
//
// Implements PutAssetAdministrationShellById: PUT /shells/{aasIdentifier}
//
// The sequential testing client checks that the server stores the shell as sent,
// and answers 201 exactly if the shell did not exist before.
func PutAssetAdministrationShellByID(
	ctx context.Context,
	server client.Server,
	aasIdentifier string,
	assetAdministrationShell types.IAssetAdministrationShell,
) error {
	return effect.RunNone(server, "aasrepository.PutAssetAdministrationShellByID", storedShell(ctx, server, aasIdentifier), func(s client.Server) error {
		return base.PutAssetAdministrationShellByID(ctx, s, aasIdentifier, assetAdministrationShell)
	}, func(c *effect.Call, before, after snapshot.State[types.IAssetAdministrationShell]) {
		c.Created(before.Exists, "shell")
		c.Ensure(snapshot.Same(assetAdministrationShell, after.Value), "The server stores the shell as sent")
	})
}

// DeleteAssetAdministrationShellByID deletes the Asset Administration Shell
// with the given identifier.
//
// Implements DeleteAssetAdministrationShellById: DELETE /shells/{aasIdentifier}
//
// The sequential testing client checks that the shell is gone.
func DeleteAssetAdministrationShellByID(
	ctx context.Context,
	server client.Server,
	aasIdentifier string,
) error {
	return effect.RunNone(server, "aasrepository.DeleteAssetAdministrationShellByID", storedShell(ctx, server, aasIdentifier), func(s client.Server) error {
		return base.DeleteAssetAdministrationShellByID(ctx, s, aasIdentifier)
	}, func(c *effect.Call, before, after snapshot.State[types.IAssetAdministrationShell]) {
		c.Ensure(!after.Exists, "The deleted shell is gone")
	})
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
	return base.GetAssetAdministrationShellByIDReference(ctx, server, aasIdentifier)
}

// GetAssetAdministrationShellVersionByIDAndDateOptions are the optional parameters of
// [GetAssetAdministrationShellVersionByIDAndDate].
type GetAssetAdministrationShellVersionByIDAndDateOptions = base.GetAssetAdministrationShellVersionByIDAndDateOptions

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
	return base.GetAssetAdministrationShellVersionByIDAndDate(ctx, server, aasIdentifier, options)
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
	return base.GetAssetAdministrationShellByIDSigned(ctx, server, aasIdentifier)
}
