// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package aasrepository_test

import (
	"bytes"
	"errors"
	"io"
	"net/http"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/eclipse-aascw/aas-client3.2-golang/aasrepository"
	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	"github.com/eclipse-aascw/aas-client3.2-golang/internal/golden"
	"github.com/eclipse-aascw/aas-client3.2-golang/internal/multipart"
	aascommon "github.com/eclipse-aascw/aas-core3.2-golang/common"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

// aasID is the identifier of the example shell; its base64url encoding needs
// padding, so the tests also check that the padding is removed.
const aasID = "urn:example:aas:1"

// submodelID is the identifier of the example submodel; it contains
// characters which need encoding.
const submodelID = "https://example.com/ids/sm/1?x=ü"

// dir is the directory of the golden files of this package in testdata/.
const dir = "aas_repository/"

// none adapts an operation without a result to golden.Call.
func none(err error) (struct{}, error) {
	return struct{}{}, err
}

func exampleAssetInformation() *types.AssetInformation {
	assetInformation := types.NewAssetInformation(types.AssetKindInstance)
	assetInformation.SetGlobalAssetID(new("urn:example:asset:1"))
	return assetInformation
}

func exampleShell() *types.AssetAdministrationShell {
	shell := types.NewAssetAdministrationShell(aasID, exampleAssetInformation())
	shell.SetIDShort(new("someShell"))
	return shell
}

func exampleSubmodelReference() *types.Reference {
	return types.NewReference(
		types.ReferenceTypesModelReference,
		[]types.IKey{types.NewKey(types.KeyTypesSubmodel, submodelID)},
	)
}

func exampleAssetID() types.ISpecificAssetID {
	return types.NewSpecificAssetID("serialNumber", "1234")
}

func pagingMetadata(cursor *string) *types.PagingMetadata {
	result := types.NewPagingMetadata()
	result.SetCursor(cursor)
	return result
}

// exampleQuery builds a query which uses a comparison, a logical expression
// and a filter; it is not meant to be meaningful.
func exampleQuery(selectID bool) *types.Query {
	equal := types.NewEqualComparison(aascommon.Tuple2[*types.Value, *types.Value]{
		Item1: types.NewValueFromFieldOperand(types.NewFieldOperand("$sm#idShort")),
		Item2: types.NewValueFromStringLiteral(types.NewStringLiteral("Nameplate")),
	})
	greater := types.NewGreaterThanComparison(aascommon.Tuple2[*types.Value, *types.Value]{
		Item1: types.NewValueFromFieldOperand(types.NewFieldOperand("$sme.speed#value")),
		Item2: types.NewValueFromNumberLiteral(types.NewNumberLiteral(5)),
	})

	aQuery := types.NewQuery(types.NewLogicalExpressionFromAndExpression(
		types.NewAndExpression([]*types.LogicalExpression{
			types.NewLogicalExpressionFromEqualComparison(equal),
			types.NewLogicalExpressionFromGreaterThanComparison(greater),
		}),
	))
	aQuery.SetFilters([]types.IQueryFilter{
		types.NewQueryFilter(
			"$sme.secret",
			types.NewLogicalExpressionFromBooleanLiteral(types.NewBooleanLiteral(false)),
		),
	})
	if selectID {
		aQuery.SetSelect(new(types.QuerySelectID))
	}
	return aQuery
}

func TestGetAllAssetAdministrationShells(t *testing.T) {
	page := types.NewGetAssetAdministrationShellsResult(pagingMetadata(new("next")))
	page.SetResult([]types.IAssetAdministrationShell{exampleShell()})

	got := golden.Call(t, dir+"get_all_asset_administration_shells", golden.Respond(t, page, http.StatusOK),
		func(server client.Server) (types.IGetAssetAdministrationShellsResult, error) {
			return aasrepository.GetAllAssetAdministrationShells(t.Context(), server,
				&aasrepository.GetAllAssetAdministrationShellsOptions{
					AssetIDs:    []types.ISpecificAssetID{exampleAssetID(), exampleAssetID()},
					IDShort:     new("someShell"),
					CreatedFrom: new(time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)),
					UpdatedFrom: new(time.Date(2026, 6, 7, 8, 9, 10, 0, time.FixedZone("", 2*60*60))),
					Limit:       new(10),
					Cursor:      new("some cursor/with+special&chars"),
				})
		})
	golden.AssertSameInstance(t, page, got)
}

func TestGetAllAssetAdministrationShellsWithoutQuery(t *testing.T) {
	page := types.NewGetAssetAdministrationShellsResult(pagingMetadata(nil))

	got := golden.Call(t, dir+"get_all_asset_administration_shells_without_query",
		golden.Respond(t, page, http.StatusOK),
		func(server client.Server) (types.IGetAssetAdministrationShellsResult, error) {
			return aasrepository.GetAllAssetAdministrationShells(t.Context(), server, nil)
		})
	golden.AssertSameInstance(t, page, got)
}

// TestNilAssetIDIsRefused takes the place of the test of the naive date
// times of the Python client: a time.Time always has a location, but a
// specific asset ID may be nil.
func TestNilAssetIDIsRefused(t *testing.T) {
	server, transport := golden.NewServer()
	_, err := aasrepository.GetAllAssetAdministrationShells(t.Context(), server,
		&aasrepository.GetAllAssetAdministrationShellsOptions{AssetIDs: []types.ISpecificAssetID{nil}})
	if !errors.Is(err, client.ErrInvalidArgument) {
		t.Fatalf("expected ErrInvalidArgument, but got %v", err)
	}
	if len(transport.Exchanges()) != 0 {
		t.Fatalf("expected no request")
	}
}

func TestPostAssetAdministrationShell(t *testing.T) {
	got := golden.Call(t, dir+"post_asset_administration_shell", golden.Respond(t, exampleShell(), http.StatusCreated),
		func(server client.Server) (types.IAssetAdministrationShell, error) {
			return aasrepository.PostAssetAdministrationShell(t.Context(), server, exampleShell())
		})
	golden.AssertSameInstance(t, exampleShell(), got)
}

func TestGetAllAssetAdministrationShellsReference(t *testing.T) {
	page := types.NewGetReferencesResult(pagingMetadata(nil))
	page.SetResult([]types.IReference{exampleSubmodelReference()})

	got := golden.Call(t, dir+"get_all_asset_administration_shells_reference", golden.Respond(t, page, http.StatusOK),
		func(server client.Server) (types.IGetReferencesResult, error) {
			return aasrepository.GetAllAssetAdministrationShellsReference(t.Context(), server,
				&aasrepository.GetAllAssetAdministrationShellsReferenceOptions{
					IDShort: new("someShell"), Limit: new(1),
				})
		})
	golden.AssertSameInstance(t, page, got)
}

func TestGetAssetAdministrationShellByID(t *testing.T) {
	got := golden.Call(t, dir+"get_asset_administration_shell_by_id", golden.Respond(t, exampleShell(), http.StatusOK),
		func(server client.Server) (types.IAssetAdministrationShell, error) {
			return aasrepository.GetAssetAdministrationShellByID(t.Context(), server, aasID)
		})
	golden.AssertSameInstance(t, exampleShell(), got)
}

func TestPutAssetAdministrationShellByID(t *testing.T) {
	for _, response := range []golden.Response{
		golden.NoContent(),
		golden.Respond(t, exampleShell(), http.StatusCreated),
	} {
		golden.Call(t, dir+"put_asset_administration_shell_by_id", response,
			func(server client.Server) (struct{}, error) {
				return none(aasrepository.PutAssetAdministrationShellByID(t.Context(), server, aasID, exampleShell()))
			})
	}
}

func TestDeleteAssetAdministrationShellByID(t *testing.T) {
	golden.Call(t, dir+"delete_asset_administration_shell_by_id", golden.NoContent(),
		func(server client.Server) (struct{}, error) {
			return none(aasrepository.DeleteAssetAdministrationShellByID(t.Context(), server, aasID))
		})
}

func TestGetAssetAdministrationShellByIDReference(t *testing.T) {
	reference := types.NewReference(
		types.ReferenceTypesModelReference,
		[]types.IKey{types.NewKey(types.KeyTypesAssetAdministrationShell, aasID)},
	)
	got := golden.Call(t, dir+"get_asset_administration_shell_by_id_reference", golden.Respond(t, reference, http.StatusOK),
		func(server client.Server) (types.IReference, error) {
			return aasrepository.GetAssetAdministrationShellByIDReference(t.Context(), server, aasID)
		})
	golden.AssertSameInstance(t, reference, got)
}

func TestGetAssetInformation(t *testing.T) {
	got := golden.Call(t, dir+"get_asset_information", golden.Respond(t, exampleAssetInformation(), http.StatusOK),
		func(server client.Server) (types.IAssetInformation, error) {
			return aasrepository.GetAssetInformation(t.Context(), server, aasID)
		})
	golden.AssertSameInstance(t, exampleAssetInformation(), got)
}

func TestPutAssetInformation(t *testing.T) {
	golden.Call(t, dir+"put_asset_information", golden.NoContent(),
		func(server client.Server) (struct{}, error) {
			return none(aasrepository.PutAssetInformation(t.Context(), server, aasID, exampleAssetInformation()))
		})
}

func TestGetAllSubmodelReferences(t *testing.T) {
	page := types.NewGetReferencesResult(pagingMetadata(new("next")))
	page.SetResult([]types.IReference{exampleSubmodelReference()})

	got := golden.Call(t, dir+"get_all_submodel_references", golden.Respond(t, page, http.StatusOK),
		func(server client.Server) (types.IGetReferencesResult, error) {
			return aasrepository.GetAllSubmodelReferences(t.Context(), server, aasID,
				&aasrepository.GetAllSubmodelReferencesOptions{Limit: new(5), Cursor: new("abc")})
		})
	golden.AssertSameInstance(t, page, got)
}

func TestPostSubmodelReference(t *testing.T) {
	got := golden.Call(t, dir+"post_submodel_reference",
		golden.Respond(t, exampleSubmodelReference(), http.StatusCreated),
		func(server client.Server) (types.IReference, error) {
			return aasrepository.PostSubmodelReference(t.Context(), server, aasID, exampleSubmodelReference())
		})
	golden.AssertSameInstance(t, exampleSubmodelReference(), got)
}

func TestDeleteSubmodelReference(t *testing.T) {
	golden.Call(t, dir+"delete_submodel_reference", golden.NoContent(),
		func(server client.Server) (struct{}, error) {
			return none(aasrepository.DeleteSubmodelReference(t.Context(), server, aasID, submodelID))
		})
}

func TestGetThumbnail(t *testing.T) {
	got := golden.Call(t, dir+"get_thumbnail",
		golden.Response{
			StatusCode: http.StatusOK,
			Header: http.Header{
				"Content-Type":        {"image/png"},
				"Content-Disposition": {"attachment; filename=thumbnail.png"},
			},
			Body: []byte("\x89PNG"),
		},
		func(server client.Server) ([]byte, error) {
			download, err := aasrepository.GetThumbnail(t.Context(), server, aasID)
			if err != nil {
				return nil, err
			}
			defer download.Close()

			if download.ContentType != "image/png" || download.FileName != "thumbnail.png" {
				t.Errorf("unexpected download: %q, %q", download.ContentType, download.FileName)
			}
			return io.ReadAll(download)
		})
	if string(got) != "\x89PNG" {
		t.Fatalf("unexpected content: %q", got)
	}
}

func TestPutThumbnail(t *testing.T) {
	original := multipart.NewBoundary
	multipart.NewBoundary = func() string { return "boundary" }
	t.Cleanup(func() { multipart.NewBoundary = original })

	golden.Call(t, dir+"put_thumbnail", golden.NoContent(),
		func(server client.Server) (struct{}, error) {
			return none(aasrepository.PutThumbnail(
				t.Context(), server, aasID, bytes.NewReader([]byte("\x89PNG")),
				&aasrepository.PutThumbnailOptions{
					FileName: new("thumbnail.png"), ContentType: new("image/png"),
				},
			))
		})
}

func TestDeleteThumbnail(t *testing.T) {
	golden.Call(t, dir+"delete_thumbnail", golden.NoContent(),
		func(server client.Server) (struct{}, error) {
			return none(aasrepository.DeleteThumbnail(t.Context(), server, aasID))
		})
}

func TestDeleteThumbnailWithTheDeprecated200(t *testing.T) {
	server, _ := golden.NewServer(golden.Response{StatusCode: http.StatusOK, Header: http.Header{}})
	if err := aasrepository.DeleteThumbnail(t.Context(), server, aasID); err != nil {
		t.Fatal(err)
	}
}

func TestGetMissingThumbnail(t *testing.T) {
	server, _ := golden.NewServer(golden.JSON(http.StatusNotFound, []byte(`{"messages": []}`)))
	download, err := aasrepository.GetThumbnail(t.Context(), server, aasID)
	if !errors.Is(err, client.ErrNotFound) {
		t.Fatalf("expected ErrNotFound, but got %v", err)
	}
	if download != nil {
		t.Fatalf("expected no download on an error")
	}
}

func TestGetAssetAdministrationShellVersionByIDAndDate(t *testing.T) {
	got := golden.Call(t, dir+"get_asset_administration_shell_version_by_id_and_date",
		golden.Respond(t, exampleShell(), http.StatusOK),
		func(server client.Server) (types.IAssetAdministrationShell, error) {
			return aasrepository.GetAssetAdministrationShellVersionByIDAndDate(t.Context(), server, aasID,
				&aasrepository.GetAssetAdministrationShellVersionByIDAndDateOptions{
					Date: new(time.Date(2026, 11, 2, 13, 30, 0, 0, time.FixedZone("", 60*60))),
				})
		})
	golden.AssertSameInstance(t, exampleShell(), got)
}

func TestGetAssetAdministrationShellByIDSigned(t *testing.T) {
	// The client never verifies the signature, so any bytes do.
	jws := "eyJhbGciOiAiUlMyNTYifQ.eyJpZCI6ICJ4In0.ZmFrZS1zaWduYXR1cmU"

	got := golden.Call(t, dir+"get_asset_administration_shell_by_id_signed",
		golden.Response{
			StatusCode: http.StatusOK,
			Header:     http.Header{"Content-Type": {"text/plain"}},
			Body:       []byte(jws),
		},
		func(server client.Server) (string, error) {
			return aasrepository.GetAssetAdministrationShellByIDSigned(t.Context(), server, aasID)
		})
	if got != jws {
		t.Fatalf("expected %q, but got %q", jws, got)
	}
}

func TestGetAllAssetAdministrationShellsRecentChanges(t *testing.T) {
	change := types.NewAssetAdministrationShellRecentChange("2026-01-01T00:00:00Z", "2026-01-01T00:00:00Z", aasID)
	change.SetGlobalAssetID(new("urn:example:asset:1"))
	page := types.NewGetAllAssetAdministrationShellsRecentChangesResult(pagingMetadata(nil))
	page.SetResult([]types.IAssetAdministrationShellRecentChange{change})

	got := golden.Call(t, dir+"get_all_asset_administration_shells_recent_changes",
		golden.Respond(t, page, http.StatusOK),
		func(server client.Server) (types.IGetAllAssetAdministrationShellsRecentChangesResult, error) {
			return aasrepository.GetAllAssetAdministrationShellsRecentChanges(t.Context(), server,
				&aasrepository.GetAllAssetAdministrationShellsRecentChangesOptions{
					AssetIDs:    []types.ISpecificAssetID{exampleAssetID()},
					IDShort:     new("someShell"),
					CreatedFrom: new(time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)),
					Limit:       new(5),
					Cursor:      new("abc"),
				})
		})
	golden.AssertSameInstance(t, page, got)
}

func TestQueryAssetAdministrationShells(t *testing.T) {
	page := types.NewGetAssetAdministrationShellsResult(pagingMetadata(new("next")))
	page.SetResult([]types.IAssetAdministrationShell{exampleShell()})

	jsonable := golden.Jsonable(t, page)
	jsonable["paging_metadata"].(map[string]any)["resultType"] = "AssetAdministrationShell"

	got := golden.Call(t, dir+"query_asset_administration_shells", golden.RawJSON(t, http.StatusOK, jsonable),
		func(server client.Server) (types.IGetAssetAdministrationShellsResult, error) {
			return aasrepository.QueryAssetAdministrationShells(t.Context(), server, exampleQuery(false),
				&aasrepository.QueryAssetAdministrationShellsOptions{Limit: new(5), Cursor: new("abc")})
		})
	golden.AssertSameInstance(t, page, got)
}

func TestQueryAssetAdministrationShellIDs(t *testing.T) {
	got := golden.Call(t, dir+"query_asset_administration_shell_ids",
		golden.RawJSON(t, http.StatusOK, map[string]any{
			"paging_metadata": map[string]any{"cursor": "next", "resultType": "Identifier"},
			"result":          []any{aasID},
		}),
		func(server client.Server) (*client.IDsResult, error) {
			return aasrepository.QueryAssetAdministrationShellIDs(t.Context(), server, exampleQuery(true),
				&aasrepository.QueryAssetAdministrationShellIDsOptions{Limit: new(5), Cursor: new("abc")})
		})

	if cursor := got.PagingMetadata().Cursor(); cursor == nil || *cursor != "next" {
		t.Fatalf("unexpected cursor: %v", cursor)
	}
	if !reflect.DeepEqual([]string{aasID}, got.Result()) {
		t.Fatalf("unexpected identifiers: %v", got.Result())
	}
}

// TestQueryWithoutPagingMetadata checks that a page without the paging
// metadata is accepted: unlike the other query results,
// QueryResultAssetAdministrationShell does not require it in the OpenAPI.
func TestQueryWithoutPagingMetadata(t *testing.T) {
	server, _ := golden.NewServer(
		golden.RawJSON(t, http.StatusOK, map[string]any{"result": []any{golden.Jsonable(t, exampleShell())}}),
		golden.RawJSON(t, http.StatusOK, map[string]any{"result": []any{aasID}}),
	)

	shells, err := aasrepository.QueryAssetAdministrationShells(t.Context(), server, exampleQuery(false), nil)
	if err != nil {
		t.Fatal(err)
	}
	if shells.PagingMetadata() != nil && shells.PagingMetadata().Cursor() != nil {
		t.Fatalf("expected no cursor, but got %v", *shells.PagingMetadata().Cursor())
	}
	if len(shells.Result()) != 1 {
		t.Fatalf("expected a single shell, but got %d", len(shells.Result()))
	}

	ids, err := aasrepository.QueryAssetAdministrationShellIDs(t.Context(), server, exampleQuery(true), nil)
	if err != nil {
		t.Fatal(err)
	}
	if ids.PagingMetadata() != nil && ids.PagingMetadata().Cursor() != nil {
		t.Fatalf("expected no cursor, but got %v", *ids.PagingMetadata().Cursor())
	}
	if !reflect.DeepEqual([]string{aasID}, ids.Result()) {
		t.Fatalf("unexpected identifiers: %v", ids.Result())
	}
}

func TestQueryRefusesTheOtherSelect(t *testing.T) {
	server, transport := golden.NewServer()

	_, err := aasrepository.QueryAssetAdministrationShells(t.Context(), server, exampleQuery(true), nil)
	if !errors.Is(err, client.ErrInvalidArgument) || !strings.Contains(err.Error(), "QueryAssetAdministrationShellIDs") {
		t.Fatalf("expected ErrInvalidArgument naming QueryAssetAdministrationShellIDs, but got %v", err)
	}

	_, err = aasrepository.QueryAssetAdministrationShellIDs(t.Context(), server, exampleQuery(false), nil)
	if !errors.Is(err, client.ErrInvalidArgument) || !strings.Contains(err.Error(), "QueryAssetAdministrationShells") {
		t.Fatalf("expected ErrInvalidArgument naming QueryAssetAdministrationShells, but got %v", err)
	}

	if len(transport.Exchanges()) != 0 {
		t.Fatalf("expected no request")
	}
}

func TestNotFound(t *testing.T) {
	result := types.NewResult()
	result.SetMessages([]types.IMessage{types.NewMessage(types.MessageTypeEnumError, "Not found")})

	server, _ := golden.NewServer(golden.Respond(t, result, http.StatusNotFound))
	_, err := aasrepository.GetAssetAdministrationShellByID(t.Context(), server, aasID)
	if !errors.Is(err, client.ErrNotFound) {
		t.Fatalf("expected ErrNotFound, but got %v", err)
	}

	var httpErr *client.HTTPError
	if !errors.As(err, &httpErr) || httpErr.Result == nil {
		t.Fatalf("expected an HTTPError with the result, but got %v", err)
	}
	var texts []string
	for _, message := range httpErr.Result.Messages() {
		texts = append(texts, message.Text())
	}
	if !reflect.DeepEqual([]string{"Not found"}, texts) {
		t.Fatalf("unexpected messages: %v", texts)
	}
}

// TestUnexpectedSuccessStatusCode checks that 200 is an error when creating
// a shell, since the specification mandates 201.
func TestUnexpectedSuccessStatusCode(t *testing.T) {
	server, _ := golden.NewServer(golden.Respond(t, exampleShell(), http.StatusOK))
	_, err := aasrepository.PostAssetAdministrationShell(t.Context(), server, exampleShell())

	var httpErr *client.HTTPError
	if !errors.As(err, &httpErr) || httpErr.StatusCode != http.StatusOK {
		t.Fatalf("expected an HTTPError with 200, but got %v", err)
	}
}

// expectUnexpected checks that err is an *UnexpectedResponseError, and that
// its message mentions the text.
func expectUnexpected(t *testing.T, err error, text string) {
	t.Helper()

	var unexpected *client.UnexpectedResponseError
	if !errors.As(err, &unexpected) {
		t.Fatalf("expected an UnexpectedResponseError, but got %v", err)
	}
	if !strings.Contains(err.Error(), text) {
		t.Fatalf("expected %q in the error, but got %v", text, err)
	}
}

func TestInvalidJSON(t *testing.T) {
	server, _ := golden.NewServer(golden.JSON(http.StatusOK, []byte("{not json")))
	_, err := aasrepository.GetAssetInformation(t.Context(), server, aasID)
	expectUnexpected(t, err, "")
}

func TestInvalidInstance(t *testing.T) {
	server, _ := golden.NewServer(golden.JSON(http.StatusOK, []byte(`{"assetKind": "Unknown"}`)))
	_, err := aasrepository.GetAssetInformation(t.Context(), server, aasID)
	expectUnexpected(t, err, "assetKind")
}

func TestNilPayloadsAreRefused(t *testing.T) {
	server, transport := golden.NewServer()
	ctx := t.Context()

	for name, err := range map[string]error{
		"PostAssetAdministrationShell": func() error {
			_, err := aasrepository.PostAssetAdministrationShell(ctx, server, nil)
			return err
		}(),
		"PutAssetAdministrationShellByID": aasrepository.PutAssetAdministrationShellByID(ctx, server, aasID, nil),
		"PutAssetInformation":             aasrepository.PutAssetInformation(ctx, server, aasID, nil),
		"PostSubmodelReference": func() error {
			_, err := aasrepository.PostSubmodelReference(ctx, server, aasID, nil)
			return err
		}(),
	} {
		if !errors.Is(err, client.ErrInvalidArgument) {
			t.Errorf("%s: expected ErrInvalidArgument, but got %v", name, err)
		}
	}
	if len(transport.Exchanges()) != 0 {
		t.Fatalf("expected no request")
	}
}

func TestEmptySubmodelReferenceIsRefused(t *testing.T) {
	server, transport := golden.NewServer()
	err := aasrepository.DeleteSubmodelReference(t.Context(), server, aasID, "")
	if !errors.Is(err, client.ErrInvalidArgument) {
		t.Fatalf("expected ErrInvalidArgument, but got %v", err)
	}
	if len(transport.Exchanges()) != 0 {
		t.Fatalf("expected no request")
	}
}
