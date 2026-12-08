// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package aasxfileserver_test

import (
	"context"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/httptest"

	"github.com/eclipse-aascw/aas-client3.2-golang/aasxfileserver"
	"github.com/eclipse-aascw/aas-client3.2-golang/client"
)

// Download an AASX package. The download streams the content, so also a large
// package is never held in memory. The example runs against a fake server.
func ExampleGetAASXByPackageID() {
	fake := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", aasxfileserver.ContentType)
		w.Header().Set("Content-Disposition", `attachment; filename="machine.aasx"`)
		fmt.Fprint(w, "the content of the package")
	}))
	defer fake.Close()

	server := client.Server{BaseURL: fake.URL}

	download, err := aasxfileserver.GetAASXByPackageID(context.Background(), server, "package-1")
	if err != nil {
		log.Fatal(err)
	}
	defer download.Close()

	// Copy the content to a file, here to io.Discard.
	size, err := io.Copy(io.Discard, download)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(download.FileName, size)
	// Output:
	// machine.aasx 26
}
