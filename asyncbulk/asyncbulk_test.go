// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package asyncbulk_test

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/eclipse-aascw/aas-client3.2-golang/asyncbulk"
	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	"github.com/eclipse-aascw/aas-client3.2-golang/internal/golden"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

const handleID = "some/handle"

// dir is the directory of the golden files of this package in testdata/.
const dir = "async_bulk/"

// none adapts an operation without a result to golden.Call.
func none(err error) (struct{}, error) {
	return struct{}{}, err
}

func running(t *testing.T, retryAfter string) golden.Response {
	t.Helper()

	result := types.NewBaseOperationResult(types.ExecutionStateRunning)
	result.SetSuccess(new(true))

	response := golden.Respond(t, result, http.StatusOK)
	if retryAfter != "" {
		response.Header.Set("Retry-After", retryAfter)
	}
	return response
}

func found() golden.Response {
	return golden.Response{
		StatusCode: http.StatusFound,
		Header:     http.Header{"Location": {"/bulk/result/some%2Fhandle"}},
	}
}

func TestRunning(t *testing.T) {
	got := golden.Call(t, dir+"bulk_get_async_status", running(t, "3"),
		func(server client.Server) (*asyncbulk.BulkStatus, error) {
			return asyncbulk.BulkGetAsyncStatus(t.Context(), server, handleID)
		},
		golden.NotFollowingRedirects)

	if got.Finished() {
		t.Fatal("expected the bulk operation to run")
	}
	if got.Running.ExecutionState() != types.ExecutionStateRunning {
		t.Fatalf("expected the execution state Running, but got %v", got.Running.ExecutionState())
	}
	if got.RetryAfter == nil || *got.RetryAfter != 3*time.Second {
		t.Fatalf("expected Retry-After of 3s, but got %v", got.RetryAfter)
	}
}

func TestRunningWithoutRetryAfter(t *testing.T) {
	server, _ := golden.NewServer(running(t, ""))
	got, err := asyncbulk.BulkGetAsyncStatus(t.Context(), server, handleID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Finished() || got.RetryAfter != nil {
		t.Fatalf("expected a running status without Retry-After, but got %+v", got)
	}
}

func TestFinished(t *testing.T) {
	server, _ := golden.NewServer(found())
	got, err := asyncbulk.BulkGetAsyncStatus(t.Context(), server, handleID)
	if err != nil {
		t.Fatal(err)
	}
	if !got.Finished() || got.Running != nil {
		t.Fatalf("expected the bulk operation to be finished, but got %+v", got)
	}
}

func TestInvalidRetryAfter(t *testing.T) {
	// The full-width digit is a digit for Unicode, but not for HTTP.
	fullWidthOne := string([]rune{0xff11})
	for _, value := range []string{
		"soon", "-1", "+1", "1.5", "Wed, 21 Oct 2026 07:28:00 GMT", fullWidthOne,
		"99999999999999999999", "9223372036854775807",
	} {
		server, _ := golden.NewServer(running(t, value))
		_, err := asyncbulk.BulkGetAsyncStatus(t.Context(), server, handleID)
		var unexpected *client.UnexpectedResponseError
		if !errors.As(err, &unexpected) {
			t.Fatalf("%q: expected an UnexpectedResponseError, but got %v", value, err)
		}
	}
}

func TestRedirectWithoutLocation(t *testing.T) {
	server, _ := golden.NewServer(golden.Response{StatusCode: http.StatusFound, Header: http.Header{}})
	_, err := asyncbulk.BulkGetAsyncStatus(t.Context(), server, handleID)
	var unexpected *client.UnexpectedResponseError
	if !errors.As(err, &unexpected) {
		t.Fatalf("expected an UnexpectedResponseError, but got %v", err)
	}
}

func TestFollowedRedirectIsRefused(t *testing.T) {
	// A transport which follows the redirect anyway gives the 204 of the
	// result, which the status endpoint never gives.
	server, _ := golden.NewServer(golden.NoContent())
	_, err := asyncbulk.BulkGetAsyncStatus(t.Context(), server, handleID)
	var httpErr *client.HTTPError
	if !errors.As(err, &httpErr) || httpErr.StatusCode != http.StatusNoContent {
		t.Fatalf("expected an HTTPError with 204, but got %v", err)
	}
}

func TestRedirectIsNotFollowedOverTheWire(t *testing.T) {
	var resultFetched atomic.Bool
	mux := http.NewServeMux()
	mux.HandleFunc("/bulk/status/{handle}", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/bulk/result/"+r.PathValue("handle"), http.StatusFound)
	})
	mux.HandleFunc("/bulk/result/{handle}", func(w http.ResponseWriter, _ *http.Request) {
		resultFetched.Store(true)
		w.WriteHeader(http.StatusNoContent)
	})
	httpServer := httptest.NewServer(mux)
	defer httpServer.Close()

	httpClient := httpServer.Client()
	server := client.Server{HTTPClient: httpClient, BaseURL: httpServer.URL}

	got, err := asyncbulk.BulkGetAsyncStatus(t.Context(), server, "abc")
	if err != nil {
		t.Fatal(err)
	}
	if !got.Finished() {
		t.Fatal("expected the bulk operation to be finished")
	}
	if resultFetched.Load() {
		t.Fatal("expected the result not to be fetched")
	}
	if httpClient.CheckRedirect != nil {
		t.Fatal("expected the *http.Client of the users to be left alone")
	}
}

func TestSuccess(t *testing.T) {
	golden.Call(t, dir+"bulk_get_async_result", golden.NoContent(),
		func(server client.Server) (struct{}, error) {
			return none(asyncbulk.BulkGetAsyncResult(t.Context(), server, handleID))
		})
}

func TestFailureGivesTheMessages(t *testing.T) {
	result := types.NewResult()
	result.SetMessages([]types.IMessage{
		types.NewMessage(types.MessageTypeEnumError, "Descriptor urn:example:aas:1 already exists"),
	})

	server, _ := golden.NewServer(golden.Respond(t, result, http.StatusBadRequest))
	err := asyncbulk.BulkGetAsyncResult(t.Context(), server, handleID)
	if !errors.Is(err, client.ErrBadRequest) {
		t.Fatalf("expected ErrBadRequest, but got %v", err)
	}

	var httpErr *client.HTTPError
	if !errors.As(err, &httpErr) || httpErr.Result == nil {
		t.Fatalf("expected an HTTPError with the messages, but got %v", err)
	}
	messages := httpErr.Result.Messages()
	if len(messages) != 1 || messages[0].Text() != "Descriptor urn:example:aas:1 already exists" {
		t.Fatalf("unexpected messages: %v", messages)
	}
}
