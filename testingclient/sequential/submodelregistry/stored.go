// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package submodelregistry

import (
	"context"

	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	api "github.com/eclipse-aascw/aas-client3.2-golang/submodelregistry"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/internal/progress"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/internal/snapshot"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

// storedDescriptor reads the submodel descriptor as stored, with the client,
// so that the read does not count as a call of the testing client.
func storedDescriptor(
	ctx context.Context, server client.Server, submodelIdentifier string,
) func() (types.ISubmodelDescriptor, error) {
	return func() (types.ISubmodelDescriptor, error) {
		return api.GetSubmodelDescriptorByID(ctx, server, submodelIdentifier)
	}
}

func fetchDescriptor(ctx context.Context, server client.Server) func(string) (types.IClass, error) {
	return func(submodelIdentifier string) (types.IClass, error) {
		return api.GetSubmodelDescriptorByID(ctx, server, submodelIdentifier)
	}
}

// storedDescriptors gives the effect of a bulk request which stores the
// submodel descriptors.
func storedDescriptors(
	ctx context.Context, server client.Server, descriptors []types.ISubmodelDescriptor,
) (progress.Effect, error) {
	identifiers, stored := snapshot.Sent(descriptors)
	return snapshot.BulkEffect(fetchDescriptor(ctx, server), identifiers, stored)
}

// deletedDescriptors gives the effect of a bulk request which deletes the
// submodel descriptors.
func deletedDescriptors(ctx context.Context, server client.Server, submodelIdentifiers []string) (progress.Effect, error) {
	identifiers, stored := snapshot.Deleted(submodelIdentifiers)
	return snapshot.BulkEffect(fetchDescriptor(ctx, server), identifiers, stored)
}
