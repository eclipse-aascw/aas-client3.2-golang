// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package serialization_test

import (
	"context"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"os"

	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	"github.com/eclipse-aascw/aas-client3.2-golang/serialization"
)

// Download an environment with a submodel as JSON. The example runs against a
// fake server.
func ExampleGenerateSerializationByIDs() {
	fake := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"submodels": [{"id": "urn:example:sm:1", "modelType": "Submodel"}]}`)
	}))
	defer fake.Close()

	server := client.Server{BaseURL: fake.URL}

	download, err := serialization.GenerateSerializationByIDs(
		context.Background(), server, &serialization.GenerateSerializationByIDsOptions{
			SubmodelIDs:         []string{"urn:example:sm:1"},
			SerializationFormat: new(serialization.FormatJSON),
		},
	)
	if err != nil {
		log.Fatal(err)
	}
	defer download.Close()

	fmt.Println(download.ContentType)
	// Copy the content as it arrives, here to the standard output.
	if _, err := io.Copy(os.Stdout, download); err != nil {
		log.Fatal(err)
	}
	// Output:
	// application/json
	// {"submodels": [{"id": "urn:example:sm:1", "modelType": "Submodel"}]}
}
