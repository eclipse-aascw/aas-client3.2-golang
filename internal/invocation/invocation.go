// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

// Package invocation handles the asynchronous invocation of operations, so
// that the APIs which invoke operations share it:
//
//   - An asynchronous invocation is accepted with 202, and the header Location
//     points to the status endpoint .../operation-status/{handleId}. The
//     handle is the last segment of that path, taken as the server gives it.
//   - The status endpoint gives a BaseOperationResult while the operation
//     runs, and redirects with 302 to the result once it is finished. The
//     client follows the redirect, but only to the origin of the server,
//     since it sends the same headers, including the credentials.
package invocation

import (
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/eclipse-aascw/aas-client3.2-golang/internal/exchange"
	"github.com/eclipse-aascw/aas-client3.2-golang/internal/jsonbody"
	"github.com/eclipse-aascw/aas-core3.2-golang/jsonization"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

// StatusSegment is the path segment of the status endpoint of an invocation,
// followed by the handle.
const StatusSegment = "/operation-status/"

// HandleFromLocation takes the handle from the location of an accepted
// request: the last segment of the path after statusSegment, such as
// "/operation-status/" or "/bulk/status/", URL-decoded.
//
// Part 2 defines the status of an invocation only at
// .../operation-status/{handleId}, also for a ValueOnly invocation, but some
// servers append /$value to the location of the status of a ValueOnly
// invocation, as Part 2 does to the endpoint of its result. We accept such a
// location of an invocation, not of a bulk operation, and take the handle
// from the segment before /$value; the testing client reports it. The handle
// is the same for the status and the result, so the users get the result
// with GetOperationAsyncResultValueOnly.
func HandleFromLocation(location string, statusSegment string) (string, error) {
	parsed, err := url.Parse(location)
	if err != nil {
		return "", fmt.Errorf("expected the location of the status to be a URL: %w", err)
	}

	path := parsed.EscapedPath()
	if statusSegment == StatusSegment {
		path = strings.TrimSuffix(path, "/$value")
	}
	segment := ""
	if index := strings.LastIndex(path, statusSegment); index >= 0 {
		segment = path[index+len(statusSegment):]
	}

	if segment == "" || strings.Contains(segment, "/") {
		return "", fmt.Errorf(
			"expected the location of the status to end with %s{handleId}, but got: %q",
			statusSegment, location,
		)
	}

	handleID, err := url.PathUnescape(segment)
	if err != nil {
		return "", fmt.Errorf("expected the handle to be URL-encoded: %w", err)
	}

	// NOTE: Such a handle could not be sent back (see EncodeHandleID); the
	// server is at fault, not the users.
	if handleID == "." || handleID == ".." {
		return "", fmt.Errorf("expected a handle which is a path segment, but got %q in: %q", handleID, location)
	}
	return handleID, nil
}

// EncodeHandleID encodes the handle as a path segment.
//
// The OpenAPI describes the handle in the path as "UTF8-BASE64-URL-encoded".
// The handle is not encoded again in base64url, since the client never makes
// up a handle: it only sends back the handle from the Location of the server,
// which is already in the form the server expects.
//
// A handle of "", "." or ".." gives an error matching
// client.ErrInvalidArgument (see exchange.PathSegment).
func EncodeHandleID(handleID string) (string, error) {
	return exchange.PathSegment("handle", handleID)
}

// ParseAccepted parses the response which accepts an asynchronous request,
// and gives the handle from its Location after statusSegment.
func ParseAccepted(response *http.Response, statusSegment string) (types.IOperationHandle, error) {
	if err := exchange.Expect(response, http.StatusAccepted); err != nil {
		return nil, err
	}

	location := response.Header.Get("Location")
	if location == "" {
		return nil, exchange.Unexpected(response, nil, errors.New(
			"expected the header Location with the status endpoint, but got none",
		))
	}

	handleID, err := HandleFromLocation(location, statusSegment)
	if err != nil {
		return nil, exchange.Unexpected(response, nil, err)
	}

	return types.NewOperationHandle(handleID), nil
}

// origin gives the scheme, the host and the port of the URL, with the default
// port of the scheme if it has none.
func origin(u *url.URL) string {
	scheme := strings.ToLower(u.Scheme)
	port := u.Port()
	if port == "" {
		switch scheme {
		case "http":
			port = "80"
		case "https":
			port = "443"
		}
	}
	return scheme + "://" + strings.ToLower(u.Hostname()) + ":" + port
}

// CheckRedirect follows the redirects only to the origin of baseURL, with the
// policy of the *http.Client of the users; for exchange.DoWithCheckRedirect.
//
// A redirect to another origin is not followed, so that the parse function
// sees it and reports it.
func CheckRedirect(baseURL string) func(*http.Client, *http.Request, []*http.Request) error {
	return func(httpClient *http.Client, request *http.Request, via []*http.Request) error {
		base, err := url.Parse(baseURL)
		if err != nil || origin(request.URL) != origin(base) {
			return http.ErrUseLastResponse
		}
		return exchange.DefaultCheckRedirect(httpClient, request, via)
	}
}

// ParseStatus parses the response of the status endpoint, sent with
// [CheckRedirect].
//
// If the redirect to the result was followed, the body is the whole result
// with the arguments, which a BaseOperationResult would refuse. A status
// without the arguments is also a valid OperationResult, so both are parsed
// as one, and the arguments are dropped.
func ParseStatus(response *http.Response) (types.IBaseOperationResult, error) {
	if err := exchange.Expect(response, http.StatusOK, http.StatusFound); err != nil {
		return nil, err
	}

	if response.StatusCode == http.StatusFound {
		location := response.Header.Get("Location")
		if location == "" {
			return nil, exchange.Unexpected(response, nil, errors.New(
				"expected the header Location with the result in the redirect, but got none",
			))
		}

		target := location
		if response.Request != nil {
			if resolved, err := response.Request.URL.Parse(location); err == nil {
				target = resolved.String()
			}
		}

		return nil, exchange.Unexpected(response, nil, fmt.Errorf(
			"expected the result at the origin of the server, "+
				"but the server redirects to: %q", target,
		))
	}

	result, err := jsonbody.Parse(response, jsonization.OperationResultFromJsonable)
	if err != nil {
		return nil, err
	}

	return BaseOf(result), nil
}

// BaseOf strips the arguments from the result.
func BaseOf(result types.IOperationResult) types.IBaseOperationResult {
	base := types.NewBaseOperationResult(result.ExecutionState())
	base.SetMessages(result.Messages())
	base.SetSuccess(result.Success())
	return base
}
