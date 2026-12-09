<!--
SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS

SPDX-License-Identifier: MIT
-->

# aas-client3.2-golang

[![CI](https://github.com/eclipse-aascw/aas-client3.2-golang/actions/workflows/ci.yml/badge.svg)](https://github.com/eclipse-aascw/aas-client3.2-golang/actions/workflows/ci.yml)
[![Reuse](https://github.com/eclipse-aascw/aas-client3.2-golang/actions/workflows/reuse.yml/badge.svg)](https://github.com/eclipse-aascw/aas-client3.2-golang/actions/workflows/reuse.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/eclipse-aascw/aas-client3.2-golang.svg)](https://pkg.go.dev/github.com/eclipse-aascw/aas-client3.2-golang)

A Go client to interact with servers of Asset Administration Shells (AAS) over
the HTTP/REST API, version 3.2.

The client works with the types of [aas-core3.2-golang][aas-core3.2-golang],
so you send and receive the same AAS models that you create, verify and
de/serialize with it. It implements every operation of the specification, one
function per operation, on top of the `net/http` package of the standard
library.

This client is part of [Eclipse AAS Core Works][eclipse-aas-core-works]. It is
the Go counterpart of [aas-client3.2-python][aas-client3.2-python] and follows
the same design.

## Status

The client implements all the operations of the specification. Version
1.0.0-rc.1 is a release candidate, so the API can still change before 1.0.0.
The [design document](docs/design.md) describes how the
operations map to Go, and how the client is tested;
[docs/operations.md](docs/operations.md) lists the function for each
operation. The package `testingclient` mirrors the client and checks the
responses of a server against the specification, for testing servers; its
variants `testingclient/sequential` and `testingclient/concurrent` also
check the effects of the calls on the state of the server.
[docs/getting-started.md](docs/getting-started.md) walks through the common
tasks.

## Appetizer

This is how the client is used: create a submodel in a Submodel
Repository, read one of its values, and list all the submodels page by page.

```go
package main

import (
	"context"
	"fmt"
	"log"
	"net/http"

	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	"github.com/eclipse-aascw/aas-client3.2-golang/submodelrepository"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

func main() {
	ctx := context.Background()
	server := client.Server{
		HTTPClient: http.DefaultClient,
		BaseURL:    "http://localhost:5005",
	}

	speed := types.NewProperty(types.DataTypeDefXSDInt)
	speed.SetIDShort(new("MaxRotationSpeed"))
	speed.SetValue(new("5000"))

	submodel := types.NewSubmodel("https://example.com/ids/sm/appetizer")
	submodel.SetSubmodelElements([]types.ISubmodelElement{speed})

	if _, err := submodelrepository.PostSubmodel(ctx, server, submodel); err != nil {
		log.Fatal(err)
	}

	speedValue, err := submodelrepository.GetSubmodelElementByPathValueOnly(
		ctx, server, submodel.ID(), "MaxRotationSpeed", nil,
	)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(speedValue)
	// Prints: 5000

	pages := client.All(func(cursor *string) (types.IGetSubmodelsResult, error) {
		return submodelrepository.GetAllSubmodels(
			ctx, server, &submodelrepository.GetAllSubmodelsOptions{Cursor: cursor},
		)
	})
	for aSubmodel, err := range pages {
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(aSubmodel.ID())
	}
}
```

## Specification

The client is based on the OpenAPI definitions of the HTTP/REST API from the
[Specification of the Asset Administration Shell, Part 2: API (IDTA-01002)
version 3.2][part2], available in [admin-shell-io/aas-specs-api at
v3.2.0][aas-specs-api]:

* [`Entire-API-Collection/V3.2.yaml`][entire-collection]: all the API
  operations in one file, and
* [`Part2-API-Schemas/openapi.yaml`][schemas]: the payload schemas.

## Contributing

See the [contributing guide](CONTRIBUTING.md). Report security issues as
described in [SECURITY.md](SECURITY.md).

## License

The client is licensed under the [MIT License](LICENSE). See
[NOTICE.md](NOTICE.md) for the notices.

[aas-core3.2-golang]: https://github.com/eclipse-aascw/aas-core3.2-golang
[aas-client3.2-python]: https://github.com/eclipse-aascw/aas-client3.2-python
[eclipse-aas-core-works]: https://projects.eclipse.org/projects/dt.aascw
[part2]: https://industrialdigitaltwin.io/aas-specifications/IDTA-01002/v3.2/index.html
[aas-specs-api]: https://github.com/admin-shell-io/aas-specs-api/tree/v3.2.0
[entire-collection]: https://github.com/admin-shell-io/aas-specs-api/blob/v3.2.0/Entire-API-Collection/V3.2.yaml
[schemas]: https://github.com/admin-shell-io/aas-specs-api/blob/v3.2.0/Part2-API-Schemas/openapi.yaml
