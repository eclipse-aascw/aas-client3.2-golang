// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package aasregistry_test

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"net/http/httptest"

	"github.com/eclipse-aascw/aas-client3.2-golang/aasregistry"
	"github.com/eclipse-aascw/aas-client3.2-golang/client"
)

// Look up the endpoints of a shell in the registry. The endpoint with the
// interface AAS-3.2 is the base URL for the package aas. The example runs
// against a fake server.
func ExampleGetAssetAdministrationShellDescriptorByID() {
	fake := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"id": "urn:example:aas:1", "endpoints": [{"interface": "AAS-3.2",
			"protocolInformation": {"href": "https://example.com/shells/dXJuOmV4YW1wbGU6YWFzOjE"}}]}`)
	}))
	defer fake.Close()

	server := client.Server{BaseURL: fake.URL}

	descriptor, err := aasregistry.GetAssetAdministrationShellDescriptorByID(
		context.Background(), server, "urn:example:aas:1",
	)
	if err != nil {
		log.Fatal(err)
	}
	for _, endpoint := range descriptor.Endpoints() {
		fmt.Println(endpoint.Interface(), endpoint.ProtocolInformation().Href())
	}
	// Output:
	// AAS-3.2 https://example.com/shells/dXJuOmV4YW1wbGU6YWFzOjE
}
