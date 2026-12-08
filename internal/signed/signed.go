// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

// Package signed requests and parses the signed identifiables of the
// operations $signed.
//
// The server gives an AAS, a submodel or a concept description as a JSON Web
// Signature (JWS, RFC 7515) in the compact serialization, as plain text. The
// client gives the JWS as it is, without verifying it, since a verification
// is only worth something against the certificates which the users trust.
package signed

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/eclipse-aascw/aas-client3.2-golang/internal/exchange"
)

// ContentType is the media type of the JWS in the OpenAPI.
const ContentType = "text/plain"

// compact is the compact serialization: three base64url segments, of which
// the payload may be empty, but not the signature.
var compact = regexp.MustCompile(`^[A-Za-z0-9_-]+\.[A-Za-z0-9_-]*\.[A-Za-z0-9_-]+$`)

// NewRequest builds the request which gets the JWS at url.
func NewRequest(ctx context.Context, url string) (*http.Request, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, url, http.NoBody)
	if err != nil {
		return nil, exchange.InvalidArgument("the request can not be built: %v", err)
	}
	request.Header.Set("Accept", ContentType)
	return request, nil
}

// Parse parses the JWS in the body of the response.
//
// The JSON string in double quotes, as some servers send the JWS, is
// refused, since the JWS libraries of the users would not accept it either.
func Parse(response *http.Response) (string, error) {
	if err := exchange.Expect(response, http.StatusOK); err != nil {
		return "", err
	}

	body, err := io.ReadAll(response.Body)
	if err != nil {
		return "", err
	}

	if err := exchange.ExpectMediaType(response, ContentType); err != nil {
		return "", exchange.Unexpected(response, body, err)
	}

	if !utf8.Valid(body) {
		return "", exchange.Unexpected(
			response, body, fmt.Errorf("expected the JWS in UTF-8"),
		)
	}

	jws := strings.TrimSpace(string(body))
	if !compact.MatchString(jws) {
		shown := jws
		if len(shown) > 64 {
			shown = shown[:64]
		}
		return "", exchange.Unexpected(response, body, fmt.Errorf(
			"expected a JWS in the compact serialization, three base64url "+
				"segments separated by dots, but got: %q", shown,
		))
	}

	return jws, nil
}
