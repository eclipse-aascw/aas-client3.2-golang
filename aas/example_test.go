// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package aas_test

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"net/http/httptest"

	"github.com/eclipse-aascw/aas-client3.2-golang/aas"
	"github.com/eclipse-aascw/aas-client3.2-golang/client"
)

// Get a shell from its endpoint, such as the endpoint which a registry lists
// in a descriptor. The example runs against a fake server.
func ExampleGetAssetAdministrationShell() {
	fake := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"id": "urn:example:aas:1", "assetInformation": {"assetKind": "Instance"},
			"modelType": "AssetAdministrationShell"}`)
	}))
	defer fake.Close()

	// The endpoint of the shell urn:example:aas:1 in a repository; the
	// identifier is encoded in base64url.
	server := client.Server{BaseURL: fake.URL + "/shells/dXJuOmV4YW1wbGU6YWFzOjE"}

	shell, err := aas.GetAssetAdministrationShell(context.Background(), server)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(shell.ID())
	// Output:
	// urn:example:aas:1
}
