// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

// Package serialization tests the operations of the Serialization API one call after
// another.
//
// The operations do not change the server, so they check the same as the
// package serialization of the testing client, which they call.
package serialization

import (
	base "github.com/eclipse-aascw/aas-client3.2-golang/testingclient/serialization"
)

// Format is the format of a serialization, as the media type of the header
// Accept.
type Format = base.Format

const (
	// FormatJSON is the environment serialized to JSON.
	FormatJSON = base.FormatJSON

	// FormatXML is the environment serialized to XML.
	FormatXML = base.FormatXML

	// FormatAASX is the AASX package, as the OpenAPI spells its media type.
	FormatAASX = base.FormatAASX
)
