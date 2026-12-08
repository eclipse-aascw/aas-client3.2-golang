// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

// Package valueonly serializes the submodels and the submodel elements in the
// ValueOnly format of Part 1, which keeps only the values of the elements.
//
// The rules are those of the Python client, which follow Part 1 (the prose,
// the mapping of the XSD types to JSON and the examples), the OpenAPI of
// Part 2, and Eclipse BaSyx Go components where they are silent:
//
//   - Every submodel element is a member of a JSON object keyed by its
//     ID-short. A submodel and a single submodel element are serialized on
//     their own, without the ID-short.
//   - The elements without a value are left out, except in a submodel element
//     list, where they are null so that the indices stay the same. A single
//     element without a value is null.
//   - A collection without children is {}, and a list without items is [].
//   - The value of a property and the bounds of a range follow their value
//     type: xs:boolean gives a boolean (also from "1" and "0"), the numeric
//     types give numbers, and everything else gives strings. The integers
//     and the xs:decimals without a fraction in their lexical form are
//     written without one; the other numbers keep a fraction also if they
//     are integral (5.0), as the Python client writes its floats.
//   - A multi-language property is an array of objects with a single member,
//     [{"en": "..."}, ...].
//   - A reference element, the first and the second of a relationship and
//     the observed of a basic event element are the references in their
//     normal serialization.
//   - The annotations of an annotated relationship element and the statements
//     of an entity are JSON objects keyed by the ID-shorts.
//   - The specific asset IDs of an entity are in their normal serialization.
//   - Operations and capabilities are not serialized.
//
// The specific asset IDs keep the normal form, with name, value and the
// optional attributes, as the prose of Part 1 says. The OpenAPI of Part 2 and
// the JSON schema of Part 1 give an object with a single member instead,
// {"name": "value"}, which drops the other attributes. Eclipse BaSyx Go
// components v1.1.5 produce and accept only the normal form, so the client
// keeps it.
package valueonly

import (
	"context"
	"encoding/base64"
	"fmt"
	"math"
	"math/big"
	"net/http"
	"regexp"
	"strconv"

	"github.com/eclipse-aascw/aas-client3.2-golang/internal/exchange"
	"github.com/eclipse-aascw/aas-client3.2-golang/internal/jsonbody"
	"github.com/eclipse-aascw/aas-core3.2-golang/jsonization"
	"github.com/eclipse-aascw/aas-core3.2-golang/stringification"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
	"github.com/eclipse-aascw/aas-core3.2-golang/verification"
)

// maxSafeInteger is the largest integer which a float64 represents exactly,
// 2^53 - 1, which is also the limit of Part 1 for the ValueOnly format.
const maxSafeInteger = 1<<53 - 1

// integralDecimal is the lexical form of an xs:decimal without a fraction.
var integralDecimal = regexp.MustCompile(`^[+-]?[0-9]+$`)

// noValue marks a submodel element without a value.
type noValue struct{}

// Serialize serializes the submodel or the submodel element in the ValueOnly
// format, as a JSON-able value for jsonbody.Marshal.
//
// An operation or a capability, which have no ValueOnly serialization, and
// a value which is not valid for its type or can not be represented in JSON
// (such as an xs:double of INF) give an error matching
// client.ErrInvalidArgument.
func Serialize(instance types.IClass) (any, error) {
	var value any
	var err error

	if instance == nil {
		return nil, exchange.InvalidArgument("expected a submodel or a submodel element, but got nil")
	}

	switch {
	case instance.ModelType() == types.ModelTypeSubmodel:
		value, err = objectOf(instance.(types.ISubmodel).SubmodelElements())

	case types.IsSubmodelElement(instance):
		casted := instance.(types.ISubmodelElement)
		if isWithoutValueOnly(casted) {
			return nil, exchange.InvalidArgument(
				"Part 1 excludes the %s from the ValueOnly serialization",
				modelTypeName(casted),
			)
		}

		value, err = valueOf(casted)
		if _, ok := value.(noValue); ok {
			value = nil
		}

	default:
		return nil, exchange.InvalidArgument(
			"expected a submodel or a submodel element, but got: %T", instance,
		)
	}

	if err != nil {
		return nil, exchange.InvalidArgument("the ValueOnly serialization is not possible: %v", err)
	}
	return value, nil
}

// NewRequest builds a request which sends the instance in the ValueOnly
// format.
func NewRequest(
	ctx context.Context, method string, url string, instance types.IClass,
) (*http.Request, error) {
	value, err := Serialize(instance)
	if err != nil {
		return nil, err
	}

	body, err := jsonbody.Marshal(value, false)
	if err != nil {
		return nil, exchange.InvalidArgument("the ValueOnly serialization is not possible: %v", err)
	}

	return jsonbody.NewRequest(ctx, method, url, body)
}

func isWithoutValueOnly(element types.ISubmodelElement) bool {
	switch element.ModelType() {
	case types.ModelTypeOperation, types.ModelTypeCapability:
		return true
	default:
		return false
	}
}

func modelTypeName(instance types.IClass) string {
	jsonable, err := jsonization.ToJsonable(instance)
	if err == nil {
		if name, ok := jsonable["modelType"].(string); ok {
			return name
		}
	}
	return fmt.Sprintf("%T", instance)
}

// primitive converts the value of a property or the bound of a range to
// JSON according to its value type.
func primitive(value string, valueType types.DataTypeDefXSD) (any, error) {
	switch valueType {
	case types.DataTypeDefXSDBoolean:
		switch value {
		case "true", "1":
			return true, nil
		case "false", "0":
			return false, nil
		default:
			return nil, fmt.Errorf("expected a valid xs:boolean, but got: %q", value)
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
		if err := checkLexical(value, valueType); err != nil {
			return nil, err
		}
		return integer(value)

	case types.DataTypeDefXSDDecimal,
		types.DataTypeDefXSDDouble,
		types.DataTypeDefXSDFloat:
		if err := checkLexical(value, valueType); err != nil {
			return nil, err
		}

		// NOTE: JSON does not distinguish 5 from 5.0. We nevertheless write
		// the integral decimals as integers, so that also the servers which
		// read the numbers by their lexical form accept them.
		if valueType == types.DataTypeDefXSDDecimal && integralDecimal.MatchString(value) {
			return integer(value)
		}

		number, err := strconv.ParseFloat(value, 64)
		if err != nil || math.IsInf(number, 0) || math.IsNaN(number) {
			return nil, fmt.Errorf("expected a finite number in JSON, but got: %q", value)
		}

		// NOTE: An xs:decimal has an arbitrary precision. We refuse it if the
		// number written to JSON would have another value, as we refuse the
		// integers beyond the safe range, instead of rounding it silently.
		if valueType == types.DataTypeDefXSDDecimal && !sameDecimal(value, number) {
			return nil, fmt.Errorf(
				"expected an xs:decimal which a JSON number represents exactly, but got: %q",
				value,
			)
		}
		// NOTE: Python holds the number as a float, and writes it with
		// a fraction also if it is integral, such as 5.0.
		return jsonbody.Float(number), nil

	default:
		return value, nil
	}
}

// checkLexical refuses a number which is not valid for its type, since
// strconv is more lenient than XSD: it reads 0x1p4 and 1e3 as an xs:decimal,
// and 200 as an xs:byte.
func checkLexical(value string, valueType types.DataTypeDefXSD) error {
	if !verification.ValueConsistentWithXSDType(value, valueType) {
		name, _ := stringification.DataTypeDefXSDToString(valueType)
		return fmt.Errorf("expected a valid %s, but got: %q", name, value)
	}
	return nil
}

// sameDecimal tells whether number, as written to JSON, has the value of the
// decimal text.
func sameDecimal(text string, number float64) bool {
	written := jsonbody.ReprFloat(number)
	expected, ok := new(big.Rat).SetString(text)
	if !ok {
		return false
	}
	got, ok := new(big.Rat).SetString(written)
	return ok && expected.Cmp(got) == 0
}

func integer(value string) (any, error) {
	number, err := strconv.ParseInt(value, 10, 64)
	if err != nil || number > maxSafeInteger || number < -maxSafeInteger {
		return nil, fmt.Errorf(
			"expected an integer in the range of the safe integers "+
				"[-(2^53 - 1), 2^53 - 1], but got: %q", value,
		)
	}
	return number, nil
}

// objectOf serializes the elements as a JSON object keyed by their ID-shorts.
func objectOf[T types.ISubmodelElement](elements []T) (jsonbody.Object, error) {
	object := jsonbody.Object{}
	for _, element := range elements {
		value, err := valueOf(element)
		if err != nil {
			return nil, err
		}
		if _, ok := value.(noValue); ok {
			continue
		}

		if element.IDShort() == nil {
			return nil, fmt.Errorf(
				"expected an ID-short of a %s which is not in a submodel element list, "+
					"but got none", modelTypeName(element),
			)
		}
		object = append(object, jsonbody.Member{Key: *element.IDShort(), Value: value})
	}
	return object, nil
}

func reference(aReference types.IReference) (any, error) {
	return jsonization.ToJsonable(aReference)
}

// valueOf serializes the value of the element without its ID-short, or gives
// noValue if it has none.
//
// NOTE: We dispatch on the model types, since the interfaces of aas-core3.2
// overlap: a submodel element list, for example, also implements the
// interface of a collection.
func valueOf(element types.ISubmodelElement) (any, error) {
	switch element.ModelType() {
	case types.ModelTypeProperty:
		casted := element.(types.IProperty)
		if casted.Value() == nil {
			return noValue{}, nil
		}
		return primitive(*casted.Value(), casted.ValueType())

	case types.ModelTypeMultiLanguageProperty:
		casted := element.(types.IMultiLanguageProperty)
		if casted.Value() == nil {
			return noValue{}, nil
		}
		items := make([]any, len(casted.Value()))
		for i, langString := range casted.Value() {
			items[i] = jsonbody.Object{{Key: langString.Language(), Value: langString.Text()}}
		}
		return items, nil

	case types.ModelTypeReferenceElement:
		casted := element.(types.IReferenceElement)
		if casted.Value() == nil {
			return noValue{}, nil
		}
		return reference(casted.Value())

	case types.ModelTypeSubmodelElementCollection:
		return objectOf(element.(types.ISubmodelElementCollection).Value())

	case types.ModelTypeSubmodelElementList:
		casted := element.(types.ISubmodelElementList)
		items := make([]any, len(casted.Value()))
		for i, item := range casted.Value() {
			value, err := valueOf(item)
			if err != nil {
				return nil, err
			}
			if _, ok := value.(noValue); ok {
				value = nil
			}
			items[i] = value
		}
		return items, nil

	case types.ModelTypeOperation, types.ModelTypeCapability:
		return noValue{}, nil
	}

	// NOTE: The remaining elements are serialized as JSON objects. We collect
	// their fields which are set, and treat an empty object as no value.
	fields, err := fieldsOf(element)
	if err != nil {
		return nil, err
	}
	if len(fields) == 0 {
		return noValue{}, nil
	}
	return fields, nil
}

// fieldsOf collects the set fields of the element as a JSON object.
func fieldsOf(element types.ISubmodelElement) (jsonbody.Object, error) {
	fields := jsonbody.Object{}
	add := func(key string, value any) {
		fields = append(fields, jsonbody.Member{Key: key, Value: value})
	}

	switch element.ModelType() {
	case types.ModelTypeRange:
		casted := element.(types.IRange)
		for _, bound := range []struct {
			key   string
			value *string
		}{{"min", casted.Min()}, {"max", casted.Max()}} {
			if bound.value == nil {
				continue
			}
			value, err := primitive(*bound.value, casted.ValueType())
			if err != nil {
				return nil, err
			}
			add(bound.key, value)
		}

	case types.ModelTypeBlob:
		casted := element.(types.IBlob)
		if casted.ContentType() != nil {
			add("contentType", *casted.ContentType())
		}
		if casted.Value() != nil {
			add("value", base64.StdEncoding.EncodeToString(casted.Value()))
		}

	case types.ModelTypeFile:
		casted := element.(types.IFile)
		if casted.ContentType() != nil {
			add("contentType", *casted.ContentType())
		}
		if casted.Value() != nil {
			add("value", *casted.Value())
		}

	case types.ModelTypeRelationshipElement, types.ModelTypeAnnotatedRelationshipElement:
		casted := element.(types.IRelationshipElement)
		for _, side := range []struct {
			key   string
			value types.IReference
		}{{"first", casted.First()}, {"second", casted.Second()}} {
			if side.value == nil {
				continue
			}
			value, err := reference(side.value)
			if err != nil {
				return nil, err
			}
			add(side.key, value)
		}

		if element.ModelType() == types.ModelTypeAnnotatedRelationshipElement &&
			element.(types.IAnnotatedRelationshipElement).Annotations() != nil {
			annotated := element.(types.IAnnotatedRelationshipElement)
			annotations, err := objectOf(annotated.Annotations())
			if err != nil {
				return nil, err
			}
			add("annotations", annotations)
		}

	case types.ModelTypeEntity:
		casted := element.(types.IEntity)
		if casted.Statements() != nil {
			statements, err := objectOf(casted.Statements())
			if err != nil {
				return nil, err
			}
			add("statements", statements)
		}
		if casted.EntityType() != nil {
			entityType, ok := stringification.EntityTypeToString(*casted.EntityType())
			if !ok {
				return nil, fmt.Errorf("unexpected entity type: %d", *casted.EntityType())
			}
			add("entityType", entityType)
		}
		if casted.GlobalAssetID() != nil {
			add("globalAssetId", *casted.GlobalAssetID())
		}
		if casted.SpecificAssetIDs() != nil {
			items := make([]any, len(casted.SpecificAssetIDs()))
			for i, specificAssetID := range casted.SpecificAssetIDs() {
				jsonable, err := jsonization.ToJsonable(specificAssetID)
				if err != nil {
					return nil, err
				}
				items[i] = jsonable
			}
			add("specificAssetIds", items)
		}

	case types.ModelTypeBasicEventElement:
		casted := element.(types.IBasicEventElement)
		if casted.Observed() != nil {
			observed, err := reference(casted.Observed())
			if err != nil {
				return nil, err
			}
			add("observed", observed)
		}

	default:
		return nil, fmt.Errorf("unexpected submodel element: %T", element)
	}

	return fields, nil
}
