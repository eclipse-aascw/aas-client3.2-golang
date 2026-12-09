// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

// Package interruption sends a request whose connection drops in the middle
// of the body.
//
// It is the counterpart of _interruption.py of the Python testing client.
// The transports send a request completely or not at all, so the request is
// sent over a connection of its own: it announces the whole body in
// Content-Length, sends only a part of it, and closes the connection, as
// a client does which crashes or loses its network during an upload.
//
// The client builds its requests in unexported functions, so [Capture] runs
// a function of the client with a transport which keeps the request instead
// of sending it.
package interruption

import (
	"bytes"
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"math"
	"net"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/eclipse-aascw/aas-client3.2-golang/client"
)

// errCaptured stops the client once the request is captured.
var errCaptured = errors.New("the request was captured instead of sent")

// capturer keeps the first request and its body, and sends nothing.
type capturer struct {
	request *http.Request
	body    []byte
	err     error
}

func (c *capturer) RoundTrip(request *http.Request) (*http.Response, error) {
	if c.request == nil {
		c.request = request
		if request.Body != nil {
			c.body, c.err = io.ReadAll(request.Body)
			_ = request.Body.Close()
		}
	}
	return nil, errCaptured
}

// Capture gives the request, and its body, which call sends to server,
// without sending it. The headers which the transport of the server would
// add, such as Authorization, are not there.
func Capture(server client.Server, call func(server client.Server) error) (*http.Request, []byte, error) {
	c := &capturer{}
	err := call(client.Server{HTTPClient: &http.Client{Transport: c}, BaseURL: server.BaseURL})
	switch {
	case c.request == nil && err != nil:
		return nil, nil, err
	case c.request == nil:
		return nil, nil, errors.New("the client sent no request")
	case c.err != nil:
		return nil, nil, fmt.Errorf("reading the body of the request: %w", c.err)
	}
	return c.request, c.body, nil
}

// SendCut sends the request with the body, but drops the connection after
// the fraction of the body, between 0 (only the headers) and 1 (the whole
// body, but the response is never read).
//
// The header is added to the headers of the request, such as Authorization,
// since the request bypasses the transport which would add it otherwise.
// After the connection is dropped, SendCut waits for settle, so that the
// server notices it before the state is read again.
func SendCut(
	ctx context.Context,
	request *http.Request,
	body []byte,
	fraction float64,
	header http.Header,
	settle time.Duration,
) error {
	if math.IsNaN(fraction) || fraction < 0 || fraction > 1 {
		return fmt.Errorf("expected the fraction in [0, 1], but got %v", fraction)
	}

	address := request.URL.Host
	if request.URL.Port() == "" {
		address = net.JoinHostPort(request.URL.Hostname(), map[string]string{"http": "80", "https": "443"}[request.URL.Scheme])
	}

	dialer := &net.Dialer{Timeout: 30 * time.Second}
	var connection net.Conn
	var err error
	switch request.URL.Scheme {
	case "http":
		connection, err = dialer.DialContext(ctx, "tcp", address)
	case "https":
		connection, err = (&tls.Dialer{NetDialer: dialer}).DialContext(ctx, "tcp", address)
	default:
		return fmt.Errorf("expected an HTTP or HTTPS URL, but got %q", request.URL)
	}
	if err != nil {
		return err
	}

	headers := request.Header.Clone()
	for name, values := range header {
		headers[name] = values
	}
	headers.Set("Content-Length", strconv.Itoa(len(body)))
	host := request.Host
	if host == "" {
		host = request.URL.Host
	}

	var message bytes.Buffer
	fmt.Fprintf(&message, "%s %s HTTP/1.1\r\nHost: %s\r\n", request.Method, request.URL.RequestURI(), host)
	_ = headers.Write(&message)
	message.WriteString("\r\n")
	message.Write(body[:int(float64(len(body))*fraction)])

	// A server which stops reading must not block the write past the
	// context: the write ends at the deadline, or when the context is done.
	if deadline, ok := ctx.Deadline(); ok {
		_ = connection.SetWriteDeadline(deadline)
	}
	stop := context.AfterFunc(ctx, func() { _ = connection.Close() })
	defer stop()

	// The server may answer and close before it got the whole part, such as
	// with a 400; the request is cut either way, so a failed write is fine.
	_, err = connection.Write(message.Bytes())
	_ = connection.Close()
	if errors.Is(err, os.ErrDeadlineExceeded) {
		// The deadline of the write is that of the context, whose timer may
		// fire a moment later.
		<-ctx.Done()
	}
	if err := ctx.Err(); err != nil {
		return err
	}

	select {
	case <-time.After(settle):
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
