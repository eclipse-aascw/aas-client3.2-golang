// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package aasregistry

import (
	"context"

	"github.com/eclipse-aascw/aas-client3.2-golang/aasregistry"
	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/internal/check"
	"github.com/eclipse-aascw/aas-core3.2-golang/jsonization"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

// GetAllSubmodelDescriptorsThroughSuperpathOptions are the optional
// parameters of [GetAllSubmodelDescriptorsThroughSuperpath].
type GetAllSubmodelDescriptorsThroughSuperpathOptions = aasregistry.GetAllSubmodelDescriptorsThroughSuperpathOptions

// GetAllSubmodelDescriptorsThroughSuperpath lists a page of the submodel
// descriptors in the descriptor of the Asset Administration Shell.
//
// Follow the pages with [client.All].
//
// Implements GetAllSubmodelDescriptorsThroughSuperpath: GET /shell-descriptors/{aasIdentifier}/submodel-descriptors
func GetAllSubmodelDescriptorsThroughSuperpath(
	ctx context.Context,
	server client.Server,
	aasIdentifier string,
	options *GetAllSubmodelDescriptorsThroughSuperpathOptions,
) (types.IGetSubmodelDescriptorsResult, error) {
	c := check.Begin(ctx, server, "aasregistry.GetAllSubmodelDescriptorsThroughSuperpath")
	o := check.Options(options)
	c.Identifier("aasIdentifier", aasIdentifier)
	c.Limit(o.Limit)
	return check.Do(c, func(s client.Server) (types.IGetSubmodelDescriptorsResult, error) {
		return aasregistry.GetAllSubmodelDescriptorsThroughSuperpath(ctx, s, aasIdentifier, options)
	}, func(x *check.Exchange, got types.IGetSubmodelDescriptorsResult) {
		c.GotPage(x, o.Limit, len(got.Result()), got)
	})
}

// PostSubmodelDescriptorThroughSuperpath adds a new submodel descriptor to
// the descriptor of the Asset Administration Shell, and gives it as stored by
// the server.
//
// Implements PostSubmodelDescriptor-ThroughSuperpath: POST /shell-descriptors/{aasIdentifier}/submodel-descriptors
func PostSubmodelDescriptorThroughSuperpath(
	ctx context.Context,
	server client.Server,
	aasIdentifier string,
	submodelDescriptor types.ISubmodelDescriptor,
) (types.ISubmodelDescriptor, error) {
	c := check.Begin(ctx, server, "aasregistry.PostSubmodelDescriptorThroughSuperpath")
	c.Identifier("aasIdentifier", aasIdentifier)
	c.Valid("submodelDescriptor", submodelDescriptor)
	check.Freeze(c, "submodelDescriptor", submodelDescriptor)
	return check.Do(c, func(s client.Server) (types.ISubmodelDescriptor, error) {
		return aasregistry.PostSubmodelDescriptorThroughSuperpath(ctx, s, aasIdentifier, submodelDescriptor)
	}, func(x *check.Exchange, got types.ISubmodelDescriptor) {
		c.JSON(x)
		c.Verifies("descriptor", got)
		c.Same("descriptor", submodelDescriptor, got)
	})
}

// GetSubmodelDescriptorByIDThroughSuperpath gets the submodel descriptor with
// the given identifier in the descriptor of the Asset Administration Shell.
//
// Implements GetSubmodelDescriptorByIdThroughSuperpath: GET /shell-descriptors/{aasIdentifier}/submodel-descriptors/{submodelIdentifier}
func GetSubmodelDescriptorByIDThroughSuperpath(
	ctx context.Context,
	server client.Server,
	aasIdentifier string,
	submodelIdentifier string,
) (types.ISubmodelDescriptor, error) {
	c := check.Begin(ctx, server, "aasregistry.GetSubmodelDescriptorByIDThroughSuperpath")
	c.Identifier("aasIdentifier", aasIdentifier)
	c.Identifier("submodelIdentifier", submodelIdentifier)
	return check.Do(c, func(s client.Server) (types.ISubmodelDescriptor, error) {
		return aasregistry.GetSubmodelDescriptorByIDThroughSuperpath(ctx, s, aasIdentifier, submodelIdentifier)
	}, func(x *check.Exchange, got types.ISubmodelDescriptor) {
		c.JSON(x)
		c.Verifies("descriptor", got)
		c.ID("descriptor", got.ID(), submodelIdentifier)
	})
}

// PutSubmodelDescriptorByIDThroughSuperpath creates or replaces the submodel
// descriptor with the given identifier in the descriptor of the Asset
// Administration Shell.
//
// The server responds with the descriptor if it created it, but the function
// does not parse it, since it is the one which was sent.
//
// Implements PutSubmodelDescriptorByIdThroughSuperpath: PUT /shell-descriptors/{aasIdentifier}/submodel-descriptors/{submodelIdentifier}
func PutSubmodelDescriptorByIDThroughSuperpath(
	ctx context.Context,
	server client.Server,
	aasIdentifier string,
	submodelIdentifier string,
	submodelDescriptor types.ISubmodelDescriptor,
) error {
	c := check.Begin(ctx, server, "aasregistry.PutSubmodelDescriptorByIDThroughSuperpath")
	c.Identifier("aasIdentifier", aasIdentifier)
	c.Identifier("submodelIdentifier", submodelIdentifier)
	c.Valid("submodelDescriptor", submodelDescriptor)
	c.IdentifierOf("submodelDescriptor", submodelDescriptor, submodelIdentifier)
	check.Freeze(c, "submodelDescriptor", submodelDescriptor)
	return check.DoNone(c, func(s client.Server) error {
		return aasregistry.PutSubmodelDescriptorByIDThroughSuperpath(ctx, s, aasIdentifier, submodelIdentifier, submodelDescriptor)
	}, func(x *check.Exchange) {
		check.BodySameOn201(c, x, "descriptor", jsonization.SubmodelDescriptorFromJsonable, submodelDescriptor)
	})
}

// DeleteSubmodelDescriptorByIDThroughSuperpath deletes the submodel
// descriptor with the given identifier in the descriptor of the Asset
// Administration Shell.
//
// Implements DeleteSubmodelDescriptorByIdThroughSuperpath: DELETE /shell-descriptors/{aasIdentifier}/submodel-descriptors/{submodelIdentifier}
func DeleteSubmodelDescriptorByIDThroughSuperpath(
	ctx context.Context,
	server client.Server,
	aasIdentifier string,
	submodelIdentifier string,
) error {
	c := check.Begin(ctx, server, "aasregistry.DeleteSubmodelDescriptorByIDThroughSuperpath")
	c.Identifier("aasIdentifier", aasIdentifier)
	c.Identifier("submodelIdentifier", submodelIdentifier)
	return check.DoNone(c, func(s client.Server) error {
		return aasregistry.DeleteSubmodelDescriptorByIDThroughSuperpath(ctx, s, aasIdentifier, submodelIdentifier)
	}, nil)
}
