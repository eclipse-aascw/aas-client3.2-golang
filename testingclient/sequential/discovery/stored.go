// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package discovery

import (
	"context"

	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	api "github.com/eclipse-aascw/aas-client3.2-golang/discovery"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

// storedLinks reads the asset links of the shell as stored, with the client,
// so that the read does not count as a call of the testing client.
func storedLinks(ctx context.Context, server client.Server, aasIdentifier string) func() ([]types.ISpecificAssetID, error) {
	return func() ([]types.ISpecificAssetID, error) {
		return api.GetAllAssetLinksByID(ctx, server, aasIdentifier)
	}
}
