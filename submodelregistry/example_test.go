// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package submodelregistry_test

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"net/http/httptest"

	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	"github.com/eclipse-aascw/aas-client3.2-golang/submodelregistry"
)

// Look up the endpoints of a submodel in the registry. The endpoint with the
// interface SUBMODEL-3.2 is the base URL for the package submodel. The example
// runs against a fake server.
func ExampleGetSubmodelDescriptorByID() {
	fake := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"id": "urn:example:sm:1", "endpoints": [{"interface": "SUBMODEL-3.2",
			"protocolInformation": {"href": "https://example.com/submodels/dXJuOmV4YW1wbGU6c206MQ"}}]}`)
	}))
	defer fake.Close()

	server := client.Server{BaseURL: fake.URL}

	descriptor, err := submodelregistry.GetSubmodelDescriptorByID(context.Background(), server, "urn:example:sm:1")
	if err != nil {
		log.Fatal(err)
	}
	for _, endpoint := range descriptor.Endpoints() {
		fmt.Println(endpoint.Interface(), endpoint.ProtocolInformation().Href())
	}
	// Output:
	// SUBMODEL-3.2 https://example.com/submodels/dXJuOmV4YW1wbGU6c206MQ
}
