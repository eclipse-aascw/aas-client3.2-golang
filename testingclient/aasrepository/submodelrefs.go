// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package aasrepository

import (
	"context"

	"github.com/eclipse-aascw/aas-client3.2-golang/aasrepository"
	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/internal/check"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

// GetAllSubmodelReferencesOptions are the optional parameters of
// [GetAllSubmodelReferences].
type GetAllSubmodelReferencesOptions = aasrepository.GetAllSubmodelReferencesOptions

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
	c := check.Begin(ctx, server, "aasrepository.GetAllSubmodelReferences")
	o := check.Options(options)
	c.Identifier("aasIdentifier", aasIdentifier)
	c.Limit(o.Limit)
	return check.Do(c, func(s client.Server) (types.IGetReferencesResult, error) {
		return aasrepository.GetAllSubmodelReferences(ctx, s, aasIdentifier, options)
	}, func(x *check.Exchange, got types.IGetReferencesResult) {
		c.GotPage(x, o.Limit, len(got.Result()), got)
	})
}

// PostSubmodelReference adds a submodel reference to the Asset
// Administration Shell with the given identifier, and gives it as stored by
// the server.
//
// Implements PostSubmodelReference_AasRepository: POST /shells/{aasIdentifier}/submodel-refs
func PostSubmodelReference(
	ctx context.Context,
	server client.Server,
	aasIdentifier string,
	submodelReference types.IReference,
) (types.IReference, error) {
	c := check.Begin(ctx, server, "aasrepository.PostSubmodelReference")
	c.Identifier("aasIdentifier", aasIdentifier)
	c.Valid("submodelReference", submodelReference)
	check.Freeze(c, "submodelReference", submodelReference)
	return check.Do(c, func(s client.Server) (types.IReference, error) {
		return aasrepository.PostSubmodelReference(ctx, s, aasIdentifier, submodelReference)
	}, func(x *check.Exchange, got types.IReference) {
		c.JSON(x)
		c.Same("submodel reference", submodelReference, got)
	})
}

// DeleteSubmodelReference removes the reference to the submodel from the
// Asset Administration Shell; the submodel itself is not deleted.
//
// Implements DeleteSubmodelReference_AasRepository: DELETE /shells/{aasIdentifier}/submodel-refs/{submodelIdentifier}
func DeleteSubmodelReference(
	ctx context.Context,
	server client.Server,
	aasIdentifier string,
	submodelIdentifier string,
) error {
	c := check.Begin(ctx, server, "aasrepository.DeleteSubmodelReference")
	c.Identifier("aasIdentifier", aasIdentifier)
	c.Identifier("submodelIdentifier", submodelIdentifier)
	return check.DoNone(c, func(s client.Server) error {
		return aasrepository.DeleteSubmodelReference(ctx, s, aasIdentifier, submodelIdentifier)
	}, nil)
}
