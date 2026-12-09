// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package aas_test

import (
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	"github.com/eclipse-aascw/aas-client3.2-golang/internal/golden"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/aas"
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

func shell() *types.AssetAdministrationShell {
	information := types.NewAssetInformation(types.AssetKindInstance)
	information.SetGlobalAssetID(new("urn:example:asset:1"))
	return types.NewAssetAdministrationShell("urn:example:aas:1", information)
}

func TestGetSubmodelByIDConformant(t *testing.T) {
	got, err := aas.GetSubmodelByID(t.Context(), server(golden.Respond(t, types.NewSubmodel(submodelID), 200)), submodelID, nil)
	noViolation(t, err)
	if got.ID() != submodelID {
		t.Fatalf("unexpected identifier: %s", got.ID())
	}
}

func TestGetSubmodelByIDAnotherSubmodel(t *testing.T) {
	_, err := aas.GetSubmodelByID(t.Context(),
		server(golden.Respond(t, types.NewSubmodel("urn:example:submodel:other"), 200)), submodelID, nil)
	violation(t, err, "instead of the requested")
}

func TestGetAssetAdministrationShellReference(t *testing.T) {
	toShell := types.NewReference(types.ReferenceTypesModelReference, []types.IKey{
		types.NewKey(types.KeyTypesAssetAdministrationShell, "urn:example:aas:1"),
	})
	_, err := aas.GetAssetAdministrationShellReference(t.Context(), server(golden.Respond(t, toShell, 200)))
	noViolation(t, err)

	toSubmodel := types.NewReference(types.ReferenceTypesModelReference, []types.IKey{
		types.NewKey(types.KeyTypesSubmodel, submodelID),
	})
	_, err = aas.GetAssetAdministrationShellReference(t.Context(), server(golden.Respond(t, toSubmodel, 200)))
	violation(t, err, "model reference")
}

func TestPutAssetAdministrationShell(t *testing.T) {
	noViolation(t, aas.PutAssetAdministrationShell(t.Context(), server(golden.NoContent()), shell()))

	// The OpenAPI gives no Location to this 201: the shell is at the URL of
	// the request.
	noViolation(t, aas.PutAssetAdministrationShell(t.Context(), server(golden.Respond(t, shell(), 201)), shell()))

	other := shell()
	other.SetIDShort(new("other"))
	err := aas.PutAssetAdministrationShell(t.Context(), server(golden.Respond(t, other, 201)), shell())
	violation(t, err, "shell")
}

func TestPatchSubmodeByIDMetadataIdentifierMustMatch(t *testing.T) {
	s, transport := golden.NewServer()
	err := aas.PatchSubmodeByIDMetadata(t.Context(), s, "urn:example:submodel:other", types.NewSubmodelMetadata(submodelID))
	violation(t, err, "precondition")
	if len(transport.Exchanges()) != 0 {
		t.Fatal("expected no request after a violated precondition")
	}
}

func TestInternalErrorIsAViolation(t *testing.T) {
	_, err := aas.GetAssetInformation(t.Context(), server(golden.JSON(http.StatusInternalServerError, []byte(`{"messages": []}`))))
	violation(t, err, "failed internally")

	var httpError *client.HTTPError
	if errors.As(err, &httpError) {
		t.Fatal("expected the violation not to unwrap to the error of the client")
	}
}
