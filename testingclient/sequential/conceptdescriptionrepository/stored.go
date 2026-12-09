// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package conceptdescriptionrepository

import (
	"context"

	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	api "github.com/eclipse-aascw/aas-client3.2-golang/conceptdescriptionrepository"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

// storedConceptDescription reads the concept description as stored, with the
// client, so that the read does not count as a call of the testing client.
func storedConceptDescription(
	ctx context.Context, server client.Server, cdIdentifier string,
) func() (types.IConceptDescription, error) {
	return func() (types.IConceptDescription, error) {
		return api.GetConceptDescriptionByID(ctx, server, cdIdentifier)
	}
}
