// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package submodelregistry

import (
	"context"

	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	"github.com/eclipse-aascw/aas-client3.2-golang/submodelregistry"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/internal/check"
	"github.com/eclipse-aascw/aas-core3.2-golang/jsonization"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

// GetAllSubmodelDescriptorsOptions are the optional parameters of
// [GetAllSubmodelDescriptors].
type GetAllSubmodelDescriptorsOptions = submodelregistry.GetAllSubmodelDescriptorsOptions

// GetAllSubmodelDescriptors lists a page of the submodel descriptors in the
// registry.
//
// Follow the pages with [client.All].
//
// Implements GetAllSubmodelDescriptors: GET /submodel-descriptors
func GetAllSubmodelDescriptors(
	ctx context.Context,
	server client.Server,
	options *GetAllSubmodelDescriptorsOptions,
) (types.IGetSubmodelDescriptorsResult, error) {
	c := check.Begin(ctx, server, "submodelregistry.GetAllSubmodelDescriptors")
	o := check.Options(options)
	c.Limit(o.Limit)
	return check.Do(c, func(s client.Server) (types.IGetSubmodelDescriptorsResult, error) {
		return submodelregistry.GetAllSubmodelDescriptors(ctx, s, options)
	}, func(x *check.Exchange, got types.IGetSubmodelDescriptorsResult) {
		c.GotPage(x, o.Limit, len(got.Result()), got)
	})
}

// PostSubmodelDescriptor registers a submodel with a new descriptor, and
// gives it as stored by the server.
//
// Implements PostSubmodelDescriptor: POST /submodel-descriptors
func PostSubmodelDescriptor(
	ctx context.Context,
	server client.Server,
	submodelDescriptor types.ISubmodelDescriptor,
) (types.ISubmodelDescriptor, error) {
	c := check.Begin(ctx, server, "submodelregistry.PostSubmodelDescriptor")
	c.Valid("submodelDescriptor", submodelDescriptor)
	check.Freeze(c, "submodelDescriptor", submodelDescriptor)
	return check.Do(c, func(s client.Server) (types.ISubmodelDescriptor, error) {
		return submodelregistry.PostSubmodelDescriptor(ctx, s, submodelDescriptor)
	}, func(x *check.Exchange, got types.ISubmodelDescriptor) {
		c.JSON(x)
		c.Verifies("descriptor", got)
		c.Same("descriptor", submodelDescriptor, got)
	})
}

// GetSubmodelDescriptorByID gets the submodel descriptor with the given
// identifier.
//
// Implements GetSubmodelDescriptorById: GET /submodel-descriptors/{submodelIdentifier}
func GetSubmodelDescriptorByID(
	ctx context.Context,
	server client.Server,
	submodelIdentifier string,
) (types.ISubmodelDescriptor, error) {
	c := check.Begin(ctx, server, "submodelregistry.GetSubmodelDescriptorByID")
	c.Identifier("submodelIdentifier", submodelIdentifier)
	return check.Do(c, func(s client.Server) (types.ISubmodelDescriptor, error) {
		return submodelregistry.GetSubmodelDescriptorByID(ctx, s, submodelIdentifier)
	}, func(x *check.Exchange, got types.ISubmodelDescriptor) {
		c.JSON(x)
		c.Verifies("descriptor", got)
		c.ID("descriptor", got.ID(), submodelIdentifier)
	})
}

// PutSubmodelDescriptorByID creates or replaces the submodel descriptor with
// the given identifier.
//
// The server responds with the descriptor if it created it, but the function
// does not parse it, since it is the one which was sent.
//
// Implements PutSubmodelDescriptorById: PUT /submodel-descriptors/{submodelIdentifier}
func PutSubmodelDescriptorByID(
	ctx context.Context,
	server client.Server,
	submodelIdentifier string,
	submodelDescriptor types.ISubmodelDescriptor,
) error {
	c := check.Begin(ctx, server, "submodelregistry.PutSubmodelDescriptorByID")
	c.Identifier("submodelIdentifier", submodelIdentifier)
	c.Valid("submodelDescriptor", submodelDescriptor)
	c.IdentifierOf("submodelDescriptor", submodelDescriptor, submodelIdentifier)
	check.Freeze(c, "submodelDescriptor", submodelDescriptor)
	return check.DoNone(c, func(s client.Server) error {
		return submodelregistry.PutSubmodelDescriptorByID(ctx, s, submodelIdentifier, submodelDescriptor)
	}, func(x *check.Exchange) {
		check.BodySameOn201(c, x, "descriptor", jsonization.SubmodelDescriptorFromJsonable, submodelDescriptor)
	})
}

// DeleteSubmodelDescriptorByID de-registers the submodel with the given
// identifier by deleting its descriptor.
//
// Implements DeleteSubmodelDescriptorById: DELETE /submodel-descriptors/{submodelIdentifier}
func DeleteSubmodelDescriptorByID(
	ctx context.Context,
	server client.Server,
	submodelIdentifier string,
) error {
	c := check.Begin(ctx, server, "submodelregistry.DeleteSubmodelDescriptorByID")
	c.Identifier("submodelIdentifier", submodelIdentifier)
	return check.DoNone(c, func(s client.Server) error {
		return submodelregistry.DeleteSubmodelDescriptorByID(ctx, s, submodelIdentifier)
	}, nil)
}
