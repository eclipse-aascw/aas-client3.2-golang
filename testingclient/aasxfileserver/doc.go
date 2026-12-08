// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

// Package aasxfileserver tests the operations of the AASX File Server API against the
// specification.
//
// It mirrors the package aasxfileserver of the client with the same function names
// and signatures; the options are the types of the client. Every function
// calls the client, and returns a
// [*github.com/eclipse-aascw/aas-client3.2-golang/testingclient.ViolationError] if the
// arguments or the response break the specification. The other errors are
// those of the client.
package aasxfileserver

import (
	"github.com/eclipse-aascw/aas-client3.2-golang/aasxfileserver"
)

// ContentType is the content type of an AASX package, as the OpenAPI gives
// it for the uploads and the downloads of the packages.
const ContentType = aasxfileserver.ContentType
