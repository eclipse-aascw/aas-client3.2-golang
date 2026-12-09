// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

// Command generate regenerates the packages of the concurrent testing client
// from the API packages of the client.
//
// Run it with:
//
//	go generate ./testingclient/concurrent
package main

import (
	"fmt"
	"os"

	"github.com/eclipse-aascw/aas-client3.2-golang/internal/conformance"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/concurrent/internal/generator"
)

func main() {
	root, err := conformance.FindRoot()
	if err == nil {
		err = generator.WriteGenerated(root)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
