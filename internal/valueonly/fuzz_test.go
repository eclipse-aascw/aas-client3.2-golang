// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package valueonly_test

import (
	"encoding/json"
	"errors"
	"math"
	"math/big"
	"regexp"
	"strconv"
	"testing"

	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	"github.com/eclipse-aascw/aas-client3.2-golang/internal/jsonbody"
	"github.com/eclipse-aascw/aas-client3.2-golang/internal/valueonly"
	"github.com/eclipse-aascw/aas-core3.2-golang/stringification"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
	"github.com/eclipse-aascw/aas-core3.2-golang/verification"
)

// dataTypes are all the value types of aas-core3.2.
var dataTypes = func() []types.DataTypeDefXSD {
	var result []types.DataTypeDefXSD
	for i := range 100 {
		if _, ok := stringification.DataTypeDefXSDToString(types.DataTypeDefXSD(i)); ok {
			result = append(result, types.DataTypeDefXSD(i))
		}
	}
	return result
}()

var integerLiteral = regexp.MustCompile(`^-?[0-9]+$`)

// FuzzPropertyValue checks the ValueOnly serialization of a property against
// its value type: the value is refused with ErrInvalidArgument, or it is
// valid for its type and written as the JSON value which the type maps to,
// with the same value.
func FuzzPropertyValue(f *testing.F) {
	for _, seed := range []struct {
		value     string
		valueType types.DataTypeDefXSD
	}{
		{"5", types.DataTypeDefXSDInt},
		{"-0042", types.DataTypeDefXSDLong},
		{"255", types.DataTypeDefXSDUnsignedByte},
		{"10", types.DataTypeDefXSDDecimal},
		{"1.50", types.DataTypeDefXSDDecimal},
		{"1e3", types.DataTypeDefXSDDouble},
		{"1.5", types.DataTypeDefXSDFloat},
		{"true", types.DataTypeDefXSDBoolean},
		{"1", types.DataTypeDefXSDBoolean},
		{"x", types.DataTypeDefXSDString},
		{"2026-01-01T00:00:00Z", types.DataTypeDefXSDDateTime},
		{"9007199254740992", types.DataTypeDefXSDLong},
		{"9007199254740991", types.DataTypeDefXSDLong},
		{"12345678901234567.89", types.DataTypeDefXSDDecimal},
		{"0.30000000000000001", types.DataTypeDefXSDDecimal},
		{"0.30000000000000001", types.DataTypeDefXSDDouble},
		{"123456.789", types.DataTypeDefXSDDecimal},
		{"INF", types.DataTypeDefXSDDouble},
		{"NaN", types.DataTypeDefXSDFloat},
	} {
		f.Add(seed.value, uint8(seed.valueType))
	}

	f.Fuzz(func(t *testing.T, value string, typeIndex uint8) {
		valueType := dataTypes[int(typeIndex)%len(dataTypes)]
		typeName, _ := stringification.DataTypeDefXSDToString(valueType)

		property := types.NewProperty(valueType)
		property.SetIDShort(new("p"))
		property.SetValue(&value)

		got, err := valueonly.Serialize(property)
		if err != nil {
			if !errors.Is(err, client.ErrInvalidArgument) {
				t.Fatalf("expected ErrInvalidArgument, but got %v", err)
			}
			return
		}

		written, err := jsonbody.Marshal(got, false)
		if err != nil || !json.Valid(written) {
			t.Fatalf("%#v can not be written as JSON: %q, %v", got, written, err)
		}
		if integerLiteral.Match(written) {
			if number, ok := new(big.Int).SetString(string(written), 10); !ok ||
				number.CmpAbs(big.NewInt(1<<53-1)) > 0 {
				t.Fatalf("%q: the integer %s is beyond the safe integers", value, written)
			}
		}

		switch valueType {
		case types.DataTypeDefXSDBoolean:
			expected := value == "true" || value == "1"
			if !verification.MatchesXsBoolean(value) || got != expected {
				t.Fatalf("%q: expected %v, but got %#v", value, expected, got)
			}

		case types.DataTypeDefXSDDecimal:
			if !verification.MatchesXsDecimal(value) {
				t.Fatalf("%q is no xs:decimal, but was written as %s", value, written)
			}
			expected, _ := new(big.Rat).SetString(value)
			actual, ok := new(big.Rat).SetString(string(written))
			if !ok || expected.Cmp(actual) != 0 {
				t.Fatalf("%q was written as %s, another number", value, written)
			}

		case types.DataTypeDefXSDDouble, types.DataTypeDefXSDFloat:
			if !verification.ValueConsistentWithXSDType(value, valueType) {
				t.Fatalf("%q is no %s, but was written as %s", value, typeName, written)
			}
			float, ok := got.(jsonbody.Float)
			number := float64(float)
			parsed, err := strconv.ParseFloat(string(written), 64)
			if !ok || err != nil || parsed != number || math.IsInf(number, 0) {
				t.Fatalf("%q: %#v was written as %s", value, got, written)
			}
			if expected, _ := strconv.ParseFloat(value, 64); expected != number {
				t.Fatalf("%q: expected %v, but got %v", value, expected, number)
			}

		case types.DataTypeDefXSDInteger,
			types.DataTypeDefXSDLong,
			types.DataTypeDefXSDInt,
			types.DataTypeDefXSDShort,
			types.DataTypeDefXSDByte,
			types.DataTypeDefXSDNonNegativeInteger,
			types.DataTypeDefXSDPositiveInteger,
			types.DataTypeDefXSDUnsignedLong,
			types.DataTypeDefXSDUnsignedInt,
			types.DataTypeDefXSDUnsignedShort,
			types.DataTypeDefXSDUnsignedByte,
			types.DataTypeDefXSDNonPositiveInteger,
			types.DataTypeDefXSDNegativeInteger:
			if !verification.ValueConsistentWithXSDType(value, valueType) {
				t.Fatalf("%q is no %s, but was written as %s", value, typeName, written)
			}
			expected, _ := new(big.Int).SetString(value, 10)
			if number, ok := got.(int64); !ok || expected.Cmp(big.NewInt(number)) != 0 {
				t.Fatalf("%q: expected %v, but got %#v", value, expected, got)
			}

		default:
			if got != value {
				t.Fatalf("expected the string %q, but got %#v", value, got)
			}
		}
	})
}
