// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package submodelrepository_test

import (
	"encoding/json"
	"errors"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	"github.com/eclipse-aascw/aas-client3.2-golang/internal/golden"
	"github.com/eclipse-aascw/aas-client3.2-golang/submodelrepository"
	aascommon "github.com/eclipse-aascw/aas-core3.2-golang/common"
	"github.com/eclipse-aascw/aas-core3.2-golang/jsonization"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
	"github.com/eclipse-aascw/aas-core3.2-golang/verification"
)

// sentQuery sends the query to a fake server, and gives the decoded body of
// the request.
func sentQuery(t *testing.T, aQuery types.IQuery) any {
	t.Helper()

	server, transport := golden.NewServer(golden.JSON(http.StatusOK, []byte(`{"paging_metadata": {}, "result": []}`)))
	var err error
	if aQuery.Select() != nil {
		_, err = submodelrepository.QuerySubmodelIDs(t.Context(), server, aQuery, nil)
	} else {
		_, err = submodelrepository.QuerySubmodels(t.Context(), server, aQuery, nil)
	}
	if err != nil {
		t.Fatal(err)
	}

	var body any
	if err := json.Unmarshal(transport.Exchanges()[0].Body, &body); err != nil {
		t.Fatal(err)
	}
	return body
}

// TestExamplesOfTheSpecification checks that the client sends the queries of
// the specification unchanged after aas-core3.2 parsed them.
//
// Unlike the Python client, it does not validate them against the JSON
// Schema of the OpenAPI, since the module depends on nothing but the
// standard library and aas-core3.2.
func TestExamplesOfTheSpecification(t *testing.T) {
	paths, err := filepath.Glob(filepath.Join(golden.TestDataDir(t), "query_language", "*.json"))
	if err != nil || len(paths) == 0 {
		t.Fatalf("expected the examples, but got %v and %v", paths, err)
	}

	for _, path := range paths {
		t.Run(filepath.Base(path), func(t *testing.T) {
			data, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			var jsonable any
			if err := json.Unmarshal(data, &jsonable); err != nil {
				t.Fatal(err)
			}

			aQuery, err := jsonization.QueryFromJsonable(jsonable)
			if err != nil {
				t.Fatal(err)
			}
			verification.Verify(aQuery, func(verificationError *verification.VerificationError) bool {
				t.Errorf("unexpected verification error: %v", verificationError)
				return false
			})

			if body := sentQuery(t, aQuery); !reflect.DeepEqual(jsonable, body) {
				t.Fatalf("expected the query sent unchanged:\n%v\ngot:\n%v", jsonable, body)
			}
		})
	}
}

func numberQuery(value float64) *types.Query {
	return types.NewQuery(types.NewLogicalExpressionFromEqualComparison(
		types.NewEqualComparison(aascommon.Tuple2[*types.Value, *types.Value]{
			Item1: types.NewValueFromFieldOperand(types.NewFieldOperand("$sme.speed#value")),
			Item2: types.NewValueFromNumberLiteral(types.NewNumberLiteral(value)),
		}),
	))
}

func TestNonFiniteNumbersAreRefusedBeforeSending(t *testing.T) {
	for _, value := range []float64{math.NaN(), math.Inf(1), math.Inf(-1)} {
		server, transport := golden.NewServer()
		_, err := submodelrepository.QuerySubmodels(t.Context(), server, numberQuery(value), nil)
		if !errors.Is(err, client.ErrInvalidArgument) {
			t.Fatalf("%v: expected ErrInvalidArgument, but got %v", value, err)
		}
		if len(transport.Exchanges()) != 0 {
			t.Fatalf("%v: expected no request", value)
		}
	}
}

func TestNumbersAreSentAsTheyAre(t *testing.T) {
	for _, value := range []float64{0, 5, -5, 42.5, 1e-7, 1e300} {
		body := sentQuery(t, numberQuery(value))
		got := body.(map[string]any)["$condition"].(map[string]any)["$eq"].([]any)[1].(map[string]any)["$numVal"]
		if got != value {
			t.Fatalf("expected %v, but got %v", value, got)
		}
	}
}

// queryKind is one of the two results of QuerySubmodels.
type queryKind struct {
	name       string
	resultType string
	item       any
	otherType  string
	call       func(t *testing.T, server client.Server) (items []any, cursor *string, err error)
}

var submodelItem = map[string]any{"id": "urn:sm", "modelType": "Submodel"}

var queryKinds = []queryKind{
	{
		name:       "QuerySubmodels",
		resultType: "Submodel",
		item:       submodelItem,
		otherType:  "Identifier",
		call: func(t *testing.T, server client.Server) ([]any, *string, error) {
			page, err := submodelrepository.QuerySubmodels(t.Context(), server, exampleQuery(false), nil)
			if err != nil {
				return nil, nil, err
			}
			var items []any
			for _, aSubmodel := range page.Result() {
				items = append(items, map[string]any(golden.Jsonable(t, aSubmodel)))
			}
			return items, page.PagingMetadata().Cursor(), nil
		},
	},
	{
		name:       "QuerySubmodelIDs",
		resultType: "Identifier",
		item:       "urn:sm",
		otherType:  "Submodel",
		call: func(t *testing.T, server client.Server) ([]any, *string, error) {
			page, err := submodelrepository.QuerySubmodelIDs(t.Context(), server, exampleQuery(true), nil)
			if err != nil {
				return nil, nil, err
			}
			var items []any
			for _, id := range page.Result() {
				items = append(items, id)
			}
			return items, page.PagingMetadata().Cursor(), nil
		},
	},
}

func TestQueryResultsWellFormed(t *testing.T) {
	for _, kind := range queryKinds {
		for _, aCase := range []struct {
			name     string
			jsonable map[string]any
			cursor   *string
			count    int
		}{
			{"one item", map[string]any{"paging_metadata": map[string]any{}, "result": []any{kind.item}}, nil, 1},
			{"two items and a cursor", map[string]any{
				"paging_metadata": map[string]any{"cursor": "next"}, "result": []any{kind.item, kind.item},
			}, new("next"), 2},
			{"the result type", map[string]any{
				"paging_metadata": map[string]any{"resultType": kind.resultType}, "result": []any{kind.item},
			}, nil, 1},
			{"an empty result", map[string]any{"paging_metadata": map[string]any{}, "result": []any{}}, nil, 0},
			{"no result", map[string]any{"paging_metadata": map[string]any{}}, nil, 0},
		} {
			t.Run(kind.name+"/"+aCase.name, func(t *testing.T) {
				server, _ := golden.NewServer(golden.RawJSON(t, http.StatusOK, aCase.jsonable))
				items, cursor, err := kind.call(t, server)
				if err != nil {
					t.Fatal(err)
				}
				if !reflect.DeepEqual(aCase.cursor, cursor) || len(items) != aCase.count {
					t.Fatalf("expected the cursor %v and %d items, but got %v and %v", aCase.cursor, aCase.count, cursor, items)
				}
				for _, item := range items {
					if !reflect.DeepEqual(kind.item, item) {
						t.Fatalf("expected the item %v, but got %v", kind.item, item)
					}
				}
			})
		}
	}
}

func TestQueryResultsMalformed(t *testing.T) {
	for _, kind := range queryKinds {
		bodies := map[string]string{
			"empty body":     "",
			"not JSON":       "not json",
			"truncated JSON": `{"paging_metadata": {}, "result": [`,
			"not UTF-8":      "{\"paging_metadata\": {}, \"result\": [\"\xff\"]}",
			"NaN as an item": `{"paging_metadata": {}, "result": [NaN]}`,
			"trailing data":  `{"paging_metadata": {}, "result": []} {}`,
		}
		for name, jsonable := range map[string]any{
			"null":                     nil,
			"an array":                 []any{kind.item},
			"a string":                 "page",
			"a number":                 1,
			"paging metadata null":     map[string]any{"paging_metadata": nil, "result": []any{}},
			"paging metadata an array": map[string]any{"paging_metadata": []any{}, "result": []any{}},
			"paging metadata a string": map[string]any{"paging_metadata": "x", "result": []any{}},
			"cursor a number":          map[string]any{"paging_metadata": map[string]any{"cursor": 1}, "result": []any{}},
			"unknown property in the paging metadata": map[string]any{"paging_metadata": map[string]any{"total": 1}, "result": []any{}},
			"result type at the top level":            map[string]any{"paging_metadata": map[string]any{}, "resultType": kind.resultType, "result": []any{}},
			"unknown property at the top level":       map[string]any{"paging_metadata": map[string]any{}, "result": []any{}, "total": 1},
			"result an object":                        map[string]any{"paging_metadata": map[string]any{}, "result": map[string]any{}},
			"result a string":                         map[string]any{"paging_metadata": map[string]any{}, "result": "x"},
			"result a number":                         map[string]any{"paging_metadata": map[string]any{}, "result": 1},
			"no paging metadata":                      map[string]any{"result": []any{kind.item}},
			"another result type":                     map[string]any{"paging_metadata": map[string]any{"resultType": kind.otherType}, "result": []any{}},
			"a wrong item":                            map[string]any{"paging_metadata": map[string]any{}, "result": []any{kind.item, []any{}}},
		} {
			data, err := json.Marshal(jsonable)
			if err != nil {
				t.Fatal(err)
			}
			bodies[name] = string(data)
		}

		for name, body := range bodies {
			t.Run(kind.name+"/"+name, func(t *testing.T) {
				server, _ := golden.NewServer(golden.JSON(http.StatusOK, []byte(body)))
				_, _, err := kind.call(t, server)
				var unexpected *client.UnexpectedResponseError
				if !errors.As(err, &unexpected) {
					t.Fatalf("expected an UnexpectedResponseError, but got %v", err)
				}
			})
		}
	}
}

func TestQueryResultsOfAnotherContentType(t *testing.T) {
	body := []byte(`{"paging_metadata": {}, "result": []}`)
	for _, kind := range queryKinds {
		for _, header := range []http.Header{
			{"Content-Type": {"text/plain"}},
			{"Content-Type": {"application/problem+json"}},
			{},
		} {
			server, _ := golden.NewServer(golden.Response{StatusCode: http.StatusOK, Header: header, Body: body})
			_, _, err := kind.call(t, server)
			var unexpected *client.UnexpectedResponseError
			if !errors.As(err, &unexpected) {
				t.Fatalf("%s %v: expected an UnexpectedResponseError, but got %v", kind.name, header, err)
			}
		}

		server, _ := golden.NewServer(golden.Response{
			StatusCode: http.StatusOK,
			Header:     http.Header{"Content-Type": {"application/json; charset=UTF-8"}},
			Body:       body,
		})
		if _, _, err := kind.call(t, server); err != nil {
			t.Fatalf("%s: expected the parameters of the content type to be ignored, but got %v", kind.name, err)
		}
	}
}

func TestQueryStatusCodes(t *testing.T) {
	body := []byte(`{"paging_metadata": {}, "result": []}`)
	for _, kind := range queryKinds {
		for statusCode, sentinel := range map[int]error{
			400: client.ErrBadRequest,
			401: client.ErrUnauthorized,
			403: client.ErrForbidden,
			404: client.ErrNotFound,
			201: nil,
			204: nil,
			500: nil,
		} {
			server, _ := golden.NewServer(golden.JSON(statusCode, body))
			_, _, err := kind.call(t, server)
			var httpError *client.HTTPError
			if !errors.As(err, &httpError) || (sentinel != nil && !errors.Is(err, sentinel)) {
				t.Fatalf("%s %d: expected an HTTPError matching %v, but got %v", kind.name, statusCode, sentinel, err)
			}
		}
	}
}

func TestIdentifiersAreParsedAsGiven(t *testing.T) {
	identifiers := []string{"urn:a", "https://example.com/ids/ü?x=1", " spaced ", strings.Repeat("x", 3000)}
	server, _ := golden.NewServer(golden.RawJSON(t, http.StatusOK, map[string]any{
		"paging_metadata": map[string]any{},
		"result":          []any{identifiers[0], identifiers[1], identifiers[2], identifiers[3]},
	}))

	page, err := submodelrepository.QuerySubmodelIDs(t.Context(), server, exampleQuery(true), nil)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(identifiers, page.Result()) {
		t.Fatalf("unexpected identifiers: %v", page.Result())
	}
}

func TestPagesOfIDsAreFollowed(t *testing.T) {
	server, transport := golden.NewServer(
		golden.RawJSON(t, http.StatusOK, map[string]any{
			"paging_metadata": map[string]any{"cursor": "c1", "resultType": "Identifier"},
			"result":          []any{"urn:a"},
		}),
		golden.RawJSON(t, http.StatusOK, map[string]any{
			"paging_metadata": map[string]any{},
			"result":          []any{"urn:b"},
		}),
	)

	var ids []string
	for id, err := range client.All(func(cursor *string) (*client.IDsResult, error) {
		return submodelrepository.QuerySubmodelIDs(t.Context(), server, exampleQuery(true),
			&submodelrepository.QuerySubmodelIDsOptions{Cursor: cursor})
	}) {
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, id)
	}

	if !reflect.DeepEqual([]string{"urn:a", "urn:b"}, ids) {
		t.Fatalf("unexpected identifiers: %v", ids)
	}
	if got := transport.Exchanges()[1].Request.URL.RawQuery; got != "cursor=c1" {
		t.Fatalf("expected the cursor in the second request, but got %q", got)
	}
}
