// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package jsonbody_test

import (
	"bytes"
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/eclipse-aascw/aas-client3.2-golang/internal/golden"
	"github.com/eclipse-aascw/aas-client3.2-golang/internal/jsonbody"
	"github.com/eclipse-aascw/aas-core3.2-golang/jsonization"
)

// pageSeeds are pages as the servers give them, from the unit tests.
var pageSeeds = []string{
	`{"paging_metadata": {"cursor": "c1", "totalCount": 42}, "result": [], "total": 1}`,
	`{"paging_metadata": {}, "result": {"speed": 1.5, "readings": [10, null], "active": true}}`,
	`{"paging_metadata": {}, "result": [{"speed": 1.5}, {"readings": [10, null]}]}`,
	`{"paging_metadata": {}, "result": {"a": 1, "a": 2, "b": {"c": []}}}`,
	`{"paging_metadata": {"cursor": "next"}, "result": ["urn:a", "urn:b"]}`,
	`{"result": {"\u00fc": 1, "x\"y": null}, "paging_metadata": "x"}`,
	`{"a": [1, 2.5, 9007199254740991]}`,
	`[1e-7, 1e300, 0.1, 1e16, 1.5e16, 123456789012345678.0, 2.5, 1e22, 5e-324, -0.0]`,
	`"\u00fc\ud83d\ude00\u2028\u007f\u0000\ud800"`,
	`9007199254740992`,
	`{} {}`,
	"\"\xff\"",
}

// addGoldenBodies adds the JSON bodies of the golden requests and the JSON
// files of testdata/ to the seed corpus.
func addGoldenBodies(f *testing.F) {
	root := golden.TestDataDir(f)
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		if strings.Contains(path, "openapi") {
			return nil
		}

		content, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		switch {
		case strings.HasSuffix(path, ".json"):
			f.Add(content)
		case filepath.Base(path) == "request.txt":
			if _, body, ok := bytes.Cut(content, []byte("\n\n")); ok && len(body) > 0 {
				f.Add(body)
			}
		}
		return nil
	})
	if err != nil {
		f.Fatal(err)
	}
}

func addSeeds(f *testing.F) {
	for _, seed := range pageSeeds {
		f.Add([]byte(seed))
	}
	addGoldenBodies(f)
}

// FuzzUnmarshalMarshal checks that what Unmarshal accepts, Marshal writes as
// valid JSON which Unmarshal parses back to the same value, and that writing
// it again gives the same bytes.
func FuzzUnmarshalMarshal(f *testing.F) {
	addSeeds(f)

	f.Fuzz(func(t *testing.T, data []byte) {
		value, err := jsonbody.Unmarshal(data)
		if err != nil {
			return
		}

		for _, ensureASCII := range []bool{false, true} {
			written, err := jsonbody.Marshal(value, ensureASCII)
			if err != nil {
				t.Fatalf("Marshal refused what Unmarshal gave: %v", err)
			}
			if !json.Valid(written) {
				t.Fatalf("Marshal wrote invalid JSON: %q", written)
			}
			if ensureASCII && bytes.ContainsFunc(written, func(r rune) bool { return r > 0x7e }) {
				t.Fatalf("Marshal with ensureASCII wrote beyond ASCII: %q", written)
			}

			again, err := jsonbody.Unmarshal(written)
			if err != nil {
				t.Fatalf("Unmarshal refused what Marshal wrote, %q: %v", written, err)
			}
			if !reflect.DeepEqual(value, again) {
				t.Fatalf("the round trip changed the value:\n%#v\n%#v", value, again)
			}

			rewritten, err := jsonbody.Marshal(again, ensureASCII)
			if err != nil || !bytes.Equal(written, rewritten) {
				t.Fatalf("Marshal is not stable:\n%q\n%q (%v)", written, rewritten, err)
			}
		}
	})
}

// FuzzMarshalString checks that every string is written as a JSON string
// which gives the same text back, with the invalid UTF-8 replaced by U+FFFD.
func FuzzMarshalString(f *testing.F) {
	for _, seed := range []string{"", "x", "\u00fc\U0001f600\u2028\x7f\x00", "\"\\\n\r\t\b\f", "\xff\xfe", "\xed\xa0\x80"} {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, text string) {
		expected := string([]rune(text))
		for _, ensureASCII := range []bool{false, true} {
			written, err := jsonbody.Marshal(text, ensureASCII)
			if err != nil {
				t.Fatal(err)
			}

			var got string
			if err := json.Unmarshal(written, &got); err != nil {
				t.Fatalf("%q: %v", written, err)
			}
			if got != expected {
				t.Fatalf("expected %q, but got %q from %q", expected, got, written)
			}
			if !utf8.Valid(written) {
				t.Fatalf("invalid UTF-8: %q", written)
			}
		}
	})
}

// FuzzAdaptPage checks that AdaptPage keeps only paging_metadata with its
// cursor and the result, unchanged, of an object with a result, and leaves
// everything else as it is.
func FuzzAdaptPage(f *testing.F) {
	addSeeds(f)

	f.Fuzz(func(t *testing.T, data []byte) {
		jsonable, err := jsonbody.Unmarshal(data)
		if err != nil {
			return
		}
		original, _ := jsonbody.Unmarshal(data)

		if err := jsonbody.AdaptPage(jsonable); err != nil {
			t.Fatal(err)
		}

		object, ok := jsonable.(map[string]any)
		if !ok {
			if !reflect.DeepEqual(jsonable, original) {
				t.Fatalf("a value which is no page was changed: %#v", jsonable)
			}
			return
		}

		originalObject := original.(map[string]any)
		_, hasResult := originalObject["result"]
		if !hasResult && len(object) != len(originalObject) {
			t.Fatalf("a property of an object without result was dropped: %#v", object)
		}
		for key, value := range object {
			if hasResult && key != "paging_metadata" && key != "result" {
				t.Fatalf("the property %q was kept", key)
			}
			if !hasResult && key != "paging_metadata" && !reflect.DeepEqual(value, originalObject[key]) {
				t.Fatalf("the property %q of an object without result was changed", key)
			}
			if key == "result" && !reflect.DeepEqual(value, originalObject[key]) {
				t.Fatalf("the result was changed: %#v", value)
			}
		}
		for _, key := range []string{"paging_metadata", "result"} {
			if hasKey(originalObject, key) != hasKey(object, key) {
				t.Fatalf("the property %q was dropped", key)
			}
		}

		if metadata, ok := object["paging_metadata"].(map[string]any); ok {
			for key, value := range metadata {
				if key != "cursor" || !reflect.DeepEqual(value, originalObject["paging_metadata"].(map[string]any)[key]) {
					t.Fatalf("the paging metadata kept %q: %#v", key, value)
				}
			}
		} else if !reflect.DeepEqual(object["paging_metadata"], originalObject["paging_metadata"]) {
			t.Fatalf("paging metadata which is no object was changed: %#v", object["paging_metadata"])
		}

		// The de-serialization must not panic on whatever the servers send.
		_, _ = jsonization.GetSubmodelsResultFromJsonable(jsonable)
		_, _ = jsonbody.IDsFromJsonable(jsonable)
	})
}

func hasKey(object map[string]any, key string) bool {
	_, ok := object[key]
	return ok
}

// FuzzElementValuePageAdapter checks that a result given as an object becomes
// an array of objects with a single key each, with the same keys and values
// as the object, in the order of their first occurrence in the body.
func FuzzElementValuePageAdapter(f *testing.F) {
	addSeeds(f)

	f.Fuzz(func(t *testing.T, data []byte) {
		jsonable, err := jsonbody.Unmarshal(data)
		if err != nil {
			return
		}
		original, _ := jsonbody.Unmarshal(data)

		if err := jsonbody.ElementValuePageAdapter(data)(jsonable); err != nil {
			t.Fatalf("the adaptation of valid JSON failed: %v", err)
		}

		object, ok := jsonable.(map[string]any)
		if !ok {
			if !reflect.DeepEqual(jsonable, original) {
				t.Fatalf("a value which is no page was changed: %#v", jsonable)
			}
			return
		}

		originalResult, ok := original.(map[string]any)["result"].(map[string]any)
		if !ok {
			if !reflect.DeepEqual(object["result"], original.(map[string]any)["result"]) {
				t.Fatalf("a result which is no object was changed: %#v", object["result"])
			}
			return
		}

		items, ok := object["result"].([]any)
		if !ok {
			t.Fatalf("expected the result as an array, but got %#v", object["result"])
		}
		if len(items) != len(originalResult) {
			t.Fatalf("expected %d items, but got %d", len(originalResult), len(items))
		}

		var keys []string
		for _, item := range items {
			member, ok := item.(map[string]any)
			if !ok || len(member) != 1 {
				t.Fatalf("expected an object with a single key, but got %#v", item)
			}
			for key, value := range member {
				expected, ok := originalResult[key]
				if !ok || !reflect.DeepEqual(value, expected) {
					t.Fatalf("the item %q: expected %#v, but got %#v", key, expected, value)
				}
				keys = append(keys, key)
			}
		}

		if expected := firstOccurrences(t, data); !reflect.DeepEqual(keys, expected) {
			t.Fatalf("expected the keys in the order %q, but got %q", expected, keys)
		}

		_, _ = jsonization.GetSubmodelElementsValueResultFromJsonable(jsonable)
	})
}

// firstOccurrences gives the distinct keys of the last member "result" of
// the top-level object, in the order of their first occurrence.
func firstOccurrences(t *testing.T, data []byte) []string {
	var page map[string]json.RawMessage
	if err := json.Unmarshal(data, &page); err != nil {
		t.Fatal(err)
	}

	decoder := json.NewDecoder(bytes.NewReader(page["result"]))
	seen := map[string]bool{}
	var keys []string
	depth := 0
	expectKey := false
	for {
		token, err := decoder.Token()
		if err != nil {
			break
		}
		switch casted := token.(type) {
		case json.Delim:
			switch casted {
			case '{', '[':
				depth++
				expectKey = depth == 1 && casted == '{'
			case '}', ']':
				depth--
				expectKey = depth == 1
			}
			continue
		case string:
			if depth == 1 && expectKey {
				if !seen[casted] {
					seen[casted] = true
					keys = append(keys, casted)
				}
				expectKey = false
				continue
			}
		}
		if depth == 1 {
			expectKey = true
		}
	}
	return keys
}
