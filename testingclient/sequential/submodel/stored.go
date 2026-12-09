// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package submodel

import (
	"context"

	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	api "github.com/eclipse-aascw/aas-client3.2-golang/submodel"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/internal/snapshot"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

// The reads of the resources as stored, with the client, so that they do
// not count as calls of the testing client.

// storedSubmodel reads the submodel with the values of the blobs, so that it
// compares with the one which was sent.
func storedSubmodel(ctx context.Context, server client.Server) func() (types.ISubmodel, error) {
	return func() (types.ISubmodel, error) {
		return api.GetSubmodel(ctx, server, &api.GetSubmodelOptions{Extent: new(types.ExtentWithBlobValue)})
	}
}

func storedFile(ctx context.Context, server client.Server, idShortPath string) func() ([]byte, error) {
	return func() ([]byte, error) {
		return snapshot.Downloaded(api.GetFileByPath(ctx, server, idShortPath))
	}
}
