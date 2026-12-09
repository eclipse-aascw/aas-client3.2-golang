// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package jsonbody_test

import (
	"math"
	"reflect"
	"strings"
	"testing"

	"github.com/eclipse-aascw/aas-client3.2-golang/internal/jsonbody"
	"github.com/eclipse-aascw/aas-core3.2-golang/jsonization"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

func TestMarshalAsPythonDoes(t *testing.T) {
	// The expected texts are json.dumps of Python; "#" stands for a backslash.
	text := string([]rune{0xfc, 0x1f600, 0x2028, 0x7f, 0})
	value := []any{1e-7, 1e300, 0.1, 1e16, 1.5e16, 123456789012345678.0, 2.5, 1e22, 5e-324, text}

	got, err := jsonbody.Marshal(value, true)
	if err != nil {
		t.Fatal(err)
	}
	expected := strings.ReplaceAll(`[1e-07, 1e+300, 0.1, 1e+16, 1.5e+16, 1.2345678901234568e+17, 2.5, 1e+22, 5e-324, `+
		`"#u00fc#ud83d#ude00#u2028#u007f#u0000"]`, "#", `\`)
	if string(got) != expected {
		t.Fatalf("expected:\n%s\ngot:\n%s", expected, got)
	}

	got, err = jsonbody.Marshal([]any{text}, false)
	if err != nil {
		t.Fatal(err)
	}
	if expected := `"` + text[:len(text)-1] + strings.ReplaceAll(`#u0000"`, "#", `\`); string(got) != "["+expected+"]" {
		t.Fatalf("expected %q, but got %q", expected, got)
	}
}

func TestIntegralFloatsAreWrittenAsIntegers(t *testing.T) {
	for value, expected := range map[float64]string{0: "0", 5: "5", -5: "-5", 1e15: "1000000000000000"} {
		if got, err := jsonbody.FormatFloat(value); err != nil || got != expected {
			t.Fatalf("%v: expected %q, but got %q and %v", value, expected, got, err)
		}
	}
}

func TestNonFiniteFloatsAreRefused(t *testing.T) {
	for _, value := range []float64{math.NaN(), math.Inf(1), math.Inf(-1)} {
		if _, err := jsonbody.Marshal([]any{value}, false); err == nil {
			t.Fatalf("%v: expected an error", value)
		}
	}
}

func TestKeysInTheOrderOfAASCore(t *testing.T) {
	property := types.NewProperty(types.DataTypeDefXSDDouble)
	property.SetIDShort(new("speed"))
	property.SetValue(new("1.5"))

	jsonable, err := jsonization.ToJsonable(property)
	if err != nil {
		t.Fatal(err)
	}
	got, err := jsonbody.Marshal(jsonable, false)
	if err != nil {
		t.Fatal(err)
	}
	expected := `{"idShort": "speed", "valueType": "xs:double", "value": "1.5", "modelType": "Property"}`
	if string(got) != expected {
		t.Fatalf("expected:\n%s\ngot:\n%s", expected, got)
	}

	// The keys of a plain map without a known class are sorted.
	got, err = jsonbody.Marshal(map[string]any{"b": 1, "a": 2}, false)
	if err != nil || string(got) != `{"a": 2, "b": 1}` {
		t.Fatalf("unexpected %s and %v", got, err)
	}
}

func TestUnmarshal(t *testing.T) {
	got, err := jsonbody.Unmarshal([]byte(`{"a": [1, 2.5, 9007199254740991]}`))
	if err != nil {
		t.Fatal(err)
	}
	items := got.(map[string]any)["a"].([]any)
	if items[0] != 1.0 || items[1] != 2.5 || items[2] != 9007199254740991.0 {
		t.Fatalf("unexpected numbers: %#v", items)
	}

	for _, data := range []string{
		"9007199254740992",
		"-9007199254740992",
		`{} {}`,
		"\"\xff\"",
		"NaN",
		"",
	} {
		if _, err := jsonbody.Unmarshal([]byte(data)); err == nil {
			t.Fatalf("%q: expected an error", data)
		}
	}
}

func TestIDsFromJsonable(t *testing.T) {
	page, err := jsonbody.IDsFromJsonable(map[string]any{
		"paging_metadata": map[string]any{"cursor": "next"},
		"result":          []any{"urn:a"},
	})
	if err != nil || *page.PagingMetadata().Cursor() != "next" || page.Result()[0] != "urn:a" {
		t.Fatalf("unexpected %v and %v", page, err)
	}

	for _, jsonable := range []any{
		nil,
		[]any{},
		map[string]any{"paging_metadata": map[string]any{}, "result": []any{1.0}},
		// NOTE: AdaptPage leaves a misspelled result, which must not give an
		// empty page.
		map[string]any{"paging_metadata": map[string]any{}, "results": []any{"urn:a"}},
	} {
		if _, err := jsonbody.IDsFromJsonable(jsonable); err == nil {
			t.Fatalf("%v: expected an error", jsonable)
		}
	}
}

func TestAdaptPageDropsThePropertiesOfTheServers(t *testing.T) {
	jsonable, err := jsonbody.Unmarshal([]byte(
		`{"paging_metadata": {"cursor": "c1", "totalCount": 42}, "result": [], "total": 1}`,
	))
	if err != nil {
		t.Fatal(err)
	}
	if err := jsonbody.AdaptPage(jsonable); err != nil {
		t.Fatal(err)
	}

	expected := map[string]any{"paging_metadata": map[string]any{"cursor": "c1"}, "result": []any{}}
	if !reflect.DeepEqual(jsonable, expected) {
		t.Fatalf("expected %v, but got %v", expected, jsonable)
	}

	// NOTE: Everything which is not a page is left to the de-serialization,
	// also a misspelled "results", which would otherwise give an empty page.
	misspelled := map[string]any{"paging_metadata": map[string]any{}, "results": []any{}}
	if err := jsonbody.AdaptPage(misspelled); err != nil || !hasKey(misspelled, "results") {
		t.Fatalf("expected the misspelled results to be kept, but got %v and %v", misspelled, err)
	}
	for _, other := range []any{nil, []any{}, "page", map[string]any{"paging_metadata": "x"}} {
		if err := jsonbody.AdaptPage(other); err != nil {
			t.Fatalf("%v: unexpected %v", other, err)
		}
	}
}
