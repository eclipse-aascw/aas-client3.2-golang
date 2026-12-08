// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

// Package exchange sends the requests of the operations and checks the
// responses: the URLs with the encoded identifiers, the status codes, and the
// errors of package client.
package exchange

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	"github.com/eclipse-aascw/aas-core3.2-golang/jsonization"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

// MaxErrorBodySize is the maximum number of bytes of the body of an error
// response which a *client.HTTPError keeps.
//
// [Do] and [Download] read at most this many bytes of the body of a response
// whose status code is not 2xx, so that a huge error body can not exhaust
// the memory.
const MaxErrorBodySize = 1 << 20

// EncodeID encodes the identifier in base64url without padding, as the
// specification requires for the identifiers in the paths.
func EncodeID(identifier string) string {
	return base64.RawURLEncoding.EncodeToString([]byte(identifier))
}

// IDSegment encodes the identifier as a path segment with [EncodeID].
//
// An empty identifier gives an error matching client.ErrInvalidArgument
// before anything is sent, since its encoding is empty, and the empty segment
// would address the collection, such as DELETE /submodels/ instead of one
// submodel.
func IDSegment(what string, identifier string) (string, error) {
	if identifier == "" {
		return "", InvalidArgument("expected a non-empty %s", what)
	}
	return EncodeID(identifier), nil
}

// EncodeSegment percent-encodes text as a single segment of a path or as
// a value of the query, such as an ID-short path "motor.list[0]".
//
// Everything except the unreserved characters of RFC 3986 is encoded, also
// the slash, the same as urllib.parse.quote(text, safe="") in Python.
func EncodeSegment(text string) string {
	return strings.ReplaceAll(url.QueryEscape(text), "+", "%20")
}

// PathSegment encodes text, a parameter of the path such as an ID-short path
// or a handle, as a single segment of a path with [EncodeSegment].
//
// The text "", "." or ".." gives an error matching client.ErrInvalidArgument
// before anything is sent, since it would address another resource: an empty
// segment the collection, and "." and ".." are dot segments (RFC 3986),
// which the servers resolve, so that, for example, deleting the element ".."
// would delete the whole submodel. The identifiers in the paths are encoded
// in base64url with [IDSegment], which never gives "." or "..", and refuses
// the identifier "", whose encoding is empty.
func PathSegment(what string, text string) (string, error) {
	if text == "" || text == "." || text == ".." {
		return "", InvalidArgument(
			"expected the %s to be a single path segment, but got %q", what, text,
		)
	}
	return EncodeSegment(text), nil
}

// URL joins baseURL and path, and appends the already encoded query, if any.
//
// The path is empty or starts with a slash, with its segments already
// encoded; an empty path is the base URL itself, such as the endpoint of
// a submodel.
func URL(baseURL string, path string, encodedQuery string) string {
	result := strings.TrimRight(baseURL, "/") + path
	if encodedQuery != "" {
		result += "?" + encodedQuery
	}
	return result
}

// InvalidArgument gives an error which matches client.ErrInvalidArgument.
func InvalidArgument(format string, args ...any) error {
	return fmt.Errorf("%w: %s", client.ErrInvalidArgument, fmt.Sprintf(format, args...))
}

// httpClientOf gives the *http.Client of the server, or the default one.
func httpClientOf(server client.Server) *http.Client {
	if server.HTTPClient != nil {
		return server.HTTPClient
	}
	return http.DefaultClient
}

// Do sends the request, and reads the whole body of the response, so that
// the parse functions do no I/O; of a response whose status code is not 2xx,
// it reads at most [MaxErrorBodySize] bytes.
//
// The errors of the *http.Client, such as a *url.Error, are returned
// unchanged.
func Do(server client.Server, request *http.Request) (*http.Response, error) {
	return do(httpClientOf(server), request)
}

// DoWithCheckRedirect is [Do] with a shallow copy of the *http.Client of the
// server whose CheckRedirect is checkRedirect. The copy shares the transport,
// and the *http.Client of the users is never modified.
func DoWithCheckRedirect(
	server client.Server,
	request *http.Request,
	checkRedirect func(original *http.Client, request *http.Request, via []*http.Request) error,
) (*http.Response, error) {
	original := httpClientOf(server)

	modified := *original
	modified.CheckRedirect = func(request *http.Request, via []*http.Request) error {
		return checkRedirect(original, request, via)
	}

	return do(&modified, request)
}

// DefaultCheckRedirect applies the redirect policy of httpClient, which is
// to follow at most ten redirects if it has none of its own.
func DefaultCheckRedirect(httpClient *http.Client, request *http.Request, via []*http.Request) error {
	if httpClient.CheckRedirect != nil {
		return httpClient.CheckRedirect(request, via)
	}

	if len(via) >= 10 {
		return fmt.Errorf("stopped after 10 redirects")
	}
	return nil
}

func do(httpClient *http.Client, request *http.Request) (*http.Response, error) {
	response, err := httpClient.Do(request)
	if err != nil {
		return nil, err
	}
	defer func() {
		_ = response.Body.Close()
	}()

	reader := io.Reader(response.Body)
	if response.StatusCode < 200 || response.StatusCode > 299 {
		reader = io.LimitReader(reader, MaxErrorBodySize)
	}
	body, err := io.ReadAll(reader)
	if err != nil {
		return nil, err
	}

	response.Body = io.NopCloser(bytes.NewReader(body))
	return response, nil
}

// Download sends the request, and gives the body of the response as
// a download if its status code is one of expected.
//
// Otherwise, it reads at most [MaxErrorBodySize] bytes of the body, closes it
// and returns the error.
func Download(
	server client.Server, request *http.Request, expected ...int,
) (*client.Download, error) {
	response, err := httpClientOf(server).Do(request)
	if err != nil {
		return nil, err
	}

	for _, statusCode := range expected {
		if response.StatusCode == statusCode {
			return client.NewDownload(response), nil
		}
	}

	defer func() {
		_ = response.Body.Close()
	}()

	body, err := io.ReadAll(io.LimitReader(response.Body, MaxErrorBodySize))
	if err != nil {
		return nil, err
	}

	return nil, NewHTTPError(response, body)
}

// Expect returns an *client.HTTPError if the status code of the response is
// none of expected, and nil otherwise.
func Expect(response *http.Response, expected ...int) error {
	for _, statusCode := range expected {
		if response.StatusCode == statusCode {
			return nil
		}
	}

	body, err := io.ReadAll(io.LimitReader(response.Body, MaxErrorBodySize))
	if err != nil {
		return err
	}

	return NewHTTPError(response, body)
}

// NewHTTPError maps the response with an unexpected status code to an error,
// with the messages of the server if body is a Result in JSON.
func NewHTTPError(response *http.Response, body []byte) *client.HTTPError {
	return &client.HTTPError{
		StatusCode: response.StatusCode,
		Header:     response.Header,
		Body:       body,
		Result:     resultFrom(response.Header, body),
	}
}

// resultFrom parses the body of an error response as a Result, or gives nil.
//
// The servers often send HTML or plain text as the error body, for example,
// from a reverse proxy, so the body is parsed only if it is JSON.
func resultFrom(header http.Header, body []byte) types.IResult {
	if len(body) == 0 || !HasMediaType(header, "application/json") {
		return nil
	}

	// NOTE: A Result has no numbers, so the plain decoding suffices here.
	var jsonable any
	if err := json.Unmarshal(body, &jsonable); err != nil {
		return nil
	}

	result, err := jsonization.ResultFromJsonable(jsonable)
	if err != nil {
		return nil
	}
	return result
}

// Unexpected gives the error of a response which can not be de-serialized.
func Unexpected(response *http.Response, body []byte, cause error) *client.UnexpectedResponseError {
	return &client.UnexpectedResponseError{
		StatusCode: response.StatusCode,
		Header:     response.Header,
		Body:       body,
		Err:        cause,
	}
}

// HasMediaType checks that the Content-Type in header is mediaType, given in
// lower case, such as "application/json".
//
// The parameters, such as charset=utf-8, are ignored, and the media types
// are compared regardless of the case, as RFC 9110 prescribes.
func HasMediaType(header http.Header, mediaType string) bool {
	contentType := header.Get("Content-Type")
	if contentType == "" {
		return false
	}

	got, _, _ := strings.Cut(contentType, ";")
	return strings.ToLower(strings.TrimSpace(got)) == mediaType
}

// ExpectMediaType returns an error if the Content-Type of the response is
// not mediaType.
func ExpectMediaType(response *http.Response, mediaType string) error {
	if HasMediaType(response.Header, mediaType) {
		return nil
	}
	return fmt.Errorf(
		"expected the Content-Type %s, but got: %q",
		mediaType, response.Header.Get("Content-Type"),
	)
}
