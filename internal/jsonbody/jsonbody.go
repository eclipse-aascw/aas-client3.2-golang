// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

// Package jsonbody builds the requests with JSON bodies, and parses the JSON
// bodies of the responses.
package jsonbody

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	"github.com/eclipse-aascw/aas-client3.2-golang/internal/exchange"
	"github.com/eclipse-aascw/aas-core3.2-golang/jsonization"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

// ContentType is the media type of the JSON payloads.
const ContentType = "application/json"

// maxSafeInteger is the largest integer which a float64 represents exactly,
// 2^53 - 1.
const maxSafeInteger = 1<<53 - 1

// Serialize serializes the instance to JSON as aas-core3.2 gives it.
//
// The instances which can not be represented in JSON, such as a number
// literal of a query which is not finite, give an error matching
// client.ErrInvalidArgument.
func Serialize(instance types.IClass) ([]byte, error) {
	jsonable, err := ToJsonable(instance)
	if err != nil {
		return nil, exchange.InvalidArgument("the instance can not be serialized to JSON: %v", err)
	}

	body, err := Marshal(jsonable, false)
	if err != nil {
		return nil, exchange.InvalidArgument("the instance can not be serialized to JSON: %v", err)
	}
	return body, nil
}

// NewRequest builds a request which accepts JSON, and sends body as JSON
// unless it is nil.
//
// The body has a length and can be replayed (GetBody); an absent body is
// http.NoBody.
func NewRequest(ctx context.Context, method string, url string, body []byte) (*http.Request, error) {
	var reader io.Reader = http.NoBody
	if body != nil {
		reader = bytes.NewReader(body)
	}

	request, err := http.NewRequestWithContext(ctx, method, url, reader)
	if err != nil {
		return nil, exchange.InvalidArgument("the request can not be built: %v", err)
	}

	request.Header.Set("Accept", ContentType)
	if body != nil {
		request.Header.Set("Content-Type", ContentType)
	}
	return request, nil
}

// NewInstanceRequest builds a request which sends the instance as JSON.
func NewInstanceRequest(
	ctx context.Context, method string, url string, instance types.IClass,
) (*http.Request, error) {
	body, err := Serialize(instance)
	if err != nil {
		return nil, err
	}
	return NewRequest(ctx, method, url, body)
}

// Parse parses the JSON body of the response with fromJsonable, such as
// jsonization.SubmodelFromJsonable.
//
// The Content-Type must be JSON, as the specification requires; the format of
// a body is not guessed from its content. Every error is an
// *client.UnexpectedResponseError.
func Parse[T any](response *http.Response, fromJsonable func(jsonable any) (T, error)) (T, error) {
	return ParseAdapted(response, nil, fromJsonable)
}

// ParsePage is [Parse] for a paged result, such as
// jsonization.GetSubmodelsResultFromJsonable, which ignores the properties of
// the servers with [AdaptPage].
func ParsePage[T any](response *http.Response, fromJsonable func(jsonable any) (T, error)) (T, error) {
	return ParseAdapted(response, AdaptPage, fromJsonable)
}

// AdaptPage removes from a parsed paged result, in place, all the properties
// but paging_metadata and result, and all the properties of its paging
// metadata but cursor.
//
// Part 2 allows the servers to add properties of their own, such as
// totalCount in the paging metadata, but aas-core3.2 refuses every property
// which it does not know. Everything which is not a page is left as it is, so
// that the de-serialization reports it; this includes an object without
// result, such as one with a misspelled "results", which would otherwise give
// an empty page.
func AdaptPage(jsonable any) error {
	object, ok := jsonable.(map[string]any)
	if !ok {
		return nil
	}

	if _, ok := object["result"]; ok {
		for key := range object {
			if key != "paging_metadata" && key != "result" {
				delete(object, key)
			}
		}
	}

	if pagingMetadata, ok := object["paging_metadata"].(map[string]any); ok {
		for key := range pagingMetadata {
			if key != "cursor" {
				delete(pagingMetadata, key)
			}
		}
	}
	return nil
}

// ElementValuePageAdapter gives the adaptation of a parsed page of the
// ValueOnly serializations of submodel elements, whose body is body.
//
// The prose of Part 2 and Eclipse BaSyx Go components give the result as an
// array of JSON objects with a single key, the ID-short of the element,
// which aas-core3.2 expects. The OpenAPI gives it as a single JSON object
// keyed by the ID-shorts instead; the adaptation turns such an object into
// the array, in the order of the keys in body, since the parsed map has lost
// it. It also applies [AdaptPage].
func ElementValuePageAdapter(body []byte) func(jsonable any) error {
	return func(jsonable any) error {
		object, ok := jsonable.(map[string]any)
		if !ok {
			return nil
		}
		_ = AdaptPage(object)

		result, ok := object["result"].(map[string]any)
		if !ok {
			return nil
		}

		keys, err := resultKeys(body)
		if err != nil {
			return err
		}

		items := make([]any, 0, len(result))
		for _, key := range keys {
			// NOTE: The last of duplicate keys is in the map, as everywhere.
			if value, ok := result[key]; ok {
				items = append(items, map[string]any{key: value})
				delete(result, key)
			}
		}
		object["result"] = items
		return nil
	}
}

// resultKeys gives the keys of the JSON object at "result" of the JSON object
// in body, in their order.
func resultKeys(body []byte) ([]string, error) {
	var page map[string]json.RawMessage
	if err := json.Unmarshal(body, &page); err != nil {
		return nil, err
	}

	decoder := json.NewDecoder(bytes.NewReader(page["result"]))
	if _, err := decoder.Token(); err != nil {
		return nil, err
	}

	var keys []string
	for decoder.More() {
		key, err := decoder.Token()
		if err != nil {
			return nil, err
		}
		keys = append(keys, key.(string))

		var value json.RawMessage
		if err := decoder.Decode(&value); err != nil {
			return nil, err
		}
	}
	return keys, nil
}

// ParseAdapted is [Parse] which adapts the freshly parsed JSON in place with
// adapt, if not nil, before the de-serialization.
func ParseAdapted[T any](
	response *http.Response,
	adapt func(jsonable any) error,
	fromJsonable func(jsonable any) (T, error),
) (T, error) {
	var zero T

	body, err := io.ReadAll(response.Body)
	if err != nil {
		return zero, err
	}

	if err := exchange.ExpectMediaType(response, ContentType); err != nil {
		return zero, exchange.Unexpected(response, body, err)
	}

	jsonable, err := Unmarshal(body)
	if err != nil {
		return zero, exchange.Unexpected(response, body, err)
	}

	if adapt != nil {
		if err := adapt(jsonable); err != nil {
			return zero, exchange.Unexpected(response, body, err)
		}
	}

	result, err := fromJsonable(jsonable)
	if err != nil {
		return zero, exchange.Unexpected(response, body, err)
	}
	return result, nil
}

// Unmarshal parses data as a JSON-able value as jsonization of aas-core3.2
// expects it, with the numbers as float64.
//
// Invalid UTF-8, trailing data and the integers which a float64 can not
// represent exactly (beyond 2^53 - 1) are refused, as in the Python client.
func Unmarshal(data []byte) (any, error) {
	if !utf8.Valid(data) {
		return nil, errors.New("expected the JSON to be valid UTF-8")
	}

	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()

	var jsonable any
	if err := decoder.Decode(&jsonable); err != nil {
		return nil, err
	}

	if _, err := decoder.Token(); !errors.Is(err, io.EOF) {
		return nil, errors.New("expected a single JSON value, but got trailing data")
	}

	return convertNumbers(jsonable)
}

// convertNumbers replaces the json.Number in jsonable with float64.
func convertNumbers(jsonable any) (any, error) {
	switch casted := jsonable.(type) {
	case json.Number:
		text := string(casted)
		if !strings.ContainsAny(text, ".eE") {
			integer, err := strconv.ParseInt(text, 10, 64)
			if err != nil || integer > maxSafeInteger || integer < -maxSafeInteger {
				return nil, fmt.Errorf(
					"expected an integer in the range of the safe integers "+
						"[-(2^53 - 1), 2^53 - 1], but got: %s", text,
				)
			}
			return float64(integer), nil
		}

		number, err := strconv.ParseFloat(text, 64)
		if err != nil || math.IsInf(number, 0) {
			return nil, fmt.Errorf("expected a finite number, but got: %s", text)
		}
		return number, nil

	case []any:
		for i, item := range casted {
			converted, err := convertNumbers(item)
			if err != nil {
				return nil, err
			}
			casted[i] = converted
		}
		return casted, nil

	case map[string]any:
		for key, value := range casted {
			converted, err := convertNumbers(value)
			if err != nil {
				return nil, err
			}
			casted[key] = converted
		}
		return casted, nil

	default:
		return jsonable, nil
	}
}

// PathsFromJsonable parses a bare JSON array of ID-short paths, as the
// operations $path on a single submodel or element give.
//
// aas-core3.2 parses only the pages of the paths, so we parse the bare arrays
// here. As everywhere else, only the structure is checked.
func PathsFromJsonable(jsonable any) ([]string, error) {
	items, ok := jsonable.([]any)
	if !ok {
		return nil, fmt.Errorf("expected a JSON array of paths, but got %T", jsonable)
	}

	return stringsFrom(items, "path")
}

// IDsFromJsonable parses a page of identifiers; parse it with [ParsePage],
// which drops the properties of the servers.
//
// aas-core3.2 does not formalize the pages of bare identifiers, which the
// queries with "$select": "id" and the Discovery API give, so we parse them
// here. As everywhere else, only the structure is checked. As aas-core3.2
// does, it refuses the properties which it does not know, since [AdaptPage]
// leaves them only in a body without result, such as one with a misspelled
// "results", which would otherwise give an empty page.
func IDsFromJsonable(jsonable any) (*client.IDsResult, error) {
	object, ok := jsonable.(map[string]any)
	if !ok {
		return nil, fmt.Errorf("expected a JSON object as the page, but got %T", jsonable)
	}

	for key := range object {
		if key != "paging_metadata" && key != "result" {
			return nil, fmt.Errorf("unexpected property %q in the page", key)
		}
	}

	pagingJsonable, ok := object["paging_metadata"]
	if !ok {
		return nil, errors.New("the required property 'paging_metadata' is missing")
	}

	pagingMetadata, err := jsonization.PagingMetadataFromJsonable(pagingJsonable)
	if err != nil {
		return nil, fmt.Errorf("paging_metadata: %w", err)
	}

	var result []string
	if resultJsonable, ok := object["result"]; ok {
		items, ok := resultJsonable.([]any)
		if !ok {
			return nil, fmt.Errorf(
				"expected the result to be a JSON array, but got %T", resultJsonable,
			)
		}

		result, err = stringsFrom(items, "identifier")
		if err != nil {
			return nil, err
		}
	}

	return client.NewIDsResult(pagingMetadata, result), nil
}

func stringsFrom(items []any, what string) ([]string, error) {
	result := make([]string, len(items))
	for i, item := range items {
		text, ok := item.(string)
		if !ok {
			return nil, fmt.Errorf(
				"expected the %s at index %d to be a string, but got %T", what, i, item,
			)
		}
		result[i] = text
	}
	return result, nil
}

// ToJsonable converts the instance with jsonization.ToJsonable of
// aas-core3.2, and gives an error instead of the panic of aas-core3.2 when
// a required property of the instance or of one in it is nil, such as the
// condition of a query.
func ToJsonable(instance types.IClass) (jsonable map[string]any, err error) {
	defer func() {
		if recovered := recover(); recovered != nil {
			jsonable = nil
			err = fmt.Errorf("a required property is missing: %v", recovered)
		}
	}()
	return jsonization.ToJsonable(instance)
}
