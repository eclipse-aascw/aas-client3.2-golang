// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

// Package aasxfileserver tests the operations of the AASX File Server API one call after
// another.
//
// It mirrors the package aasxfileserver of the client with the same function names and
// signatures, and calls the package aasxfileserver of the testing client. On top, the
// functions which change the server check their effect, as their doc comments
// tell; see the package sequential. The other functions are the same as in the
// testing client.
package aasxfileserver

import (
	base "github.com/eclipse-aascw/aas-client3.2-golang/testingclient/aasxfileserver"
)

// ContentType is the content type of an AASX package, as the OpenAPI gives
// it for the uploads and the downloads of the packages.
const ContentType = base.ContentType
