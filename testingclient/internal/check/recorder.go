// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package check

import (
	"fmt"
	"io"
	"net/http"
	"slices"

	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient"
)

// Exchange is one request and its response, as they passed the transport.
type Exchange struct {
	// Request is the request as sent.
	Request *http.Request

	// StatusCode is the status code of the response.
	StatusCode int

	// Header holds the headers of the response.
	Header http.Header

	// Body is the body of the response as read so far; nil for downloads,
	// whose bodies are only counted.
	Body []byte

	// Received is the number of the bytes of the body read so far.
	Received int64

	// ContentLength is the Content-Length of the response, or -1 if unknown.
	ContentLength int64
}

// recorder is an http.RoundTripper which records the exchanges of one call.
//
// A recorder belongs to a single call, so it needs no lock: the redirects
// are sent one after the other, and a download is read by one goroutine.
type recorder struct {
	next      http.RoundTripper
	operation string

	// countOnly tells to count the bytes of the bodies instead of keeping
	// them, for the downloads.
	countOnly bool

	exchanges []*Exchange
}

// RoundTrip sends the request with the transport of the user, and records
// the response while it is read.
func (r *recorder) RoundTrip(request *http.Request) (*http.Response, error) {
	response, err := r.next.RoundTrip(request)
	if err != nil {
		return nil, err
	}

	x := &Exchange{
		Request:       request,
		StatusCode:    response.StatusCode,
		Header:        response.Header,
		ContentLength: response.ContentLength,
	}
	r.exchanges = append(r.exchanges, x)

	response.Body = &recordingBody{
		ReadCloser: response.Body, exchange: x, keep: !r.countOnly, operation: r.operation,
	}
	return response, nil
}

// last gives the last exchange, or an empty one if nothing was sent.
func (r *recorder) last() *Exchange {
	if len(r.exchanges) == 0 {
		return &Exchange{ContentLength: -1}
	}
	return r.exchanges[len(r.exchanges)-1]
}

// recordingBody keeps or counts the bytes of a body as they are read.
type recordingBody struct {
	io.ReadCloser
	exchange  *Exchange
	keep      bool
	operation string
}

// Read reads from the body, and, at the end of a counted body, checks that
// the number of the received bytes equals Content-Length, if the server
// sent it.
func (b *recordingBody) Read(p []byte) (int, error) {
	n, err := b.ReadCloser.Read(p)
	b.exchange.Received += int64(n)
	if b.keep {
		b.exchange.Body = append(b.exchange.Body, p[:n]...)
	}

	if err == io.EOF && !b.keep &&
		b.exchange.ContentLength >= 0 && b.exchange.Received != b.exchange.ContentLength {
		return n, &testingclient.ViolationError{
			Operation: b.operation,
			Violations: []string{fmt.Sprintf(
				"the download has %d bytes, but the server announced %d in Content-Length",
				b.exchange.Received, b.exchange.ContentLength,
			)},
		}
	}
	return n, err
}

// recordingServer gives a copy of server whose *http.Client is a shallow copy
// of the original with the recorder wrapped around its transport.
func recordingServer(server client.Server, r *recorder) client.Server {
	original := server.HTTPClient
	if original == nil {
		original = http.DefaultClient
	}

	copied := *original
	r.next = copied.Transport
	if r.next == nil {
		r.next = http.DefaultTransport
	}
	copied.Transport = r

	return client.Server{HTTPClient: &copied, BaseURL: server.BaseURL}
}

// Record gives a copy of server whose exchanges are recorded, and a function
// which gives them so far, for the variants which wrap the testing client,
// such as the sequential one, which needs the status code of a call.
//
// The recording is not safe for concurrent calls; record each call
// separately.
func Record(server client.Server, operation string) (client.Server, func() []*Exchange) {
	r := &recorder{operation: operation}
	return recordingServer(server, r), func() []*Exchange {
		return slices.Clone(r.exchanges)
	}
}
