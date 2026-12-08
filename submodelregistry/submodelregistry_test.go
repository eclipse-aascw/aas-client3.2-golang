// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package submodelregistry_test

import (
	"errors"
	"net/http"
	"slices"
	"testing"
	"time"

	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	"github.com/eclipse-aascw/aas-client3.2-golang/internal/golden"
	"github.com/eclipse-aascw/aas-client3.2-golang/submodelregistry"
	aascommon "github.com/eclipse-aascw/aas-core3.2-golang/common"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

// submodelID contains characters which need encoding.
const submodelID = "https://example.com/ids/sm/1?x=ü"

// dir is the directory of the golden files of this package in testdata/.
const dir = "submodel_registry/"

// none adapts an operation without a result to golden.Call.
func none(err error) (struct{}, error) {
	return struct{}{}, err
}

func exampleSubmodelDescriptor() *types.SubmodelDescriptor {
	descriptor := types.NewSubmodelDescriptor(
		[]types.IEndpoint{types.NewEndpoint(
			types.NewProtocolInformation(
				"https://example.com/submodels/aHR0cHM6Ly9leGFtcGxlLmNvbS9pZHMvc20vMT94PcO8",
			),
			"SUBMODEL-3.2",
		)},
		submodelID,
	)
	descriptor.SetIDShort(new("someSubmodel"))
	return descriptor
}

func pagingMetadata(cursor *string) *types.PagingMetadata {
	result := types.NewPagingMetadata()
	result.SetCursor(cursor)
	return result
}

func accepted() golden.Response {
	return golden.Response{
		StatusCode: http.StatusAccepted,
		Header:     http.Header{"Location": {"https://example.com/api/v3.2/bulk/status/abc"}},
	}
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

// assertNothingSent checks that err matches client.ErrInvalidArgument and
// that no request was sent.
func assertNothingSent(t *testing.T, err error, transport *golden.Transport) {
	t.Helper()
	if !errors.Is(err, client.ErrInvalidArgument) {
		t.Fatalf("expected ErrInvalidArgument, but got %v", err)
	}
	if len(transport.Exchanges()) != 0 {
		t.Fatalf("expected no request, but got %d", len(transport.Exchanges()))
	}
}

func TestGetAllSubmodelDescriptors(t *testing.T) {
	page := types.NewGetSubmodelDescriptorsResult(pagingMetadata(new("next")))
	page.SetResult([]types.ISubmodelDescriptor{exampleSubmodelDescriptor()})

	got := golden.Call(t, dir+"get_all_submodel_descriptors", golden.Respond(t, page, http.StatusOK),
		func(server client.Server) (types.IGetSubmodelDescriptorsResult, error) {
			return submodelregistry.GetAllSubmodelDescriptors(t.Context(), server,
				&submodelregistry.GetAllSubmodelDescriptorsOptions{
					CreatedFrom: new(time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)),
					UpdatedFrom: new(time.Date(2026, 6, 7, 8, 9, 10, 0, time.UTC)),
					Limit:       new(10),
					Cursor:      new("abc"),
				})
		})
	golden.AssertSameInstance(t, page, got)
}

func TestPostSubmodelDescriptor(t *testing.T) {
	got := golden.Call(t, dir+"post_submodel_descriptor",
		golden.Respond(t, exampleSubmodelDescriptor(), http.StatusCreated),
		func(server client.Server) (types.ISubmodelDescriptor, error) {
			return submodelregistry.PostSubmodelDescriptor(t.Context(), server, exampleSubmodelDescriptor())
		})
	golden.AssertSameInstance(t, exampleSubmodelDescriptor(), got)
}

func TestGetSubmodelDescriptorByID(t *testing.T) {
	got := golden.Call(t, dir+"get_submodel_descriptor_by_id",
		golden.Respond(t, exampleSubmodelDescriptor(), http.StatusOK),
		func(server client.Server) (types.ISubmodelDescriptor, error) {
			return submodelregistry.GetSubmodelDescriptorByID(t.Context(), server, submodelID)
		})
	golden.AssertSameInstance(t, exampleSubmodelDescriptor(), got)
}

func TestPutSubmodelDescriptorByID(t *testing.T) {
	for _, response := range []golden.Response{
		golden.NoContent(),
		golden.Respond(t, exampleSubmodelDescriptor(), http.StatusCreated),
	} {
		golden.Call(t, dir+"put_submodel_descriptor_by_id", response,
			func(server client.Server) (struct{}, error) {
				return none(submodelregistry.PutSubmodelDescriptorByID(
					t.Context(), server, submodelID, exampleSubmodelDescriptor()))
			})
	}
}

func TestDeleteSubmodelDescriptorByID(t *testing.T) {
	golden.Call(t, dir+"delete_submodel_descriptor_by_id", golden.NoContent(),
		func(server client.Server) (struct{}, error) {
			return none(submodelregistry.DeleteSubmodelDescriptorByID(t.Context(), server, submodelID))
		})
}

func TestNilDescriptorsAreRefusedBeforeSending(t *testing.T) {
	server, transport := golden.NewServer()

	_, err := submodelregistry.PostSubmodelDescriptor(t.Context(), server, nil)
	assertNothingSent(t, err, transport)

	err = submodelregistry.PutSubmodelDescriptorByID(t.Context(), server, submodelID, nil)
	assertNothingSent(t, err, transport)
}

func TestErrorStatus(t *testing.T) {
	server, _ := golden.NewServer(golden.JSON(http.StatusNotFound, []byte(`{"messages": []}`)))
	_, err := submodelregistry.GetSubmodelDescriptorByID(t.Context(), server, submodelID)
	if !errors.Is(err, client.ErrNotFound) {
		t.Fatalf("expected ErrNotFound, but got %v", err)
	}
}

func TestQuerySubmodelDescriptors(t *testing.T) {
	page := types.NewGetSubmodelDescriptorsResult(pagingMetadata(new("next")))
	page.SetResult([]types.ISubmodelDescriptor{exampleSubmodelDescriptor()})

	jsonable := golden.Jsonable(t, page)
	jsonable["paging_metadata"].(map[string]any)["resultType"] = "SubmodelDescriptor"

	got := golden.Call(t, dir+"query_submodel_descriptors", golden.RawJSON(t, http.StatusOK, jsonable),
		func(server client.Server) (types.IGetSubmodelDescriptorsResult, error) {
			return submodelregistry.QuerySubmodelDescriptors(t.Context(), server, exampleQuery(false),
				&submodelregistry.QuerySubmodelDescriptorsOptions{Limit: new(5), Cursor: new("abc")})
		})
	golden.AssertSameInstance(t, page, got)
}

func TestQuerySubmodelDescriptorIDs(t *testing.T) {
	got := golden.Call(t, dir+"query_submodel_descriptor_ids",
		golden.RawJSON(t, http.StatusOK, map[string]any{
			"paging_metadata": map[string]any{},
			"result":          []any{submodelID},
		}),
		func(server client.Server) (*client.IDsResult, error) {
			return submodelregistry.QuerySubmodelDescriptorIDs(t.Context(), server, exampleQuery(true), nil)
		})
	if !slices.Equal(got.Result(), []string{submodelID}) {
		t.Fatalf("expected [%s], but got %v", submodelID, got.Result())
	}
}

func TestQueryRefusesTheOtherSelect(t *testing.T) {
	server, transport := golden.NewServer()

	_, err := submodelregistry.QuerySubmodelDescriptors(t.Context(), server, exampleQuery(true), nil)
	assertNothingSent(t, err, transport)

	_, err = submodelregistry.QuerySubmodelDescriptorIDs(t.Context(), server, exampleQuery(false), nil)
	assertNothingSent(t, err, transport)
}

func TestBulkPostSubmodel(t *testing.T) {
	got := golden.Call(t, dir+"bulk_post_submodel", accepted(),
		func(server client.Server) (types.IOperationHandle, error) {
			return submodelregistry.BulkPostSubmodel(t.Context(), server,
				[]types.ISubmodelDescriptor{exampleSubmodelDescriptor()})
		})
	if got.HandleID() != "abc" {
		t.Fatalf("expected the handle abc, but got %q", got.HandleID())
	}
}

func TestBulkPutSubmodelDescriptorsByID(t *testing.T) {
	got := golden.Call(t, dir+"bulk_put_submodel_descriptors_by_id", accepted(),
		func(server client.Server) (types.IOperationHandle, error) {
			return submodelregistry.BulkPutSubmodelDescriptorsByID(t.Context(), server,
				[]types.ISubmodelDescriptor{exampleSubmodelDescriptor()})
		})
	if got.HandleID() != "abc" {
		t.Fatalf("expected the handle abc, but got %q", got.HandleID())
	}
}

func TestBulkDeleteSubmodelDescriptorsByID(t *testing.T) {
	got := golden.Call(t, dir+"bulk_delete_submodel_descriptors_by_id", accepted(),
		func(server client.Server) (types.IOperationHandle, error) {
			return submodelregistry.BulkDeleteSubmodelDescriptorsByID(t.Context(), server, []string{submodelID})
		})
	if got.HandleID() != "abc" {
		t.Fatalf("expected the handle abc, but got %q", got.HandleID())
	}
}

func TestEmptyBulkIsRefusedBeforeSending(t *testing.T) {
	server, transport := golden.NewServer()

	_, err := submodelregistry.BulkPostSubmodel(t.Context(), server, nil)
	assertNothingSent(t, err, transport)

	_, err = submodelregistry.BulkPutSubmodelDescriptorsByID(t.Context(), server, []types.ISubmodelDescriptor{})
	assertNothingSent(t, err, transport)

	_, err = submodelregistry.BulkDeleteSubmodelDescriptorsByID(t.Context(), server, nil)
	assertNothingSent(t, err, transport)

	_, err = submodelregistry.BulkPutSubmodelDescriptorsByID(t.Context(), server, []types.ISubmodelDescriptor{nil})
	assertNothingSent(t, err, transport)
}
