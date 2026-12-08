// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package aasrepository_test

import (
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	"github.com/eclipse-aascw/aas-client3.2-golang/internal/golden"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/aasrepository"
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

func exampleShell(id string) *types.AssetAdministrationShell {
	information := types.NewAssetInformation(types.AssetKindInstance)
	information.SetGlobalAssetID(new("urn:example:asset:1"))
	return types.NewAssetAdministrationShell(id, information)
}

func withHeaders(response golden.Response, header http.Header) golden.Response {
	response.Header = header
	return response
}

func TestPostAssetAdministrationShellConformant(t *testing.T) {
	got, err := aasrepository.PostAssetAdministrationShell(t.Context(), server(withHeaders(
		golden.Respond(t, exampleShell(aasID), 201),
		http.Header{
			"Content-Type": {"application/json; charset=utf-8"},
			"Location":     {"/shells/dXJuOmV4YW1wbGU6YWFzOjE"},
		},
	)), exampleShell(aasID))
	noViolation(t, err)
	if got.ID() != aasID {
		t.Fatalf("unexpected identifier: %s", got.ID())
	}
}

func TestPostAssetAdministrationShellWithoutLocation(t *testing.T) {
	_, err := aasrepository.PostAssetAdministrationShell(
		t.Context(), server(golden.Respond(t, exampleShell(aasID), 201)), exampleShell(aasID))
	violation(t, err, "Location")
}

func TestPostAssetAdministrationShellDifferentShell(t *testing.T) {
	_, err := aasrepository.PostAssetAdministrationShell(t.Context(), server(withHeaders(
		golden.Respond(t, exampleShell("urn:example:aas:other"), 201),
		http.Header{"Content-Type": {"application/json"}, "Location": {"/somewhere"}},
	)), exampleShell(aasID))
	violation(t, err, "must be the same as the one sent")
}

func TestPostAssetAdministrationShellUnexpectedStatusCode(t *testing.T) {
	_, err := aasrepository.PostAssetAdministrationShell(
		t.Context(), server(golden.Respond(t, exampleShell(aasID), 200)), exampleShell(aasID))
	var httpError *client.HTTPError
	if !errors.As(err, &httpError) {
		t.Fatalf("expected the error of the client, but got: %v", err)
	}
}

func TestInvalidPayloadIsRejectedBeforeSending(t *testing.T) {
	s, transport := golden.NewServer()
	_, err := aasrepository.PostAssetAdministrationShell(t.Context(), s, exampleShell(""))
	violation(t, err, "precondition")
	if len(transport.Exchanges()) != 0 {
		t.Fatal("expected no request after a violated precondition")
	}
}

func TestGetAssetAdministrationShellByIDConformant(t *testing.T) {
	got, err := aasrepository.GetAssetAdministrationShellByID(
		t.Context(), server(golden.Respond(t, exampleShell(aasID), 200)), aasID)
	noViolation(t, err)
	if got.ID() != aasID {
		t.Fatalf("unexpected identifier: %s", got.ID())
	}
}

func TestGetAssetAdministrationShellByIDWrongShell(t *testing.T) {
	_, err := aasrepository.GetAssetAdministrationShellByID(
		t.Context(), server(golden.Respond(t, exampleShell("urn:example:aas:other"), 200)), aasID)
	violation(t, err, "instead of the requested")
}

func TestGetAssetAdministrationShellByIDMissingContentType(t *testing.T) {
	// The client itself refuses the response already.
	_, err := aasrepository.GetAssetAdministrationShellByID(t.Context(), server(
		withHeaders(golden.Respond(t, exampleShell(aasID), 200), http.Header{}),
	), aasID)
	var unexpected *client.UnexpectedResponseError
	if !errors.As(err, &unexpected) || !strings.Contains(err.Error(), "Content-Type") {
		t.Fatalf("expected the client to refuse the response, but got: %v", err)
	}
}

func TestGetAssetAdministrationShellByIDEmptyIdentifier(t *testing.T) {
	_, err := aasrepository.GetAssetAdministrationShellByID(t.Context(), server(), "")
	violation(t, err, "precondition")
}

func TestPutAssetAdministrationShellByIDUpdated(t *testing.T) {
	noViolation(t, aasrepository.PutAssetAdministrationShellByID(
		t.Context(), server(golden.NoContent()), aasID, exampleShell(aasID)))
}

func TestPutAssetAdministrationShellByIDCreatedWithoutLocation(t *testing.T) {
	err := aasrepository.PutAssetAdministrationShellByID(
		t.Context(), server(golden.Respond(t, exampleShell(aasID), 201)), aasID, exampleShell(aasID))
	violation(t, err, "Location")
}

func TestPutAssetAdministrationShellByIDIdentifierMustMatchTheShell(t *testing.T) {
	err := aasrepository.PutAssetAdministrationShellByID(
		t.Context(), server(), "urn:example:aas:other", exampleShell(aasID))
	violation(t, err, "precondition")
}

func TestGetAllAssetAdministrationShellsPageExceedsTheLimit(t *testing.T) {
	page := types.NewGetAssetAdministrationShellsResult(types.NewPagingMetadata())
	page.SetResult([]types.IAssetAdministrationShell{exampleShell("urn:example:aas:1"), exampleShell("urn:x:2")})
	_, err := aasrepository.GetAllAssetAdministrationShells(t.Context(), server(golden.Respond(t, page, 200)),
		&aasrepository.GetAllAssetAdministrationShellsOptions{Limit: new(1)})
	violation(t, err, "more than the limit")
}

func TestGetAllAssetAdministrationShellsEmptyPage(t *testing.T) {
	// The OpenAPI of Part 2 allows an empty array as the result of a page.
	got, err := aasrepository.GetAllAssetAdministrationShells(t.Context(),
		server(golden.JSON(http.StatusOK, []byte(`{"paging_metadata": {}, "result": []}`))), nil)
	noViolation(t, err)
	if len(got.Result()) != 0 {
		t.Fatalf("expected an empty page, but got %d shells", len(got.Result()))
	}
}

func TestGetAllAssetAdministrationShellsLimitMustBePositive(t *testing.T) {
	_, err := aasrepository.GetAllAssetAdministrationShells(t.Context(), server(),
		&aasrepository.GetAllAssetAdministrationShellsOptions{Limit: new(0)})
	violation(t, err, "precondition")
}

func TestGetAssetAdministrationShellByIDReferenceToAnotherShell(t *testing.T) {
	reference := types.NewReference(types.ReferenceTypesModelReference, []types.IKey{
		types.NewKey(types.KeyTypesAssetAdministrationShell, "urn:example:aas:other"),
	})
	_, err := aasrepository.GetAssetAdministrationShellByIDReference(
		t.Context(), server(golden.Respond(t, reference, 200)), aasID)
	violation(t, err, "model reference")
}

func TestThumbnailDownloadConformant(t *testing.T) {
	download, err := aasrepository.GetThumbnail(t.Context(), server(golden.Response{
		StatusCode: http.StatusOK, Header: http.Header{"Content-Type": {"image/png"}}, Body: []byte("x"),
	}), aasID)
	noViolation(t, err)
	defer func() { _ = download.Close() }()

	content, err := io.ReadAll(download)
	noViolation(t, err)
	if string(content) != "x" {
		t.Fatalf("unexpected content: %q", content)
	}
}

func TestThumbnailDownloadWithoutContentType(t *testing.T) {
	_, err := aasrepository.GetThumbnail(t.Context(), server(golden.Response{
		StatusCode: http.StatusOK, Body: []byte("x"),
	}), aasID)
	violation(t, err, "content type of the file")
}

func TestThumbnailUploadAndDeleteConformant(t *testing.T) {
	noViolation(t, aasrepository.PutThumbnail(
		t.Context(), server(golden.NoContent()), aasID, strings.NewReader("x"), nil))
	noViolation(t, aasrepository.DeleteThumbnail(t.Context(), server(golden.NoContent()), aasID))
}

func exampleQuery(selectID bool) *types.Query {
	aQuery := types.NewQuery(types.NewLogicalExpressionFromBooleanLiteral(types.NewBooleanLiteral(true)))
	if selectID {
		aQuery.SetSelect(new(types.QuerySelectID))
	}
	return aQuery
}

func TestQueryShells(t *testing.T) {
	page := types.NewGetAssetAdministrationShellsResult(types.NewPagingMetadata())
	page.SetResult([]types.IAssetAdministrationShell{exampleShell(aasID)})
	got, err := aasrepository.QueryAssetAdministrationShells(
		t.Context(), server(golden.Respond(t, page, 200)), exampleQuery(false), nil)
	noViolation(t, err)
	if len(got.Result()) != 1 {
		t.Fatalf("expected 1 shell, but got %d", len(got.Result()))
	}
}

func TestQueryEmptyID(t *testing.T) {
	_, err := aasrepository.QueryAssetAdministrationShellIDs(t.Context(),
		server(golden.JSON(http.StatusOK, []byte(`{"result": [""]}`))), exampleQuery(true), nil)
	violation(t, err, "invalid identifiers")
}
