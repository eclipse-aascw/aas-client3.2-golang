// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package description_test

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"net/http/httptest"

	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	"github.com/eclipse-aascw/aas-client3.2-golang/description"
)

// List the service profiles which a server announces. The example runs
// against a fake server.
func ExampleGetSelfDescriptionProfiles() {
	fake := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"profiles": ["https://admin-shell.io/aas/API/3/2/SubmodelRepositoryServiceSpecification/SSP-002"]}`)
	}))
	defer fake.Close()

	server := client.Server{BaseURL: fake.URL}

	announced, err := description.GetSelfDescriptionProfiles(context.Background(), server)
	if err != nil {
		log.Fatal(err)
	}
	for _, profile := range announced {
		fmt.Println(profile)
	}
	// Output:
	// https://admin-shell.io/aas/API/3/2/SubmodelRepositoryServiceSpecification/SSP-002
}
