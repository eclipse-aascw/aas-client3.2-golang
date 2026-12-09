// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package testingclient_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"

	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/submodelrepository"
)

// Test a server: the testing client has the same functions as the client, and
// returns a *testingclient.ViolationError if the server answers against the
// specification. In a test, report it with t.Fatal(err). Here, a fake server
// returns another submodel than the requested one.
func Example() {
	fake := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"id": "urn:example:sm:2", "modelType": "Submodel"}`)
	}))
	defer fake.Close()

	server := client.Server{BaseURL: fake.URL}

	_, err := submodelrepository.GetSubmodelByID(context.Background(), server, "urn:example:sm:1", nil)

	var violation *testingclient.ViolationError
	if errors.As(err, &violation) {
		// violation.Violations explain the failed checks.
		fmt.Println("violated:", violation.Operation)
	}
	// Output:
	// violated: submodelrepository.GetSubmodelByID
}
