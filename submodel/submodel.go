// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

// Package submodel implements the operations of the Submodel API of Part 2,
// the interface of a single submodel.
//
// Every exported function implements exactly one operation, which the last
// line of its doc comment states, and is named after its operation ID.
//
// The paths are relative to the endpoint of the submodel, as a registry lists
// it in protocolInformation.href of a descriptor with the interface
// SUBMODEL-3.2: the base URL of the [client.Server] is the endpoint itself,
// and the paths are appended without the prefix /submodel of the OpenAPI. For
// example, GetSubmodel (GET /submodel) is GET {endpoint}. Part 2 has the
// clients use the endpoint from the registry as it is, so a submodel served
// by a repository, at /submodels/{submodelIdentifier}, is accessed the same
// way.
//
// For example:
//
//	server := client.Server{
//		BaseURL: "https://example.com/api/v3.2/submodels/dXJuOmV4YW1wbGU6c206MQ",
//	}
//
//	aSubmodel, err := submodel.GetSubmodel(ctx, server, nil)
//	switch {
//	case errors.Is(err, client.ErrNotFound):
//		// …
//	case err != nil:
//		return err
//	}
package submodel

// submodelPath is the path of the submodel relative to its endpoint, which is
// the submodel itself.
const submodelPath = ""
