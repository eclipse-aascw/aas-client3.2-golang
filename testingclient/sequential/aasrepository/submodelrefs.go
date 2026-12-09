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

// GetAllSubmodelReferencesOptions are the optional parameters of
// [GetAllSubmodelReferences].
type GetAllSubmodelReferencesOptions = base.GetAllSubmodelReferencesOptions

// GetAllSubmodelReferences lists a page of the submodel references of the
// Asset Administration Shell with the given identifier.
//
// This is not to be confused with
// submodelrepository.GetAllSubmodelsReference, which lists a reference for
// each submodel in a repository. Follow the pages with [client.All].
//
// Implements GetAllSubmodelReferences_AasRepository: GET /shells/{aasIdentifier}/submodel-refs
func GetAllSubmodelReferences(
	ctx context.Context,
	server client.Server,
	aasIdentifier string,
	options *GetAllSubmodelReferencesOptions,
) (types.IGetReferencesResult, error) {
	return base.GetAllSubmodelReferences(ctx, server, aasIdentifier, options)
}

// PostSubmodelReference adds a submodel reference to the Asset
// Administration Shell with the given identifier, and gives it as stored by
// the server.
//
// Implements PostSubmodelReference_AasRepository: POST /shells/{aasIdentifier}/submodel-refs
//
// The sequential testing client checks that the server adds the reference, and
// leaves the rest of the shell as it was.
func PostSubmodelReference(
	ctx context.Context,
	server client.Server,
	aasIdentifier string,
	submodelReference types.IReference,
) (types.IReference, error) {
	return effect.Run(server, "aasrepository.PostSubmodelReference", storedShell(ctx, server, aasIdentifier), func(s client.Server) (types.IReference, error) {
		return base.PostSubmodelReference(ctx, s, aasIdentifier, submodelReference)
	}, func(c *effect.Call, got types.IReference, before, after snapshot.State[types.IAssetAdministrationShell]) {
		c.Ensure(snapshot.ReferenceAdded(before.Value, after.Value, submodelReference),
			"The server adds the reference, and leaves the rest of the shell as it was")
	})
}

// DeleteSubmodelReference removes the reference to the submodel from the
// Asset Administration Shell; the submodel itself is not deleted.
//
// Implements DeleteSubmodelReference_AasRepository: DELETE /shells/{aasIdentifier}/submodel-refs/{submodelIdentifier}
//
// The sequential testing client checks that the server removes the references to
// the submodel, and leaves the rest of the shell as it was.
func DeleteSubmodelReference(
	ctx context.Context,
	server client.Server,
	aasIdentifier string,
	submodelIdentifier string,
) error {
	return effect.RunNone(server, "aasrepository.DeleteSubmodelReference", storedShell(ctx, server, aasIdentifier), func(s client.Server) error {
		return base.DeleteSubmodelReference(ctx, s, aasIdentifier, submodelIdentifier)
	}, func(c *effect.Call, before, after snapshot.State[types.IAssetAdministrationShell]) {
		c.Ensure(snapshot.ReferenceRemoved(before.Value, after.Value, submodelIdentifier),
			"The server removes the references to the submodel, and leaves the rest of the shell as it was")
	})
}
