// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

// Package aasregistry tests the operations of the Asset Administration Shell Registry API one call after
// another.
//
// It mirrors the package aasregistry of the client with the same function names and
// signatures, and calls the package aasregistry of the testing client. On top, the
// functions which change the server check their effect, as their doc comments
// tell; see the package sequential. The other functions are the same as in the
// testing client.
package aasregistry
