// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package discovery_test

import (
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	"github.com/eclipse-aascw/aas-client3.2-golang/internal/golden"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/discovery"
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

func links(t *testing.T, statusCode int, assetIDs ...types.ISpecificAssetID) golden.Response {
	t.Helper()
	items := make([]any, len(assetIDs))
	for i, assetID := range assetIDs {
		items[i] = golden.Jsonable(t, assetID)
	}
	return golden.RawJSON(t, statusCode, items)
}

func TestPostAllAssetLinksByID(t *testing.T) {
	sent := []types.ISpecificAssetID{
		types.NewSpecificAssetID("globalAssetId", "urn:example:asset:1"),
		types.NewSpecificAssetID("serial", "1"),
	}

	// The 201 needs no Location, since the links have no URL of their own,
	// and the server may give them in another order.
	_, err := discovery.PostAllAssetLinksByID(t.Context(), server(links(t, http.StatusCreated, sent[1], sent[0])), aasID, sent)
	noViolation(t, err)

	_, err = discovery.PostAllAssetLinksByID(t.Context(), server(links(t, http.StatusCreated, sent[0])), aasID, sent)
	violation(t, err, "as they were sent")
}

func TestGlobalAssetIDWithAnExternalSubjectID(t *testing.T) {
	globalAssetID := types.NewSpecificAssetID("globalAssetId", "urn:example:asset:1")
	globalAssetID.SetExternalSubjectID(types.NewReference(types.ReferenceTypesExternalReference,
		[]types.IKey{types.NewKey(types.KeyTypesGlobalReference, "urn:example:subject")}))

	_, err := discovery.PostAllAssetLinksByID(t.Context(), server(), aasID, []types.ISpecificAssetID{globalAssetID})
	violation(t, err, "external subject ID")
}

func TestGetAllAssetAdministrationShellIDsByAssetLink(t *testing.T) {
	page := func(ids ...any) golden.Response {
		return golden.RawJSON(t, http.StatusOK, map[string]any{"paging_metadata": map[string]any{}, "result": ids})
	}

	got, err := discovery.GetAllAssetAdministrationShellIDsByAssetLink(t.Context(), server(page(aasID)), nil)
	noViolation(t, err)
	if len(got.Result()) != 1 {
		t.Fatalf("expected one identifier, but got %d", len(got.Result()))
	}

	_, err = discovery.GetAllAssetAdministrationShellIDsByAssetLink(t.Context(), server(page(aasID, "urn:example:aas:2")),
		&discovery.GetAllAssetAdministrationShellIDsByAssetLinkOptions{Limit: new(1)})
	violation(t, err, "more than the limit")
}

func TestSearchWithAnInvalidLink(t *testing.T) {
	_, err := discovery.SearchAllAssetAdministrationShellIDsByAssetLink(t.Context(), server(),
		[]types.IAssetLink{types.NewAssetLink("", "1")}, nil)
	violation(t, err, "precondition")
}

func TestDeleteAllAssetLinksByIDRejectedWithoutAResult(t *testing.T) {
	err := discovery.DeleteAllAssetLinksByID(t.Context(), server(golden.Response{StatusCode: http.StatusNotFound}), aasID)
	violation(t, err, "not a valid Result")

	var httpError *client.HTTPError
	if errors.As(err, &httpError) {
		t.Fatal("expected the violation not to unwrap to the error of the client")
	}
}
