// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package asyncbulk_test

import (
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	"github.com/eclipse-aascw/aas-client3.2-golang/internal/golden"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/asyncbulk"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

const handleID = "some/handle"

func server(responses ...golden.Response) client.Server {
	s, _ := golden.NewServer(responses...)
	return s
}

// violation asserts that err is a violation which mentions text.
func violation(t *testing.T, err error, text string) {
	t.Helper()
	var v *testingclient.ViolationError
	if !errors.As(err, &v) {
		t.Fatalf("expected a violation, but got: %v", err)
	}
	if !strings.Contains(v.Error(), text) {
		t.Fatalf("expected the violation to mention %q, but got: %v", text, v)
	}
}

func noViolation(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func found(location string) golden.Response {
	return golden.Response{StatusCode: http.StatusFound, Header: http.Header{"Location": {location}}}
}

func status(state types.ExecutionState) *types.BaseOperationResult {
	return types.NewBaseOperationResult(state)
}

func TestRunning(t *testing.T) {
	got, err := asyncbulk.BulkGetAsyncStatus(t.Context(), server(golden.Respond(t, status(types.ExecutionStateRunning), 200)), handleID)
	noViolation(t, err)
	if got.Finished() {
		t.Fatal("expected the bulk operation to run")
	}
}

func TestStatusOtherThanRunning(t *testing.T) {
	_, err := asyncbulk.BulkGetAsyncStatus(t.Context(), server(golden.Respond(t, status(types.ExecutionStateCompleted), 200)), handleID)
	violation(t, err, "only while the bulk operation runs")
}

func TestFinished(t *testing.T) {
	got, err := asyncbulk.BulkGetAsyncStatus(t.Context(), server(found("/bulk/result/some%2Fhandle")), handleID)
	noViolation(t, err)
	if !got.Finished() {
		t.Fatal("expected the bulk operation to be finished")
	}
}

func TestFinishedWithARedirectElsewhere(t *testing.T) {
	_, err := asyncbulk.BulkGetAsyncStatus(t.Context(), server(found("/bulk/result/other")), handleID)
	violation(t, err, "must redirect to /bulk/result/")
}

func TestResult(t *testing.T) {
	noViolation(t, asyncbulk.BulkGetAsyncResult(t.Context(), server(golden.NoContent()), handleID))

	// A failed bulk operation is an error of the client, not a violation.
	err := asyncbulk.BulkGetAsyncResult(t.Context(), server(golden.JSON(http.StatusBadRequest, []byte(`{"messages": []}`))), handleID)
	var v *testingclient.ViolationError
	if errors.As(err, &v) || !errors.Is(err, client.ErrBadRequest) {
		t.Fatalf("expected ErrBadRequest, but got: %v", err)
	}
}

func TestEmptyHandleIsAPrecondition(t *testing.T) {
	err := asyncbulk.BulkGetAsyncResult(t.Context(), server(), "")
	violation(t, err, "precondition")
}

func TestDotSegmentHandleIsAPrecondition(t *testing.T) {
	// NOTE: The client sends the handle as a path segment, and ".." would
	// address another resource.
	s, transport := golden.NewServer()
	_, err := asyncbulk.BulkGetAsyncStatus(t.Context(), s, "..")
	violation(t, err, "precondition")
	if len(transport.Exchanges()) != 0 {
		t.Fatalf("expected no request, but got %d", len(transport.Exchanges()))
	}
}
