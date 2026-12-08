// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package conceptdescriptionrepository_test

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"net/http/httptest"

	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	"github.com/eclipse-aascw/aas-client3.2-golang/conceptdescriptionrepository"
)

// Get a concept description by its identifier. The example runs against a
// fake server.
func ExampleGetConceptDescriptionByID() {
	fake := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"id": "urn:example:cd:1", "idShort": "MaxRotationSpeed", "modelType": "ConceptDescription"}`)
	}))
	defer fake.Close()

	server := client.Server{BaseURL: fake.URL}

	conceptDescription, err := conceptdescriptionrepository.GetConceptDescriptionByID(
		context.Background(), server, "urn:example:cd:1",
	)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(*conceptDescription.IDShort())
	// Output:
	// MaxRotationSpeed
}
