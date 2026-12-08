// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package conceptdescriptionrepository_test

import (
	"errors"
	"net/http"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	"github.com/eclipse-aascw/aas-client3.2-golang/conceptdescriptionrepository"
	"github.com/eclipse-aascw/aas-client3.2-golang/internal/golden"
	aascommon "github.com/eclipse-aascw/aas-core3.2-golang/common"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

// cdID is the identifier of the example concept description; it contains
// characters which need encoding.
const cdID = "https://example.com/ids/cd/1?x=ü"

// dir is the directory of the golden files of this package in testdata/.
const dir = "concept_description_repository/"

// none adapts an operation without a result to golden.Call.
func none(err error) (struct{}, error) {
	return struct{}{}, err
}

func globalReference(value string) types.IReference {
	return types.NewReference(
		types.ReferenceTypesExternalReference,
		[]types.IKey{types.NewKey(types.KeyTypesGlobalReference, value)},
	)
}

func exampleIsCaseOf() types.IReference {
	return globalReference("0173-1#02-AAO677#002")
}

func exampleDataSpecificationRef() types.IReference {
	return globalReference(
		"https://admin-shell.io/DataSpecificationTemplates/DataSpecificationIec61360/3",
	)
}

func exampleConceptDescription() *types.ConceptDescription {
	conceptDescription := types.NewConceptDescription(cdID)
	conceptDescription.SetIDShort(new("someConceptDescription"))
	conceptDescription.SetIsCaseOf([]types.IReference{exampleIsCaseOf()})
	return conceptDescription
}

func pagingMetadata(cursor *string) *types.PagingMetadata {
	result := types.NewPagingMetadata()
	result.SetCursor(cursor)
	return result
}

// exampleQuery builds the query of the Python tests; it is not meant to be
// meaningful.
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

func TestGetAllConceptDescriptions(t *testing.T) {
	page := types.NewGetConceptDescriptionsResult(pagingMetadata(new("next")))
	page.SetResult([]types.IConceptDescription{exampleConceptDescription()})

	got := golden.Call(t, dir+"get_all_concept_descriptions", golden.Respond(t, page, http.StatusOK),
		func(server client.Server) (types.IGetConceptDescriptionsResult, error) {
			return conceptdescriptionrepository.GetAllConceptDescriptions(t.Context(), server,
				&conceptdescriptionrepository.GetAllConceptDescriptionsOptions{
					IDShort:              new("someConceptDescription"),
					IsCaseOf:             exampleIsCaseOf(),
					DataSpecificationRef: exampleDataSpecificationRef(),
					CreatedFrom:          new(time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)),
					UpdatedFrom:          new(time.Date(2026, 6, 7, 8, 9, 10, 0, time.UTC)),
					Limit:                new(10),
					Cursor:               new("some cursor/with+special&chars"),
				})
		})
	golden.AssertSameInstance(t, page, got)
}

func TestGetAllConceptDescriptionsWithoutQuery(t *testing.T) {
	page := types.NewGetConceptDescriptionsResult(pagingMetadata(nil))

	got := golden.Call(t, dir+"get_all_concept_descriptions_without_query",
		golden.Respond(t, page, http.StatusOK),
		func(server client.Server) (types.IGetConceptDescriptionsResult, error) {
			return conceptdescriptionrepository.GetAllConceptDescriptions(t.Context(), server, nil)
		})
	golden.AssertSameInstance(t, page, got)
}

func TestPostConceptDescription(t *testing.T) {
	got := golden.Call(t, dir+"post_concept_description",
		golden.Respond(t, exampleConceptDescription(), http.StatusCreated),
		func(server client.Server) (types.IConceptDescription, error) {
			return conceptdescriptionrepository.PostConceptDescription(
				t.Context(), server, exampleConceptDescription(),
			)
		})
	golden.AssertSameInstance(t, exampleConceptDescription(), got)
}

func TestGetConceptDescriptionByID(t *testing.T) {
	got := golden.Call(t, dir+"get_concept_description_by_id",
		golden.Respond(t, exampleConceptDescription(), http.StatusOK),
		func(server client.Server) (types.IConceptDescription, error) {
			return conceptdescriptionrepository.GetConceptDescriptionByID(t.Context(), server, cdID)
		})
	golden.AssertSameInstance(t, exampleConceptDescription(), got)
}

func TestPutConceptDescriptionByID(t *testing.T) {
	for _, response := range []golden.Response{
		golden.NoContent(),
		golden.Respond(t, exampleConceptDescription(), http.StatusCreated),
	} {
		golden.Call(t, dir+"put_concept_description_by_id", response,
			func(server client.Server) (struct{}, error) {
				return none(conceptdescriptionrepository.PutConceptDescriptionByID(
					t.Context(), server, cdID, exampleConceptDescription(),
				))
			})
	}
}

func TestDeleteConceptDescriptionByID(t *testing.T) {
	golden.Call(t, dir+"delete_concept_description_by_id", golden.NoContent(),
		func(server client.Server) (struct{}, error) {
			return none(conceptdescriptionrepository.DeleteConceptDescriptionByID(t.Context(), server, cdID))
		})
}

func TestNilPayloadsAreRefused(t *testing.T) {
	server, transport := golden.NewServer()

	_, err := conceptdescriptionrepository.PostConceptDescription(t.Context(), server, nil)
	if !errors.Is(err, client.ErrInvalidArgument) {
		t.Fatalf("expected ErrInvalidArgument, but got %v", err)
	}

	err = conceptdescriptionrepository.PutConceptDescriptionByID(t.Context(), server, cdID, nil)
	if !errors.Is(err, client.ErrInvalidArgument) {
		t.Fatalf("expected ErrInvalidArgument, but got %v", err)
	}

	if len(transport.Exchanges()) != 0 {
		t.Fatalf("expected no request")
	}
}

func TestGetConceptDescriptionByIDSigned(t *testing.T) {
	// The client never verifies the signature, so any bytes do.
	jws := "eyJhbGciOiAiUlMyNTYifQ.eyJpZCI6ICJ4In0.ZmFrZS1zaWduYXR1cmU"

	got := golden.Call(t, dir+"get_concept_description_by_id_signed",
		golden.Response{
			StatusCode: http.StatusOK,
			Header:     http.Header{"Content-Type": {"text/plain"}},
			Body:       []byte(jws),
		},
		func(server client.Server) (string, error) {
			return conceptdescriptionrepository.GetConceptDescriptionByIDSigned(t.Context(), server, cdID)
		})
	if got != jws {
		t.Fatalf("expected %q, but got %q", jws, got)
	}
}

func TestGetAllConceptDescriptionsRecentChanges(t *testing.T) {
	page := types.NewGetAllConceptDescriptionsRecentChangesResult(pagingMetadata(nil))
	page.SetResult([]types.IConceptDescriptionRecentChange{
		types.NewConceptDescriptionRecentChange("2026-01-01T00:00:00Z", "2026-01-01T00:00:00Z", cdID),
	})

	got := golden.Call(t, dir+"get_all_concept_descriptions_recent_changes",
		golden.Respond(t, page, http.StatusOK),
		func(server client.Server) (types.IGetAllConceptDescriptionsRecentChangesResult, error) {
			return conceptdescriptionrepository.GetAllConceptDescriptionsRecentChanges(t.Context(), server,
				&conceptdescriptionrepository.GetAllConceptDescriptionsRecentChangesOptions{
					CreatedFrom: new(time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)),
					UpdatedFrom: new(time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC)),
					Limit:       new(5),
					Cursor:      new("abc"),
				})
		})
	golden.AssertSameInstance(t, page, got)
}

func TestQueryConceptDescriptions(t *testing.T) {
	page := types.NewGetConceptDescriptionsResult(pagingMetadata(new("next")))
	page.SetResult([]types.IConceptDescription{exampleConceptDescription()})

	jsonable := golden.Jsonable(t, page)
	jsonable["paging_metadata"].(map[string]any)["resultType"] = "ConceptDescription"

	got := golden.Call(t, dir+"query_concept_descriptions", golden.RawJSON(t, http.StatusOK, jsonable),
		func(server client.Server) (types.IGetConceptDescriptionsResult, error) {
			return conceptdescriptionrepository.QueryConceptDescriptions(t.Context(), server, exampleQuery(false),
				&conceptdescriptionrepository.QueryConceptDescriptionsOptions{Limit: new(5), Cursor: new("abc")})
		})
	golden.AssertSameInstance(t, page, got)
}

func TestQueryConceptDescriptionIDs(t *testing.T) {
	got := golden.Call(t, dir+"query_concept_description_ids",
		golden.RawJSON(t, http.StatusOK, map[string]any{
			"paging_metadata": map[string]any{"cursor": "next", "resultType": "Identifier"},
			"result":          []any{cdID},
		}),
		func(server client.Server) (*client.IDsResult, error) {
			return conceptdescriptionrepository.QueryConceptDescriptionIDs(t.Context(), server, exampleQuery(true),
				&conceptdescriptionrepository.QueryConceptDescriptionIDsOptions{Limit: new(5), Cursor: new("abc")})
		})

	if cursor := got.PagingMetadata().Cursor(); cursor == nil || *cursor != "next" {
		t.Fatalf("unexpected cursor: %v", cursor)
	}
	if !reflect.DeepEqual([]string{cdID}, got.Result()) {
		t.Fatalf("unexpected identifiers: %v", got.Result())
	}
}

// expectUnexpected checks that err is an *UnexpectedResponseError.
func expectUnexpected(t *testing.T, err error) {
	t.Helper()

	var unexpected *client.UnexpectedResponseError
	if !errors.As(err, &unexpected) {
		t.Fatalf("expected an UnexpectedResponseError, but got %v", err)
	}
}

func TestPagingMetadataIsRequired(t *testing.T) {
	// Unlike QueryResultAssetAdministrationShell, QueryResultConceptDescription
	// requires the paging metadata in the OpenAPI.
	server, _ := golden.NewServer(
		golden.RawJSON(t, http.StatusOK, map[string]any{
			"result": []any{golden.Jsonable(t, exampleConceptDescription())},
		}),
		golden.RawJSON(t, http.StatusOK, map[string]any{"result": []any{cdID}}),
	)

	_, err := conceptdescriptionrepository.QueryConceptDescriptions(t.Context(), server, exampleQuery(false), nil)
	expectUnexpected(t, err)

	_, err = conceptdescriptionrepository.QueryConceptDescriptionIDs(t.Context(), server, exampleQuery(true), nil)
	expectUnexpected(t, err)
}

func TestWrongResultType(t *testing.T) {
	server, _ := golden.NewServer(golden.RawJSON(t, http.StatusOK, map[string]any{
		"paging_metadata": map[string]any{"resultType": "Submodel"},
		"result":          []any{},
	}))
	_, err := conceptdescriptionrepository.QueryConceptDescriptions(t.Context(), server, exampleQuery(false), nil)
	expectUnexpected(t, err)
}

func TestQuerySelectionIsChecked(t *testing.T) {
	server, transport := golden.NewServer()

	_, err := conceptdescriptionrepository.QueryConceptDescriptions(t.Context(), server, exampleQuery(true), nil)
	if !errors.Is(err, client.ErrInvalidArgument) || !strings.Contains(err.Error(), "QueryConceptDescriptionIDs") {
		t.Fatalf("expected ErrInvalidArgument naming QueryConceptDescriptionIDs, but got %v", err)
	}

	_, err = conceptdescriptionrepository.QueryConceptDescriptionIDs(t.Context(), server, exampleQuery(false), nil)
	if !errors.Is(err, client.ErrInvalidArgument) || !strings.Contains(err.Error(), "QueryConceptDescriptions") {
		t.Fatalf("expected ErrInvalidArgument naming QueryConceptDescriptions, but got %v", err)
	}

	if len(transport.Exchanges()) != 0 {
		t.Fatalf("expected no request")
	}
}

func TestNotFound(t *testing.T) {
	result := types.NewResult()
	result.SetMessages([]types.IMessage{types.NewMessage(types.MessageTypeEnumError, "Not found")})

	server, _ := golden.NewServer(golden.Respond(t, result, http.StatusNotFound))
	_, err := conceptdescriptionrepository.GetConceptDescriptionByID(t.Context(), server, cdID)
	if !errors.Is(err, client.ErrNotFound) {
		t.Fatalf("expected ErrNotFound, but got %v", err)
	}

	var httpErr *client.HTTPError
	if !errors.As(err, &httpErr) || httpErr.Result == nil || len(httpErr.Result.Messages()) != 1 {
		t.Fatalf("expected an HTTPError with the message of the server, but got %v", err)
	}
}

func TestUnexpectedSuccessStatusCode(t *testing.T) {
	// The specification mandates 201 for creating a concept description.
	server, _ := golden.NewServer(golden.Respond(t, exampleConceptDescription(), http.StatusOK))
	_, err := conceptdescriptionrepository.PostConceptDescription(t.Context(), server, exampleConceptDescription())

	var httpErr *client.HTTPError
	if !errors.As(err, &httpErr) || httpErr.StatusCode != http.StatusOK {
		t.Fatalf("expected an HTTPError with the status 200, but got %v", err)
	}
}

func TestInvalidInstance(t *testing.T) {
	server, _ := golden.NewServer(golden.JSON(http.StatusOK, []byte(`{"modelType": "Submodel"}`)))
	_, err := conceptdescriptionrepository.GetConceptDescriptionByID(t.Context(), server, cdID)
	expectUnexpected(t, err)
}
