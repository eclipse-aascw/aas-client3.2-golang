// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package aas

import (
	"context"

	"github.com/eclipse-aascw/aas-client3.2-golang/aas"
	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/internal/check"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

// GetAllSubmodelReferencesOptions are the optional parameters of
// [GetAllSubmodelReferences].
type GetAllSubmodelReferencesOptions = aas.GetAllSubmodelReferencesOptions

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
	c := check.Begin(ctx, server, "aas.GetAllSubmodelReferences")
	o := check.Options(options)
	c.Limit(o.Limit)
	return check.Do(c, func(s client.Server) (types.IGetReferencesResult, error) {
		return aas.GetAllSubmodelReferences(ctx, s, options)
	}, func(x *check.Exchange, got types.IGetReferencesResult) {
		c.GotPage(x, o.Limit, len(got.Result()), got)
	})
}

// PostSubmodelReference adds a submodel reference to the Asset
// Administration Shell, and gives it as stored by the server.
//
// Implements PostSubmodelReference: POST /aas/submodel-refs
func PostSubmodelReference(
	ctx context.Context,
	server client.Server,
	submodelReference types.IReference,
) (types.IReference, error) {
	c := check.Begin(ctx, server, "aas.PostSubmodelReference")
	c.Valid("submodelReference", submodelReference)
	check.Freeze(c, "submodelReference", submodelReference)
	return check.Do(c, func(s client.Server) (types.IReference, error) {
		return aas.PostSubmodelReference(ctx, s, submodelReference)
	}, func(x *check.Exchange, got types.IReference) {
		c.JSON(x)
		c.Same("submodel reference", submodelReference, got)
	})
}

// DeleteSubmodelReference removes the reference to the submodel with the
// given identifier from the Asset Administration Shell. The submodel itself
// is not deleted.
//
// Implements DeleteSubmodelReference: DELETE /aas/submodel-refs/{submodelIdentifier}
func DeleteSubmodelReference(
	ctx context.Context,
	server client.Server,
	submodelIdentifier string,
) error {
	c := check.Begin(ctx, server, "aas.DeleteSubmodelReference")
	c.Identifier("submodelIdentifier", submodelIdentifier)
	return check.DoNone(c, func(s client.Server) error {
		return aas.DeleteSubmodelReference(ctx, s, submodelIdentifier)
	}, nil)
}
