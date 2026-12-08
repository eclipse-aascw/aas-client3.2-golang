// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package interruption

// The tests of TestSendCut of test_testing_client_contracts.py of
// aas-client3.2-python, and of Capture.

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	"github.com/eclipse-aascw/aas-client3.2-golang/submodelrepository"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

// received sends a request cut at the fraction, and gives what the server
// received.
func received(t *testing.T, fraction float64, body []byte) (head string, gotBody []byte) {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = listener.Close() }()

	done := make(chan []byte)
	go func() {
		connection, err := listener.Accept()
		if err != nil {
			done <- nil
			return
		}
		defer func() { _ = connection.Close() }()
		data, _ := io.ReadAll(connection)
		done <- data
	}()

	request, err := http.NewRequest(http.MethodPut, "http://"+listener.Addr().String()+"/submodels/abc?level=core", nil)
	if err != nil {
		t.Fatal(err)
	}
	request.Header.Set("Content-Type", "application/json")
	if err := SendCut(t.Context(), request, body, fraction, http.Header{"Authorization": {"Bearer token"}}, 0); err != nil {
		t.Fatal(err)
	}

	before, after, _ := bytes.Cut(<-done, []byte("\r\n\r\n"))
	return string(before), after
}

func TestSendCutInTheMiddle(t *testing.T) {
	head, body := received(t, 0.5, []byte("0123456789"))
	for _, want := range []string{"PUT /submodels/abc?level=core HTTP/1.1\r\n", "Content-Length: 10", "Authorization: Bearer token"} {
		if !strings.Contains(head, want) {
			t.Errorf("expected %q in the head, but got %q", want, head)
		}
	}
	if string(body) != "01234" {
		t.Fatalf("expected the first half of the body, but got %q", body)
	}
}

func TestSendCutBeforeTheBody(t *testing.T) {
	if _, body := received(t, 0, []byte("0123456789")); len(body) != 0 {
		t.Fatalf("expected no body, but got %q", body)
	}
}

func TestSendCutWholeBody(t *testing.T) {
	if _, body := received(t, 1, []byte("0123456789")); string(body) != "0123456789" {
		t.Fatalf("expected the whole body, but got %q", body)
	}
}

func TestSendCutRefusesAFractionOutOfRange(t *testing.T) {
	request, _ := http.NewRequest(http.MethodPut, "http://127.0.0.1:1/", nil)
	if err := SendCut(t.Context(), request, nil, 1.5, nil, 0); err == nil {
		t.Fatal("expected the fraction to be refused")
	}
}

func TestCaptureGivesTheRequestOfTheClient(t *testing.T) {
	server := client.Server{BaseURL: "http://example.com/api"}
	request, body, err := Capture(server, func(s client.Server) error {
		return submodelrepository.PutSubmodelByID(t.Context(), s, "urn:a", types.NewSubmodel("urn:a"))
	})
	if err != nil {
		t.Fatal(err)
	}
	if request.Method != http.MethodPut || request.URL.String() != "http://example.com/api/submodels/dXJuOmE" ||
		!strings.Contains(string(body), `"urn:a"`) {
		t.Fatalf("expected the request of the client, but got %s %s %q", request.Method, request.URL, body)
	}
}

// stalled sends a large request to a server which accepts the connection
// but never reads, and gives the error of SendCut.
func stalled(ctx context.Context, t *testing.T) error {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = listener.Close() }()
	accepted := make(chan net.Conn, 1)
	go func() {
		connection, _ := listener.Accept()
		accepted <- connection
	}()
	defer func() {
		if connection := <-accepted; connection != nil {
			_ = connection.Close()
		}
	}()

	request, err := http.NewRequest(http.MethodPut, "http://"+listener.Addr().String()+"/", nil)
	if err != nil {
		t.Fatal(err)
	}
	started := time.Now()
	// Far more than the buffers of the sockets take.
	err = SendCut(ctx, request, make([]byte, 64<<20), 1, nil, 0)
	if elapsed := time.Since(started); elapsed > 5*time.Second {
		t.Fatalf("expected the write to end with the context, but it took %v", elapsed)
	}
	return err
}

func TestSendCutStopsAtTheDeadline(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 200*time.Millisecond)
	defer cancel()
	if err := stalled(ctx, t); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expected the deadline to end the write, but got: %v", err)
	}
}

func TestSendCutStopsWhenCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	time.AfterFunc(200*time.Millisecond, cancel)
	if err := stalled(ctx, t); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected the cancellation to end the write, but got: %v", err)
	}
}
