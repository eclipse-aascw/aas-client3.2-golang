// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package aasregistry_test

import (
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	"github.com/eclipse-aascw/aas-client3.2-golang/internal/golden"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/aasregistry"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

const aasID = "urn:example:aas:1"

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

func descriptor(id string, kind types.AssetKind) *types.AssetAdministrationShellDescriptor {
	d := types.NewAssetAdministrationShellDescriptor(id)
	d.SetAssetKind(new(kind))
	return d
}

func page(descriptors ...types.IAssetAdministrationShellDescriptor) *types.GetAssetAdministrationShellDescriptorsResult {
	p := types.NewGetAssetAdministrationShellDescriptorsResult(types.NewPagingMetadata())
	p.SetResult(descriptors)
	return p
}

func accepted() golden.Response {
	return golden.Response{
		StatusCode: http.StatusAccepted,
		Header:     http.Header{"Location": {"/bulk/status/some%2Fhandle"}},
	}
}

func TestGetAllAssetAdministrationShellDescriptorsOfTheAssetKind(t *testing.T) {
	options := &aasregistry.GetAllAssetAdministrationShellDescriptorsOptions{AssetKind: new(types.AssetKindInstance)}

	_, err := aasregistry.GetAllAssetAdministrationShellDescriptors(t.Context(),
		server(golden.Respond(t, page(descriptor(aasID, types.AssetKindInstance)), 200)), options)
	noViolation(t, err)

	_, err = aasregistry.GetAllAssetAdministrationShellDescriptors(t.Context(),
		server(golden.Respond(t, page(descriptor(aasID, types.AssetKindType)), 200)), options)
	violation(t, err, "another asset kind")
}

func TestGetAssetAdministrationShellDescriptorByIDAnotherDescriptor(t *testing.T) {
	_, err := aasregistry.GetAssetAdministrationShellDescriptorByID(t.Context(),
		server(golden.Respond(t, descriptor("urn:example:aas:other", types.AssetKindInstance), 200)), aasID)
	violation(t, err, "instead of the requested")
}

func TestPutAssetAdministrationShellDescriptorByIDIdentifierMustMatch(t *testing.T) {
	err := aasregistry.PutAssetAdministrationShellDescriptorByID(t.Context(), server(),
		"urn:example:aas:other", descriptor(aasID, types.AssetKindInstance))
	violation(t, err, "precondition")
}

func TestPostSubmodelDescriptorThroughSuperpathNotAsSent(t *testing.T) {
	endpoints := []types.IEndpoint{
		types.NewEndpoint(types.NewProtocolInformation("https://example.com/submodels/1"), "SUBMODEL-3.2"),
	}
	sent := types.NewSubmodelDescriptor(endpoints, "urn:example:submodel:1")
	stored := types.NewSubmodelDescriptor(endpoints, "urn:example:submodel:2")
	response := golden.Respond(t, stored, 201)
	response.Header.Set("Location", "/somewhere")
	_, err := aasregistry.PostSubmodelDescriptorThroughSuperpath(t.Context(), server(response), aasID, sent)
	violation(t, err, "must be the same as the one sent")
}

func TestBulkPostAssetAdministrationShellDescriptor(t *testing.T) {
	handle, err := aasregistry.BulkPostAssetAdministrationShellDescriptor(t.Context(), server(accepted()),
		[]types.IAssetAdministrationShellDescriptor{descriptor(aasID, types.AssetKindInstance)})
	noViolation(t, err)
	if handle.HandleID() != "some/handle" {
		t.Fatalf("unexpected handle: %q", handle.HandleID())
	}
}

func TestEmptyBulkIsAPrecondition(t *testing.T) {
	s, transport := golden.NewServer()
	_, err := aasregistry.BulkDeleteAssetAdministrationShellDescriptorByID(t.Context(), s, nil)
	violation(t, err, "at least one identifier")
	if len(transport.Exchanges()) != 0 {
		t.Fatal("expected no request after a violated precondition")
	}
}
