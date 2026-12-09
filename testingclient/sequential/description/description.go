// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package description

import (
	"context"

	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	base "github.com/eclipse-aascw/aas-client3.2-golang/testingclient/description"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

// GetSelfDescription gets the description of the service, which lists the
// profiles it implements.
//
// The profiles are the literals of types.ServiceSpecificationProfileEnum.
// A server may also list proprietary profiles and properties; the client
// drops them before the de-serialization, as the OpenAPI of Part 2 asks the
// clients to ignore them. Use [GetSelfDescriptionProfiles] to get the
// proprietary profiles too.
//
// Implements GetSelfDescription: GET /description
func GetSelfDescription(
	ctx context.Context,
	server client.Server,
) (types.IServiceDescription, error) {
	return base.GetSelfDescription(ctx, server)
}

// GetSelfDescriptionProfiles gets all the profiles which the service lists
// in its description, as strings, in the order of the server.
//
// In contrast to [GetSelfDescription], the proprietary profiles, which Part 2
// allows, are kept, such as those of Eclipse BaSyx. The proprietary
// properties of the description are ignored. As the OpenAPI requires, the
// description must list at least one profile, and every profile must be a
// string.
//
// Implements GetSelfDescription: GET /description
func GetSelfDescriptionProfiles(
	ctx context.Context,
	server client.Server,
) ([]string, error) {
	return base.GetSelfDescriptionProfiles(ctx, server)
}
