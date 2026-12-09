// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package submodelrepository

import (
	"context"

	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	api "github.com/eclipse-aascw/aas-client3.2-golang/submodelrepository"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/internal/snapshot"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

// The reads of the resources as stored, with the client, so that they do
// not count as calls of the testing client.

// storedSubmodel reads the submodel with the values of the blobs, so that it
// compares with the one which was sent.
func storedSubmodel(ctx context.Context, server client.Server, submodelIdentifier string) func() (types.ISubmodel, error) {
	return func() (types.ISubmodel, error) {
		return api.GetSubmodelByID(ctx, server, submodelIdentifier,
			&api.GetSubmodelByIDOptions{Extent: new(types.ExtentWithBlobValue)})
	}
}

// storedFile reads the content of the file element.
func storedFile(ctx context.Context, server client.Server, submodelIdentifier string, idShortPath string) func() ([]byte, error) {
	return func() ([]byte, error) {
		return snapshot.Downloaded(api.GetFileByPath(ctx, server, submodelIdentifier, idShortPath))
	}
}
