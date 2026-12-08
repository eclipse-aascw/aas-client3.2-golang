// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

// Package serialization implements the operation of the Serialization API of
// Part 2, which gives the requested shells and submodels as an environment.
//
// The exported function implements exactly one operation, which the last
// line of its doc comment states, and is named after its operation ID.
//
// For example:
//
//	server := client.Server{BaseURL: "https://example.com/api/v3.2"}
//
//	download, err := serialization.GenerateSerializationByIDs(
//		ctx, server,
//		&serialization.GenerateSerializationByIDsOptions{
//			AASIDs:              []string{"urn:example:aas:1"},
//			SerializationFormat: new(serialization.FormatJSON),
//		},
//	)
//	if err != nil {
//		return err
//	}
//	defer download.Close()
//
//	var jsonable any
//	if err := json.NewDecoder(download).Decode(&jsonable); err != nil {
//		return err
//	}
//	environment, err := jsonization.EnvironmentFromJsonable(jsonable)
package serialization

import (
	"context"
	"net/http"

	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	"github.com/eclipse-aascw/aas-client3.2-golang/internal/exchange"
	"github.com/eclipse-aascw/aas-client3.2-golang/internal/query"
)

// Format is the format of a serialization, as the media type of the header
// Accept.
//
// Part 2 lists JSON and XML as the values of SerializationFormat, with XML
// as the default. The OpenAPI gives the AASX package as a third format, with
// its own spelling of the media type, which the client follows, although the
// table of the HTTP API and the AASX File Server API spell it differently.
type Format string

const (
	// FormatJSON is the environment serialized to JSON.
	FormatJSON Format = "application/json"

	// FormatXML is the environment serialized to XML.
	FormatXML Format = "application/xml"

	// FormatAASX is the AASX package, as the OpenAPI spells its media type.
	FormatAASX Format = "application/aas+zip"
)

// GenerateSerializationByIDsOptions are the optional parameters of
// [GenerateSerializationByIDs].
type GenerateSerializationByIDsOptions struct {
	// AASIDs are the identifiers of the shells to be included.
	AASIDs []string

	// SubmodelIDs are the identifiers of the submodels to be included.
	SubmodelIDs []string

	// IncludeConceptDescriptions tells whether to include the concept
	// descriptions which the submodels refer to; the default of the OpenAPI
	// is to include them.
	IncludeConceptDescriptions *bool

	// SerializationFormat is the format of the serialization; if nil, the
	// client asks for [FormatXML], the default of Part 2. It is sent in the
	// header Accept, not in the query.
	SerializationFormat *Format
}

// GenerateSerializationByIDs downloads the serialization of the given shells
// and submodels as an environment.
//
// The serialization can be large, so it is always streamed as a download,
// whatever its format; the users must close it. On an error status, the
// client reads at most 1 MiB of the body and gives a [*client.HTTPError]
// instead. Parse a JSON serialization with
// jsonization.EnvironmentFromJsonable of aas-core3.2-golang, as the package
// documentation shows.
//
// The client asks for the format with the header Accept, and always sends it,
// so that the result does not depend on a default of the server. The
// identifiers are encoded in base64url, one query parameter per identifier.
//
// Implements GenerateSerializationByIds: GET /serialization
func GenerateSerializationByIDs(
	ctx context.Context,
	server client.Server,
	options *GenerateSerializationByIDsOptions,
) (*client.Download, error) {
	request, err := buildGenerateSerializationByIDs(ctx, server.BaseURL, options)
	if err != nil {
		return nil, err
	}

	return exchange.Download(server, request, http.StatusOK)
}

func buildGenerateSerializationByIDs(
	ctx context.Context, baseURL string, options *GenerateSerializationByIDsOptions,
) (*http.Request, error) {
	if options == nil {
		options = &GenerateSerializationByIDsOptions{}
	}

	format := FormatXML
	if options.SerializationFormat != nil {
		format = *options.SerializationFormat
	}
	switch format {
	case FormatJSON, FormatXML, FormatAASX:
	default:
		return nil, exchange.InvalidArgument(
			"expected the serialization format %q, %q or %q, but got %q",
			FormatJSON, FormatXML, FormatAASX, format,
		)
	}

	var q query.Query
	for _, aasID := range options.AASIDs {
		q.Add("aasIds", exchange.EncodeID(aasID))
	}
	for _, submodelID := range options.SubmodelIDs {
		q.Add("submodelIds", exchange.EncodeID(submodelID))
	}
	if options.IncludeConceptDescriptions != nil {
		if *options.IncludeConceptDescriptions {
			q.Add("includeConceptDescriptions", "true")
		} else {
			q.Add("includeConceptDescriptions", "false")
		}
	}

	request, err := http.NewRequestWithContext(
		ctx, http.MethodGet, exchange.URL(baseURL, "/serialization", q.Encode()), http.NoBody,
	)
	if err != nil {
		return nil, exchange.InvalidArgument("the request can not be built: %v", err)
	}
	request.Header.Set("Accept", string(format))
	return request, nil
}
