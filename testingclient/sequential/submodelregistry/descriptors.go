// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package submodelregistry

import (
	"context"

	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/internal/snapshot"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/sequential/internal/effect"
	base "github.com/eclipse-aascw/aas-client3.2-golang/testingclient/submodelregistry"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

// GetAllSubmodelDescriptorsOptions are the optional parameters of
// [GetAllSubmodelDescriptors].
type GetAllSubmodelDescriptorsOptions = base.GetAllSubmodelDescriptorsOptions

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
	return base.GetAllSubmodelDescriptors(ctx, server, options)
}

// PostSubmodelDescriptor registers a submodel with a new descriptor, and
// gives it as stored by the server.
//
// Implements PostSubmodelDescriptor: POST /submodel-descriptors
//
// The sequential testing client checks that the server stores the submodel
// descriptor as sent.
func PostSubmodelDescriptor(
	ctx context.Context,
	server client.Server,
	submodelDescriptor types.ISubmodelDescriptor,
) (types.ISubmodelDescriptor, error) {
	return effect.Run(server, "submodelregistry.PostSubmodelDescriptor", storedDescriptor(ctx, server, effect.ID(submodelDescriptor)), func(s client.Server) (types.ISubmodelDescriptor, error) {
		return base.PostSubmodelDescriptor(ctx, s, submodelDescriptor)
	}, func(c *effect.Call, got types.ISubmodelDescriptor, before, after snapshot.State[types.ISubmodelDescriptor]) {
		c.Ensure(snapshot.Same(submodelDescriptor, after.Value), "The server stores the submodel descriptor as sent")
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
	return base.GetSubmodelDescriptorByID(ctx, server, submodelIdentifier)
}

// PutSubmodelDescriptorByID creates or replaces the submodel descriptor with
// the given identifier.
//
// The server responds with the descriptor if it created it, but the function
// does not parse it, since it is the one which was sent.
//
// Implements PutSubmodelDescriptorById: PUT /submodel-descriptors/{submodelIdentifier}
//
// The sequential testing client checks that the server stores the submodel
// descriptor as sent, and answers 201 exactly if it did not exist before.
func PutSubmodelDescriptorByID(
	ctx context.Context,
	server client.Server,
	submodelIdentifier string,
	submodelDescriptor types.ISubmodelDescriptor,
) error {
	return effect.RunNone(server, "submodelregistry.PutSubmodelDescriptorByID", storedDescriptor(ctx, server, submodelIdentifier), func(s client.Server) error {
		return base.PutSubmodelDescriptorByID(ctx, s, submodelIdentifier, submodelDescriptor)
	}, func(c *effect.Call, before, after snapshot.State[types.ISubmodelDescriptor]) {
		c.Created(before.Exists, "submodel descriptor")
		c.Ensure(snapshot.Same(submodelDescriptor, after.Value), "The server stores the submodel descriptor as sent")
	})
}

// DeleteSubmodelDescriptorByID de-registers the submodel with the given
// identifier by deleting its descriptor.
//
// Implements DeleteSubmodelDescriptorById: DELETE /submodel-descriptors/{submodelIdentifier}
//
// The sequential testing client checks that the submodel descriptor is gone.
func DeleteSubmodelDescriptorByID(
	ctx context.Context,
	server client.Server,
	submodelIdentifier string,
) error {
	return effect.RunNone(server, "submodelregistry.DeleteSubmodelDescriptorByID", storedDescriptor(ctx, server, submodelIdentifier), func(s client.Server) error {
		return base.DeleteSubmodelDescriptorByID(ctx, s, submodelIdentifier)
	}, func(c *effect.Call, before, after snapshot.State[types.ISubmodelDescriptor]) {
		c.Ensure(!after.Exists, "The deleted submodel descriptor is gone")
	})
}
