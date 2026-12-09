// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package bulk_test

import (
	"errors"
	"io"
	"net/http"
	"testing"

	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	"github.com/eclipse-aascw/aas-client3.2-golang/internal/bulk"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

func TestEmptyBulkRequestsAreRefused(t *testing.T) {
	_, err := bulk.NewDescriptorsRequest[types.ISubmodelDescriptor](
		t.Context(), http.MethodPost, "https://example.com/bulk/submodel-descriptors", nil,
	)
	if !errors.Is(err, client.ErrInvalidArgument) {
		t.Fatalf("expected ErrInvalidArgument, but got %v", err)
	}

	_, err = bulk.NewIdentifiersRequest(t.Context(), "https://example.com/bulk/submodel-descriptors", []string{})
	if !errors.Is(err, client.ErrInvalidArgument) {
		t.Fatalf("expected ErrInvalidArgument, but got %v", err)
	}
}

func TestIdentifiersAreSentAsTheyAre(t *testing.T) {
	request, err := bulk.NewIdentifiersRequest(t.Context(), "https://example.com/bulk/submodel-descriptors", []string{"urn:a", "b/c"})
	if err != nil {
		t.Fatal(err)
	}
	body, err := io.ReadAll(request.Body)
	if err != nil {
		t.Fatal(err)
	}
	if request.Method != http.MethodDelete || string(body) != `["urn:a", "b/c"]` {
		t.Fatalf("unexpected request: %s %s", request.Method, body)
	}
}

func TestAccepted(t *testing.T) {
	handle, err := bulk.ParseAccepted(&http.Response{
		StatusCode: http.StatusAccepted,
		Header:     http.Header{"Location": {"https://example.com/api/bulk/status/some%2Fhandle"}},
		Body:       http.NoBody,
	})
	if err != nil || handle.HandleID() != "some/handle" {
		t.Fatalf("expected the handle some/handle, but got %v and %v", handle, err)
	}
}

func TestNilDescriptorsAreRefused(t *testing.T) {
	_, err := bulk.NewDescriptorsRequest(
		t.Context(), http.MethodPost, "https://example.com/bulk/submodel-descriptors",
		[]types.ISubmodelDescriptor{nil},
	)
	if !errors.Is(err, client.ErrInvalidArgument) {
		t.Fatalf("expected ErrInvalidArgument, but got %v", err)
	}
}
