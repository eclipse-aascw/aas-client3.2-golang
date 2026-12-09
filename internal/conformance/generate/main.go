// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

// Command generate regenerates the files which are derived from the
// Implements lines of the API packages and the vendored OpenAPI: the list of
// the functions for the dynamic part of the conformance check, the index of
// the operations in docs/operations.md and the profiles in
// profiles/functions.go.
//
// Run it with:
//
//	go generate ./internal/conformance
package main

import (
	"fmt"
	"os"

	"github.com/eclipse-aascw/aas-client3.2-golang/internal/conformance"
)

func main() {
	root, err := conformance.FindRoot()
	if err == nil {
		err = conformance.WriteGenerated(root)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
