// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package valueonly_test

import (
	"errors"
	"reflect"
	"testing"

	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	"github.com/eclipse-aascw/aas-client3.2-golang/internal/jsonbody"
	"github.com/eclipse-aascw/aas-client3.2-golang/internal/valueonly"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

func reference(value string) types.IReference {
	return types.NewReference(
		types.ReferenceTypesExternalReference,
		[]types.IKey{types.NewKey(types.KeyTypesGlobalReference, value)},
	)
}

func property(value *string, valueType types.DataTypeDefXSD, idShort *string) *types.Property {
	result := types.NewProperty(valueType)
	result.SetIDShort(idShort)
	result.SetValue(value)
	return result
}

func TestPropertyTypes(t *testing.T) {
	for _, aCase := range []struct {
		valueType types.DataTypeDefXSD
		value     string
		expected  any
	}{
		{types.DataTypeDefXSDInt, "5", int64(5)},
		{types.DataTypeDefXSDLong, "-0042", int64(-42)},
		{types.DataTypeDefXSDUnsignedByte, "255", int64(255)},
		{types.DataTypeDefXSDDecimal, "10", int64(10)},
		{types.DataTypeDefXSDDecimal, "1.50", jsonbody.Float(1.5)},
		{types.DataTypeDefXSDDouble, "1e3", jsonbody.Float(1000)},
		{types.DataTypeDefXSDFloat, "1.5", jsonbody.Float(1.5)},
		{types.DataTypeDefXSDBoolean, "true", true},
		{types.DataTypeDefXSDBoolean, "1", true},
		{types.DataTypeDefXSDBoolean, "0", false},
		{types.DataTypeDefXSDString, "x", "x"},
		{types.DataTypeDefXSDDateTime, "2026-01-01T00:00:00Z", "2026-01-01T00:00:00Z"},
	} {
		got, err := valueonly.Serialize(property(new(aCase.value), aCase.valueType, new("p")))
		if err != nil {
			t.Fatalf("%v %q: %v", aCase.valueType, aCase.value, err)
		}
		if !reflect.DeepEqual(aCase.expected, got) {
			t.Fatalf("%v %q: expected %#v, but got %#v", aCase.valueType, aCase.value, aCase.expected, got)
		}
	}
}

func TestPropertyWithoutValue(t *testing.T) {
	got, err := valueonly.Serialize(property(nil, types.DataTypeDefXSDInt, new("p")))
	if err != nil || got != nil {
		t.Fatalf("expected nil, but got %#v and %v", got, err)
	}
}

func TestUnsafeInteger(t *testing.T) {
	_, err := valueonly.Serialize(property(new("9007199254740992"), types.DataTypeDefXSDLong, new("p")))
	if !errors.Is(err, client.ErrInvalidArgument) {
		t.Fatalf("expected ErrInvalidArgument, but got %v", err)
	}

	got, err := valueonly.Serialize(property(new("9007199254740991"), types.DataTypeDefXSDLong, new("p")))
	if err != nil || got != int64(9007199254740991) {
		t.Fatalf("expected the largest safe integer, but got %#v and %v", got, err)
	}
}

func TestInexactDecimal(t *testing.T) {
	// NOTE: A float64 would round these, so they are refused, as the integers
	// beyond the safe range are.
	for _, value := range []string{"12345678901234567.89", "0.30000000000000001"} {
		_, err := valueonly.Serialize(property(new(value), types.DataTypeDefXSDDecimal, new("p")))
		if !errors.Is(err, client.ErrInvalidArgument) {
			t.Fatalf("%q: expected ErrInvalidArgument, but got %v", value, err)
		}
	}

	for value, expected := range map[string]float64{"0.1": 0.1, "-1.250": -1.25, "123456.789": 123456.789} {
		got, err := valueonly.Serialize(property(new(value), types.DataTypeDefXSDDecimal, new("p")))
		if err != nil || got != jsonbody.Float(expected) {
			t.Fatalf("%q: expected %v, but got %#v and %v", value, expected, got, err)
		}
	}

	// NOTE: xs:double and xs:float are binary, so rounding them is expected.
	if _, err := valueonly.Serialize(property(new("0.30000000000000001"), types.DataTypeDefXSDDouble, new("p"))); err != nil {
		t.Fatal(err)
	}
}

func TestInfinity(t *testing.T) {
	_, err := valueonly.Serialize(property(new("INF"), types.DataTypeDefXSDDouble, new("p")))
	if !errors.Is(err, client.ErrInvalidArgument) {
		t.Fatalf("expected ErrInvalidArgument, but got %v", err)
	}
}

func TestOperationAndCapabilityOnTheirOwnAreRefused(t *testing.T) {
	for _, element := range []types.ISubmodelElement{types.NewOperation(), types.NewCapability()} {
		if _, err := valueonly.Serialize(element); !errors.Is(err, client.ErrInvalidArgument) {
			t.Fatalf("%v: expected ErrInvalidArgument, but got %v", element.ModelType(), err)
		}
	}
}

func TestAllKinds(t *testing.T) {
	mlp := types.NewMultiLanguageProperty()
	mlp.SetIDShort(new("mlp"))
	mlp.SetValue([]types.ILangStringTextType{
		types.NewLangStringTextType("en", "hi"),
		types.NewLangStringTextType("de", "hallo"),
	})

	aRange := types.NewRange(types.DataTypeDefXSDInt)
	aRange.SetIDShort(new("range"))
	aRange.SetMin(new("1"))
	aRange.SetMax(new("5"))

	rangeMin := types.NewRange(types.DataTypeDefXSDInt)
	rangeMin.SetIDShort(new("rangeMin"))
	rangeMin.SetMin(new("1"))

	blob := types.NewBlob()
	blob.SetIDShort(new("blob"))
	blob.SetContentType(new("text/plain"))
	blob.SetValue([]byte("hi"))

	blobWithoutValue := types.NewBlob()
	blobWithoutValue.SetIDShort(new("blobWithoutValue"))
	blobWithoutValue.SetContentType(new("text/plain"))

	file := types.NewFile()
	file.SetIDShort(new("file"))
	file.SetContentType(new("text/plain"))

	referenceElement := types.NewReferenceElement()
	referenceElement.SetIDShort(new("reference"))
	referenceElement.SetValue(reference("urn:a"))

	noReference := types.NewReferenceElement()
	noReference.SetIDShort(new("noReference"))

	relationship := types.NewRelationshipElement()
	relationship.SetIDShort(new("relationship"))
	relationship.SetFirst(reference("urn:a"))
	relationship.SetSecond(reference("urn:a"))

	annotated := types.NewAnnotatedRelationshipElement()
	annotated.SetIDShort(new("annotated"))
	annotated.SetFirst(reference("urn:a"))
	annotated.SetSecond(reference("urn:a"))
	annotated.SetAnnotations([]types.IDataElement{property(new("7"), types.DataTypeDefXSDInt, new("note"))})

	entity := types.NewEntity()
	entity.SetIDShort(new("entity"))
	entity.SetEntityType(new(types.EntityTypeSelfManagedEntity))
	entity.SetGlobalAssetID(new("urn:asset"))
	entity.SetSpecificAssetIDs([]types.ISpecificAssetID{types.NewSpecificAssetID("serial", "42")})
	entity.SetStatements([]types.ISubmodelElement{property(new("7"), types.DataTypeDefXSDInt, new("statement"))})

	event := types.NewBasicEventElement(reference("urn:a"), types.DirectionOutput, types.StateOfEventOn)
	event.SetIDShort(new("event"))

	operation := types.NewOperation()
	operation.SetIDShort(new("operation"))

	capability := types.NewCapability()
	capability.SetIDShort(new("capability"))

	empty := types.NewSubmodelElementCollection()
	empty.SetIDShort(new("empty"))

	motor := types.NewSubmodelElementCollection()
	motor.SetIDShort(new("motor"))
	motor.SetValue([]types.ISubmodelElement{property(new("20"), types.DataTypeDefXSDInt, new("temperature")), empty})

	readings := types.NewSubmodelElementList(types.AASSubmodelElementsProperty)
	readings.SetIDShort(new("readings"))
	readings.SetValueTypeListElement(new(types.DataTypeDefXSDInt))
	readings.SetValue([]types.ISubmodelElement{
		property(new("10"), types.DataTypeDefXSDInt, nil),
		property(nil, types.DataTypeDefXSDInt, nil),
	})

	emptyList := types.NewSubmodelElementList(types.AASSubmodelElementsProperty)
	emptyList.SetIDShort(new("emptyList"))

	submodel := types.NewSubmodel("urn:sm")
	submodel.SetSubmodelElements([]types.ISubmodelElement{
		property(new("1"), types.DataTypeDefXSDInt, new("speed")),
		property(nil, types.DataTypeDefXSDInt, new("novalue")),
		mlp, aRange, rangeMin, blob, blobWithoutValue, file, referenceElement, noReference,
		relationship, annotated, entity, event, operation, capability, motor, readings, emptyList,
	})

	serialized, err := valueonly.Serialize(submodel)
	if err != nil {
		t.Fatal(err)
	}
	got, err := jsonbody.Marshal(serialized, false)
	if err != nil {
		t.Fatal(err)
	}

	// The expected text is json.dumps of the Python client, which also gives
	// the order of the members.
	const ref = `{"type": "ExternalReference", "keys": [{"type": "GlobalReference", "value": "urn:a"}]}`
	expected := `{"speed": 1, "mlp": [{"en": "hi"}, {"de": "hallo"}], "range": {"min": 1, "max": 5}, ` +
		`"rangeMin": {"min": 1}, "blob": {"contentType": "text/plain", "value": "aGk="}, ` +
		`"blobWithoutValue": {"contentType": "text/plain"}, "file": {"contentType": "text/plain"}, ` +
		`"reference": ` + ref + `, "relationship": {"first": ` + ref + `, "second": ` + ref + `}, ` +
		`"annotated": {"first": ` + ref + `, "second": ` + ref + `, "annotations": {"note": 7}}, ` +
		`"entity": {"statements": {"statement": 7}, "entityType": "SelfManagedEntity", ` +
		`"globalAssetId": "urn:asset", "specificAssetIds": [{"name": "serial", "value": "42"}]}, ` +
		`"event": {"observed": ` + ref + `}, "motor": {"temperature": 20, "empty": {}}, ` +
		`"readings": [10, null], "emptyList": []}`
	if string(got) != expected {
		t.Fatalf("expected:\n%s\ngot:\n%s", expected, got)
	}
}

// TestDoublesAreWrittenAsPythonWritesFloats checks the bytes against
// json.dumps(float(value)) of Python, which the Python client writes for an
// xs:double and an xs:float.
func TestDoublesAreWrittenAsPythonWritesFloats(t *testing.T) {
	for _, aCase := range []struct{ value, expected string }{
		// NOTE: Generated with json.dumps(float(value)) of Python 3.
		{"0", "0.0"},
		{"5", "5.0"},
		{"-5", "-5.0"},
		{"0.1", "0.1"},
		{"-0.0", "-0.0"},
		{"1.5", "1.5"},
		{"1e3", "1000.0"},
		{"100", "100.0"},
		{"123456789", "123456789.0"},
		{"1e15", "1000000000000000.0"},
		{"9999999999999998", "9999999999999998.0"},
		{"1e16", "1e+16"},
		{"1.5e16", "1.5e+16"},
		{"9007199254740991", "9007199254740991.0"},
		{"9007199254740992", "9007199254740992.0"},
		{"9007199254740993", "9007199254740992.0"},
		{"18446744073709551615", "1.8446744073709552e+19"},
		{"1e22", "1e+22"},
		{"1e100", "1e+100"},
		{"-1e100", "-1e+100"},
		{"1.7976931348623157e308", "1.7976931348623157e+308"},
		{"5e-324", "5e-324"},
		{"2.2250738585072014e-308", "2.2250738585072014e-308"},
		{"1e-4", "0.0001"},
		{"1.5e-4", "0.00015"},
		{"1e-5", "1e-05"},
		{"1.5e-7", "1.5e-07"},
		{"0.30000000000000004", "0.30000000000000004"},
		{"123456.789", "123456.789"},
		{"-123456.789e-10", "-1.23456789e-05"},
		{"3.141592653589793", "3.141592653589793"},
		{"1e21", "1e+21"},
		{"12345678901234567890", "1.2345678901234567e+19"},
	} {
		written(t, aCase.value, types.DataTypeDefXSDDouble, aCase.expected)
	}

	written(t, "5", types.DataTypeDefXSDFloat, "5.0")

	// NOTE: Python writes an xs:decimal without a fraction in its lexical
	// form as an int, and the others as floats.
	for value, expected := range map[string]string{"5": "5", "-0": "0", "5.0": "5.0", "0.5": "0.5"} {
		written(t, value, types.DataTypeDefXSDDecimal, expected)
	}
}

// written asserts the ValueOnly serialization of a property.
func written(t *testing.T, value string, valueType types.DataTypeDefXSD, expected string) {
	t.Helper()
	serialized, err := valueonly.Serialize(property(new(value), valueType, new("p")))
	if err != nil {
		t.Fatalf("%v %q: %v", valueType, value, err)
	}
	if got, err := jsonbody.Marshal(serialized, false); err != nil || string(got) != expected {
		t.Fatalf("%v %q: expected %s, but got %s and %v", valueType, value, expected, got, err)
	}
}
