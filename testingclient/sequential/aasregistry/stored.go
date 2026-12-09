// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package aasregistry

import (
	"context"

	api "github.com/eclipse-aascw/aas-client3.2-golang/aasregistry"
	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/internal/progress"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/internal/snapshot"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

// The reads of the resources as stored, with the client, so that they do
// not count as calls of the testing client.

func storedShellDescriptor(
	ctx context.Context, server client.Server, aasIdentifier string,
) func() (types.IAssetAdministrationShellDescriptor, error) {
	return func() (types.IAssetAdministrationShellDescriptor, error) {
		return api.GetAssetAdministrationShellDescriptorByID(ctx, server, aasIdentifier)
	}
}

func storedSubmodelDescriptor(
	ctx context.Context, server client.Server, aasIdentifier string, submodelIdentifier string,
) func() (types.ISubmodelDescriptor, error) {
	return func() (types.ISubmodelDescriptor, error) {
		return api.GetSubmodelDescriptorByIDThroughSuperpath(ctx, server, aasIdentifier, submodelIdentifier)
	}
}

func fetchShellDescriptor(ctx context.Context, server client.Server) func(string) (types.IClass, error) {
	return func(aasIdentifier string) (types.IClass, error) {
		return api.GetAssetAdministrationShellDescriptorByID(ctx, server, aasIdentifier)
	}
}

// storedDescriptors gives the effect of a bulk request which stores the
// shell descriptors.
func storedDescriptors(
	ctx context.Context, server client.Server, descriptors []types.IAssetAdministrationShellDescriptor,
) (progress.Effect, error) {
	identifiers, stored := snapshot.Sent(descriptors)
	return snapshot.BulkEffect(fetchShellDescriptor(ctx, server), identifiers, stored)
}

// deletedDescriptors gives the effect of a bulk request which deletes the
// shell descriptors.
func deletedDescriptors(ctx context.Context, server client.Server, aasIdentifiers []string) (progress.Effect, error) {
	identifiers, stored := snapshot.Deleted(aasIdentifiers)
	return snapshot.BulkEffect(fetchShellDescriptor(ctx, server), identifiers, stored)
}
