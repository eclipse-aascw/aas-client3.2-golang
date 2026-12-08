// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package livetests

// The live tests of the Submodel Repository API: the submodels, their
// elements, the ValueOnly serialization, the references and paths, and
// the files, as in test_submodel_repository.py of aas-client3.2-python.

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	"github.com/eclipse-aascw/aas-client3.2-golang/internal/jsonbody"
	"github.com/eclipse-aascw/aas-client3.2-golang/internal/metadata"
	"github.com/eclipse-aascw/aas-client3.2-golang/internal/valueonly"
	"github.com/eclipse-aascw/aas-client3.2-golang/submodelrepository"
	"github.com/eclipse-aascw/aas-core3.2-golang/jsonization"
	"github.com/eclipse-aascw/aas-core3.2-golang/stringification"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

func smrProperty(idShort *string, value string) *types.Property {
	property := types.NewProperty(types.DataTypeDefXSDInt)
	property.SetIDShort(idShort)
	property.SetValue(new(value))
	return property
}

func smrCollection(idShort string, value ...types.ISubmodelElement) *types.SubmodelElementCollection {
	collection := types.NewSubmodelElementCollection()
	collection.SetIDShort(new(idShort))
	collection.SetValue(value)
	return collection
}

func smrReadings() *types.SubmodelElementList {
	readings := types.NewSubmodelElementList(types.AASSubmodelElementsProperty)
	readings.SetIDShort(new("readings"))
	readings.SetValueTypeListElement(new(types.DataTypeDefXSDInt))
	readings.SetValue([]types.ISubmodelElement{smrProperty(nil, "10"), smrProperty(nil, "11")})
	return readings
}

func smrSemanticID(value string) types.IReference {
	return types.NewReference(
		types.ReferenceTypesExternalReference,
		[]types.IKey{types.NewKey(types.KeyTypesGlobalReference, value)},
	)
}

// smrSubmodel creates a submodel with a nested collection and a list.
func smrSubmodel(submodelIdentifier string, idShort *string) *types.Submodel {
	submodel := types.NewSubmodel(submodelIdentifier)
	submodel.SetIDShort(idShort)
	submodel.SetSubmodelElements([]types.ISubmodelElement{
		smrProperty(new("speed"), "1"),
		smrCollection("motor",
			smrProperty(new("temperature"), "20"),
			smrCollection("gearbox", smrProperty(new("ratio"), "3")),
		),
		smrReadings(),
	})
	return submodel
}

func smrUniqueIDShort() string {
	return "submodel_" + strings.ReplaceAll(newUUID(), "-", "")
}

// smrUnordered lists, per model type, the property which holds the elements
// named by their ID-shorts, which Part 1 does not order.
var smrUnordered = map[string]string{
	"Submodel":                     "submodelElements",
	"SubmodelElementCollection":    "value",
	"Entity":                       "statements",
	"AnnotatedRelationshipElement": "annotations",
}

// smrJsonable serializes the instance to JSON for the comparison in the
// tests, in a form which compares by meaning: the optional attributes with a
// default in Part 1 are set to it, and the elements named by their ID-shorts
// are sorted by them, since the servers may order them as they like.
func smrJsonable(t testing.TB, instance types.IClass) any {
	t.Helper()
	jsonable, err := jsonization.ToJsonable(instance)
	if err != nil {
		t.Fatalf("Failed to serialize %v: %v", instance, err)
	}
	return smrCanonical(jsonable, "")
}

func smrCanonical(jsonable any, key string) any {
	switch value := jsonable.(type) {
	case []any:
		result := make([]any, len(value))
		for i, item := range value {
			result[i] = smrCanonical(item, key)
		}
		return result

	case map[string]any:
		result := make(map[string]any, len(value)+1)
		for k, v := range value {
			result[k] = smrCanonical(v, k)
		}

		modelType, _ := result["modelType"].(string)
		setDefault := func(property string, defaultValue any) {
			if _, ok := result[property]; !ok {
				result[property] = defaultValue
			}
		}
		switch {
		case modelType == "Submodel":
			setDefault("kind", "Instance")
		case modelType == "SubmodelElementList":
			setDefault("orderRelevant", true)
		case modelType == "" && key == "qualifiers":
			setDefault("kind", "ConceptQualifier")
		case modelType == "" && key == "extensions":
			setDefault("valueType", "xs:string")
		}

		if property, ok := smrUnordered[modelType]; ok {
			if items, ok := result[property].([]any); ok {
				slices.SortStableFunc(items, func(a, b any) int {
					return strings.Compare(smrIDShortOf(a), smrIDShortOf(b))
				})
			}
		}
		return result

	default:
		return jsonable
	}
}

func smrIDShortOf(jsonable any) string {
	object, _ := jsonable.(map[string]any)
	idShort, _ := object["idShort"].(string)
	return idShort
}

// smrNotInMetadata lists the fields, per model type, which Part 1 leaves out
// of the metadata.
var smrNotInMetadata = map[string][]string{
	"Submodel":                     {"submodelElements"},
	"SubmodelElementCollection":    {"value"},
	"SubmodelElementList":          {"value"},
	"Entity":                       {"statements", "globalAssetId", "specificAssetIds"},
	"BasicEventElement":            {"observed"},
	"Property":                     {"value", "valueId"},
	"MultiLanguageProperty":        {"value", "valueId"},
	"Range":                        {"min", "max"},
	"ReferenceElement":             {"value"},
	"RelationshipElement":          {"first", "second"},
	"AnnotatedRelationshipElement": {"first", "second", "annotations"},
	"Blob":                         {"value", "contentType"},
	"File":                         {"value", "contentType"},
}

// smrExpectedMetadata gives the metadata of the instance as Part 1 defines
// it, in JSON.
func smrExpectedMetadata(t testing.TB, instance types.IClass) any {
	t.Helper()
	jsonable, err := jsonization.ToJsonable(instance)
	if err != nil {
		t.Fatal(err)
	}
	for _, key := range smrNotInMetadata[jsonable["modelType"].(string)] {
		delete(jsonable, key)
	}
	return map[string]any(jsonable)
}

// smrMetadataJsonable serializes the metadata to JSON as sent over HTTP.
func smrMetadataJsonable(t testing.TB, instance types.IClass) any {
	t.Helper()
	jsonable, err := jsonization.ToJsonable(instance)
	if err != nil {
		t.Fatal(err)
	}
	metadata.StripSuffix(jsonable)
	return map[string]any(jsonable)
}

// smrValueOnly serializes the instance in the ValueOnly format, normalized by
// a round trip through JSON so that it compares with what the client parsed.
func smrValueOnly(t testing.TB, instance types.IClass) any {
	t.Helper()
	serialized, err := valueonly.Serialize(instance)
	if err != nil {
		t.Fatal(err)
	}
	data, err := jsonbody.Marshal(serialized, false)
	if err != nil {
		t.Fatal(err)
	}
	var result any
	if err := json.Unmarshal(data, &result); err != nil {
		t.Fatal(err)
	}
	return result
}

// smrNormalized gives the JSON value as encoding/json parses it.
func smrNormalized(t testing.TB, value any) any {
	t.Helper()
	data, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	var result any
	if err := json.Unmarshal(data, &result); err != nil {
		t.Fatal(err)
	}
	return result
}

func smrAssertEqual(t testing.TB, expected, got any) {
	t.Helper()
	if !reflect.DeepEqual(expected, got) {
		t.Fatalf("Expected\n%#v\nbut got\n%#v", expected, got)
	}
}

func smrAssertIs(t testing.TB, err, target error) {
	t.Helper()
	if !errors.Is(err, target) {
		t.Fatalf("Expected an error matching %v, but got %v", target, err)
	}
}

// smrMust gives the value of a call, or fails the test with its error, as in
// smrMust(f())(t).
func smrMust[T any](value T, err error) func(t testing.TB) T {
	return func(t testing.TB) T {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		return value
	}
}

func smrServer(t testing.TB) client.Server {
	t.Helper()
	return serverFromEnvironment(t, submodelRepositoryURLVariable)
}

// smrDeleteIfExists deletes the submodel after the test.
func smrDeleteIfExists(t testing.TB, server client.Server, submodelIdentifier string) {
	t.Cleanup(func() {
		// The context of the test is canceled before the cleanups run.
		err := submodelrepository.DeleteSubmodelByID(
			context.Background(), server, submodelIdentifier,
		)
		if err != nil && !errors.Is(err, client.ErrNotFound) {
			t.Errorf("Failed to delete the submodel %q: %v", submodelIdentifier, err)
		}
	})
}

// smrPost creates the submodel, and deletes it after the test.
func smrPost(t testing.TB, server client.Server, submodel types.ISubmodel) {
	t.Helper()
	if _, err := submodelrepository.PostSubmodel(t.Context(), server, submodel); err != nil {
		t.Fatal(err)
	}
	smrDeleteIfExists(t, server, submodel.ID())
}

func smrReferenceValues[R interface{ Keys() []types.IKey }](references []R) []string {
	result := make([]string, 0, len(references))
	for _, reference := range references {
		result = append(result, reference.Keys()[0].Value())
	}
	slices.Sort(result)
	return result
}

func smrCollect[T any](t testing.TB, items func(func(T, error) bool)) []T {
	t.Helper()
	var result []T
	for item, err := range items {
		if err != nil {
			t.Fatal(err)
		}
		result = append(result, item)
	}
	return result
}

func smrSorted(values []string) []string {
	slices.Sort(values)
	return values
}

func TestSubmodelRepository_RoundTrip(t *testing.T) {
	server := smrServer(t)
	submodelIdentifier := uniqueIdentifier("sm")
	submodel := smrSubmodel(submodelIdentifier, new(smrUniqueIDShort()))
	smrPost(t, server, submodel)

	got := smrMust(submodelrepository.GetSubmodelByID(t.Context(), server, submodelIdentifier, nil))(t)
	smrAssertEqual(t, smrJsonable(t, submodel), smrJsonable(t, got))

	smrMust(submodelrepository.GetSubmodelByIDReference(t.Context(), server, submodelIdentifier))(t)
}

func TestSubmodelRepository_SubmodelWithoutIDShort(t *testing.T) {
	server := smrServer(t)
	submodelIdentifier := uniqueIdentifier("sm")
	submodel := smrSubmodel(submodelIdentifier, nil)
	smrPost(t, server, submodel)

	got := smrMust(submodelrepository.GetSubmodelByID(t.Context(), server, submodelIdentifier, nil))(t)
	smrAssertEqual(t, smrJsonable(t, submodel), smrJsonable(t, got))
}

func TestSubmodelRepository_PutCreatesAndThenUpdates(t *testing.T) {
	server := smrServer(t)
	submodelIdentifier := uniqueIdentifier("sm")
	smrDeleteIfExists(t, server, submodelIdentifier)

	recording, recorder := recordStatuses(server)
	err := submodelrepository.PutSubmodelByID(
		t.Context(), recording, submodelIdentifier,
		smrSubmodel(submodelIdentifier, new(smrUniqueIDShort())),
	)
	if err != nil {
		t.Fatal(err)
	}
	smrAssertEqual(t, 201, recorder.lastStatus())

	updatedSubmodel := smrSubmodel(submodelIdentifier, new(smrUniqueIDShort()))
	err = submodelrepository.PutSubmodelByID(t.Context(), recording, submodelIdentifier, updatedSubmodel)
	if err != nil {
		t.Fatal(err)
	}
	smrAssertEqual(t, 204, recorder.lastStatus())

	got := smrMust(submodelrepository.GetSubmodelByID(t.Context(), server, submodelIdentifier, nil))(t)
	smrAssertEqual(t, smrJsonable(t, updatedSubmodel), smrJsonable(t, got))
}

func TestSubmodelRepository_PostExistingSubmodelConflicts(t *testing.T) {
	server := smrServer(t)
	submodelIdentifier := uniqueIdentifier("sm")
	smrPost(t, server, smrSubmodel(submodelIdentifier, nil))

	_, err := submodelrepository.PostSubmodel(t.Context(), server, smrSubmodel(submodelIdentifier, nil))
	smrAssertIs(t, err, client.ErrConflict)
}

func TestSubmodelRepository_Delete(t *testing.T) {
	server := smrServer(t)
	submodelIdentifier := uniqueIdentifier("sm")
	smrMust(submodelrepository.PostSubmodel(t.Context(), server, smrSubmodel(submodelIdentifier, nil)))(t)

	if err := submodelrepository.DeleteSubmodelByID(t.Context(), server, submodelIdentifier); err != nil {
		t.Fatal(err)
	}

	_, err := submodelrepository.GetSubmodelByID(t.Context(), server, submodelIdentifier, nil)
	smrAssertIs(t, err, client.ErrNotFound)
	var httpError *client.HTTPError
	if !errors.As(err, &httpError) || httpError.Result == nil {
		t.Fatalf("Expected a Result in the error, got %v", err)
	}

	err = submodelrepository.DeleteSubmodelByID(t.Context(), server, submodelIdentifier)
	smrAssertIs(t, err, client.ErrNotFound)
}

func TestSubmodelRepository_PatchSubmodelByID(t *testing.T) {
	server := smrServer(t)
	submodelIdentifier := uniqueIdentifier("sm")
	idShort := smrUniqueIDShort()
	smrPost(t, server, smrSubmodel(submodelIdentifier, &idShort))

	// NOTE (mristin):
	// Part 2 requires the patched elements to exist on the server, so we keep
	// the structure and change only the values.
	patched := smrSubmodel(submodelIdentifier, &idShort)
	patched.SubmodelElements()[0].(*types.Property).SetValue(new("2"))

	if err := submodelrepository.PatchSubmodelByID(t.Context(), server, submodelIdentifier, patched); err != nil {
		t.Fatal(err)
	}

	got := smrMust(submodelrepository.GetSubmodelByID(t.Context(), server, submodelIdentifier, nil))(t)
	smrAssertEqual(t, smrJsonable(t, patched), smrJsonable(t, got))
}

func TestSubmodelRepository_GetSubmodelByIDMetadata(t *testing.T) {
	server := smrServer(t)
	submodelIdentifier := uniqueIdentifier("sm")
	submodel := smrSubmodel(submodelIdentifier, new(smrUniqueIDShort()))
	submodel.SetSemanticID(smrSemanticID("urn:example:metadata"))
	smrPost(t, server, submodel)

	got := smrMust(submodelrepository.GetSubmodelByIDMetadata(t.Context(), server, submodelIdentifier))(t)
	smrAssertEqual(t, smrExpectedMetadata(t, submodel), smrMetadataJsonable(t, got))
}

func TestSubmodelRepository_GetAllSubmodelsMetadataWithIDShort(t *testing.T) {
	server := smrServer(t)
	submodelIdentifier := uniqueIdentifier("sm")
	idShort := smrUniqueIDShort()
	submodel := smrSubmodel(submodelIdentifier, &idShort)
	smrPost(t, server, submodel)

	page := smrMust(submodelrepository.GetAllSubmodelsMetadata(
		t.Context(), server, &submodelrepository.GetAllSubmodelsMetadataOptions{IDShort: &idShort},
	))(t)
	var got []any
	for _, item := range page.Result() {
		got = append(got, smrMetadataJsonable(t, item))
	}
	smrAssertEqual(t, []any{smrExpectedMetadata(t, submodel)}, got)
}

func TestSubmodelRepository_PatchSubmodelByIDMetadata(t *testing.T) {
	server := smrServer(t)
	submodelIdentifier := uniqueIdentifier("sm")
	idShort := smrUniqueIDShort()
	smrPost(t, server, smrSubmodel(submodelIdentifier, &idShort))

	semanticID := smrSemanticID("urn:example:patched")
	submodelMetadata := types.NewSubmodelMetadata(submodelIdentifier)
	submodelMetadata.SetIDShort(&idShort)
	submodelMetadata.SetSemanticID(semanticID)
	err := submodelrepository.PatchSubmodelByIDMetadata(t.Context(), server, submodelIdentifier, submodelMetadata)
	if err != nil {
		t.Fatal(err)
	}

	// NOTE (mristin):
	// The submodel elements remain unchanged with the metadata.
	expected := smrSubmodel(submodelIdentifier, &idShort)
	expected.SetSemanticID(semanticID)
	got := smrMust(submodelrepository.GetSubmodelByID(t.Context(), server, submodelIdentifier, nil))(t)
	smrAssertEqual(t, smrJsonable(t, expected), smrJsonable(t, got))
}

func TestSubmodelRepository_PaginationWithIDShort(t *testing.T) {
	server := smrServer(t)
	idShort := smrUniqueIDShort()
	var submodelIdentifiers []string
	for range 3 {
		submodelIdentifiers = append(submodelIdentifiers, uniqueIdentifier("sm"))
	}
	slices.Sort(submodelIdentifiers)
	for _, submodelIdentifier := range submodelIdentifiers {
		smrPost(t, server, smrSubmodel(submodelIdentifier, &idShort))
	}

	submodels := smrCollect(t, client.All(func(cursor *string) (types.IGetSubmodelsResult, error) {
		return submodelrepository.GetAllSubmodels(t.Context(), server, &submodelrepository.GetAllSubmodelsOptions{
			IDShort: &idShort, Limit: new(1), Cursor: cursor,
		})
	}))
	var got []string
	for _, submodel := range submodels {
		got = append(got, submodel.ID())
	}
	smrAssertEqual(t, submodelIdentifiers, smrSorted(got))

	references := smrCollect(t, client.All(func(cursor *string) (types.IGetReferencesResult, error) {
		return submodelrepository.GetAllSubmodelsReference(t.Context(), server,
			&submodelrepository.GetAllSubmodelsReferenceOptions{IDShort: &idShort, Limit: new(2), Cursor: cursor})
	}))
	smrAssertEqual(t, submodelIdentifiers, smrReferenceValues(references))
}

func TestSubmodelRepository_FilterBySemanticID(t *testing.T) {
	server := smrServer(t)
	semanticID := smrSemanticID("https://example.com/semantics/" + newUUID())

	withSemanticID := uniqueIdentifier("sm")
	submodel := smrSubmodel(withSemanticID, nil)
	submodel.SetSemanticID(semanticID)
	smrPost(t, server, submodel)

	withSupplemental := uniqueIdentifier("sm")
	submodel = smrSubmodel(withSupplemental, nil)
	submodel.SetSemanticID(smrSemanticID("https://example.com/semantics/other"))
	submodel.SetSupplementalSemanticIDs([]types.IReference{semanticID})
	smrPost(t, server, submodel)

	smrPost(t, server, smrSubmodel(uniqueIdentifier("sm"), nil))

	// NOTE (mristin):
	// The specification lets the parameter target both the semantic ID and
	// the supplemental semantic IDs.
	expected := smrSorted([]string{withSemanticID, withSupplemental})

	submodels := smrCollect(t, client.All(func(cursor *string) (types.IGetSubmodelsResult, error) {
		return submodelrepository.GetAllSubmodels(t.Context(), server,
			&submodelrepository.GetAllSubmodelsOptions{SemanticID: semanticID, Cursor: cursor})
	}))
	var got []string
	for _, aSubmodel := range submodels {
		got = append(got, aSubmodel.ID())
	}
	smrAssertEqual(t, expected, smrSorted(got))

	references := smrCollect(t, client.All(func(cursor *string) (types.IGetReferencesResult, error) {
		return submodelrepository.GetAllSubmodelsReference(t.Context(), server,
			&submodelrepository.GetAllSubmodelsReferenceOptions{SemanticID: semanticID, Cursor: cursor})
	}))
	smrAssertEqual(t, expected, smrReferenceValues(references))
}

func TestSubmodelRepository_BlobValuesAreOmittedByDefault(t *testing.T) {
	server := smrServer(t)
	submodelIdentifier := uniqueIdentifier("sm")
	smrPost(t, server, smrSubmodel(submodelIdentifier, new(smrUniqueIDShort())))

	// NOTE (mristin):
	// We add the blob with an update, which has no body in the response, so
	// that the test does not depend on whether the server sends the blob
	// values back when creating.
	blob := types.NewBlob()
	blob.SetIDShort(new("image"))
	blob.SetContentType(new("image/png"))
	blob.SetValue([]byte("\x89PNG\r\n\x1a\n"))
	withBlob := smrSubmodel(submodelIdentifier, new(smrUniqueIDShort()))
	withBlob.SetSubmodelElements(append(withBlob.SubmodelElements(), blob))
	if err := submodelrepository.PutSubmodelByID(t.Context(), server, submodelIdentifier, withBlob); err != nil {
		t.Fatal(err)
	}

	// NOTE (mristin):
	// The testing client of the Python client checks that the blob values are
	// omitted; we check it here.
	got := smrMust(submodelrepository.GetSubmodelByID(t.Context(), server, submodelIdentifier, nil))(t)
	for _, element := range got.SubmodelElements() {
		if gotBlob, ok := element.(types.IBlob); ok && gotBlob.Value() != nil {
			t.Fatalf("Expected the blob value to be omitted, got %v", gotBlob.Value())
		}
	}
	element := smrMust(submodelrepository.GetSubmodelElementByPath(
		t.Context(), server, submodelIdentifier, "image", nil,
	))(t)
	if gotBlob, ok := element.(types.IBlob); !ok || gotBlob.Value() != nil {
		t.Fatalf("Expected a blob without its value, got %v", element)
	}

	element = smrMust(submodelrepository.GetSubmodelElementByPath(
		t.Context(), server, submodelIdentifier, "image",
		&submodelrepository.GetSubmodelElementByPathOptions{Extent: new(types.ExtentWithBlobValue)},
	))(t)
	smrAssertEqual(t, smrJsonable(t, blob), smrJsonable(t, element))
}

// smrWithSubmodel creates the submodel of smrSubmodel for the test, and deletes
// it after the test.
func smrWithSubmodel(t testing.TB, idShort *string) (client.Server, string) {
	t.Helper()
	server := smrServer(t)
	submodelIdentifier := uniqueIdentifier("sm")
	smrPost(t, server, smrSubmodel(submodelIdentifier, idShort))
	return server, submodelIdentifier
}

// smrAssertNoGrandchildren checks that the elements come without their
// children, as the modifier Level=Core cuts them.
func smrAssertNoGrandchildren(t testing.TB, elements []types.ISubmodelElement) {
	t.Helper()
	for _, element := range elements {
		children := 0
		switch typed := element.(type) {
		case types.ISubmodelElementCollection:
			children = len(typed.Value())
		case types.ISubmodelElementList:
			children = len(typed.Value())
		case types.IEntity:
			children = len(typed.Statements())
		case types.IAnnotatedRelationshipElement:
			children = len(typed.Annotations())
		}
		if children > 0 {
			t.Fatalf("Expected %v without its children with Level=Core", *element.IDShort())
		}
	}
}

func smrIDShorts(elements []types.ISubmodelElement) []string {
	var result []string
	for _, element := range elements {
		idShort := ""
		if element.IDShort() != nil {
			idShort = *element.IDShort()
		}
		result = append(result, idShort)
	}
	return smrSorted(result)
}

func TestSubmodelElements_GetAllSubmodelElementsInPages(t *testing.T) {
	server, submodelIdentifier := smrWithSubmodel(t, nil)

	elements := smrCollect(t, client.All(func(cursor *string) (types.IGetSubmodelElementsResult, error) {
		return submodelrepository.GetAllSubmodelElements(t.Context(), server, submodelIdentifier,
			&submodelrepository.GetAllSubmodelElementsOptions{Limit: new(1), Cursor: cursor})
	}))
	// NOTE (mristin):
	// The elements of a submodel are not ordered, so the server may page them
	// in any order.
	smrAssertEqual(t, []string{"motor", "readings", "speed"}, smrIDShorts(elements))
}

func TestSubmodelElements_GetAllSubmodelElementsMetadataInPages(t *testing.T) {
	server, submodelIdentifier := smrWithSubmodel(t, nil)

	items := smrCollect(t, client.All(func(cursor *string) (types.IGetSubmodelElementsMetadataResult, error) {
		return submodelrepository.GetAllSubmodelElementsMetadata(t.Context(), server, submodelIdentifier,
			&submodelrepository.GetAllSubmodelElementsMetadataOptions{Limit: new(1), Cursor: cursor})
	}))
	var got []string
	for _, item := range items {
		jsonable := smrMust(jsonization.ToJsonable(item))(t)
		got = append(got, *item.IDShort()+" "+jsonable["modelType"].(string))
	}
	smrAssertEqual(t, []string{
		"motor SubmodelElementCollectionMetadata",
		"readings SubmodelElementListMetadata",
		"speed PropertyMetadata",
	}, smrSorted(got))
}

func TestSubmodelElements_GetSubmodelElementByPathMetadata(t *testing.T) {
	server, submodelIdentifier := smrWithSubmodel(t, nil)

	got := smrMust(submodelrepository.GetSubmodelElementByPathMetadata(
		t.Context(), server, submodelIdentifier, "motor.temperature",
	))(t)
	smrAssertEqual(t,
		smrExpectedMetadata(t, smrProperty(new("temperature"), "20")),
		smrMetadataJsonable(t, got),
	)
}

func TestSubmodelElements_GetSubmodelElementByPathMetadataOfACollection(t *testing.T) {
	server, submodelIdentifier := smrWithSubmodel(t, nil)

	got := smrMust(submodelrepository.GetSubmodelElementByPathMetadata(
		t.Context(), server, submodelIdentifier, "motor",
	))(t)
	smrAssertEqual(t,
		map[string]any{"idShort": "motor", "modelType": "SubmodelElementCollection"},
		smrMetadataJsonable(t, got),
	)
}

func TestSubmodelElements_GetSubmodelElementByPath(t *testing.T) {
	server, submodelIdentifier := smrWithSubmodel(t, nil)

	got := smrMust(submodelrepository.GetSubmodelElementByPath(
		t.Context(), server, submodelIdentifier, "motor.temperature", nil,
	))(t)
	smrAssertEqual(t, smrJsonable(t, smrProperty(new("temperature"), "20")), smrJsonable(t, got))
}

func TestSubmodelElements_GetSubmodelElementOfAListByIndex(t *testing.T) {
	server, submodelIdentifier := smrWithSubmodel(t, nil)

	got := smrMust(submodelrepository.GetSubmodelElementByPath(
		t.Context(), server, submodelIdentifier, "readings[1]", nil,
	))(t)
	smrAssertEqual(t, smrJsonable(t, smrProperty(nil, "11")), smrJsonable(t, got))
}

func TestSubmodelElements_LevelCoreOfASubmodel(t *testing.T) {
	server, submodelIdentifier := smrWithSubmodel(t, nil)

	// NOTE (mristin):
	// The testing client of the Python client checks that the direct children
	// come without their children; we check it here.
	got := smrMust(submodelrepository.GetSubmodelByID(t.Context(), server, submodelIdentifier,
		&submodelrepository.GetSubmodelByIDOptions{Level: new(types.LevelCore)}))(t)
	smrAssertEqual(t, []string{"motor", "readings", "speed"}, smrIDShorts(got.SubmodelElements()))
	smrAssertNoGrandchildren(t, got.SubmodelElements())
}

func TestSubmodelElements_LevelCoreOfAnElement(t *testing.T) {
	server, submodelIdentifier := smrWithSubmodel(t, nil)

	got := smrMust(submodelrepository.GetSubmodelElementByPath(t.Context(), server, submodelIdentifier, "motor",
		&submodelrepository.GetSubmodelElementByPathOptions{Level: new(types.LevelCore)}))(t)
	collection, ok := got.(types.ISubmodelElementCollection)
	if !ok {
		t.Fatalf("Expected a collection, got %v", got)
	}
	smrAssertEqual(t, []string{"gearbox", "temperature"}, smrIDShorts(collection.Value()))
	smrAssertNoGrandchildren(t, collection.Value())
}

func TestSubmodelElements_LevelCoreOfAListing(t *testing.T) {
	server, _ := smrWithSubmodel(t, nil)

	page := smrMust(submodelrepository.GetAllSubmodels(t.Context(), server,
		&submodelrepository.GetAllSubmodelsOptions{Level: new(types.LevelCore), Limit: new(10)}))(t)
	if len(page.Result()) == 0 {
		t.Fatal("Expected at least one submodel")
	}
}

func TestSubmodelElements_MissingElementIsNotFound(t *testing.T) {
	server, submodelIdentifier := smrWithSubmodel(t, nil)

	_, err := submodelrepository.GetSubmodelElementByPath(
		t.Context(), server, submodelIdentifier, "motor.missing", nil,
	)
	smrAssertIs(t, err, client.ErrNotFound)
}

func TestSubmodelElements_PostSubmodelElement(t *testing.T) {
	server, submodelIdentifier := smrWithSubmodel(t, nil)

	element := smrProperty(new("torque"), "5")
	smrMust(submodelrepository.PostSubmodelElement(t.Context(), server, submodelIdentifier, element))(t)

	got := smrMust(submodelrepository.GetSubmodelElementByPath(
		t.Context(), server, submodelIdentifier, "torque", nil,
	))(t)
	smrAssertEqual(t, smrJsonable(t, element), smrJsonable(t, got))
}

func TestSubmodelElements_PostExistingSubmodelElementConflicts(t *testing.T) {
	server, submodelIdentifier := smrWithSubmodel(t, nil)

	_, err := submodelrepository.PostSubmodelElement(
		t.Context(), server, submodelIdentifier, smrProperty(new("speed"), "2"),
	)
	smrAssertIs(t, err, client.ErrConflict)
}

func TestSubmodelElements_PostSubmodelElementByPath(t *testing.T) {
	server, submodelIdentifier := smrWithSubmodel(t, nil)

	element := smrProperty(new("pressure"), "3")
	smrMust(submodelrepository.PostSubmodelElementByPath(
		t.Context(), server, submodelIdentifier, "motor", element,
	))(t)

	got := smrMust(submodelrepository.GetSubmodelElementByPath(
		t.Context(), server, submodelIdentifier, "motor.pressure", nil,
	))(t)
	smrAssertEqual(t, smrJsonable(t, element), smrJsonable(t, got))
}

func TestSubmodelElements_PutSubmodelElementByPathUpdates(t *testing.T) {
	server, submodelIdentifier := smrWithSubmodel(t, nil)
	recording, recorder := recordStatuses(server)

	element := smrProperty(new("temperature"), "25")
	err := submodelrepository.PutSubmodelElementByPath(
		t.Context(), recording, submodelIdentifier, "motor.temperature", element,
	)
	if err != nil {
		t.Fatal(err)
	}
	smrAssertEqual(t, 204, recorder.lastStatus())

	got := smrMust(submodelrepository.GetSubmodelElementByPath(
		t.Context(), server, submodelIdentifier, "motor.temperature", nil,
	))(t)
	smrAssertEqual(t, smrJsonable(t, element), smrJsonable(t, got))
}

func TestSubmodelElements_PutSubmodelElementByPathCreates(t *testing.T) {
	server, submodelIdentifier := smrWithSubmodel(t, nil)
	recording, recorder := recordStatuses(server)

	element := smrProperty(new("humidity"), "40")
	err := submodelrepository.PutSubmodelElementByPath(
		t.Context(), recording, submodelIdentifier, "motor.humidity", element,
	)
	if err != nil {
		t.Fatal(err)
	}
	smrAssertEqual(t, 201, recorder.lastStatus())

	got := smrMust(submodelrepository.GetSubmodelElementByPath(
		t.Context(), server, submodelIdentifier, "motor.humidity", nil,
	))(t)
	smrAssertEqual(t, smrJsonable(t, element), smrJsonable(t, got))
}

func TestSubmodelElements_PatchSubmodelElementByPath(t *testing.T) {
	server, submodelIdentifier := smrWithSubmodel(t, nil)

	element := smrProperty(new("temperature"), "30")
	err := submodelrepository.PatchSubmodelElementByPath(
		t.Context(), server, submodelIdentifier, "motor.temperature", element,
	)
	if err != nil {
		t.Fatal(err)
	}

	got := smrMust(submodelrepository.GetSubmodelElementByPath(
		t.Context(), server, submodelIdentifier, "motor.temperature", nil,
	))(t)
	smrAssertEqual(t, smrJsonable(t, element), smrJsonable(t, got))
}

func TestSubmodelElements_PatchSubmodelElementByPathMetadata(t *testing.T) {
	server, submodelIdentifier := smrWithSubmodel(t, nil)

	description := []types.ILangStringTextType{types.NewLangStringTextType("en", "Heat")}
	propertyMetadata := types.NewPropertyMetadata(types.DataTypeDefXSDInt)
	propertyMetadata.SetIDShort(new("temperature"))
	propertyMetadata.SetDescription(description)
	err := submodelrepository.PatchSubmodelElementByPathMetadata(
		t.Context(), server, submodelIdentifier, "motor.temperature", propertyMetadata,
	)
	if err != nil {
		t.Fatal(err)
	}

	// NOTE (mristin):
	// The value remains unchanged with the metadata.
	expected := smrProperty(new("temperature"), "20")
	expected.SetDescription(description)

	got := smrMust(submodelrepository.GetSubmodelElementByPath(
		t.Context(), server, submodelIdentifier, "motor.temperature", nil,
	))(t)
	smrAssertEqual(t, smrJsonable(t, expected), smrJsonable(t, got))
}

func TestSubmodelElements_DeleteSubmodelElementByPath(t *testing.T) {
	server, submodelIdentifier := smrWithSubmodel(t, nil)

	err := submodelrepository.DeleteSubmodelElementByPath(t.Context(), server, submodelIdentifier, "motor.temperature")
	if err != nil {
		t.Fatal(err)
	}

	_, err = submodelrepository.GetSubmodelElementByPath(
		t.Context(), server, submodelIdentifier, "motor.temperature", nil,
	)
	smrAssertIs(t, err, client.ErrNotFound)

	err = submodelrepository.DeleteSubmodelElementByPath(t.Context(), server, submodelIdentifier, "motor.temperature")
	smrAssertIs(t, err, client.ErrNotFound)
}

func smrExternalReference(value string) types.IReference {
	return smrSemanticID(value)
}

func smrTyped(idShort string, valueType types.DataTypeDefXSD, value string) *types.Property {
	property := types.NewProperty(valueType)
	property.SetIDShort(new(idShort))
	property.SetValue(new(value))
	return property
}

// smrValueSubmodel creates a submodel with every kind of submodel element
// which has a value.
//
// We leave out the elements without a value, which
// TestSubmodelValueOnly_OmitsTheElementsWithoutAValue tests on its own, and
// the empty collections, which TestSubmodelValueOnly_OfAnEmptyCollection tests
// on its own. We also give a multi-language property only one language, since
// the language strings are a set, and the servers may order them as they
// like. The boolean is given in its canonical form true, since BaSyx Go
// stores 1 as true, which is the same value of xs:boolean.
func smrValueSubmodel(submodelIdentifier, idShort, speed, temperature string) *types.Submodel {
	label := types.NewMultiLanguageProperty()
	label.SetIDShort(new("label"))
	label.SetValue([]types.ILangStringTextType{types.NewLangStringTextType("en", "Motor")})

	aRange := types.NewRange(types.DataTypeDefXSDInt)
	aRange.SetIDShort(new("range"))
	aRange.SetMin(new("1"))
	aRange.SetMax(new("5"))

	manual := types.NewFile()
	manual.SetIDShort(new("manual"))
	manual.SetContentType(new("text/plain"))
	manual.SetValue(new("/manual.txt"))

	reference := types.NewReferenceElement()
	reference.SetIDShort(new("reference"))
	reference.SetValue(smrExternalReference("urn:example:a"))

	relationship := types.NewRelationshipElement()
	relationship.SetIDShort(new("relationship"))
	relationship.SetFirst(smrExternalReference("urn:example:a"))
	relationship.SetSecond(smrExternalReference("urn:example:b"))

	annotated := types.NewAnnotatedRelationshipElement()
	annotated.SetIDShort(new("annotated"))
	annotated.SetFirst(smrExternalReference("urn:example:a"))
	annotated.SetSecond(smrExternalReference("urn:example:b"))
	annotated.SetAnnotations([]types.IDataElement{smrTyped("note", types.DataTypeDefXSDString, "checked")})

	entity := types.NewEntity()
	entity.SetIDShort(new("entity"))
	entity.SetEntityType(new(types.EntityTypeSelfManagedEntity))
	entity.SetGlobalAssetID(new("urn:example:asset"))
	entity.SetStatements([]types.ISubmodelElement{smrProperty(new("count"), "7")})

	// NOTE (mristin):
	// Constraint AASd-014 allows either the global asset ID or the specific
	// asset IDs of a self-managed entity, so we test them separately.
	part := types.NewEntity()
	part.SetIDShort(new("part"))
	part.SetEntityType(new(types.EntityTypeSelfManagedEntity))
	part.SetSpecificAssetIDs([]types.ISpecificAssetID{types.NewSpecificAssetID("serial", "42")})

	event := types.NewBasicEventElement(
		types.NewReference(
			types.ReferenceTypesModelReference,
			[]types.IKey{types.NewKey(types.KeyTypesSubmodel, submodelIdentifier)},
		),
		types.DirectionOutput,
		types.StateOfEventOn,
	)
	event.SetIDShort(new("event"))

	submodel := types.NewSubmodel(submodelIdentifier)
	submodel.SetIDShort(new(idShort))
	submodel.SetSubmodelElements([]types.ISubmodelElement{
		smrProperty(new("speed"), speed),
		smrTyped("flag", types.DataTypeDefXSDBoolean, "true"),
		smrTyped("ratio", types.DataTypeDefXSDDouble, "1.5"),
		label,
		aRange,
		manual,
		reference,
		relationship,
		annotated,
		entity,
		part,
		event,
		smrCollection("motor",
			smrProperty(new("temperature"), temperature),
			smrCollection("gearbox", smrProperty(new("ratio"), "3")),
		),
		smrReadings(),
	})
	return submodel
}

// smrCore cuts the children of the elements of the submodel in place, as
// the modifier Level=Core does.
func smrCore(submodel *types.Submodel) *types.Submodel {
	for _, element := range submodel.SubmodelElements() {
		switch typed := element.(type) {
		case *types.SubmodelElementCollection:
			typed.SetValue(nil)
		case *types.SubmodelElementList:
			typed.SetValue(nil)
		case *types.Entity:
			typed.SetStatements(nil)
		case *types.AnnotatedRelationshipElement:
			typed.SetAnnotations(nil)
		}
	}
	return submodel
}

// smrWithValueSubmodel creates the submodel of smrValueSubmodel for the test,
// and deletes it after the test.
func smrWithValueSubmodel(t testing.TB) (client.Server, *types.Submodel) {
	t.Helper()
	server := smrServer(t)
	submodel := smrValueSubmodel(uniqueIdentifier("sm"), smrUniqueIDShort(), "1", "20")
	smrPost(t, server, submodel)
	return server, submodel
}

func TestSubmodelValueOnly_GetSubmodelByIDValueOnly(t *testing.T) {
	server, submodel := smrWithValueSubmodel(t)

	got := smrMust(submodelrepository.GetSubmodelByIDValueOnly(t.Context(), server, submodel.ID(), nil))(t)
	smrAssertEqual(t, smrValueOnly(t, submodel), smrNormalized(t, got))
}

func TestSubmodelValueOnly_GetAllSubmodelsValueOnlyWithIDShort(t *testing.T) {
	server, submodel := smrWithValueSubmodel(t)

	page := smrMust(submodelrepository.GetAllSubmodelsValueOnly(t.Context(), server,
		&submodelrepository.GetAllSubmodelsValueOnlyOptions{IDShort: submodel.IDShort()}))(t)
	smrAssertEqual(t, []any{smrValueOnly(t, submodel)}, smrNormalized(t, page.Result()))
}

func TestSubmodelValueOnly_GetAllSubmodelElementsValueOnly(t *testing.T) {
	server, submodel := smrWithValueSubmodel(t)

	items := smrCollect(t, client.All(func(cursor *string) (types.IGetSubmodelElementsValueResult, error) {
		return submodelrepository.GetAllSubmodelElementsValueOnly(t.Context(), server, submodel.ID(),
			&submodelrepository.GetAllSubmodelElementsValueOnlyOptions{Limit: new(5), Cursor: cursor})
	}))
	got := map[string]any{}
	for _, item := range items {
		for key, value := range item {
			got[key] = value
		}
	}
	smrAssertEqual(t, smrValueOnly(t, submodel), smrNormalized(t, got))
}

func TestSubmodelValueOnly_GetSubmodelElementByPathValueOnly(t *testing.T) {
	server, submodel := smrWithValueSubmodel(t)

	for _, element := range submodel.SubmodelElements() {
		t.Run(*element.IDShort(), func(t *testing.T) {
			got := smrMust(submodelrepository.GetSubmodelElementByPathValueOnly(
				t.Context(), server, submodel.ID(), *element.IDShort(), nil,
			))(t)
			smrAssertEqual(t, smrValueOnly(t, element), smrNormalized(t, got))
		})
	}
}

func TestSubmodelValueOnly_GetSubmodelElementOfAListByIndexValueOnly(t *testing.T) {
	server, submodel := smrWithValueSubmodel(t)

	got := smrMust(submodelrepository.GetSubmodelElementByPathValueOnly(
		t.Context(), server, submodel.ID(), "readings[1]", nil,
	))(t)
	smrAssertEqual(t, float64(11), smrNormalized(t, got))
}

func TestSubmodelValueOnly_PatchSubmodelByIDValueOnly(t *testing.T) {
	server, submodel := smrWithValueSubmodel(t)

	patched := smrValueSubmodel(submodel.ID(), *submodel.IDShort(), "2", "30")
	if err := submodelrepository.PatchSubmodelByIDValueOnly(t.Context(), server, submodel.ID(), patched); err != nil {
		t.Fatal(err)
	}

	got := smrMust(submodelrepository.GetSubmodelByID(t.Context(), server, submodel.ID(), nil))(t)
	smrAssertEqual(t, smrJsonable(t, patched), smrJsonable(t, got))
}

func TestSubmodelValueOnly_PatchSubmodelElementByPathValueOnly(t *testing.T) {
	server, submodel := smrWithValueSubmodel(t)

	err := submodelrepository.PatchSubmodelElementByPathValueOnly(
		t.Context(), server, submodel.ID(), "motor.temperature", smrProperty(new("temperature"), "30"),
	)
	if err != nil {
		t.Fatal(err)
	}

	expected := smrValueSubmodel(submodel.ID(), *submodel.IDShort(), "1", "30")
	got := smrMust(submodelrepository.GetSubmodelByID(t.Context(), server, submodel.ID(), nil))(t)
	smrAssertEqual(t, smrJsonable(t, expected), smrJsonable(t, got))
}

func TestSubmodelValueOnly_LevelCoreOfASubmodel(t *testing.T) {
	server, submodel := smrWithValueSubmodel(t)

	// NOTE (mristin):
	// The annex "SerializationModifier Examples" of Part 2 gives
	// {"RotationSpeed": {}} for a submodel with a single collection.
	got := smrMust(submodelrepository.GetSubmodelByIDValueOnly(t.Context(), server, submodel.ID(),
		&submodelrepository.GetSubmodelByIDValueOnlyOptions{Level: new(types.LevelCore)}))(t)
	smrAssertEqual(t, smrValueOnly(t, smrCore(submodel)), smrNormalized(t, got))
}

func TestSubmodelValueOnly_LevelCoreOfAListing(t *testing.T) {
	server, submodel := smrWithValueSubmodel(t)

	page := smrMust(submodelrepository.GetAllSubmodelsValueOnly(t.Context(), server,
		&submodelrepository.GetAllSubmodelsValueOnlyOptions{
			IDShort: submodel.IDShort(), Level: new(types.LevelCore),
		}))(t)
	smrAssertEqual(t, []any{smrValueOnly(t, smrCore(submodel))}, smrNormalized(t, page.Result()))
}

func TestSubmodelValueOnly_LevelCoreOfAnElement(t *testing.T) {
	server, submodel := smrWithValueSubmodel(t)

	got := smrMust(submodelrepository.GetSubmodelElementByPathValueOnly(t.Context(), server, submodel.ID(),
		"motor", &submodelrepository.GetSubmodelElementByPathValueOnlyOptions{Level: new(types.LevelCore)}))(t)
	smrAssertEqual(t,
		map[string]any{"temperature": float64(20), "gearbox": map[string]any{}},
		smrNormalized(t, got),
	)
}

// NOTE (mristin):
// We do not test the modifier Level on the listing of the submodel elements,
// since Part 2 does not say whether the requested hierarchy level is the
// submodel or the listed elements (see _get_all_submodel_elements of
// the testing client).

func TestSubmodelValueOnly_OmitsTheElementsWithoutAValue(t *testing.T) {
	server := smrServer(t)

	nothing := types.NewProperty(types.DataTypeDefXSDInt)
	nothing.SetIDShort(new("nothing"))
	label := types.NewMultiLanguageProperty()
	label.SetIDShort(new("label"))
	reference := types.NewReferenceElement()
	reference.SetIDShort(new("reference"))
	aRange := types.NewRange(types.DataTypeDefXSDInt)
	aRange.SetIDShort(new("range"))
	aRange.SetMin(new("1"))
	manual := types.NewFile()
	manual.SetIDShort(new("manual"))
	manual.SetContentType(new("text/plain"))

	submodel := types.NewSubmodel(uniqueIdentifier("sm"))
	submodel.SetSubmodelElements([]types.ISubmodelElement{
		smrProperty(new("speed"), "1"), nothing, label, reference, aRange, manual,
	})
	smrPost(t, server, submodel)

	got := smrMust(submodelrepository.GetSubmodelByIDValueOnly(t.Context(), server, submodel.ID(), nil))(t)
	smrAssertEqual(t,
		map[string]any{
			"speed":  float64(1),
			"range":  map[string]any{"min": float64(1)},
			"manual": map[string]any{"contentType": "text/plain"},
		},
		smrNormalized(t, got),
	)
}

// NOTE (mristin):
// Part 1 says that "SubmodelElements without a value are not serialized", but
// does not say whether a collection without children is such an element. Its
// attribute value is optional, and an empty array is the same as an omitted
// attribute in the normal JSON serialization, so one can read it as having no
// value. On the other hand, it is not a data element, and the client gives it
// as {}, as the annex of Part 2 gives a collection whose children are cut off
// by the modifier Level set to Core.
//
// The client keeps {}, as BaSyx Go does since v1.1.5 (up to v1.1.3, it left
// out an empty collection with the modifier Level set to Deep).
func TestSubmodelValueOnly_OfAnEmptyCollection(t *testing.T) {
	server := smrServer(t)

	submodel := types.NewSubmodel(uniqueIdentifier("sm"))
	submodel.SetSubmodelElements([]types.ISubmodelElement{
		smrProperty(new("speed"), "1"), smrCollection("empty"),
	})
	smrPost(t, server, submodel)

	got := smrMust(submodelrepository.GetSubmodelByIDValueOnly(t.Context(), server, submodel.ID(), nil))(t)
	smrAssertEqual(t, smrValueOnly(t, submodel), smrNormalized(t, got))
}

// smrPaths are the ID-short paths of all the elements of smrSubmodel.
var smrPaths = []string{
	"motor",
	"motor.gearbox",
	"motor.gearbox.ratio",
	"motor.temperature",
	"readings",
	"readings[0]",
	"readings[1]",
	"speed",
}

func smrModelReference(submodelIdentifier string, keys ...types.IKey) types.IReference {
	return types.NewReference(
		types.ReferenceTypesModelReference,
		append([]types.IKey{types.NewKey(types.KeyTypesSubmodel, submodelIdentifier)}, keys...),
	)
}

func TestSubmodelReferenceAndPath_GetAllSubmodelElementsReferenceInPages(t *testing.T) {
	server, submodelIdentifier := smrWithSubmodel(t, new(smrUniqueIDShort()))

	references := smrCollect(t, client.All(func(cursor *string) (types.IGetReferencesResult, error) {
		return submodelrepository.GetAllSubmodelElementsReference(t.Context(), server, submodelIdentifier,
			&submodelrepository.GetAllSubmodelElementsReferenceOptions{Limit: new(2), Cursor: cursor})
	}))
	var got []string
	for _, reference := range references {
		key := reference.Keys()[1]
		got = append(got, stringification.MustKeyTypesToString(key.Type())+" "+key.Value())
	}
	smrAssertEqual(t, smrSorted([]string{
		"SubmodelElementCollection motor",
		"SubmodelElementList readings",
		"Property speed",
	}), smrSorted(got))
}

func TestSubmodelReferenceAndPath_GetSubmodelElementByPathReference(t *testing.T) {
	server, submodelIdentifier := smrWithSubmodel(t, new(smrUniqueIDShort()))

	got := smrMust(submodelrepository.GetSubmodelElementByPathReference(
		t.Context(), server, submodelIdentifier, "motor.gearbox.ratio",
	))(t)
	expected := smrModelReference(
		submodelIdentifier,
		types.NewKey(types.KeyTypesSubmodelElementCollection, "motor"),
		types.NewKey(types.KeyTypesSubmodelElementCollection, "gearbox"),
		types.NewKey(types.KeyTypesProperty, "ratio"),
	)
	smrAssertEqual(t, smrJsonable(t, expected), smrJsonable(t, got))
}

func TestSubmodelReferenceAndPath_GetReferenceToAnItemOfAList(t *testing.T) {
	server, submodelIdentifier := smrWithSubmodel(t, new(smrUniqueIDShort()))

	// NOTE (mristin):
	// Part 1 gives the example "(SubmodelElementList)Documents,
	// (SubmodelElementCollection)0, ..." of a valid model reference.
	got := smrMust(submodelrepository.GetSubmodelElementByPathReference(
		t.Context(), server, submodelIdentifier, "readings[1]",
	))(t)
	expected := smrModelReference(
		submodelIdentifier,
		types.NewKey(types.KeyTypesSubmodelElementList, "readings"),
		types.NewKey(types.KeyTypesProperty, "1"),
	)
	smrAssertEqual(t, smrJsonable(t, expected), smrJsonable(t, got))
}

func TestSubmodelReferenceAndPath_GetSubmodelByIDPath(t *testing.T) {
	server, submodelIdentifier := smrWithSubmodel(t, new(smrUniqueIDShort()))

	got := smrMust(submodelrepository.GetSubmodelByIDPath(t.Context(), server, submodelIdentifier, nil))(t)
	smrAssertEqual(t, smrPaths, smrSorted(got))
}

func TestSubmodelReferenceAndPath_GetSubmodelByIDPathWithLevelCore(t *testing.T) {
	server, submodelIdentifier := smrWithSubmodel(t, new(smrUniqueIDShort()))

	got := smrMust(submodelrepository.GetSubmodelByIDPath(t.Context(), server, submodelIdentifier,
		&submodelrepository.GetSubmodelByIDPathOptions{Level: new(types.LevelCore)}))(t)
	smrAssertEqual(t, []string{"motor", "readings", "speed"}, smrSorted(got))
}

func TestSubmodelReferenceAndPath_GetAllSubmodelsPathWithIDShort(t *testing.T) {
	idShort := smrUniqueIDShort()
	server, _ := smrWithSubmodel(t, &idShort)

	page := smrMust(submodelrepository.GetAllSubmodelsPath(t.Context(), server,
		&submodelrepository.GetAllSubmodelsPathOptions{IDShort: &idShort}))(t)
	smrAssertEqual(t, smrPaths, smrSorted(page.Result()))
}

func TestSubmodelReferenceAndPath_GetAllSubmodelElementsPathInPages(t *testing.T) {
	server, submodelIdentifier := smrWithSubmodel(t, new(smrUniqueIDShort()))

	got := smrCollect(t, client.All(func(cursor *string) (types.IGetPathItemsResult, error) {
		return submodelrepository.GetAllSubmodelElementsPath(t.Context(), server, submodelIdentifier,
			&submodelrepository.GetAllSubmodelElementsPathOptions{Limit: new(3), Cursor: cursor})
	}))
	smrAssertEqual(t, smrPaths, smrSorted(got))
}

func TestSubmodelReferenceAndPath_GetSubmodelElementByPathPath(t *testing.T) {
	server, submodelIdentifier := smrWithSubmodel(t, new(smrUniqueIDShort()))

	got := smrMust(submodelrepository.GetSubmodelElementByPathPath(
		t.Context(), server, submodelIdentifier, "motor", nil,
	))(t)
	var expected []string
	for _, path := range smrPaths {
		if strings.HasPrefix(path, "motor") {
			expected = append(expected, path)
		}
	}
	smrAssertEqual(t, expected, smrSorted(got))
}

func TestSubmodelReferenceAndPath_GetSubmodelElementByPathPathWithLevelCore(t *testing.T) {
	server, submodelIdentifier := smrWithSubmodel(t, new(smrUniqueIDShort()))

	// NOTE (mristin):
	// The annex "SerializationModifier Examples" of Part 2 gives
	// ["RotationSpeed", "RotationSpeed.MaxRotationSpeed"] for a collection.
	got := smrMust(submodelrepository.GetSubmodelElementByPathPath(t.Context(), server, submodelIdentifier,
		"motor", &submodelrepository.GetSubmodelElementByPathPathOptions{Level: new(types.LevelCore)}))(t)
	smrAssertEqual(t, []string{"motor", "motor.gearbox", "motor.temperature"}, smrSorted(got))
}

func TestSubmodelReferenceAndPath_MissingElementIsNotFound(t *testing.T) {
	server, submodelIdentifier := smrWithSubmodel(t, new(smrUniqueIDShort()))

	_, err := submodelrepository.GetSubmodelElementByPathReference(t.Context(), server, submodelIdentifier, "nothing")
	smrAssertIs(t, err, client.ErrNotFound)

	_, err = submodelrepository.GetSubmodelElementByPathPath(t.Context(), server, submodelIdentifier, "nothing", nil)
	smrAssertIs(t, err, client.ErrNotFound)
}

// smrWithFile creates a submodel with an empty file element "manual" and
// a property "speed" for the test, and deletes it after the test.
func smrWithFile(t testing.TB) (client.Server, string) {
	t.Helper()
	server := smrServer(t)

	manual := types.NewFile()
	manual.SetIDShort(new("manual"))
	manual.SetContentType(new("text/plain"))

	submodel := types.NewSubmodel(uniqueIdentifier("sm"))
	submodel.SetSubmodelElements([]types.ISubmodelElement{manual, smrProperty(new("speed"), "1")})
	smrPost(t, server, submodel)
	return server, submodel.ID()
}

func smrDownload(t testing.TB, server client.Server, submodelIdentifier, idShortPath string) ([]byte, error) {
	t.Helper()
	download, err := submodelrepository.GetFileByPath(t.Context(), server, submodelIdentifier, idShortPath)
	if err != nil {
		return nil, err
	}
	defer download.Close()
	return io.ReadAll(download)
}

func smrPutFile(
	t testing.TB, server client.Server, submodelIdentifier string,
	content io.ReadSeeker, options *submodelrepository.PutFileByPathOptions,
) {
	t.Helper()
	err := submodelrepository.PutFileByPath(t.Context(), server, submodelIdentifier, "manual", content, options)
	if err != nil {
		t.Fatal(err)
	}
}

func TestSubmodelFiles_UploadAndDownloadBytes(t *testing.T) {
	server, submodelIdentifier := smrWithFile(t)

	smrPutFile(t, server, submodelIdentifier, bytes.NewReader([]byte("%PDF-1.4 manual")),
		&submodelrepository.PutFileByPathOptions{
			FileName: new("manual.pdf"), ContentType: new("application/pdf"),
		})

	download := smrMust(submodelrepository.GetFileByPath(t.Context(), server, submodelIdentifier, "manual"))(t)
	defer download.Close()
	smrAssertEqual(t, "application/pdf", download.ContentType)
	smrAssertEqual(t, "manual.pdf", download.FileName)
	var destination bytes.Buffer
	if _, err := io.Copy(&destination, download); err != nil {
		t.Fatal(err)
	}
	smrAssertEqual(t, "%PDF-1.4 manual", destination.String())

	element := smrMust(submodelrepository.GetSubmodelElementByPath(
		t.Context(), server, submodelIdentifier, "manual", nil,
	))(t)
	if file, ok := element.(types.IFile); !ok || file.Value() == nil {
		t.Fatalf("Expected a file with a value, got %v", element)
	}
}

func TestSubmodelFiles_UploadAFileLargerThanAChunk(t *testing.T) {
	server, submodelIdentifier := smrWithFile(t)

	var pattern [256]byte
	for i := range pattern {
		pattern[i] = byte(i)
	}
	content := bytes.Repeat(pattern[:], 3*64*1024/256+7)

	file, err := os.CreateTemp(t.TempDir(), "large")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	if _, err := file.Write(content); err != nil {
		t.Fatal(err)
	}
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		t.Fatal(err)
	}
	smrPutFile(t, server, submodelIdentifier, file,
		&submodelrepository.PutFileByPathOptions{FileName: new("large.bin")})

	got := smrMust(smrDownload(t, server, submodelIdentifier, "manual"))(t)
	if !bytes.Equal(content, got) {
		t.Fatalf("Expected the %d bytes uploaded, got %d different bytes", len(content), len(got))
	}
}

func TestSubmodelFiles_CopyThroughATemporaryFile(t *testing.T) {
	server, submodelIdentifier := smrWithFile(t)

	smrPutFile(t, server, submodelIdentifier, bytes.NewReader([]byte("original")),
		&submodelrepository.PutFileByPathOptions{FileName: new("original.txt")})

	buffer, err := os.CreateTemp(t.TempDir(), "copy")
	if err != nil {
		t.Fatal(err)
	}
	defer buffer.Close()

	download := smrMust(submodelrepository.GetFileByPath(t.Context(), server, submodelIdentifier, "manual"))(t)
	_, err = io.Copy(buffer, download)
	_ = download.Close()
	if err != nil {
		t.Fatal(err)
	}

	if _, err := buffer.Seek(0, io.SeekStart); err != nil {
		t.Fatal(err)
	}
	smrPutFile(t, server, submodelIdentifier, buffer,
		&submodelrepository.PutFileByPathOptions{FileName: new("copy.txt")})

	smrAssertEqual(t, "original", string(smrMust(smrDownload(t, server, submodelIdentifier, "manual"))(t)))
}

func TestSubmodelFiles_FileNameWithNonASCIICharacters(t *testing.T) {
	server, submodelIdentifier := smrWithFile(t)

	smrPutFile(t, server, submodelIdentifier, bytes.NewReader([]byte("content")),
		&submodelrepository.PutFileByPathOptions{
			FileName: new("résumé 1.txt"), ContentType: new("text/plain"),
		})

	download := smrMust(submodelrepository.GetFileByPath(t.Context(), server, submodelIdentifier, "manual"))(t)
	defer download.Close()
	smrAssertEqual(t, "résumé 1.txt", download.FileName)
}

func TestSubmodelFiles_UploadWithoutAFileName(t *testing.T) {
	server, submodelIdentifier := smrWithFile(t)

	smrPutFile(t, server, submodelIdentifier, bytes.NewReader([]byte("content")), nil)
	smrAssertEqual(t, "content", string(smrMust(smrDownload(t, server, submodelIdentifier, "manual"))(t)))
}

func TestSubmodelFiles_DeleteFileByPath(t *testing.T) {
	server, submodelIdentifier := smrWithFile(t)

	smrPutFile(t, server, submodelIdentifier, bytes.NewReader([]byte("content")),
		&submodelrepository.PutFileByPathOptions{FileName: new("content.txt")})
	if err := submodelrepository.DeleteFileByPath(t.Context(), server, submodelIdentifier, "manual"); err != nil {
		t.Fatal(err)
	}

	element := smrMust(submodelrepository.GetSubmodelElementByPath(
		t.Context(), server, submodelIdentifier, "manual", nil,
	))(t)
	if file, ok := element.(types.IFile); !ok || file.Value() != nil {
		t.Fatalf("Expected a file without a value, got %v", element)
	}

	_, err := smrDownload(t, server, submodelIdentifier, "manual")
	smrAssertIs(t, err, client.ErrNotFound)
}

func TestSubmodelFiles_ElementWhichIsNotAFile(t *testing.T) {
	server, submodelIdentifier := smrWithFile(t)

	_, err := smrDownload(t, server, submodelIdentifier, "speed")
	smrAssertIs(t, err, client.ErrMethodNotAllowed)

	err = submodelrepository.PutFileByPath(
		t.Context(), server, submodelIdentifier, "speed", bytes.NewReader([]byte("content")), nil,
	)
	smrAssertIs(t, err, client.ErrMethodNotAllowed)
}
