// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package exchange_test

import (
	"bytes"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	"github.com/eclipse-aascw/aas-client3.2-golang/internal/exchange"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

const resultBody = `{"messages": [{"messageType": "Error", "text": "Submodel not found", "code": "AAS-404"}]}`

func response(statusCode int, body string, contentType string) *http.Response {
	return &http.Response{
		StatusCode: statusCode,
		Header:     http.Header{"Content-Type": {contentType}},
		Body:       io.NopCloser(strings.NewReader(body)),
	}
}

func TestMappingOfStatusCodes(t *testing.T) {
	sentinels := []error{
		client.ErrBadRequest, client.ErrUnauthorized, client.ErrForbidden, client.ErrNotFound,
		client.ErrMethodNotAllowed, client.ErrConflict, client.ErrNotImplementedByServer,
	}

	for statusCode, expected := range map[int]error{
		400: client.ErrBadRequest,
		401: client.ErrUnauthorized,
		403: client.ErrForbidden,
		404: client.ErrNotFound,
		405: client.ErrMethodNotAllowed,
		409: client.ErrConflict,
		501: client.ErrNotImplementedByServer,
		500: nil,
		418: nil,
		302: nil,
	} {
		err := exchange.Expect(response(statusCode, "", "application/json"), http.StatusOK)

		var httpError *client.HTTPError
		if !errors.As(err, &httpError) || httpError.StatusCode != statusCode {
			t.Fatalf("%d: expected an HTTPError, but got %v", statusCode, err)
		}
		for _, sentinel := range sentinels {
			if errors.Is(err, sentinel) != (sentinel == expected) {
				t.Fatalf("%d: unexpected match of %v", statusCode, sentinel)
			}
		}
	}
}

func TestExpected(t *testing.T) {
	if err := exchange.Expect(response(201, "", ""), http.StatusOK, http.StatusCreated); err != nil {
		t.Fatal(err)
	}
}

func TestResultIsParsed(t *testing.T) {
	err := exchange.Expect(response(404, resultBody, "application/json; charset=utf-8"), http.StatusOK)

	var httpError *client.HTTPError
	if !errors.As(err, &httpError) || httpError.Result == nil {
		t.Fatalf("expected an HTTPError with a result, but got %v", err)
	}
	messages := httpError.Result.Messages()
	if len(messages) != 1 || messages[0].MessageType() != types.MessageTypeEnumError ||
		messages[0].Text() != "Submodel not found" {
		t.Fatalf("unexpected messages: %v", messages)
	}
	if got := err.Error(); got != "unexpected status code 404; Error (AAS-404): Submodel not found" {
		t.Fatalf("unexpected message: %q", got)
	}
}

func TestResultWithAnotherContentTypeIsNotParsed(t *testing.T) {
	err := exchange.Expect(response(404, resultBody, "text/plain"), http.StatusOK)

	var httpError *client.HTTPError
	if !errors.As(err, &httpError) || httpError.Result != nil {
		t.Fatalf("expected an HTTPError without a result, but got %v", err)
	}
	if err.Error() != "unexpected status code 404" {
		t.Fatalf("unexpected message: %q", err.Error())
	}
}

func TestBodyWhichIsNotAResult(t *testing.T) {
	for _, body := range []string{"", "<html>Bad Gateway</html>", "\xff\xfe", "[1, 2, 3]", `{"messages": "oops"}`} {
		err := exchange.Expect(response(502, body, "application/json"), http.StatusOK)

		var httpError *client.HTTPError
		if !errors.As(err, &httpError) || httpError.Result != nil || err.Error() != "unexpected status code 502" {
			t.Fatalf("%q: unexpected error %v", body, err)
		}
	}
}

// countingReader gives the bytes in chunks, and counts the bytes read.
type countingReader struct {
	remaining int
	read      int
}

func (r *countingReader) Read(p []byte) (int, error) {
	if r.remaining == 0 {
		return 0, io.EOF
	}
	n := min(len(p), r.remaining, 64*1024)
	for i := range n {
		p[i] = 'x'
	}
	r.remaining -= n
	r.read += n
	return n, nil
}

func TestErrorBodyIsTruncated(t *testing.T) {
	body := &countingReader{remaining: 64 * 1024 * 1000}
	err := exchange.Expect(&http.Response{
		StatusCode: 500,
		Header:     http.Header{"Content-Type": {"application/json"}},
		Body:       io.NopCloser(body),
	}, http.StatusOK)

	var httpError *client.HTTPError
	if !errors.As(err, &httpError) || len(httpError.Body) != exchange.MaxErrorBodySize {
		t.Fatalf("expected a body of %d bytes, but got %v", exchange.MaxErrorBodySize, err)
	}
	if !bytes.Equal(httpError.Body, bytes.Repeat([]byte("x"), exchange.MaxErrorBodySize)) {
		t.Fatalf("unexpected body")
	}
	// The rest of the body must not be read.
	if body.read > exchange.MaxErrorBodySize+64*1024 {
		t.Fatalf("expected the rest of the body unread, but read %d bytes", body.read)
	}
}

// roundTripper answers every request with its function.
type roundTripper func(*http.Request) (*http.Response, error)

func (f roundTripper) RoundTrip(request *http.Request) (*http.Response, error) { return f(request) }

func TestDoTruncatesTheErrorBody(t *testing.T) {
	body := &countingReader{remaining: 64 * 1024 * 1000}
	server := client.Server{HTTPClient: &http.Client{Transport: roundTripper(func(*http.Request) (*http.Response, error) {
		return &http.Response{
			StatusCode: 500,
			Header:     http.Header{"Content-Type": {"text/plain"}},
			Body:       io.NopCloser(body),
		}, nil
	})}}
	request, err := http.NewRequestWithContext(t.Context(), http.MethodGet, "http://example.com/submodels", nil)
	if err != nil {
		t.Fatal(err)
	}

	got, err := exchange.Do(server, request)
	if err != nil {
		t.Fatal(err)
	}
	read, err := io.ReadAll(got.Body)
	if err != nil || len(read) != exchange.MaxErrorBodySize {
		t.Fatalf("expected a body of %d bytes, but got %d, %v", exchange.MaxErrorBodySize, len(read), err)
	}
	// The rest of the body must not be read.
	if body.read > exchange.MaxErrorBodySize+64*1024 {
		t.Fatalf("expected the rest of the body unread, but read %d bytes", body.read)
	}
}

func TestUnexpectedResponseMessage(t *testing.T) {
	err := exchange.Unexpected(response(200, "{", "application/json"), []byte("{"), errors.New("expecting value"))
	if err.Error() != "failed to de-serialize the response with the status code 200: expecting value" {
		t.Fatalf("unexpected message: %q", err.Error())
	}
}

func TestMediaType(t *testing.T) {
	for contentType, expected := range map[string]bool{
		"application/json":                true,
		"Application/JSON; charset=utf-8": true,
		" application/json ;q=1":          true,
		"application/json-patch+json":     false,
		"text/plain":                      false,
		"":                                false,
	} {
		if got := exchange.HasMediaType(http.Header{"Content-Type": {contentType}}, "application/json"); got != expected {
			t.Fatalf("%q: expected %v, but got %v", contentType, expected, got)
		}
	}
}

func TestEncodeID(t *testing.T) {
	if got := exchange.EncodeID("https://example.com/ids/sm/1?x=ü"); got != "aHR0cHM6Ly9leGFtcGxlLmNvbS9pZHMvc20vMT94PcO8" {
		t.Fatalf("unexpected encoding: %q", got)
	}
	if got := exchange.EncodeSegment("motor.list[0]/a b"); got != "motor.list%5B0%5D%2Fa%20b" {
		t.Fatalf("unexpected encoding: %q", got)
	}
}

func TestPathSegment(t *testing.T) {
	if got, err := exchange.PathSegment("ID-short path", "motor..speed"); err != nil || got != "motor..speed" {
		t.Fatalf("unexpected encoding: %q, %v", got, err)
	}
	for _, text := range []string{"", ".", ".."} {
		if _, err := exchange.PathSegment("ID-short path", text); !errors.Is(err, client.ErrInvalidArgument) {
			t.Fatalf("%q: expected an ErrInvalidArgument, but got %v", text, err)
		}
	}
}

func TestIDSegment(t *testing.T) {
	if got, err := exchange.IDSegment("submodel identifier", "."); err != nil || got != "Lg" {
		t.Fatalf("unexpected encoding: %q, %v", got, err)
	}
	if _, err := exchange.IDSegment("submodel identifier", ""); !errors.Is(err, client.ErrInvalidArgument) {
		t.Fatalf("expected an ErrInvalidArgument, but got %v", err)
	}
}
