// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

// Package serialization tests the operations of the Serialization API against the
// specification.
//
// It mirrors the package serialization of the client with the same function names
// and signatures; the options are the types of the client. Every function
// calls the client, and returns a
// [*github.com/eclipse-aascw/aas-client3.2-golang/testingclient.ViolationError] if the
// arguments or the response break the specification. The other errors are
// those of the client.
package serialization

import (
	"github.com/eclipse-aascw/aas-client3.2-golang/serialization"
)

// Format is the format of a serialization, as the media type of the header
// Accept.
type Format = serialization.Format

const (
	// FormatJSON is the environment serialized to JSON.
	FormatJSON = serialization.FormatJSON

	// FormatXML is the environment serialized to XML.
	FormatXML = serialization.FormatXML

	// FormatAASX is the AASX package, as the OpenAPI spells its media type.
	FormatAASX = serialization.FormatAASX
)
