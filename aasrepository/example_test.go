// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package aasrepository_test

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"net/http/httptest"

	"github.com/eclipse-aascw/aas-client3.2-golang/aasrepository"
	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

// List all the shells of a repository, page by page. The example runs against
// a fake server.
func ExampleGetAllAssetAdministrationShells() {
	fake := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"result": [
			{"id": "urn:example:aas:1", "assetInformation": {"assetKind": "Instance"}, "modelType": "AssetAdministrationShell"},
			{"id": "urn:example:aas:2", "assetInformation": {"assetKind": "Type"}, "modelType": "AssetAdministrationShell"}
		], "paging_metadata": {}}`)
	}))
	defer fake.Close()

	ctx := context.Background()
	server := client.Server{BaseURL: fake.URL}

	pages := client.All(func(cursor *string) (types.IGetAssetAdministrationShellsResult, error) {
		return aasrepository.GetAllAssetAdministrationShells(
			ctx, server, &aasrepository.GetAllAssetAdministrationShellsOptions{Limit: new(100), Cursor: cursor},
		)
	})
	for shell, err := range pages {
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(shell.ID())
	}
	// Output:
	// urn:example:aas:1
	// urn:example:aas:2
}
