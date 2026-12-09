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

// GetAllAssetAdministrationShellDescriptorsOptions are the optional
// parameters of [GetAllAssetAdministrationShellDescriptors].
type GetAllAssetAdministrationShellDescriptorsOptions = base.GetAllAssetAdministrationShellDescriptorsOptions

// GetAllAssetAdministrationShellDescriptors lists a page of the descriptors
// of the Asset Administration Shells in the registry.
//
// The filters are combined with "and". Follow the pages with [client.All].
//
// Implements GetAllAssetAdministrationShellDescriptors: GET /shell-descriptors
func GetAllAssetAdministrationShellDescriptors(
	ctx context.Context,
	server client.Server,
	options *GetAllAssetAdministrationShellDescriptorsOptions,
) (types.IGetAssetAdministrationShellDescriptorsResult, error) {
	return base.GetAllAssetAdministrationShellDescriptors(ctx, server, options)
}

// PostAssetAdministrationShellDescriptor registers an Asset Administration
// Shell with a new descriptor, and gives it as stored by the server.
//
// Implements PostAssetAdministrationShellDescriptor: POST /shell-descriptors
//
// The sequential testing client checks that the server stores the shell
// descriptor as sent.
func PostAssetAdministrationShellDescriptor(
	ctx context.Context,
	server client.Server,
	assetAdministrationShellDescriptor types.IAssetAdministrationShellDescriptor,
) (types.IAssetAdministrationShellDescriptor, error) {
	return effect.Run(server, "aasregistry.PostAssetAdministrationShellDescriptor", storedShellDescriptor(ctx, server, effect.ID(assetAdministrationShellDescriptor)), func(s client.Server) (types.IAssetAdministrationShellDescriptor, error) {
		return base.PostAssetAdministrationShellDescriptor(ctx, s, assetAdministrationShellDescriptor)
	}, func(c *effect.Call, got types.IAssetAdministrationShellDescriptor, before, after snapshot.State[types.IAssetAdministrationShellDescriptor]) {
		c.Ensure(snapshot.Same(assetAdministrationShellDescriptor, after.Value), "The server stores the shell descriptor as sent")
	})
}

// GetAssetAdministrationShellDescriptorByID gets the descriptor of the Asset
// Administration Shell with the given identifier.
//
// Implements GetAssetAdministrationShellDescriptorById: GET /shell-descriptors/{aasIdentifier}
func GetAssetAdministrationShellDescriptorByID(
	ctx context.Context,
	server client.Server,
	aasIdentifier string,
) (types.IAssetAdministrationShellDescriptor, error) {
	return base.GetAssetAdministrationShellDescriptorByID(ctx, server, aasIdentifier)
}

// PutAssetAdministrationShellDescriptorByID creates or replaces the
// descriptor of the Asset Administration Shell with the given identifier.
//
// The server responds with the descriptor if it created it, but the function
// does not parse it, since it is the one which was sent.
//
// Implements PutAssetAdministrationShellDescriptorById: PUT /shell-descriptors/{aasIdentifier}
//
// The sequential testing client checks that the server stores the shell
// descriptor as sent, and answers 201 exactly if it did not exist before.
func PutAssetAdministrationShellDescriptorByID(
	ctx context.Context,
	server client.Server,
	aasIdentifier string,
	assetAdministrationShellDescriptor types.IAssetAdministrationShellDescriptor,
) error {
	return effect.RunNone(server, "aasregistry.PutAssetAdministrationShellDescriptorByID", storedShellDescriptor(ctx, server, aasIdentifier), func(s client.Server) error {
		return base.PutAssetAdministrationShellDescriptorByID(ctx, s, aasIdentifier, assetAdministrationShellDescriptor)
	}, func(c *effect.Call, before, after snapshot.State[types.IAssetAdministrationShellDescriptor]) {
		c.Created(before.Exists, "shell descriptor")
		c.Ensure(snapshot.Same(assetAdministrationShellDescriptor, after.Value), "The server stores the shell descriptor as sent")
	})
}

// DeleteAssetAdministrationShellDescriptorByID de-registers the Asset
// Administration Shell with the given identifier by deleting its descriptor.
//
// Implements DeleteAssetAdministrationShellDescriptorById: DELETE /shell-descriptors/{aasIdentifier}
//
// The sequential testing client checks that the shell descriptor is gone.
func DeleteAssetAdministrationShellDescriptorByID(
	ctx context.Context,
	server client.Server,
	aasIdentifier string,
) error {
	return effect.RunNone(server, "aasregistry.DeleteAssetAdministrationShellDescriptorByID", storedShellDescriptor(ctx, server, aasIdentifier), func(s client.Server) error {
		return base.DeleteAssetAdministrationShellDescriptorByID(ctx, s, aasIdentifier)
	}, func(c *effect.Call, before, after snapshot.State[types.IAssetAdministrationShellDescriptor]) {
		c.Ensure(!after.Exists, "The deleted shell descriptor is gone")
	})
}
