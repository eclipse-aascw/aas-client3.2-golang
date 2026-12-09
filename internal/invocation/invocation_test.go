// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package invocation_test

import (
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	"github.com/eclipse-aascw/aas-client3.2-golang/internal/invocation"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

func response(statusCode int, header http.Header, body string) *http.Response {
	if header == nil {
		header = http.Header{}
	}
	if body != "" {
		header.Set("Content-Type", "application/json")
	}
	request, _ := http.NewRequest(http.MethodGet, "https://example.com/api/op/operation-status/h", nil)
	return &http.Response{
		StatusCode: statusCode,
		Header:     header,
		Body:       io.NopCloser(strings.NewReader(body)),
		Request:    request,
	}
}

func TestHandleFromLocation(t *testing.T) {
	for location, expected := range map[string]string{
		"http://example.com/submodels/c20x/submodel-elements/op/operation-status/SMREPO-ASYNC-0WWh_q3M": "SMREPO-ASYNC-0WWh_q3M",
		"/submodel-elements/op/operation-status/h-1?x=1":                                                "h-1",
		"/submodel-elements/op/operation-status/h%2F1%20x":                                              "h/1 x",
		"/submodel-elements/op/operation-status/h-1/$value":                                             "h-1",
	} {
		got, err := invocation.HandleFromLocation(location, invocation.StatusSegment)
		if err != nil || got != expected {
			t.Fatalf("%q: expected %q, but got %q and %v", location, expected, got, err)
		}
	}
}

func TestValueSuffixOnlyForTheInvocations(t *testing.T) {
	// NOTE: Part 2 defines no /$value for the status of the bulk operations.
	if _, err := invocation.HandleFromLocation("/bulk/status/h-1/$value", "/bulk/status/"); err == nil {
		t.Fatal("expected an error for /$value after the status of a bulk operation")
	}
	if got, err := invocation.HandleFromLocation("/bulk/status/h-1", "/bulk/status/"); err != nil || got != "h-1" {
		t.Fatalf("expected the handle h-1, but got %q and %v", got, err)
	}
}

func TestHandleIsEncodedAgainOnlyAsASegment(t *testing.T) {
	if got, err := invocation.EncodeHandleID("h/1 x"); err != nil || got != "h%2F1%20x" {
		t.Fatalf("unexpected encoding: %q, %v", got, err)
	}
	if got, err := invocation.EncodeHandleID("aDE"); err != nil || got != "aDE" {
		t.Fatalf("unexpected encoding: %q, %v", got, err)
	}
}

func TestHandleWhichIsNoSegment(t *testing.T) {
	for _, handleID := range []string{"", ".", ".."} {
		if _, err := invocation.EncodeHandleID(handleID); !errors.Is(err, client.ErrInvalidArgument) {
			t.Fatalf("%q: expected an ErrInvalidArgument, but got %v", handleID, err)
		}
	}
}

func TestLocationWithoutAHandle(t *testing.T) {
	for _, location := range []string{
		"/submodel-elements/op",
		"/submodel-elements/op/operation-status/",
		"/submodel-elements/op/operation-status/h/more",
		"/submodel-elements/op/operation-status/$value",
	} {
		if _, err := invocation.HandleFromLocation(location, invocation.StatusSegment); err == nil {
			t.Fatalf("%q: expected an error", location)
		}
	}
}

func TestAccepted(t *testing.T) {
	handle, err := invocation.ParseAccepted(
		response(202, http.Header{"Location": {"/op/operation-status/h-1"}}, ""), invocation.StatusSegment,
	)
	if err != nil || handle.HandleID() != "h-1" {
		t.Fatalf("expected the handle h-1, but got %v and %v", handle, err)
	}

	_, err = invocation.ParseAccepted(response(202, nil, ""), invocation.StatusSegment)
	var unexpected *client.UnexpectedResponseError
	if !errors.As(err, &unexpected) || !strings.Contains(err.Error(), "Location") {
		t.Fatalf("expected an UnexpectedResponseError on the Location, but got %v", err)
	}

	_, err = invocation.ParseAccepted(
		response(200, http.Header{"Location": {"/op/operation-status/h-1"}}, ""), invocation.StatusSegment,
	)
	var httpError *client.HTTPError
	if !errors.As(err, &httpError) {
		t.Fatalf("expected an HTTPError, but got %v", err)
	}
}

func TestStatus(t *testing.T) {
	for body, expected := range map[string]types.ExecutionState{
		`{"executionState": "Running", "success": true}`:                          types.ExecutionStateRunning,
		`{"executionState": "Completed", "success": true, "outputArguments": []}`: types.ExecutionStateCompleted,
	} {
		status, err := invocation.ParseStatus(response(200, nil, body))
		if err != nil || status.ExecutionState() != expected {
			t.Fatalf("%s: expected %v, but got %v and %v", body, expected, status, err)
		}
		if _, ok := status.(*types.BaseOperationResult); !ok {
			t.Fatalf("%s: expected a *types.BaseOperationResult, but got %T", body, status)
		}
	}
}

func TestStatusErrors(t *testing.T) {
	for name, aResponse := range map[string]*http.Response{
		"redirect which was not followed": response(302, http.Header{"Location": {"https://elsewhere.com/op/operation-results/h"}}, ""),
		"redirect without location":       response(302, nil, ""),
		"invalid state":                   response(200, nil, `{"executionState": "?"}`),
	} {
		_, err := invocation.ParseStatus(aResponse)
		var unexpected *client.UnexpectedResponseError
		if !errors.As(err, &unexpected) {
			t.Fatalf("%s: expected an UnexpectedResponseError, but got %v", name, err)
		}
	}
}

func TestCheckRedirect(t *testing.T) {
	checkRedirect := invocation.CheckRedirect("https://example.com/api")
	via := []*http.Request{response(302, nil, "").Request}

	for location, followed := range map[string]bool{
		"https://example.com/api/op/operation-results/h":      true,
		"https://EXAMPLE.com:443/api/op/operation-results/h":  true,
		"https://elsewhere.com/api/op/operation-results/h":    false,
		"http://example.com/api/op/operation-results/h":       false,
		"https://example.com:8443/api/op/operation-results/h": false,
	} {
		request, err := http.NewRequest(http.MethodGet, location, nil)
		if err != nil {
			t.Fatal(err)
		}

		err = checkRedirect(&http.Client{}, request, via)
		if followed != (err == nil) || (!followed && !errors.Is(err, http.ErrUseLastResponse)) {
			t.Fatalf("%q: expected followed %v, but got %v", location, followed, err)
		}
	}
}
