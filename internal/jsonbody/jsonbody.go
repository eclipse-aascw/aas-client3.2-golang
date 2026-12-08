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
	jsonable, err := jsonization.ToJsonable(instance)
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

// IDsFromJsonable parses a page of identifiers.
//
// aas-core3.2 does not formalize the pages of bare identifiers, which the
// queries with "$select": "id" and the Discovery API give, so we parse them
// here. As everywhere else, only the structure is checked.
func IDsFromJsonable(jsonable any) (*client.IDsResult, error) {
	object, ok := jsonable.(map[string]any)
	if !ok {
		return nil, fmt.Errorf("expected a JSON object as the page, but got %T", jsonable)
	}

	for key := range object {
		if key != "paging_metadata" && key != "result" {
			return nil, fmt.Errorf("unexpected property: %s", key)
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
