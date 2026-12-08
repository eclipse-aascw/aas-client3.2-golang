// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package aas

import (
	"context"

	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	base "github.com/eclipse-aascw/aas-client3.2-golang/testingclient/aas"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/internal/snapshot"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/sequential/internal/effect"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

// GetAllSubmodelReferencesOptions are the optional parameters of
// [GetAllSubmodelReferences].
type GetAllSubmodelReferencesOptions = base.GetAllSubmodelReferencesOptions

// GetAllSubmodelReferences lists a page of the submodel references of the
// Asset Administration Shell.
//
// This is not to be confused with
// [submodelrepository.GetAllSubmodelsReference], which lists a reference for
// each submodel in a repository. Follow the pages with [client.All].
//
// Implements GetAllSubmodelReferences: GET /aas/submodel-refs
func GetAllSubmodelReferences(
	ctx context.Context,
	server client.Server,
	options *GetAllSubmodelReferencesOptions,
) (types.IGetReferencesResult, error) {
	return base.GetAllSubmodelReferences(ctx, server, options)
}

// PostSubmodelReference adds a submodel reference to the Asset
// Administration Shell, and gives it as stored by the server.
//
// Implements PostSubmodelReference: POST /aas/submodel-refs
//
// The sequential testing client checks that the server adds the reference, and
// leaves the rest of the shell as it was.
func PostSubmodelReference(
	ctx context.Context,
	server client.Server,
	submodelReference types.IReference,
) (types.IReference, error) {
	return effect.Run(server, "aas.PostSubmodelReference", storedShell(ctx, server), func(s client.Server) (types.IReference, error) {
		return base.PostSubmodelReference(ctx, s, submodelReference)
	}, func(c *effect.Call, got types.IReference, before, after snapshot.State[types.IAssetAdministrationShell]) {
		c.Ensure(snapshot.ReferenceAdded(before.Value, after.Value, submodelReference),
			"The server adds the reference, and leaves the rest of the shell as it was")
	})
}

// DeleteSubmodelReference removes the reference to the submodel with the
// given identifier from the Asset Administration Shell. The submodel itself
// is not deleted.
//
// Implements DeleteSubmodelReference: DELETE /aas/submodel-refs/{submodelIdentifier}
//
// The sequential testing client checks that the server removes the references to
// the submodel, and leaves the rest of the shell as it was.
func DeleteSubmodelReference(
	ctx context.Context,
	server client.Server,
	submodelIdentifier string,
) error {
	return effect.RunNone(server, "aas.DeleteSubmodelReference", storedShell(ctx, server), func(s client.Server) error {
		return base.DeleteSubmodelReference(ctx, s, submodelIdentifier)
	}, func(c *effect.Call, before, after snapshot.State[types.IAssetAdministrationShell]) {
		c.Ensure(snapshot.ReferenceRemoved(before.Value, after.Value, submodelIdentifier),
			"The server removes the references to the submodel, and leaves the rest of the shell as it was")
	})
}
