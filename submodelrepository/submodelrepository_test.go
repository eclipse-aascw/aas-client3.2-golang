// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package submodelrepository_test

import (
	"bytes"
	"errors"
	"io"
	"net/http"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	"github.com/eclipse-aascw/aas-client3.2-golang/internal/golden"
	"github.com/eclipse-aascw/aas-client3.2-golang/internal/multipart"
	"github.com/eclipse-aascw/aas-client3.2-golang/submodelrepository"
	aascommon "github.com/eclipse-aascw/aas-core3.2-golang/common"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

// submodelID is the identifier of the example submodel; it contains
// characters which need encoding.
const submodelID = "https://example.com/ids/sm/1?x=ü"

// idShortPath is an ID-short path with an index, so that the tests also check
// its URL-encoding.
const idShortPath = "motor.list[0]"

const operationPath = "control.start"

const handleID = "SMREPO-ASYNC-0WWh_q3M"

// dir is the directory of the golden files of this package in testdata/.
const dir = "submodel_repository/"

// none adapts an operation without a result to golden.Call.
func none(err error) (struct{}, error) {
	return struct{}{}, err
}

func exampleSemanticID() types.IReference {
	return types.NewReference(
		types.ReferenceTypesExternalReference,
		[]types.IKey{
			types.NewKey(types.KeyTypesGlobalReference, "https://example.com/semantics/nameplate"),
		},
	)
}

func exampleProperty() *types.Property {
	property := types.NewProperty(types.DataTypeDefXSDDouble)
	property.SetIDShort(new("speed"))
	property.SetValue(new("1.5"))
	return property
}

func exampleSubmodel() *types.Submodel {
	motor := types.NewSubmodelElementCollection()
	motor.SetIDShort(new("motor"))
	motor.SetValue([]types.ISubmodelElement{exampleProperty()})

	submodel := types.NewSubmodel(submodelID)
	submodel.SetIDShort(new("someSubmodel"))
	submodel.SetSemanticID(exampleSemanticID())
	submodel.SetSubmodelElements([]types.ISubmodelElement{exampleProperty(), motor})
	return submodel
}

func exampleSubmodelMetadata() *types.SubmodelMetadata {
	submodelMetadata := types.NewSubmodelMetadata(submodelID)
	submodelMetadata.SetIDShort(new("someSubmodel"))
	submodelMetadata.SetSemanticID(exampleSemanticID())
	return submodelMetadata
}

func examplePropertyMetadata() *types.PropertyMetadata {
	propertyMetadata := types.NewPropertyMetadata(types.DataTypeDefXSDDouble)
	propertyMetadata.SetIDShort(new("speed"))
	return propertyMetadata
}

func pagingMetadata(cursor *string) *types.PagingMetadata {
	result := types.NewPagingMetadata()
	result.SetCursor(cursor)
	return result
}

func elementReference(keys ...types.IKey) *types.Reference {
	return types.NewReference(
		types.ReferenceTypesModelReference,
		append([]types.IKey{types.NewKey(types.KeyTypesSubmodel, submodelID)}, keys...),
	)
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

func TestGetAllSubmodels(t *testing.T) {
	page := types.NewGetSubmodelsResult(pagingMetadata(new("next")))
	page.SetResult([]types.ISubmodel{exampleSubmodel()})

	got := golden.Call(t, dir+"get_all_submodels", golden.Respond(t, page, http.StatusOK),
		func(server client.Server) (types.IGetSubmodelsResult, error) {
			return submodelrepository.GetAllSubmodels(t.Context(), server,
				&submodelrepository.GetAllSubmodelsOptions{
					SemanticID:  exampleSemanticID(),
					IDShort:     new("someSubmodel"),
					CreatedFrom: new(time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)),
					UpdatedFrom: new(time.Date(2026, 6, 7, 8, 9, 10, 0, time.UTC)),
					Limit:       new(10),
					Cursor:      new("abc"),
					Level:       new(types.LevelCore),
					Extent:      new(types.ExtentWithBlobValue),
				})
		})
	golden.AssertSameInstance(t, page, got)
}

func TestPagesWithPropertiesOfTheServer(t *testing.T) {
	// NOTE: Part 2 allows the servers to add properties of their own.
	server, _ := golden.NewServer(
		golden.JSON(http.StatusOK, []byte(`{"paging_metadata": {"cursor": "c1", "totalCount": 2}, `+
			`"result": [{"modelType": "Submodel", "id": "urn:a"}], "self": "/submodels"}`)),
		golden.JSON(http.StatusOK, []byte(`{"paging_metadata": {"totalCount": 2}, `+
			`"result": [{"modelType": "Submodel", "id": "urn:b"}], "self": "/submodels"}`)),
	)

	var ids []string
	for aSubmodel, err := range client.All(func(cursor *string) (types.IGetSubmodelsResult, error) {
		return submodelrepository.GetAllSubmodels(t.Context(), server,
			&submodelrepository.GetAllSubmodelsOptions{Cursor: cursor})
	}) {
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, aSubmodel.ID())
	}

	if !reflect.DeepEqual(ids, []string{"urn:a", "urn:b"}) {
		t.Fatalf("unexpected identifiers: %v", ids)
	}
}

func TestGetAllSubmodelsWithoutQuery(t *testing.T) {
	page := types.NewGetSubmodelsResult(pagingMetadata(nil))
	page.SetResult([]types.ISubmodel{})

	got := golden.Call(t, dir+"get_all_submodels_without_query", golden.Respond(t, page, http.StatusOK),
		func(server client.Server) (types.IGetSubmodelsResult, error) {
			return submodelrepository.GetAllSubmodels(t.Context(), server, nil)
		})
	golden.AssertSameInstance(t, page, got)
}

func TestPostSubmodel(t *testing.T) {
	got := golden.Call(t, dir+"post_submodel", golden.Respond(t, exampleSubmodel(), http.StatusCreated),
		func(server client.Server) (types.ISubmodel, error) {
			return submodelrepository.PostSubmodel(t.Context(), server, exampleSubmodel())
		})
	golden.AssertSameInstance(t, exampleSubmodel(), got)
}

func TestGetAllSubmodelsMetadata(t *testing.T) {
	page := types.NewGetSubmodelsMetadataResult(pagingMetadata(new("next")))
	page.SetResult([]types.ISubmodelMetadata{exampleSubmodelMetadata()})

	got := golden.Call(t, dir+"get_all_submodels_metadata", golden.RespondMetadataPage(t, page),
		func(server client.Server) (types.IGetSubmodelsMetadataResult, error) {
			return submodelrepository.GetAllSubmodelsMetadata(t.Context(), server,
				&submodelrepository.GetAllSubmodelsMetadataOptions{
					IDShort: new("someSubmodel"), Limit: new(1), Cursor: new("abc"),
				})
		})
	golden.AssertSameInstance(t, page, got)
}

func TestGetAllSubmodelsMetadataPageWithoutResult(t *testing.T) {
	page := types.NewGetSubmodelsMetadataResult(pagingMetadata(nil))
	server, _ := golden.NewServer(golden.Respond(t, page, http.StatusOK))

	got, err := submodelrepository.GetAllSubmodelsMetadata(t.Context(), server, nil)
	if err != nil {
		t.Fatal(err)
	}
	if got.Result() != nil {
		t.Fatalf("expected no result, but got %v", got.Result())
	}
}

func TestGetAllSubmodelsReference(t *testing.T) {
	page := types.NewGetReferencesResult(pagingMetadata(nil))
	page.SetResult([]types.IReference{elementReference()})

	got := golden.Call(t, dir+"get_all_submodels_reference", golden.Respond(t, page, http.StatusOK),
		func(server client.Server) (types.IGetReferencesResult, error) {
			return submodelrepository.GetAllSubmodelsReference(t.Context(), server,
				&submodelrepository.GetAllSubmodelsReferenceOptions{
					SemanticID: exampleSemanticID(), Limit: new(1),
				})
		})
	golden.AssertSameInstance(t, page, got)
}

func TestGetSubmodelByID(t *testing.T) {
	got := golden.Call(t, dir+"get_submodel_by_id", golden.Respond(t, exampleSubmodel(), http.StatusOK),
		func(server client.Server) (types.ISubmodel, error) {
			return submodelrepository.GetSubmodelByID(t.Context(), server, submodelID,
				&submodelrepository.GetSubmodelByIDOptions{
					Level: new(types.LevelDeep), Extent: new(types.ExtentWithoutBlobValue),
				})
		})
	golden.AssertSameInstance(t, exampleSubmodel(), got)
}

func TestPutSubmodelByID(t *testing.T) {
	for _, response := range []golden.Response{
		golden.NoContent(),
		golden.Respond(t, exampleSubmodel(), http.StatusCreated),
	} {
		golden.Call(t, dir+"put_submodel_by_id", response,
			func(server client.Server) (struct{}, error) {
				return none(submodelrepository.PutSubmodelByID(t.Context(), server, submodelID, exampleSubmodel()))
			})
	}
}

func TestPatchSubmodelByID(t *testing.T) {
	golden.Call(t, dir+"patch_submodel_by_id", golden.NoContent(),
		func(server client.Server) (struct{}, error) {
			return none(submodelrepository.PatchSubmodelByID(t.Context(), server, submodelID, exampleSubmodel()))
		})
}

func TestDeleteSubmodelByID(t *testing.T) {
	golden.Call(t, dir+"delete_submodel_by_id", golden.NoContent(),
		func(server client.Server) (struct{}, error) {
			return none(submodelrepository.DeleteSubmodelByID(t.Context(), server, submodelID))
		})
}

func TestGetSubmodelByIDMetadata(t *testing.T) {
	got := golden.Call(t, dir+"get_submodel_by_id_metadata", golden.RespondMetadata(t, exampleSubmodelMetadata()),
		func(server client.Server) (types.ISubmodelMetadata, error) {
			return submodelrepository.GetSubmodelByIDMetadata(t.Context(), server, submodelID)
		})
	golden.AssertSameInstance(t, exampleSubmodelMetadata(), got)
}

func TestPatchSubmodelByIDMetadata(t *testing.T) {
	golden.Call(t, dir+"patch_submodel_by_id_metadata", golden.NoContent(),
		func(server client.Server) (struct{}, error) {
			return none(submodelrepository.PatchSubmodelByIDMetadata(
				t.Context(), server, submodelID, exampleSubmodelMetadata(),
			))
		})
}

func TestGetSubmodelByIDReference(t *testing.T) {
	reference := elementReference()
	got := golden.Call(t, dir+"get_submodel_by_id_reference", golden.Respond(t, reference, http.StatusOK),
		func(server client.Server) (types.IReference, error) {
			return submodelrepository.GetSubmodelByIDReference(t.Context(), server, submodelID)
		})
	golden.AssertSameInstance(t, reference, got)
}

func TestGetAllSubmodelElements(t *testing.T) {
	page := types.NewGetSubmodelElementsResult(pagingMetadata(new("next")))
	page.SetResult([]types.ISubmodelElement{exampleProperty()})

	got := golden.Call(t, dir+"get_all_submodel_elements", golden.Respond(t, page, http.StatusOK),
		func(server client.Server) (types.IGetSubmodelElementsResult, error) {
			return submodelrepository.GetAllSubmodelElements(t.Context(), server, submodelID,
				&submodelrepository.GetAllSubmodelElementsOptions{
					Limit: new(5), Cursor: new("abc"),
					Level: new(types.LevelDeep), Extent: new(types.ExtentWithBlobValue),
				})
		})
	golden.AssertSameInstance(t, page, got)
}

func TestPostSubmodelElement(t *testing.T) {
	got := golden.Call(t, dir+"post_submodel_element", golden.Respond(t, exampleProperty(), http.StatusCreated),
		func(server client.Server) (types.ISubmodelElement, error) {
			return submodelrepository.PostSubmodelElement(t.Context(), server, submodelID, exampleProperty())
		})
	golden.AssertSameInstance(t, exampleProperty(), got)
}

func TestGetAllSubmodelElementsMetadata(t *testing.T) {
	motor := types.NewSubmodelElementCollectionMetadata()
	motor.SetIDShort(new("motor"))
	page := types.NewGetSubmodelElementsMetadataResult(pagingMetadata(nil))
	page.SetResult([]types.ISubmodelElementMetadata{examplePropertyMetadata(), motor})

	got := golden.Call(t, dir+"get_all_submodel_elements_metadata", golden.RespondMetadataPage(t, page),
		func(server client.Server) (types.IGetSubmodelElementsMetadataResult, error) {
			return submodelrepository.GetAllSubmodelElementsMetadata(t.Context(), server, submodelID,
				&submodelrepository.GetAllSubmodelElementsMetadataOptions{Limit: new(5), Cursor: new("abc")})
		})
	golden.AssertSameInstance(t, page, got)
}

func TestGetSubmodelElementByPath(t *testing.T) {
	got := golden.Call(t, dir+"get_submodel_element_by_path", golden.Respond(t, exampleProperty(), http.StatusOK),
		func(server client.Server) (types.ISubmodelElement, error) {
			return submodelrepository.GetSubmodelElementByPath(t.Context(), server, submodelID, idShortPath,
				&submodelrepository.GetSubmodelElementByPathOptions{Level: new(types.LevelCore)})
		})
	golden.AssertSameInstance(t, exampleProperty(), got)
}

func TestPostSubmodelElementByPath(t *testing.T) {
	got := golden.Call(t, dir+"post_submodel_element_by_path", golden.Respond(t, exampleProperty(), http.StatusCreated),
		func(server client.Server) (types.ISubmodelElement, error) {
			return submodelrepository.PostSubmodelElementByPath(t.Context(), server, submodelID, "motor", exampleProperty())
		})
	golden.AssertSameInstance(t, exampleProperty(), got)
}

func TestPutSubmodelElementByPath(t *testing.T) {
	for _, response := range []golden.Response{
		golden.NoContent(),
		golden.Respond(t, exampleProperty(), http.StatusCreated),
	} {
		golden.Call(t, dir+"put_submodel_element_by_path", response,
			func(server client.Server) (struct{}, error) {
				return none(submodelrepository.PutSubmodelElementByPath(
					t.Context(), server, submodelID, "motor.speed", exampleProperty(),
				))
			})
	}
}

func TestPatchSubmodelElementByPath(t *testing.T) {
	golden.Call(t, dir+"patch_submodel_element_by_path", golden.NoContent(),
		func(server client.Server) (struct{}, error) {
			return none(submodelrepository.PatchSubmodelElementByPath(
				t.Context(), server, submodelID, "motor.speed", exampleProperty(),
			))
		})
}

func TestDeleteSubmodelElementByPath(t *testing.T) {
	golden.Call(t, dir+"delete_submodel_element_by_path", golden.NoContent(),
		func(server client.Server) (struct{}, error) {
			return none(submodelrepository.DeleteSubmodelElementByPath(t.Context(), server, submodelID, idShortPath))
		})
}

func TestGetSubmodelElementByPathMetadata(t *testing.T) {
	got := golden.Call(t, dir+"get_submodel_element_by_path_metadata",
		golden.RespondMetadata(t, examplePropertyMetadata()),
		func(server client.Server) (types.ISubmodelElementMetadata, error) {
			return submodelrepository.GetSubmodelElementByPathMetadata(t.Context(), server, submodelID, idShortPath)
		})
	golden.AssertSameInstance(t, examplePropertyMetadata(), got)
}

func TestPatchSubmodelElementByPathMetadata(t *testing.T) {
	golden.Call(t, dir+"patch_submodel_element_by_path_metadata", golden.NoContent(),
		func(server client.Server) (struct{}, error) {
			return none(submodelrepository.PatchSubmodelElementByPathMetadata(
				t.Context(), server, submodelID, "motor.speed", examplePropertyMetadata(),
			))
		})
}

func TestGetAllSubmodelsValueOnly(t *testing.T) {
	page := types.NewGetSubmodelsValueResult(pagingMetadata(new("next")))
	page.SetResult([]types.JsonObject{
		{"speed": 1.5, "motor": map[string]any{"speed": 1.5}},
	})

	got := golden.Call(t, dir+"get_all_submodels_value_only", golden.Respond(t, page, http.StatusOK),
		func(server client.Server) (types.IGetSubmodelsValueResult, error) {
			return submodelrepository.GetAllSubmodelsValueOnly(t.Context(), server,
				&submodelrepository.GetAllSubmodelsValueOnlyOptions{
					SemanticID: exampleSemanticID(),
					IDShort:    new("someSubmodel"),
					Limit:      new(10),
					Cursor:     new("abc"),
					Level:      new(types.LevelCore),
					Extent:     new(types.ExtentWithBlobValue),
				})
		})
	golden.AssertSameInstance(t, page, got)
}

func TestGetSubmodelByIDValueOnly(t *testing.T) {
	got := golden.Call(t, dir+"get_submodel_by_id_value_only",
		golden.JSON(http.StatusOK, []byte(`{"speed": 1.5, "motor": {"n": 5}}`)),
		func(server client.Server) (types.JsonObject, error) {
			return submodelrepository.GetSubmodelByIDValueOnly(t.Context(), server, submodelID,
				&submodelrepository.GetSubmodelByIDValueOnlyOptions{Level: new(types.LevelCore)})
		})

	expected := types.JsonObject{"speed": 1.5, "motor": types.JsonObject{"n": 5.0}}
	if !reflect.DeepEqual(expected, got) {
		t.Fatalf("expected %#v, but got %#v", expected, got)
	}
}

func TestPatchSubmodelByIDValueOnly(t *testing.T) {
	golden.Call(t, dir+"patch_submodel_by_id_value_only", golden.NoContent(),
		func(server client.Server) (struct{}, error) {
			return none(submodelrepository.PatchSubmodelByIDValueOnly(t.Context(), server, submodelID, exampleSubmodel()))
		})
}

func TestGetAllSubmodelElementsValueOnly(t *testing.T) {
	page := types.NewGetSubmodelElementsValueResult(pagingMetadata(nil))
	page.SetResult([]types.JsonObject{
		{"speed": 1.5},
		{"readings": types.JsonArray{10.0, nil}},
	})

	got := golden.Call(t, dir+"get_all_submodel_elements_value_only", golden.Respond(t, page, http.StatusOK),
		func(server client.Server) (types.IGetSubmodelElementsValueResult, error) {
			return submodelrepository.GetAllSubmodelElementsValueOnly(t.Context(), server, submodelID,
				&submodelrepository.GetAllSubmodelElementsValueOnlyOptions{Limit: new(2), Cursor: new("abc")})
		})
	golden.AssertSameInstance(t, page, got)
}

func TestGetAllSubmodelElementsValueOnlyAsAnObject(t *testing.T) {
	// NOTE: The OpenAPI gives the result as an object keyed by the ID-shorts;
	// the order of its keys is kept, also where it is not alphabetical.
	server, _ := golden.NewServer(golden.JSON(http.StatusOK, []byte(
		`{"paging_metadata": {}, "result": {"speed": 1.5, "readings": [10, null], "active": true}}`,
	)))

	got, err := submodelrepository.GetAllSubmodelElementsValueOnly(t.Context(), server, submodelID, nil)
	if err != nil {
		t.Fatal(err)
	}

	expected := []types.JsonObject{
		{"speed": 1.5},
		{"readings": types.JsonArray{10.0, nil}},
		{"active": true},
	}
	if !reflect.DeepEqual(got.Result(), expected) {
		t.Fatalf("expected %v, but got %v", expected, got.Result())
	}
}

func TestGetSubmodelElementByPathValueOnly(t *testing.T) {
	got := golden.Call(t, dir+"get_submodel_element_by_path_value_only",
		golden.JSON(http.StatusOK, []byte("5")),
		func(server client.Server) (types.JsonValue, error) {
			return submodelrepository.GetSubmodelElementByPathValueOnly(t.Context(), server, submodelID, idShortPath,
				&submodelrepository.GetSubmodelElementByPathValueOnlyOptions{Extent: new(types.ExtentWithBlobValue)})
		})

	// aas-core3.2 parses every JSON number as a float64.
	if got != 5.0 {
		t.Fatalf("expected 5.0, but got %#v", got)
	}
}

func TestPatchSubmodelElementByPathValueOnly(t *testing.T) {
	golden.Call(t, dir+"patch_submodel_element_by_path_value_only", golden.NoContent(),
		func(server client.Server) (struct{}, error) {
			return none(submodelrepository.PatchSubmodelElementByPathValueOnly(
				t.Context(), server, submodelID, "motor.speed", exampleProperty(),
			))
		})
}

func TestPatchValueOnlyOfAnOperationIsRefused(t *testing.T) {
	operation := types.NewOperation()
	operation.SetIDShort(new("operation"))

	server, transport := golden.NewServer()
	err := submodelrepository.PatchSubmodelElementByPathValueOnly(t.Context(), server, submodelID, "operation", operation)
	if !errors.Is(err, client.ErrInvalidArgument) {
		t.Fatalf("expected ErrInvalidArgument, but got %v", err)
	}
	if len(transport.Exchanges()) != 0 {
		t.Fatalf("expected no request")
	}
}

func TestIDShortPathWhichIsNoSegmentIsRefused(t *testing.T) {
	// NOTE: ".." would address the submodel itself, after the server
	// resolves the dot segment, so the deletion would delete the submodel.
	for _, path := range []string{"", ".", ".."} {
		server, transport := golden.NewServer()
		err := submodelrepository.DeleteSubmodelElementByPath(t.Context(), server, submodelID, path)
		if !errors.Is(err, client.ErrInvalidArgument) {
			t.Fatalf("%q: expected ErrInvalidArgument, but got %v", path, err)
		}

		_, err = submodelrepository.GetOperationAsyncStatus(t.Context(), server, submodelID, path, handleID)
		if !errors.Is(err, client.ErrInvalidArgument) {
			t.Fatalf("%q: expected ErrInvalidArgument, but got %v", path, err)
		}

		if len(transport.Exchanges()) != 0 {
			t.Fatalf("%q: expected no request", path)
		}
	}
}

func TestGetAllSubmodelsPath(t *testing.T) {
	page := types.NewGetPathItemsResult(pagingMetadata(new("next")))
	page.SetResult([]string{"motor", "motor.speed"})

	got := golden.Call(t, dir+"get_all_submodels_path", golden.Respond(t, page, http.StatusOK),
		func(server client.Server) (types.IGetPathItemsResult, error) {
			return submodelrepository.GetAllSubmodelsPath(t.Context(), server,
				&submodelrepository.GetAllSubmodelsPathOptions{
					SemanticID: exampleSemanticID(),
					IDShort:    new("someSubmodel"),
					Limit:      new(10),
					Cursor:     new("abc"),
					Level:      new(types.LevelCore),
				})
		})
	golden.AssertSameInstance(t, page, got)
}

func TestGetSubmodelByIDPath(t *testing.T) {
	got := golden.Call(t, dir+"get_submodel_by_id_path",
		golden.JSON(http.StatusOK, []byte(`["motor", "motor.list[0]"]`)),
		func(server client.Server) ([]string, error) {
			return submodelrepository.GetSubmodelByIDPath(t.Context(), server, submodelID,
				&submodelrepository.GetSubmodelByIDPathOptions{Level: new(types.LevelDeep)})
		})
	if !reflect.DeepEqual([]string{"motor", "motor.list[0]"}, got) {
		t.Fatalf("unexpected paths: %v", got)
	}
}

func TestGetAllSubmodelElementsReference(t *testing.T) {
	page := types.NewGetReferencesResult(pagingMetadata(nil))
	page.SetResult([]types.IReference{
		elementReference(types.NewKey(types.KeyTypesProperty, "speed")),
	})

	got := golden.Call(t, dir+"get_all_submodel_elements_reference", golden.Respond(t, page, http.StatusOK),
		func(server client.Server) (types.IGetReferencesResult, error) {
			return submodelrepository.GetAllSubmodelElementsReference(t.Context(), server, submodelID,
				&submodelrepository.GetAllSubmodelElementsReferenceOptions{Limit: new(2), Cursor: new("abc")})
		})
	golden.AssertSameInstance(t, page, got)
}

func TestGetAllSubmodelElementsPath(t *testing.T) {
	page := types.NewGetPathItemsResult(pagingMetadata(nil))
	page.SetResult([]string{"motor", "motor.speed"})

	got := golden.Call(t, dir+"get_all_submodel_elements_path", golden.Respond(t, page, http.StatusOK),
		func(server client.Server) (types.IGetPathItemsResult, error) {
			return submodelrepository.GetAllSubmodelElementsPath(t.Context(), server, submodelID,
				&submodelrepository.GetAllSubmodelElementsPathOptions{
					Limit: new(2), Cursor: new("abc"), Level: new(types.LevelCore),
				})
		})
	golden.AssertSameInstance(t, page, got)
}

func TestGetSubmodelElementByPathReference(t *testing.T) {
	reference := elementReference(
		types.NewKey(types.KeyTypesSubmodelElementCollection, "motor"),
		types.NewKey(types.KeyTypesSubmodelElementList, "list"),
		types.NewKey(types.KeyTypesProperty, "0"),
	)
	got := golden.Call(t, dir+"get_submodel_element_by_path_reference", golden.Respond(t, reference, http.StatusOK),
		func(server client.Server) (types.IReference, error) {
			return submodelrepository.GetSubmodelElementByPathReference(t.Context(), server, submodelID, idShortPath)
		})
	golden.AssertSameInstance(t, reference, got)
}

func TestGetSubmodelElementByPathPath(t *testing.T) {
	got := golden.Call(t, dir+"get_submodel_element_by_path_path",
		golden.JSON(http.StatusOK, []byte(`["motor", "motor.speed"]`)),
		func(server client.Server) ([]string, error) {
			return submodelrepository.GetSubmodelElementByPathPath(t.Context(), server, submodelID, "motor",
				&submodelrepository.GetSubmodelElementByPathPathOptions{Level: new(types.LevelCore)})
		})
	if !reflect.DeepEqual([]string{"motor", "motor.speed"}, got) {
		t.Fatalf("unexpected paths: %v", got)
	}
}

func TestGetFileByPath(t *testing.T) {
	got := golden.Call(t, dir+"get_file_by_path",
		golden.Response{
			StatusCode: http.StatusOK,
			Header: http.Header{
				"Content-Type":        {"application/pdf"},
				"Content-Disposition": {"attachment; filename=manual.pdf"},
			},
			Body: []byte("%PDF"),
		},
		func(server client.Server) ([]byte, error) {
			download, err := submodelrepository.GetFileByPath(t.Context(), server, submodelID, idShortPath)
			if err != nil {
				return nil, err
			}
			defer download.Close()

			if download.ContentType != "application/pdf" || download.FileName != "manual.pdf" {
				t.Errorf("unexpected download: %q, %q", download.ContentType, download.FileName)
			}
			return io.ReadAll(download)
		})
	if string(got) != "%PDF" {
		t.Fatalf("unexpected content: %q", got)
	}
}

func TestPutFileByPath(t *testing.T) {
	original := multipart.NewBoundary
	multipart.NewBoundary = func() string { return "boundary" }
	t.Cleanup(func() { multipart.NewBoundary = original })

	golden.Call(t, dir+"put_file_by_path", golden.NoContent(),
		func(server client.Server) (struct{}, error) {
			return none(submodelrepository.PutFileByPath(
				t.Context(), server, submodelID, idShortPath, bytes.NewReader([]byte("%PDF")),
				&submodelrepository.PutFileByPathOptions{
					FileName: new("manual.pdf"), ContentType: new("application/pdf"),
				},
			))
		})
}

func TestDeleteFileByPath(t *testing.T) {
	golden.Call(t, dir+"delete_file_by_path", golden.Response{StatusCode: http.StatusOK},
		func(server client.Server) (struct{}, error) {
			return none(submodelrepository.DeleteFileByPath(t.Context(), server, submodelID, idShortPath))
		})
}

// pipe is a source which can not seek, as a pipe.
type pipe struct {
	io.Reader
}

func (pipe) Seek(int64, int) (int64, error) {
	return 0, errors.New("illegal seek")
}

func TestPutOfAPipeIsRefused(t *testing.T) {
	server, transport := golden.NewServer()
	err := submodelrepository.PutFileByPath(
		t.Context(), server, submodelID, idShortPath, pipe{strings.NewReader("%PDF")}, nil,
	)
	if !errors.Is(err, client.ErrInvalidArgument) {
		t.Fatalf("expected ErrInvalidArgument, but got %v", err)
	}
	if len(transport.Exchanges()) != 0 {
		t.Fatalf("expected no request")
	}
}

func TestGetFileOfAnElementWhichIsNotAFile(t *testing.T) {
	server, _ := golden.NewServer(golden.JSON(http.StatusMethodNotAllowed, []byte(`{"messages": []}`)))
	download, err := submodelrepository.GetFileByPath(t.Context(), server, submodelID, "speed")
	if !errors.Is(err, client.ErrMethodNotAllowed) {
		t.Fatalf("expected ErrMethodNotAllowed, but got %v", err)
	}
	if download != nil {
		t.Fatalf("expected no download on an error")
	}
}

func exampleOperationVariable() types.IOperationVariable {
	count := types.NewProperty(types.DataTypeDefXSDInt)
	count.SetIDShort(new("count"))
	count.SetValue(new("5"))
	return types.NewOperationVariable(count)
}

func exampleOperationResult() *types.OperationResult {
	result := types.NewOperationResult(types.ExecutionStateCompleted)
	result.SetSuccess(new(true))
	result.SetOutputArguments([]types.IOperationVariable{exampleOperationVariable()})
	return result
}

func exampleOperationResultValueOnly() *types.OperationResultValueOnly {
	result := types.NewOperationResultValueOnly(types.ExecutionStateCompleted)
	result.SetSuccess(new(true))
	result.SetOutputArguments(types.JsonObject{"count": 5.0})
	return result
}

func accepted() golden.Response {
	return golden.Response{
		StatusCode: http.StatusAccepted,
		Header: http.Header{"Location": {
			"http://localhost/submodels/x/submodel-elements/control.start/operation-status/" + handleID,
		}},
	}
}

func TestInvokeOperation(t *testing.T) {
	request := types.NewOperationRequest()
	request.SetInputArguments([]types.IOperationVariable{exampleOperationVariable()})
	request.SetClientTimeoutDuration(new("PT30S"))

	got := golden.Call(t, dir+"invoke_operation", golden.Respond(t, exampleOperationResult(), http.StatusOK),
		func(server client.Server) (types.IOperationResult, error) {
			return submodelrepository.InvokeOperation(t.Context(), server, submodelID, operationPath, request)
		})
	golden.AssertSameInstance(t, exampleOperationResult(), got)
}

func TestInvokeOperationValueOnly(t *testing.T) {
	request := types.NewOperationRequestValueOnly()
	request.SetInputArguments(types.JsonObject{"count": 5})

	got := golden.Call(t, dir+"invoke_operation_value_only",
		golden.Respond(t, exampleOperationResultValueOnly(), http.StatusOK),
		func(server client.Server) (types.IOperationResultValueOnly, error) {
			return submodelrepository.InvokeOperationValueOnly(t.Context(), server, submodelID, operationPath, request)
		})
	golden.AssertSameInstance(t, exampleOperationResultValueOnly(), got)
}

func TestInvokeOperationAsync(t *testing.T) {
	request := types.NewOperationRequestAsync("PT30S")
	request.SetInputArguments([]types.IOperationVariable{exampleOperationVariable()})

	got := golden.Call(t, dir+"invoke_operation_async", accepted(),
		func(server client.Server) (types.IOperationHandle, error) {
			return submodelrepository.InvokeOperationAsync(t.Context(), server, submodelID, operationPath, request)
		})
	if got.HandleID() != handleID {
		t.Fatalf("unexpected handle: %q", got.HandleID())
	}
}

func TestInvokeOperationAsyncValueOnly(t *testing.T) {
	request := types.NewOperationRequestAsyncValueOnly("PT30S")
	request.SetInputArguments(types.JsonObject{"count": 5})

	got := golden.Call(t, dir+"invoke_operation_async_value_only", accepted(),
		func(server client.Server) (types.IOperationHandle, error) {
			return submodelrepository.InvokeOperationAsyncValueOnly(t.Context(), server, submodelID, operationPath, request)
		})
	if got.HandleID() != handleID {
		t.Fatalf("unexpected handle: %q", got.HandleID())
	}
}

func TestGetOperationAsyncStatus(t *testing.T) {
	running := types.NewBaseOperationResult(types.ExecutionStateRunning)
	running.SetSuccess(new(true))

	got := golden.Call(t, dir+"get_operation_async_status", golden.Respond(t, running, http.StatusOK),
		func(server client.Server) (types.IBaseOperationResult, error) {
			return submodelrepository.GetOperationAsyncStatus(t.Context(), server, submodelID, operationPath, handleID)
		})
	golden.AssertSameInstance(t, running, got)
}

func TestGetOperationAsyncResult(t *testing.T) {
	got := golden.Call(t, dir+"get_operation_async_result", golden.Respond(t, exampleOperationResult(), http.StatusOK),
		func(server client.Server) (types.IOperationResult, error) {
			return submodelrepository.GetOperationAsyncResult(t.Context(), server, submodelID, operationPath, handleID)
		})
	golden.AssertSameInstance(t, exampleOperationResult(), got)
}

func TestGetOperationAsyncResultValueOnly(t *testing.T) {
	got := golden.Call(t, dir+"get_operation_async_result_value_only",
		golden.Respond(t, exampleOperationResultValueOnly(), http.StatusOK),
		func(server client.Server) (types.IOperationResultValueOnly, error) {
			return submodelrepository.GetOperationAsyncResultValueOnly(t.Context(), server, submodelID, operationPath, handleID)
		})
	golden.AssertSameInstance(t, exampleOperationResultValueOnly(), got)
}

func TestStatusFollowsARedirectToTheOrigin(t *testing.T) {
	failed := types.NewOperationResult(types.ExecutionStateFailed)
	failed.SetSuccess(new(false))

	server, transport := golden.NewServer(
		golden.Response{
			StatusCode: http.StatusFound,
			Header:     http.Header{"Location": {"../operation-results/" + handleID}},
		},
		golden.Respond(t, failed, http.StatusOK),
	)
	status, err := submodelrepository.GetOperationAsyncStatus(t.Context(), server, submodelID, operationPath, handleID)
	if err != nil {
		t.Fatal(err)
	}
	if status.ExecutionState() != types.ExecutionStateFailed {
		t.Fatalf("unexpected execution state: %v", status.ExecutionState())
	}

	exchanges := transport.Exchanges()
	if len(exchanges) != 2 {
		t.Fatalf("expected two requests, but got %d", len(exchanges))
	}
	expected := strings.Replace(exchanges[0].Request.URL.String(), "/operation-status/", "/operation-results/", 1)
	if got := exchanges[1].Request.URL.String(); got != expected {
		t.Fatalf("expected the result at %s, but got %s", expected, got)
	}
}

func TestStatusDoesNotFollowARedirectToAnotherOrigin(t *testing.T) {
	server, transport := golden.NewServer(golden.Response{
		StatusCode: http.StatusFound,
		Header:     http.Header{"Location": {"https://elsewhere.com/operation-results/h"}},
	})
	_, err := submodelrepository.GetOperationAsyncStatus(t.Context(), server, submodelID, operationPath, handleID)

	var unexpected *client.UnexpectedResponseError
	if !errors.As(err, &unexpected) || !strings.Contains(err.Error(), "elsewhere.com") {
		t.Fatalf("expected an UnexpectedResponseError naming elsewhere.com, but got %v", err)
	}
	if len(transport.Exchanges()) != 1 {
		t.Fatalf("expected a single request, but got %d", len(transport.Exchanges()))
	}
}

func TestInvokeOfAnElementWhichIsNotAnOperation(t *testing.T) {
	server, _ := golden.NewServer(golden.JSON(http.StatusMethodNotAllowed, []byte(`{"messages": []}`)))
	_, err := submodelrepository.InvokeOperation(t.Context(), server, submodelID, "speed", types.NewOperationRequest())
	if !errors.Is(err, client.ErrMethodNotAllowed) {
		t.Fatalf("expected ErrMethodNotAllowed, but got %v", err)
	}
}

func TestGetSubmodelVersionByIDAndDate(t *testing.T) {
	got := golden.Call(t, dir+"get_submodel_version_by_id_and_date",
		golden.Respond(t, exampleSubmodel(), http.StatusOK),
		func(server client.Server) (types.ISubmodel, error) {
			return submodelrepository.GetSubmodelVersionByIDAndDate(t.Context(), server, submodelID,
				&submodelrepository.GetSubmodelVersionByIDAndDateOptions{
					Date:   new(time.Date(2026, 11, 2, 12, 30, 15, 250_000_000, time.UTC)),
					Level:  new(types.LevelCore),
					Extent: new(types.ExtentWithoutBlobValue),
				})
		})
	golden.AssertSameInstance(t, exampleSubmodel(), got)
}

func TestGetSubmodelVersionByIDAndDateLatest(t *testing.T) {
	golden.Call(t, dir+"get_submodel_version_by_id_and_date_latest",
		golden.Respond(t, exampleSubmodel(), http.StatusOK),
		func(server client.Server) (types.ISubmodel, error) {
			return submodelrepository.GetSubmodelVersionByIDAndDate(t.Context(), server, submodelID, nil)
		})
}

func TestGetSubmodelByIDSigned(t *testing.T) {
	// The client never verifies the signature, so any bytes do.
	jws := "eyJhbGciOiAiUlMyNTYifQ.eyJpZCI6ICJ4In0.ZmFrZS1zaWduYXR1cmU"

	got := golden.Call(t, dir+"get_submodel_by_id_signed",
		golden.Response{
			StatusCode: http.StatusOK,
			Header:     http.Header{"Content-Type": {"text/plain"}},
			Body:       []byte(jws),
		},
		func(server client.Server) (string, error) {
			return submodelrepository.GetSubmodelByIDSigned(t.Context(), server, submodelID)
		})
	if got != jws {
		t.Fatalf("expected %q, but got %q", jws, got)
	}
}

func TestGetAllSubmodelsRecentChanges(t *testing.T) {
	change := types.NewSubmodelRecentChange("2026-01-01T00:00:00Z", "2026-06-01T00:00:00Z", submodelID)
	change.SetSemanticID(exampleSemanticID())
	page := types.NewGetAllSubmodelsRecentChangesResult(pagingMetadata(new("next")))
	page.SetResult([]types.ISubmodelRecentChange{change})

	got := golden.Call(t, dir+"get_all_submodels_recent_changes", golden.Respond(t, page, http.StatusOK),
		func(server client.Server) (types.IGetAllSubmodelsRecentChangesResult, error) {
			return submodelrepository.GetAllSubmodelsRecentChanges(t.Context(), server,
				&submodelrepository.GetAllSubmodelsRecentChangesOptions{
					SemanticID:  exampleSemanticID(),
					IDShort:     new("motor"),
					CreatedFrom: new(time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)),
					UpdatedFrom: new(time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC)),
					Limit:       new(5),
					Cursor:      new("abc"),
				})
		})
	golden.AssertSameInstance(t, page, got)
}

func TestQuerySubmodels(t *testing.T) {
	page := types.NewGetSubmodelsResult(pagingMetadata(new("next")))
	page.SetResult([]types.ISubmodel{exampleSubmodel()})

	jsonable := golden.Jsonable(t, page)
	jsonable["paging_metadata"].(map[string]any)["resultType"] = "Submodel"

	got := golden.Call(t, dir+"query_submodels", golden.RawJSON(t, http.StatusOK, jsonable),
		func(server client.Server) (types.IGetSubmodelsResult, error) {
			return submodelrepository.QuerySubmodels(t.Context(), server, exampleQuery(false),
				&submodelrepository.QuerySubmodelsOptions{Limit: new(5), Cursor: new("abc")})
		})
	golden.AssertSameInstance(t, page, got)
}

func TestQuerySubmodelsWithoutResultType(t *testing.T) {
	page := types.NewGetSubmodelsResult(pagingMetadata(nil))
	page.SetResult([]types.ISubmodel{exampleSubmodel()})

	server, _ := golden.NewServer(golden.Respond(t, page, http.StatusOK))
	got, err := submodelrepository.QuerySubmodels(t.Context(), server, exampleQuery(false), nil)
	if err != nil {
		t.Fatal(err)
	}
	golden.AssertSameInstance(t, page, got)
}

func TestQuerySubmodelIDs(t *testing.T) {
	got := golden.Call(t, dir+"query_submodel_ids",
		golden.RawJSON(t, http.StatusOK, map[string]any{
			"paging_metadata": map[string]any{"cursor": "next", "resultType": "Identifier"},
			"result":          []any{submodelID},
		}),
		func(server client.Server) (*client.IDsResult, error) {
			return submodelrepository.QuerySubmodelIDs(t.Context(), server, exampleQuery(true),
				&submodelrepository.QuerySubmodelIDsOptions{Limit: new(5), Cursor: new("abc")})
		})

	if cursor := got.PagingMetadata().Cursor(); cursor == nil || *cursor != "next" {
		t.Fatalf("unexpected cursor: %v", cursor)
	}
	if !reflect.DeepEqual([]string{submodelID}, got.Result()) {
		t.Fatalf("unexpected identifiers: %v", got.Result())
	}
}

func TestQuerySelectionIsChecked(t *testing.T) {
	server, transport := golden.NewServer()

	_, err := submodelrepository.QuerySubmodels(t.Context(), server, exampleQuery(true), nil)
	if !errors.Is(err, client.ErrInvalidArgument) || !strings.Contains(err.Error(), "QuerySubmodelIDs") {
		t.Fatalf("expected ErrInvalidArgument naming QuerySubmodelIDs, but got %v", err)
	}

	_, err = submodelrepository.QuerySubmodelIDs(t.Context(), server, exampleQuery(false), nil)
	if !errors.Is(err, client.ErrInvalidArgument) || !strings.Contains(err.Error(), "QuerySubmodels") {
		t.Fatalf("expected ErrInvalidArgument naming QuerySubmodels, but got %v", err)
	}

	if len(transport.Exchanges()) != 0 {
		t.Fatalf("expected no request")
	}
}

// expectUnexpected checks that err is an *UnexpectedResponseError, and that
// its cause mentions the text.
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

func TestQueryResponsesAreChecked(t *testing.T) {
	server, _ := golden.NewServer(golden.RawJSON(t, http.StatusOK, map[string]any{
		"paging_metadata": map[string]any{"resultType": "Identifier"},
		"result":          []any{},
	}))
	_, err := submodelrepository.QuerySubmodels(t.Context(), server, exampleQuery(false), nil)
	expectUnexpected(t, err, "resultType")

	// The OpenAPI requires the paging metadata in QueryResultSubmodel.
	server, _ = golden.NewServer(golden.RawJSON(t, http.StatusOK, map[string]any{"result": []any{}}))
	_, err = submodelrepository.QuerySubmodels(t.Context(), server, exampleQuery(false), nil)
	expectUnexpected(t, err, "")

	page := types.NewGetSubmodelsResult(pagingMetadata(nil))
	page.SetResult([]types.ISubmodel{exampleSubmodel()})
	server, _ = golden.NewServer(golden.Respond(t, page, http.StatusOK))
	_, err = submodelrepository.QuerySubmodelIDs(t.Context(), server, exampleQuery(true), nil)
	expectUnexpected(t, err, "")
}

func TestUnexpectedResponses(t *testing.T) {
	ctx := t.Context()

	cases := []struct {
		name      string
		response  golden.Response
		operation func(server client.Server) error
	}{
		{
			"an element which is not a submodel element",
			golden.Respond(t, exampleSubmodel(), http.StatusOK),
			func(server client.Server) error {
				_, err := submodelrepository.GetSubmodelElementByPath(ctx, server, submodelID, idShortPath, nil)
				return err
			},
		},
		{
			// Part 2 sends the metadata with the model types of the normal
			// classes, so those of the metadata classes of aas-core3.2 are
			// invalid over HTTP.
			"metadata with the model type of aas-core",
			golden.Respond(t, exampleSubmodelMetadata(), http.StatusOK),
			func(server client.Server) error {
				_, err := submodelrepository.GetSubmodelByIDMetadata(ctx, server, submodelID)
				return err
			},
		},
		{
			"value-only of a submodel which is not an object",
			golden.JSON(http.StatusOK, []byte("[1, 2]")),
			func(server client.Server) error {
				_, err := submodelrepository.GetSubmodelByIDValueOnly(ctx, server, submodelID, nil)
				return err
			},
		},
		{
			"value-only with a not-a-number",
			golden.JSON(http.StatusOK, []byte("NaN")),
			func(server client.Server) error {
				_, err := submodelrepository.GetSubmodelElementByPathValueOnly(ctx, server, submodelID, idShortPath, nil)
				return err
			},
		},
		{
			"value-only with an unsafe integer",
			golden.JSON(http.StatusOK, []byte("9007199254740992")),
			func(server client.Server) error {
				_, err := submodelrepository.GetSubmodelElementByPathValueOnly(ctx, server, submodelID, idShortPath, nil)
				return err
			},
		},
		{
			"paths which are not an array",
			golden.JSON(http.StatusOK, []byte(`{"result": []}`)),
			func(server client.Server) error {
				_, err := submodelrepository.GetSubmodelByIDPath(ctx, server, submodelID, nil)
				return err
			},
		},
		{
			"a path which is not a string",
			golden.JSON(http.StatusOK, []byte(`["motor", 1]`)),
			func(server client.Server) error {
				_, err := submodelrepository.GetSubmodelElementByPathPath(ctx, server, submodelID, "motor", nil)
				return err
			},
		},
	}

	for _, aCase := range cases {
		t.Run(aCase.name, func(t *testing.T) {
			server, _ := golden.NewServer(aCase.response)
			expectUnexpected(t, aCase.operation(server), "")
		})
	}
}

func TestConflictOnPostSubmodelElement(t *testing.T) {
	server, _ := golden.NewServer(golden.JSON(http.StatusConflict, nil))
	_, err := submodelrepository.PostSubmodelElement(t.Context(), server, submodelID, exampleProperty())
	if !errors.Is(err, client.ErrConflict) {
		t.Fatalf("expected ErrConflict, but got %v", err)
	}
}

func TestEmptyIdentifierIsRefused(t *testing.T) {
	// NOTE: The encoding of "" is "", so DELETE /submodels/ would address the
	// whole collection.
	server, transport := golden.NewServer()
	err := submodelrepository.DeleteSubmodelByID(t.Context(), server, "")
	if !errors.Is(err, client.ErrInvalidArgument) {
		t.Fatalf("expected ErrInvalidArgument, but got %v", err)
	}
	if len(transport.Exchanges()) != 0 {
		t.Fatalf("expected no request")
	}
}
