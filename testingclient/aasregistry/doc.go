// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

// Package aasregistry tests the operations of the Asset Administration Shell Registry API and of the Async Bulk
// Asset Administration Shell Registry API against the
// specification.
//
// It mirrors the package aasregistry of the client with the same function names
// and signatures; the options are the types of the client. Every function
// calls the client, and returns a
// [*github.com/eclipse-aascw/aas-client3.2-golang/testingclient.ViolationError] if the
// arguments or the response break the specification. The other errors are
// those of the client.
package aasregistry
