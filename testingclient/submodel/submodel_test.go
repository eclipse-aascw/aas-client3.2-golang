// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package submodel_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	"github.com/eclipse-aascw/aas-client3.2-golang/internal/golden"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/submodel"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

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

func TestGetSubmodelOfAnyIdentifier(t *testing.T) {
	// The endpoint is the submodel, so the client does not know its
	// identifier, and any identifier passes.
	got, err := submodel.GetSubmodel(t.Context(), server(golden.Respond(t, types.NewSubmodel("urn:example:submodel:1"), 200)), nil)
	noViolation(t, err)
	if got.ID() != "urn:example:submodel:1" {
		t.Fatalf("unexpected identifier: %s", got.ID())
	}
}

func TestGetSubmodelWithBlobValues(t *testing.T) {
	blob := types.NewBlob()
	blob.SetIDShort(new("image"))
	blob.SetContentType(new("image/png"))
	blob.SetValue([]byte("x"))
	s := types.NewSubmodel("urn:example:submodel:1")
	s.SetSubmodelElements([]types.ISubmodelElement{blob})

	_, err := submodel.GetSubmodel(t.Context(), server(golden.Respond(t, s, 200)), nil)
	violation(t, err, "without their values")
}

func TestGetSubmodelReferenceToAShell(t *testing.T) {
	reference := types.NewReference(types.ReferenceTypesModelReference, []types.IKey{
		types.NewKey(types.KeyTypesAssetAdministrationShell, "urn:example:aas:1"),
	})
	_, err := submodel.GetSubmodelReference(t.Context(), server(golden.Respond(t, reference, 200)))
	violation(t, err, "model reference")
}

func TestPutSubmodel(t *testing.T) {
	noViolation(t, submodel.PutSubmodel(t.Context(), server(golden.NoContent()), types.NewSubmodel("urn:example:submodel:1")))

	s, transport := golden.NewServer()
	err := submodel.PutSubmodel(t.Context(), s, types.NewSubmodel(""))
	violation(t, err, "precondition")
	if len(transport.Exchanges()) != 0 {
		t.Fatal("expected no request after a violated precondition")
	}
}
