// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package submodelrepository_test

import (
	"errors"
	"net/http"
	"testing"

	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	"github.com/eclipse-aascw/aas-client3.2-golang/submodelrepository"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

// noRequests fails the test if anything is sent.
type noRequests struct{ t *testing.T }

func (n noRequests) RoundTrip(*http.Request) (*http.Response, error) {
	n.t.Fatal("expected no request")
	return nil, nil
}

func TestInstanceWithoutARequiredPropertyIsRefused(t *testing.T) {
	server := client.Server{
		HTTPClient: &http.Client{Transport: noRequests{t}},
		BaseURL:    "https://example.com/api/v3.2",
	}

	// NOTE: aas-core3.2 panics when it serializes a nil required property.
	_, err := submodelrepository.QuerySubmodels(t.Context(), server, types.NewQuery(nil), nil)
	if !errors.Is(err, client.ErrInvalidArgument) {
		t.Fatalf("expected an error matching ErrInvalidArgument, but got %v", err)
	}

	element := types.NewMultiLanguageProperty()
	element.SetIDShort(new("label"))
	element.SetValue([]types.ILangStringTextType{nil})
	submodel := types.NewSubmodel("urn:example:submodel:1")
	submodel.SetSubmodelElements([]types.ISubmodelElement{element})
	_, err = submodelrepository.PostSubmodel(t.Context(), server, submodel)
	if !errors.Is(err, client.ErrInvalidArgument) {
		t.Fatalf("expected an error matching ErrInvalidArgument, but got %v", err)
	}
}
