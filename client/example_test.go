// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package client_test

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"net/http/httptest"

	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	"github.com/eclipse-aascw/aas-client3.2-golang/submodelrepository"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

// List all the submodels of a Submodel Repository, page by page. The example
// runs against a fake server which serves two pages.
func ExampleAll() {
	fake := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Query().Get("cursor") == "" {
			fmt.Fprint(w, `{"result": [{"id": "urn:example:sm:1", "modelType": "Submodel"}],
				"paging_metadata": {"cursor": "page-2"}}`)
			return
		}
		fmt.Fprint(w, `{"result": [{"id": "urn:example:sm:2", "modelType": "Submodel"}],
			"paging_metadata": {}}`)
	}))
	defer fake.Close()

	ctx := context.Background()
	server := client.Server{BaseURL: fake.URL}

	pages := client.All(func(cursor *string) (types.IGetSubmodelsResult, error) {
		return submodelrepository.GetAllSubmodels(
			ctx, server, &submodelrepository.GetAllSubmodelsOptions{Cursor: cursor},
		)
	})
	for submodel, err := range pages {
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(submodel.ID())
	}
	// Output:
	// urn:example:sm:1
	// urn:example:sm:2
}

// Tell the errors of the server apart with errors.Is, and read the messages
// of the server with errors.As. The example runs against a fake server which
// knows no submodel.
func ExampleHTTPError() {
	fake := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		fmt.Fprint(w, `{"messages": [{"messageType": "Error", "text": "Submodel not found"}]}`)
	}))
	defer fake.Close()

	server := client.Server{BaseURL: fake.URL}

	_, err := submodelrepository.GetSubmodelByID(context.Background(), server, "urn:example:sm:1", nil)
	if errors.Is(err, client.ErrNotFound) {
		fmt.Println("not found")
	}

	var httpError *client.HTTPError
	if errors.As(err, &httpError) {
		fmt.Println(httpError.StatusCode)
		// Result is nil if the body is not a Result.
		if httpError.Result != nil {
			for _, message := range httpError.Result.Messages() {
				fmt.Println(message.Text())
			}
		}
	}
	fmt.Println(err)
	// Output:
	// not found
	// 404
	// Submodel not found
	// unexpected status code 404; Error: Submodel not found
}
