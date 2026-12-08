// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package submodel_test

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"net/http/httptest"

	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	"github.com/eclipse-aascw/aas-client3.2-golang/submodel"
)

// Read the value of an element of a submodel from the endpoint of the
// submodel, without its metadata. The example runs against a fake server.
func ExampleGetSubmodelElementByPathValueOnly() {
	fake := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"MaxRotationSpeed": "5000", "Temperature": "21.5"}`)
	}))
	defer fake.Close()

	// The endpoint of the submodel urn:example:sm:1 in a repository; the
	// identifier is encoded in base64url.
	server := client.Server{BaseURL: fake.URL + "/submodels/dXJuOmV4YW1wbGU6c206MQ"}

	value, err := submodel.GetSubmodelElementByPathValueOnly(context.Background(), server, "Motor", nil)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(value)
	// Output:
	// map[MaxRotationSpeed:5000 Temperature:21.5]
}
