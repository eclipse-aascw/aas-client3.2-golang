// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package discovery_test

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"net/http/httptest"

	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	"github.com/eclipse-aascw/aas-client3.2-golang/discovery"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

// Find the shells of an asset by its global asset ID, page by page. The
// example runs against a fake server.
func ExampleSearchAllAssetAdministrationShellIDsByAssetLink() {
	fake := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"result": ["urn:example:aas:1"], "paging_metadata": {}}`)
	}))
	defer fake.Close()

	ctx := context.Background()
	server := client.Server{BaseURL: fake.URL}
	links := []types.IAssetLink{types.NewAssetLink("globalAssetId", "urn:example:asset:1")}

	pages := client.All(func(cursor *string) (*client.IDsResult, error) {
		return discovery.SearchAllAssetAdministrationShellIDsByAssetLink(
			ctx, server, links, &discovery.SearchAllAssetAdministrationShellIDsByAssetLinkOptions{Cursor: cursor},
		)
	})
	for aasIdentifier, err := range pages {
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(aasIdentifier)
	}
	// Output:
	// urn:example:aas:1
}
