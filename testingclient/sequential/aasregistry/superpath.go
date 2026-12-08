// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package aasregistry

import (
	"context"

	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	base "github.com/eclipse-aascw/aas-client3.2-golang/testingclient/aasregistry"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/internal/snapshot"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/sequential/internal/effect"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

// GetAllSubmodelDescriptorsThroughSuperpathOptions are the optional
// parameters of [GetAllSubmodelDescriptorsThroughSuperpath].
type GetAllSubmodelDescriptorsThroughSuperpathOptions = base.GetAllSubmodelDescriptorsThroughSuperpathOptions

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
	return base.GetAllSubmodelDescriptorsThroughSuperpath(ctx, server, aasIdentifier, options)
}

// PostSubmodelDescriptorThroughSuperpath adds a new submodel descriptor to
// the descriptor of the Asset Administration Shell, and gives it as stored by
// the server.
//
// Implements PostSubmodelDescriptor-ThroughSuperpath: POST /shell-descriptors/{aasIdentifier}/submodel-descriptors
//
// The sequential testing client checks that the server stores the submodel
// descriptor as sent.
func PostSubmodelDescriptorThroughSuperpath(
	ctx context.Context,
	server client.Server,
	aasIdentifier string,
	submodelDescriptor types.ISubmodelDescriptor,
) (types.ISubmodelDescriptor, error) {
	return effect.Run(server, "aasregistry.PostSubmodelDescriptorThroughSuperpath", storedSubmodelDescriptor(ctx, server, aasIdentifier, effect.ID(submodelDescriptor)), func(s client.Server) (types.ISubmodelDescriptor, error) {
		return base.PostSubmodelDescriptorThroughSuperpath(ctx, s, aasIdentifier, submodelDescriptor)
	}, func(c *effect.Call, got types.ISubmodelDescriptor, before, after snapshot.State[types.ISubmodelDescriptor]) {
		c.Ensure(snapshot.Same(submodelDescriptor, after.Value), "The server stores the submodel descriptor as sent")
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
	return base.GetSubmodelDescriptorByIDThroughSuperpath(ctx, server, aasIdentifier, submodelIdentifier)
}

// PutSubmodelDescriptorByIDThroughSuperpath creates or replaces the submodel
// descriptor with the given identifier in the descriptor of the Asset
// Administration Shell.
//
// The server responds with the descriptor if it created it, but the function
// does not parse it, since it is the one which was sent.
//
// Implements PutSubmodelDescriptorByIdThroughSuperpath: PUT /shell-descriptors/{aasIdentifier}/submodel-descriptors/{submodelIdentifier}
//
// The sequential testing client checks that the server stores the submodel
// descriptor as sent, and answers 201 exactly if it did not exist before.
func PutSubmodelDescriptorByIDThroughSuperpath(
	ctx context.Context,
	server client.Server,
	aasIdentifier string,
	submodelIdentifier string,
	submodelDescriptor types.ISubmodelDescriptor,
) error {
	return effect.RunNone(server, "aasregistry.PutSubmodelDescriptorByIDThroughSuperpath", storedSubmodelDescriptor(ctx, server, aasIdentifier, submodelIdentifier), func(s client.Server) error {
		return base.PutSubmodelDescriptorByIDThroughSuperpath(ctx, s, aasIdentifier, submodelIdentifier, submodelDescriptor)
	}, func(c *effect.Call, before, after snapshot.State[types.ISubmodelDescriptor]) {
		c.Created(before.Exists, "submodel descriptor")
		c.Ensure(snapshot.Same(submodelDescriptor, after.Value), "The server stores the submodel descriptor as sent")
	})
}

// DeleteSubmodelDescriptorByIDThroughSuperpath deletes the submodel
// descriptor with the given identifier in the descriptor of the Asset
// Administration Shell.
//
// Implements DeleteSubmodelDescriptorByIdThroughSuperpath: DELETE /shell-descriptors/{aasIdentifier}/submodel-descriptors/{submodelIdentifier}
//
// The sequential testing client checks that the submodel descriptor is gone.
func DeleteSubmodelDescriptorByIDThroughSuperpath(
	ctx context.Context,
	server client.Server,
	aasIdentifier string,
	submodelIdentifier string,
) error {
	return effect.RunNone(server, "aasregistry.DeleteSubmodelDescriptorByIDThroughSuperpath", storedSubmodelDescriptor(ctx, server, aasIdentifier, submodelIdentifier), func(s client.Server) error {
		return base.DeleteSubmodelDescriptorByIDThroughSuperpath(ctx, s, aasIdentifier, submodelIdentifier)
	}, func(c *effect.Call, before, after snapshot.State[types.ISubmodelDescriptor]) {
		c.Ensure(!after.Exists, "The deleted submodel descriptor is gone")
	})
}
