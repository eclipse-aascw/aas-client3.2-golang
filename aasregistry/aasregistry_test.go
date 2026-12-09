// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package aasregistry_test

import (
	"errors"
	"net/http"
	"slices"
	"testing"
	"time"

	"github.com/eclipse-aascw/aas-client3.2-golang/aasregistry"
	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	"github.com/eclipse-aascw/aas-client3.2-golang/internal/golden"
	aascommon "github.com/eclipse-aascw/aas-core3.2-golang/common"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

const aasID = "urn:example:aas:1"

// submodelID contains characters which need encoding.
const submodelID = "https://example.com/ids/sm/1?x=ü"

// dir is the directory of the golden files of this package in testdata/.
const dir = "aas_registry/"

// none adapts an operation without a result to golden.Call.
func none(err error) (struct{}, error) {
	return struct{}{}, err
}

func endpoint(anInterface string, href string) types.IEndpoint {
	return types.NewEndpoint(types.NewProtocolInformation(href), anInterface)
}

func exampleSubmodelDescriptor() *types.SubmodelDescriptor {
	return types.NewSubmodelDescriptor(
		[]types.IEndpoint{endpoint(
			"SUBMODEL-3.2",
			"https://example.com/submodels/aHR0cHM6Ly9leGFtcGxlLmNvbS9pZHMvc20vMT94PcO8",
		)},
		submodelID,
	)
}

func exampleShellDescriptor() *types.AssetAdministrationShellDescriptor {
	descriptor := types.NewAssetAdministrationShellDescriptor(aasID)
	descriptor.SetIDShort(new("someShell"))
	descriptor.SetAssetKind(new(types.AssetKindInstance))
	descriptor.SetGlobalAssetID(new("urn:example:asset:1"))
	descriptor.SetEndpoints([]types.IEndpoint{
		endpoint("AAS-3.2", "https://example.com/shells/dXJuOmV4YW1wbGU6YWFzOjE"),
	})
	descriptor.SetSubmodelDescriptors([]types.ISubmodelDescriptor{exampleSubmodelDescriptor()})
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
		Header:     http.Header{"Location": {"/bulk/status/some%2Fhandle"}},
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

func TestGetAllAssetAdministrationShellDescriptors(t *testing.T) {
	page := types.NewGetAssetAdministrationShellDescriptorsResult(pagingMetadata(new("next")))
	page.SetResult([]types.IAssetAdministrationShellDescriptor{exampleShellDescriptor()})

	got := golden.Call(t, dir+"get_all_asset_administration_shell_descriptors",
		golden.Respond(t, page, http.StatusOK),
		func(server client.Server) (types.IGetAssetAdministrationShellDescriptorsResult, error) {
			return aasregistry.GetAllAssetAdministrationShellDescriptors(t.Context(), server,
				&aasregistry.GetAllAssetAdministrationShellDescriptorsOptions{
					AssetKind:   new(types.AssetKindInstance),
					AssetType:   new("urn:example:type:1"),
					AssetIDs:    []types.ISpecificAssetID{types.NewSpecificAssetID("serialNumber", "1")},
					CreatedFrom: new(time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)),
					UpdatedFrom: new(time.Date(2026, 6, 7, 8, 9, 10, 0, time.UTC)),
					Limit:       new(10),
					Cursor:      new("abc"),
				})
		})
	golden.AssertSameInstance(t, page, got)
}

func TestGetAllAssetAdministrationShellDescriptorsWithoutQuery(t *testing.T) {
	page := types.NewGetAssetAdministrationShellDescriptorsResult(types.NewPagingMetadata())

	got := golden.Call(t, dir+"get_all_asset_administration_shell_descriptors_without_query",
		golden.Respond(t, page, http.StatusOK),
		func(server client.Server) (types.IGetAssetAdministrationShellDescriptorsResult, error) {
			return aasregistry.GetAllAssetAdministrationShellDescriptors(t.Context(), server, nil)
		})
	golden.AssertSameInstance(t, page, got)
}

func TestInvalidFiltersAreRefusedBeforeSending(t *testing.T) {
	server, transport := golden.NewServer()

	_, err := aasregistry.GetAllAssetAdministrationShellDescriptors(t.Context(), server,
		&aasregistry.GetAllAssetAdministrationShellDescriptorsOptions{AssetKind: new(types.AssetKind(99))})
	assertNothingSent(t, err, transport)

	_, err = aasregistry.GetAllAssetAdministrationShellDescriptors(t.Context(), server,
		&aasregistry.GetAllAssetAdministrationShellDescriptorsOptions{AssetIDs: []types.ISpecificAssetID{nil}})
	assertNothingSent(t, err, transport)
}

func TestPostAssetAdministrationShellDescriptor(t *testing.T) {
	got := golden.Call(t, dir+"post_asset_administration_shell_descriptor",
		golden.Respond(t, exampleShellDescriptor(), http.StatusCreated),
		func(server client.Server) (types.IAssetAdministrationShellDescriptor, error) {
			return aasregistry.PostAssetAdministrationShellDescriptor(t.Context(), server, exampleShellDescriptor())
		})
	golden.AssertSameInstance(t, exampleShellDescriptor(), got)
}

func TestGetAssetAdministrationShellDescriptorByID(t *testing.T) {
	got := golden.Call(t, dir+"get_asset_administration_shell_descriptor_by_id",
		golden.Respond(t, exampleShellDescriptor(), http.StatusOK),
		func(server client.Server) (types.IAssetAdministrationShellDescriptor, error) {
			return aasregistry.GetAssetAdministrationShellDescriptorByID(t.Context(), server, aasID)
		})
	golden.AssertSameInstance(t, exampleShellDescriptor(), got)
}

func TestPutAssetAdministrationShellDescriptorByID(t *testing.T) {
	for _, response := range []golden.Response{
		golden.NoContent(),
		golden.Respond(t, exampleShellDescriptor(), http.StatusCreated),
	} {
		golden.Call(t, dir+"put_asset_administration_shell_descriptor_by_id", response,
			func(server client.Server) (struct{}, error) {
				return none(aasregistry.PutAssetAdministrationShellDescriptorByID(
					t.Context(), server, aasID, exampleShellDescriptor()))
			})
	}
}

func TestDeleteAssetAdministrationShellDescriptorByID(t *testing.T) {
	golden.Call(t, dir+"delete_asset_administration_shell_descriptor_by_id", golden.NoContent(),
		func(server client.Server) (struct{}, error) {
			return none(aasregistry.DeleteAssetAdministrationShellDescriptorByID(t.Context(), server, aasID))
		})
}

func TestNilDescriptorsAreRefusedBeforeSending(t *testing.T) {
	server, transport := golden.NewServer()

	_, err := aasregistry.PostAssetAdministrationShellDescriptor(t.Context(), server, nil)
	assertNothingSent(t, err, transport)

	err = aasregistry.PutAssetAdministrationShellDescriptorByID(t.Context(), server, aasID, nil)
	assertNothingSent(t, err, transport)

	_, err = aasregistry.PostSubmodelDescriptorThroughSuperpath(t.Context(), server, aasID, nil)
	assertNothingSent(t, err, transport)

	err = aasregistry.PutSubmodelDescriptorByIDThroughSuperpath(t.Context(), server, aasID, submodelID, nil)
	assertNothingSent(t, err, transport)
}

func TestGetAllSubmodelDescriptorsThroughSuperpath(t *testing.T) {
	page := types.NewGetSubmodelDescriptorsResult(types.NewPagingMetadata())
	page.SetResult([]types.ISubmodelDescriptor{exampleSubmodelDescriptor()})

	got := golden.Call(t, dir+"get_all_submodel_descriptors_through_superpath",
		golden.Respond(t, page, http.StatusOK),
		func(server client.Server) (types.IGetSubmodelDescriptorsResult, error) {
			return aasregistry.GetAllSubmodelDescriptorsThroughSuperpath(t.Context(), server, aasID,
				&aasregistry.GetAllSubmodelDescriptorsThroughSuperpathOptions{Limit: new(1), Cursor: new("abc")})
		})
	golden.AssertSameInstance(t, page, got)
}

func TestPostSubmodelDescriptorThroughSuperpath(t *testing.T) {
	got := golden.Call(t, dir+"post_submodel_descriptor_through_superpath",
		golden.Respond(t, exampleSubmodelDescriptor(), http.StatusCreated),
		func(server client.Server) (types.ISubmodelDescriptor, error) {
			return aasregistry.PostSubmodelDescriptorThroughSuperpath(
				t.Context(), server, aasID, exampleSubmodelDescriptor())
		})
	golden.AssertSameInstance(t, exampleSubmodelDescriptor(), got)
}

func TestGetSubmodelDescriptorByIDThroughSuperpath(t *testing.T) {
	got := golden.Call(t, dir+"get_submodel_descriptor_by_id_through_superpath",
		golden.Respond(t, exampleSubmodelDescriptor(), http.StatusOK),
		func(server client.Server) (types.ISubmodelDescriptor, error) {
			return aasregistry.GetSubmodelDescriptorByIDThroughSuperpath(t.Context(), server, aasID, submodelID)
		})
	golden.AssertSameInstance(t, exampleSubmodelDescriptor(), got)
}

func TestPutSubmodelDescriptorByIDThroughSuperpath(t *testing.T) {
	for _, response := range []golden.Response{
		golden.NoContent(),
		golden.Respond(t, exampleSubmodelDescriptor(), http.StatusCreated),
	} {
		golden.Call(t, dir+"put_submodel_descriptor_by_id_through_superpath", response,
			func(server client.Server) (struct{}, error) {
				return none(aasregistry.PutSubmodelDescriptorByIDThroughSuperpath(
					t.Context(), server, aasID, submodelID, exampleSubmodelDescriptor()))
			})
	}
}

func TestDeleteSubmodelDescriptorByIDThroughSuperpath(t *testing.T) {
	golden.Call(t, dir+"delete_submodel_descriptor_by_id_through_superpath", golden.NoContent(),
		func(server client.Server) (struct{}, error) {
			return none(aasregistry.DeleteSubmodelDescriptorByIDThroughSuperpath(
				t.Context(), server, aasID, submodelID))
		})
}

func TestQueryAssetAdministrationShellDescriptors(t *testing.T) {
	page := types.NewGetAssetAdministrationShellDescriptorsResult(pagingMetadata(new("next")))
	page.SetResult([]types.IAssetAdministrationShellDescriptor{exampleShellDescriptor()})

	jsonable := golden.Jsonable(t, page)
	jsonable["paging_metadata"].(map[string]any)["resultType"] = "AssetAdministrationShellDescriptor"

	got := golden.Call(t, dir+"query_asset_administration_shell_descriptors",
		golden.RawJSON(t, http.StatusOK, jsonable),
		func(server client.Server) (types.IGetAssetAdministrationShellDescriptorsResult, error) {
			return aasregistry.QueryAssetAdministrationShellDescriptors(t.Context(), server, exampleQuery(false),
				&aasregistry.QueryAssetAdministrationShellDescriptorsOptions{Limit: new(5), Cursor: new("abc")})
		})
	golden.AssertSameInstance(t, page, got)
}

func TestQueryAssetAdministrationShellDescriptorIDs(t *testing.T) {
	got := golden.Call(t, dir+"query_asset_administration_shell_descriptor_ids",
		golden.RawJSON(t, http.StatusOK, map[string]any{
			"paging_metadata": map[string]any{"resultType": "Identifier"},
			"result":          []any{aasID},
		}),
		func(server client.Server) (*client.IDsResult, error) {
			return aasregistry.QueryAssetAdministrationShellDescriptorIDs(t.Context(), server, exampleQuery(true), nil)
		})
	if !slices.Equal(got.Result(), []string{aasID}) {
		t.Fatalf("expected [%s], but got %v", aasID, got.Result())
	}
}

func TestQueryRefusesTheOtherSelect(t *testing.T) {
	server, transport := golden.NewServer()

	_, err := aasregistry.QueryAssetAdministrationShellDescriptors(t.Context(), server, exampleQuery(true), nil)
	assertNothingSent(t, err, transport)

	_, err = aasregistry.QueryAssetAdministrationShellDescriptorIDs(t.Context(), server, exampleQuery(false), nil)
	assertNothingSent(t, err, transport)
}

func TestBulkPostAssetAdministrationShellDescriptor(t *testing.T) {
	got := golden.Call(t, dir+"bulk_post_asset_administration_shell_descriptor", accepted(),
		func(server client.Server) (types.IOperationHandle, error) {
			return aasregistry.BulkPostAssetAdministrationShellDescriptor(t.Context(), server,
				[]types.IAssetAdministrationShellDescriptor{exampleShellDescriptor()})
		})
	if got.HandleID() != "some/handle" {
		t.Fatalf("expected the handle some/handle, but got %q", got.HandleID())
	}
}

func TestBulkPutAssetAdministrationShellDescriptorByID(t *testing.T) {
	got := golden.Call(t, dir+"bulk_put_asset_administration_shell_descriptor_by_id", accepted(),
		func(server client.Server) (types.IOperationHandle, error) {
			return aasregistry.BulkPutAssetAdministrationShellDescriptorByID(t.Context(), server,
				[]types.IAssetAdministrationShellDescriptor{exampleShellDescriptor()})
		})
	if got.HandleID() != "some/handle" {
		t.Fatalf("expected the handle some/handle, but got %q", got.HandleID())
	}
}

func TestBulkDeleteAssetAdministrationShellDescriptorByID(t *testing.T) {
	got := golden.Call(t, dir+"bulk_delete_asset_administration_shell_descriptor_by_id", accepted(),
		func(server client.Server) (types.IOperationHandle, error) {
			return aasregistry.BulkDeleteAssetAdministrationShellDescriptorByID(t.Context(), server,
				[]string{aasID, "urn:example:aas:2"})
		})
	if got.HandleID() != "some/handle" {
		t.Fatalf("expected the handle some/handle, but got %q", got.HandleID())
	}
}

func TestEmptyBulkIsRefusedBeforeSending(t *testing.T) {
	server, transport := golden.NewServer()

	_, err := aasregistry.BulkPostAssetAdministrationShellDescriptor(t.Context(), server, nil)
	assertNothingSent(t, err, transport)

	_, err = aasregistry.BulkPutAssetAdministrationShellDescriptorByID(
		t.Context(), server, []types.IAssetAdministrationShellDescriptor{})
	assertNothingSent(t, err, transport)

	_, err = aasregistry.BulkDeleteAssetAdministrationShellDescriptorByID(t.Context(), server, []string{})
	assertNothingSent(t, err, transport)

	_, err = aasregistry.BulkPostAssetAdministrationShellDescriptor(
		t.Context(), server, []types.IAssetAdministrationShellDescriptor{exampleShellDescriptor(), nil})
	assertNothingSent(t, err, transport)
}

func TestLocationMustLeadToTheBulkStatus(t *testing.T) {
	server, _ := golden.NewServer(golden.Response{
		StatusCode: http.StatusAccepted,
		Header:     http.Header{"Location": {"/operation-status/abc"}},
	})

	_, err := aasregistry.BulkDeleteAssetAdministrationShellDescriptorByID(t.Context(), server, []string{aasID})
	var unexpected *client.UnexpectedResponseError
	if !errors.As(err, &unexpected) {
		t.Fatalf("expected an UnexpectedResponseError, but got %v", err)
	}
}
