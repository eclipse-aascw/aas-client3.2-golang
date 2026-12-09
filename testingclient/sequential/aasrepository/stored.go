// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package aasrepository

import (
	"context"

	api "github.com/eclipse-aascw/aas-client3.2-golang/aasrepository"
	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/internal/snapshot"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

// The reads of the resources as stored, with the client, so that they do
// not count as calls of the testing client.

func storedShell(ctx context.Context, server client.Server, aasIdentifier string) func() (types.IAssetAdministrationShell, error) {
	return func() (types.IAssetAdministrationShell, error) {
		return api.GetAssetAdministrationShellByID(ctx, server, aasIdentifier)
	}
}

func storedThumbnail(ctx context.Context, server client.Server, aasIdentifier string) func() ([]byte, error) {
	return func() ([]byte, error) {
		return snapshot.Downloaded(api.GetThumbnail(ctx, server, aasIdentifier))
	}
}

// storedSubmodel reads the submodel through the shell with the values of the
// blobs, so that it compares with the one which was sent.
func storedSubmodel(
	ctx context.Context, server client.Server, aasIdentifier string, submodelIdentifier string,
) func() (types.ISubmodel, error) {
	return func() (types.ISubmodel, error) {
		return api.GetSubmodelByID(ctx, server, aasIdentifier, submodelIdentifier,
			&api.GetSubmodelByIDOptions{Extent: new(types.ExtentWithBlobValue)})
	}
}

func storedFile(
	ctx context.Context, server client.Server, aasIdentifier string, submodelIdentifier string, idShortPath string,
) func() ([]byte, error) {
	return func() ([]byte, error) {
		return snapshot.Downloaded(api.GetFileByPath(ctx, server, aasIdentifier, submodelIdentifier, idShortPath))
	}
}

// onlyTheThumbnailChanged checks that the shell changed at most in the
// default thumbnail: Part 2 does not say whether the server updates
// defaultThumbnail of the asset information when the thumbnail is uploaded
// or deleted, so it may change.
func onlyTheThumbnailChanged(before types.IAssetAdministrationShell, after types.IAssetAdministrationShell) bool {
	return before != nil && after != nil &&
		snapshot.SameExcept(before, after, "assetInformation") &&
		snapshot.SameExcept(before.AssetInformation(), after.AssetInformation(), "defaultThumbnail")
}
