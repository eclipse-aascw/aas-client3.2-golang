// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package jsonbody

import (
	"bytes"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
)

// Member is a member of an [Object].
type Member struct {
	Key   string
	Value any
}

// Object is a JSON object whose members keep their order, such as the
// ValueOnly serialization, whose members follow the order of the elements.
type Object []Member

// Marshal writes the JSON-able value the same as json.dumps of Python with
// the default separators does, so that both clients send the same bytes:
//
//   - the members are separated by ", ", and the keys from the values by ": ",
//   - the members of a map of aas-core3.2 are ordered as aas-core3.2 writes
//     them, the members of an [Object] keep their order, and the other maps
//     are ordered by their keys,
//   - a float64 which is integral and in the range of the safe integers is
//     written without a fraction (5, not 5.0), as Python writes an int, and
//     the other float64 values and every [Float] as Python writes a float
//     (see [FormatFloat] and [ReprFloat]), and
//   - if ensureASCII is set, all the characters beyond ASCII are escaped,
//     as json.dumps does by default.
//
// The value is a nil, a bool, a float64, a [Float], an int64, an int, a
// string, an []any, a map[string]any or an [Object], as jsonization of
// aas-core3.2 gives them. The numbers which JSON can not represent are refused.
func Marshal(value any, ensureASCII bool) ([]byte, error) {
	var buffer bytes.Buffer
	if err := write(&buffer, value, ensureASCII); err != nil {
		return nil, err
	}
	return buffer.Bytes(), nil
}

func write(buffer *bytes.Buffer, value any, ensureASCII bool) error {
	switch casted := value.(type) {
	case nil:
		buffer.WriteString("null")

	case bool:
		buffer.WriteString(strconv.FormatBool(casted))

	case string:
		writeString(buffer, casted, ensureASCII)

	case int:
		buffer.WriteString(strconv.Itoa(casted))

	case int64:
		buffer.WriteString(strconv.FormatInt(casted, 10))

	case float64:
		text, err := FormatFloat(casted)
		if err != nil {
			return err
		}
		buffer.WriteString(text)

	case Float:
		if math.IsNaN(float64(casted)) || math.IsInf(float64(casted), 0) {
			return fmt.Errorf("the number %v can not be represented in JSON", casted)
		}
		buffer.WriteString(ReprFloat(float64(casted)))

	case []any:
		buffer.WriteByte('[')
		for i, item := range casted {
			if i > 0 {
				buffer.WriteString(", ")
			}
			if err := write(buffer, item, ensureASCII); err != nil {
				return err
			}
		}
		buffer.WriteByte(']')

	case Object:
		buffer.WriteByte('{')
		for i, member := range casted {
			if i > 0 {
				buffer.WriteString(", ")
			}
			writeString(buffer, member.Key, ensureASCII)
			buffer.WriteString(": ")
			if err := write(buffer, member.Value, ensureASCII); err != nil {
				return err
			}
		}
		buffer.WriteByte('}')

	case map[string]any:
		keys := orderKeys(casted)
		object := make(Object, len(keys))
		for i, key := range keys {
			object[i] = Member{Key: key, Value: casted[key]}
		}
		return write(buffer, object, ensureASCII)

	default:
		return fmt.Errorf("expected a JSON-able value, but got: %T", value)
	}

	return nil
}

// Float is a number which Python holds as a float, so that [Marshal] writes
// it as repr of Python does, with a fraction also if it is integral (5.0,
// 1e+16): the ValueOnly serialization of an xs:double, an xs:float and an
// xs:decimal with a fraction, which the Python client writes this way.
type Float float64

// FormatFloat writes value as a JSON number: an integral number in the range
// of the safe integers without a fraction, and the others as repr of Python
// does.
//
// The float64 values are the numbers which [Unmarshal] and jsonization of
// aas-core3.2 give for every JSON number, also for an integer, which Python
// holds as an int; hence the integral ones are written without a fraction.
// A number which Python holds as a float is a [Float]. An integral number
// beyond 2^53 - 1, such as 9007199254740992.0, keeps its fraction, since
// Part 1 and [Unmarshal] refuse such integers.
func FormatFloat(value float64) (string, error) {
	if math.IsNaN(value) || math.IsInf(value, 0) {
		return "", fmt.Errorf("the number %v can not be represented in JSON", value)
	}

	if value == math.Trunc(value) && math.Abs(value) <= maxSafeInteger {
		return strconv.FormatInt(int64(value), 10), nil
	}

	return ReprFloat(value), nil
}

// ReprFloat writes the finite value as repr of Python does: the shortest
// digits which give back the same float64, in the fixed notation with at
// least one fractional digit if the exponent is between -4 and 15, and in the
// scientific one otherwise, such as 1.0, 1e-05 and 1e+16.
func ReprFloat(value float64) string {
	scientific := strconv.FormatFloat(value, 'e', -1, 64)
	mantissa, exponentText, _ := strings.Cut(scientific, "e")
	exponent, _ := strconv.Atoi(exponentText)

	if exponent >= -4 && exponent < 16 {
		fixed := strconv.FormatFloat(value, 'f', -1, 64)
		if !strings.Contains(fixed, ".") {
			fixed += ".0"
		}
		return fixed
	}

	sign := "+"
	if exponent < 0 {
		sign = "-"
		exponent = -exponent
	}
	return fmt.Sprintf("%se%s%02d", mantissa, sign, exponent)
}

// writeString writes text as a JSON string as json.dumps of Python does.
func writeString(buffer *bytes.Buffer, text string, ensureASCII bool) {
	buffer.WriteByte('"')
	for _, character := range text {
		switch character {
		case '"':
			buffer.WriteString(`\"`)
		case '\\':
			buffer.WriteString(`\\`)
		case '\n':
			buffer.WriteString(`\n`)
		case '\r':
			buffer.WriteString(`\r`)
		case '\t':
			buffer.WriteString(`\t`)
		case '\b':
			buffer.WriteString(`\b`)
		case '\f':
			buffer.WriteString(`\f`)
		default:
			switch {
			case character < 0x20:
				fmt.Fprintf(buffer, `\u%04x`, character)
			case ensureASCII && character > 0x7e:
				if character > 0xffff {
					high, low := utf16Surrogates(character)
					fmt.Fprintf(buffer, `\u%04x\u%04x`, high, low)
				} else {
					fmt.Fprintf(buffer, `\u%04x`, character)
				}
			default:
				buffer.WriteRune(character)
			}
		}
	}
	buffer.WriteByte('"')
}

func utf16Surrogates(character rune) (rune, rune) {
	character -= 0x10000
	return 0xd800 + (character>>10)&0x3ff, 0xdc00 + character&0x3ff
}

// orderKeys orders the keys of a map as aas-core3.2 writes them (see
// keyorder.go). The keys which the order does not know come last, sorted.
func orderKeys(m map[string]any) []string {
	keys := make([]string, 0, len(m))
	for key := range m {
		keys = append(keys, key)
	}
	slices.Sort(keys)

	var order []string
	if _, ok := m["modelType"]; ok {
		order = modelTypeKeyOrder
	} else {
		for _, candidate := range classKeyOrders {
			if containsAll(candidate, keys) {
				order = candidate
				break
			}
		}
	}

	if order == nil {
		return keys
	}

	rank := func(key string) int {
		if index := slices.Index(order, key); index >= 0 {
			return index
		}
		return len(order)
	}
	slices.SortStableFunc(keys, func(a, b string) int {
		return rank(a) - rank(b)
	})
	return keys
}

func containsAll(candidate []string, keys []string) bool {
	for _, key := range keys {
		if !slices.Contains(candidate, key) {
			return false
		}
	}
	return true
}
