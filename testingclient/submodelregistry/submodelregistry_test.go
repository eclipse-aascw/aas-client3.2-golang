// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package submodelregistry_test

import (
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	"github.com/eclipse-aascw/aas-client3.2-golang/internal/golden"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/submodelregistry"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

const submodelID = "urn:example:submodel:1"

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

func descriptor(id string) *types.SubmodelDescriptor {
	return types.NewSubmodelDescriptor([]types.IEndpoint{
		types.NewEndpoint(types.NewProtocolInformation("https://example.com/submodels/1"), "SUBMODEL-3.2"),
	}, id)
}

func TestGetSubmodelDescriptorByID(t *testing.T) {
	_, err := submodelregistry.GetSubmodelDescriptorByID(t.Context(), server(golden.Respond(t, descriptor(submodelID), 200)), submodelID)
	noViolation(t, err)

	_, err = submodelregistry.GetSubmodelDescriptorByID(t.Context(),
		server(golden.Respond(t, descriptor("urn:example:submodel:other"), 200)), submodelID)
	violation(t, err, "instead of the requested")
}

func TestGetAllSubmodelDescriptorsPageExceedsTheLimit(t *testing.T) {
	p := types.NewGetSubmodelDescriptorsResult(types.NewPagingMetadata())
	p.SetResult([]types.ISubmodelDescriptor{descriptor(submodelID), descriptor("urn:example:submodel:2")})
	_, err := submodelregistry.GetAllSubmodelDescriptors(t.Context(), server(golden.Respond(t, p, 200)),
		&submodelregistry.GetAllSubmodelDescriptorsOptions{Limit: new(1)})
	violation(t, err, "more than the limit")
}

func TestPutSubmodelDescriptorByIDCreated(t *testing.T) {
	created := golden.Respond(t, descriptor(submodelID), 201)
	created.Header.Set("Location", "/submodel-descriptors/x")
	noViolation(t, submodelregistry.PutSubmodelDescriptorByID(t.Context(), server(created), submodelID, descriptor(submodelID)))

	err := submodelregistry.PutSubmodelDescriptorByID(t.Context(),
		server(golden.Respond(t, descriptor(submodelID), 201)), submodelID, descriptor(submodelID))
	violation(t, err, "Location")
}

func TestBulkPostSubmodelWithoutLocation(t *testing.T) {
	// The client needs the Location for the handle, so it refuses the
	// response itself.
	_, err := submodelregistry.BulkPostSubmodel(t.Context(), server(golden.Response{StatusCode: http.StatusAccepted}),
		[]types.ISubmodelDescriptor{descriptor(submodelID)})
	var unexpected *client.UnexpectedResponseError
	if !errors.As(err, &unexpected) {
		t.Fatalf("expected the client to refuse the response, but got: %v", err)
	}
}

// TestBulkPostSubmodelWithAValidStatusLocation checks that the check of the
// location of the status reports no violation for a valid one. A location
// which the check
// refuses, such as one with /$value appended, is already refused by the
// client.
func TestBulkPostSubmodelWithAValidStatusLocation(t *testing.T) {
	_, err := submodelregistry.BulkPostSubmodel(t.Context(), server(golden.Response{
		StatusCode: http.StatusAccepted, Header: http.Header{"Location": {"/bulk/status/h-1"}},
	}), []types.ISubmodelDescriptor{descriptor(submodelID)})
	noViolation(t, err)

	// NOTE: A query is no part of the path.
	_, err = submodelregistry.BulkPostSubmodel(t.Context(), server(golden.Response{
		StatusCode: http.StatusAccepted, Header: http.Header{"Location": {"/bulk/status/h-1?x=/y"}},
	}), []types.ISubmodelDescriptor{descriptor(submodelID)})
	noViolation(t, err)
}

func TestQuerySubmodelDescriptorIDsMustSelectTheIdentifiers(t *testing.T) {
	aQuery := types.NewQuery(types.NewLogicalExpressionFromBooleanLiteral(types.NewBooleanLiteral(true)))
	_, err := submodelregistry.QuerySubmodelDescriptorIDs(t.Context(), server(), aQuery, nil)
	violation(t, err, "must select the identifiers")
}
