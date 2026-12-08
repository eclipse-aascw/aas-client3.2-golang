// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package snapshot

// The tests of the helpers, as TestSnapshotHelpers, TestShellHelpers of
// test_testing_client_sequential.py and TestValuesStored of
// test_testing_client_contracts.py of aas-client3.2-python.

import (
	"slices"
	"testing"

	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

func property(idShort *string, value string) *types.Property {
	p := types.NewProperty(types.DataTypeDefXSDInt)
	p.SetIDShort(idShort)
	p.SetValue(&value)
	return p
}

func submodel(elements ...types.ISubmodelElement) *types.Submodel {
	s := types.NewSubmodel("urn:example:submodel:1")
	s.SetSubmodelElements(elements)
	return s
}

func readings(values ...string) *types.SubmodelElementList {
	list := types.NewSubmodelElementList(types.AASSubmodelElementsProperty)
	list.SetIDShort(new("readings"))
	list.SetValueTypeListElement(new(types.DataTypeDefXSDInt))
	var items []types.ISubmodelElement
	for _, value := range values {
		items = append(items, property(nil, value))
	}
	list.SetValue(items)
	return list
}

func motor() *types.Submodel {
	limits := types.NewSubmodelElementCollection()
	limits.SetIDShort(new("limits"))
	limits.SetValue([]types.ISubmodelElement{property(new("max"), "10")})
	return submodel(property(new("speed"), "1"), limits, readings("1", "2"))
}

func TestAddedToAListAtAnyPosition(t *testing.T) {
	after := submodel(property(new("speed"), "1"), motor().SubmodelElements()[1], readings("1", "3", "2"))
	if !Added(motor(), after, new("readings"), property(nil, "3")) {
		t.Fatal("expected the item to be added in the middle")
	}
}

func TestAddedToAListReorderingTheOthers(t *testing.T) {
	after := submodel(property(new("speed"), "1"), motor().SubmodelElements()[1], readings("2", "1", "3"))
	if Added(motor(), after, new("readings"), property(nil, "3")) {
		t.Fatal("expected the reordering to be detected")
	}
}

func TestAddedToTheSubmodel(t *testing.T) {
	element := property(new("torque"), "5")
	if !Added(motor(), WithElement(motor(), "torque", element), nil, element) {
		t.Fatal("expected the element to be added")
	}
	if Added(motor(), motor(), nil, element) {
		t.Fatal("expected the missing element to be detected")
	}
}

func TestFindByIndex(t *testing.T) {
	found, ok := Find(motor(), "readings[1]").(*types.Property)
	if !ok || *found.Value() != "2" {
		t.Fatalf("expected the second reading, but got %v", found)
	}
	if Find(motor(), "readings[2]") != nil || Find(motor(), "limits.min") != nil || Find(nil, "speed") != nil {
		t.Fatal("expected nothing at the paths which do not exist")
	}
}

func TestWithoutTheLastChildUnsetsTheList(t *testing.T) {
	limits, ok := Find(Without(motor(), "limits.max"), "limits").(*types.SubmodelElementCollection)
	if !ok || limits.Value() != nil {
		t.Fatalf("expected the collection without children, but got %v", limits)
	}
	if Without(motor(), "limits.min") != nil {
		t.Fatal("expected nothing without an element at the path")
	}
}

func TestWithElementReplacesOrAppends(t *testing.T) {
	replaced := WithElement(motor(), "limits.max", property(new("max"), "20"))
	if value := *Find(replaced, "limits.max").(*types.Property).Value(); value != "20" {
		t.Fatalf("expected the replaced value, but got %s", value)
	}
	if appended := WithElement(motor(), "limits.min", property(new("min"), "0")); Find(appended, "limits.min") == nil {
		t.Fatal("expected the appended element")
	}
	if WithElement(motor(), "gearbox.ratio", property(new("ratio"), "3")) != nil {
		t.Fatal("expected nothing without a parent")
	}
}

func TestMetadataOfTheSubmodelPatched(t *testing.T) {
	after := motor()
	after.SetCategory(new("CONSTANT"))
	if !MetadataPatched(motor(), after, nil) {
		t.Fatal("expected only the metadata to be patched")
	}
	if MetadataPatched(motor(), WithElement(after, "speed", property(new("speed"), "5")), nil) {
		t.Fatal("expected the changed value to be detected")
	}
}

func TestValuesOfTheSubmodelPatched(t *testing.T) {
	after := WithElement(motor(), "readings[0]", property(nil, "8"))
	if !ValuesPatched(motor(), after, nil) {
		t.Fatal("expected only the values to be patched")
	}
	after.SetCategory(new("CONSTANT"))
	if ValuesPatched(motor(), after, nil) {
		t.Fatal("expected the changed category to be detected")
	}
}

func TestChangedOnlyIn(t *testing.T) {
	changed := property(new("speed"), "2")
	if !ChangedOnlyIn(motor(), WithElement(motor(), "speed", changed), "speed", "value") {
		t.Fatal("expected the change of the value to be allowed")
	}
	changed.SetCategory(new("PARAMETER"))
	if ChangedOnlyIn(motor(), WithElement(motor(), "speed", changed), "speed", "value") {
		t.Fatal("expected the change of the category to be detected")
	}
}

func reference(submodelIdentifier string) types.IReference {
	return types.NewReference(types.ReferenceTypesModelReference,
		[]types.IKey{types.NewKey(types.KeyTypesSubmodel, submodelIdentifier)})
}

func shell(submodelIdentifiers ...string) *types.AssetAdministrationShell {
	information := types.NewAssetInformation(types.AssetKindInstance)
	information.SetGlobalAssetID(new("urn:x"))
	result := types.NewAssetAdministrationShell("urn:example:aas:1", information)
	var references []types.IReference
	for _, identifier := range submodelIdentifiers {
		references = append(references, reference(identifier))
	}
	result.SetSubmodels(references)
	return result
}

func TestReferenceAddedInAnyOrder(t *testing.T) {
	if !ReferenceAdded(shell("urn:a"), shell("urn:b", "urn:a"), reference("urn:b")) {
		t.Fatal("expected the reference to be added")
	}
}

func TestReferenceAddedButAnotherLost(t *testing.T) {
	if ReferenceAdded(shell("urn:a"), shell("urn:b"), reference("urn:b")) {
		t.Fatal("expected the lost reference to be detected")
	}
}

func TestReferenceRemoved(t *testing.T) {
	if !ReferenceRemoved(shell("urn:a", "urn:b"), shell("urn:a"), "urn:b") {
		t.Fatal("expected the reference to be removed")
	}
	if ReferenceRemoved(shell("urn:a"), shell("urn:a"), "urn:b") {
		t.Fatal("expected a reference which was not there to be detected")
	}
}

func TestSameExceptDetectsOtherChanges(t *testing.T) {
	after := shell("urn:a")
	after.SetIDShort(new("changed"))
	if SameExcept(shell("urn:a"), after, "assetInformation") {
		t.Fatal("expected the changed ID-short to be detected")
	}
	if !SameExcept(shell("urn:a"), after, "idShort") {
		t.Fatal("expected the ID-short to be ignored")
	}
}

func TestSameStateOfListsByValue(t *testing.T) {
	links := func() []types.ISpecificAssetID {
		return []types.ISpecificAssetID{types.NewSpecificAssetID("batch", "1"), types.NewSpecificAssetID("serial", "2")}
	}
	reversed := links()
	slices.Reverse(reversed)
	if !SameState(State[[]types.ISpecificAssetID]{links(), true}, State[[]types.ISpecificAssetID]{reversed, true}) {
		t.Fatal("expected the links in another order to be the same")
	}
	if SameState(State[[]types.ISpecificAssetID]{links(), true}, State[[]types.ISpecificAssetID]{links()[:1], true}) {
		t.Fatal("expected the lost link to be detected")
	}
	if !SameState(State[[]byte]{}, State[[]byte]{}) || SameState(State[[]byte]{}, State[[]byte]{[]byte{}, true}) {
		t.Fatal("expected only two absent resources to be the same")
	}
}

func TestValuesStored(t *testing.T) {
	collection := types.NewSubmodelElementCollection()
	collection.SetIDShort(new("limits"))
	collection.SetValue([]types.ISubmodelElement{property(new("maximum"), "100")})
	stored := submodel(collection)

	for _, aCase := range []struct {
		name  string
		sent  types.IClass
		after types.ISubmodel
		path  *string
		want  bool
	}{
		{"same values", submodel(property(new("speed"), "2")), submodel(property(new("speed"), "2")), nil, true},
		{"other value", submodel(property(new("speed"), "2")), submodel(property(new("speed"), "1")), nil, false},
		{
			"elements not in the patch may stay", submodel(property(new("speed"), "2")),
			submodel(property(new("speed"), "2"), property(new("torque"), "3")), nil, true,
		},
		{"element at a path", property(new("maximum"), "100"), stored, new("limits.maximum"), true},
		{"other value at a path", property(new("maximum"), "99"), stored, new("limits.maximum"), false},
		{"items of a list must match", submodel(readings("1", "2")), submodel(readings("1", "2", "3")), nil, false},
	} {
		if got := ValuesStored(aCase.sent, aCase.after, aCase.path); got != aCase.want {
			t.Errorf("%s: expected %t, but got %t", aCase.name, aCase.want, got)
		}
	}
}

func TestSent(t *testing.T) {
	first, second, other := types.NewConceptDescription("urn:a"), types.NewConceptDescription("urn:a"), types.NewConceptDescription("urn:b")
	identifiers, stored := Sent([]types.IConceptDescription{first, second, other})
	if !slices.Equal(identifiers, []string{"urn:a", "urn:b"}) || len(stored) != 1 || stored["urn:b"] != other {
		t.Fatalf("expected the duplicates to be left out of the stored, but got %v and %v", identifiers, stored)
	}
}
