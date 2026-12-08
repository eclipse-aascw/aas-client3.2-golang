// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package asyncbulk_test

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"time"

	"github.com/eclipse-aascw/aas-client3.2-golang/asyncbulk"
	"github.com/eclipse-aascw/aas-client3.2-golang/client"
)

// Wait for a bulk operation of a registry to finish, and learn whether it
// succeeded. The handle comes from a function such as
// aasregistry.BulkPostAssetAdministrationShellDescriptor. The example runs
// against a fake server, whose bulk operation has already finished.
func ExampleBulkGetAsyncStatus() {
	fake := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/bulk/status/") {
			w.Header().Set("Location", "/bulk/result/handle-1")
			w.WriteHeader(http.StatusFound)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	defer fake.Close()

	ctx := context.Background()
	server := client.Server{BaseURL: fake.URL}
	handleID := "handle-1"

	for {
		status, err := asyncbulk.BulkGetAsyncStatus(ctx, server, handleID)
		if err != nil {
			log.Fatal(err)
		}
		if status.Finished() {
			break
		}
		wait := time.Second
		if status.RetryAfter != nil {
			wait = *status.RetryAfter
		}
		time.Sleep(wait)
	}

	// A failed bulk operation gives an error matching client.ErrBadRequest.
	if err := asyncbulk.BulkGetAsyncResult(ctx, server, handleID); err != nil {
		log.Fatal(err)
	}
	fmt.Println("succeeded")
	// Output:
	// succeeded
}
