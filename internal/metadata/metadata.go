// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

// Package metadata serializes and parses the metadata of the submodels and
// the submodel elements as sent over HTTP.
//
// aas-core3.2 gives the metadata classes model types of their own, such as
// "PropertyMetadata", so that a file can tell the metadata of a property from
// a property without a value. Over HTTP, Part 2 sends the metadata with the
// model types of the normal classes, such as "Property", since the path
// suffix $metadata gives the context, and the servers expect exactly that.
// Hence the model types are renamed on the way: the suffix "Metadata" is
// removed before sending, and added after receiving.
//
// The metadata leaves out the children, so a metadata instance never nests
// another one, and only the model type at the top level of an instance, or of
// each item of a page, needs renaming. A server which sends the model types of
// aas-core3.2, such as "PropertyMetadata", is not conformant: the renaming
// gives "PropertyMetadataMetadata", which aas-core3.2 refuses.
package metadata

import (
	"context"
	"net/http"
	"strings"

	"github.com/eclipse-aascw/aas-client3.2-golang/internal/exchange"
	"github.com/eclipse-aascw/aas-client3.2-golang/internal/jsonbody"
	"github.com/eclipse-aascw/aas-core3.2-golang/jsonization"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

// suffix of the model types of the metadata classes in aas-core3.2.
const suffix = "Metadata"

// StripSuffix renames the model type of the metadata jsonable in place as
// sent over HTTP, such as "PropertyMetadata" to "Property".
func StripSuffix(jsonable any) {
	object, ok := jsonable.(map[string]any)
	if !ok {
		return
	}

	if modelType, ok := object["modelType"].(string); ok {
		object["modelType"] = strings.TrimSuffix(modelType, suffix)
	}
}

// AppendSuffix renames the model type of the metadata jsonable received over
// HTTP in place, such as "Property" to "PropertyMetadata".
func AppendSuffix(jsonable any) error {
	object, ok := jsonable.(map[string]any)
	if !ok {
		return nil
	}

	if modelType, ok := object["modelType"].(string); ok {
		object["modelType"] = modelType + suffix
	}
	return nil
}

// appendSuffixToItems applies [AppendSuffix] to every item of a page, after
// jsonbody.AdaptPage.
func appendSuffixToItems(jsonable any) error {
	object, ok := jsonable.(map[string]any)
	if !ok {
		return nil
	}
	_ = jsonbody.AdaptPage(object)

	items, _ := object["result"].([]any)
	for _, item := range items {
		_ = AppendSuffix(item)
	}
	return nil
}

// Serialize serializes the metadata instance to JSON as sent over HTTP.
func Serialize(instance types.IClass) ([]byte, error) {
	jsonable, err := jsonization.ToJsonable(instance)
	if err != nil {
		return nil, exchange.InvalidArgument("the metadata can not be serialized to JSON: %v", err)
	}

	StripSuffix(jsonable)

	body, err := jsonbody.Marshal(jsonable, false)
	if err != nil {
		return nil, exchange.InvalidArgument("the metadata can not be serialized to JSON: %v", err)
	}
	return body, nil
}

// NewRequest builds a request which sends the metadata instance as JSON.
func NewRequest(
	ctx context.Context, method string, url string, instance types.IClass,
) (*http.Request, error) {
	body, err := Serialize(instance)
	if err != nil {
		return nil, err
	}
	return jsonbody.NewRequest(ctx, method, url, body)
}

// Parse parses the metadata in the body of the response (see
// jsonbody.Parse).
func Parse[T any](response *http.Response, fromJsonable func(jsonable any) (T, error)) (T, error) {
	return jsonbody.ParseAdapted(response, AppendSuffix, fromJsonable)
}

// ParsePage parses the page of metadata in the body of the response.
func ParsePage[T any](response *http.Response, fromJsonable func(jsonable any) (T, error)) (T, error) {
	return jsonbody.ParseAdapted(response, appendSuffixToItems, fromJsonable)
}
