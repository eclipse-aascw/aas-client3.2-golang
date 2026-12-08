// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package jsonbody

import (
	"context"
	"net/http"
	"slices"

	"github.com/eclipse-aascw/aas-client3.2-golang/internal/exchange"
	"github.com/eclipse-aascw/aas-core3.2-golang/jsonization"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

// submodelDescriptorKeyOrder is the order in which aas-core3.2 writes the
// properties of a SubmodelDescriptor.
//
// orderKeys can not tell a submodel descriptor without semantic IDs from a
// descriptor of a shell, whose order comes first in classKeyOrders but puts
// "id" before "endpoints". The descriptors are therefore ordered here, where
// their class is still known.
var submodelDescriptorKeyOrder = []string{
	"description", "displayName", "extensions", "endpoints", "id",
	"administration", "idShort", "semanticId", "supplementalSemanticIds",
}

// orderedJsonable serializes the instance with aas-core3.2, and fixes the
// order of the properties of the submodel descriptors in it, at the top level
// or in a descriptor of a shell.
func orderedJsonable(instance types.IClass) (any, error) {
	jsonable, err := jsonization.ToJsonable(instance)
	if err != nil {
		return nil, err
	}

	switch instance.ModelType() {
	case types.ModelTypeSubmodelDescriptor:
		return orderSubmodelDescriptor(jsonable), nil

	case types.ModelTypeAssetAdministrationShellDescriptor:
		if items, ok := jsonable["submodelDescriptors"].([]any); ok {
			for i, item := range items {
				if descriptor, ok := item.(map[string]any); ok {
					items[i] = orderSubmodelDescriptor(descriptor)
				}
			}
		}
	}

	return jsonable, nil
}

// orderSubmodelDescriptor gives the members of the submodel descriptor in the
// order of aas-core3.2; unknown keys come last, sorted.
func orderSubmodelDescriptor(descriptor map[string]any) Object {
	keys := make([]string, 0, len(descriptor))
	for key := range descriptor {
		keys = append(keys, key)
	}
	slices.Sort(keys)

	rank := func(key string) int {
		if index := slices.Index(submodelDescriptorKeyOrder, key); index >= 0 {
			return index
		}
		return len(submodelDescriptorKeyOrder)
	}
	slices.SortStableFunc(keys, func(a, b string) int { return rank(a) - rank(b) })

	object := make(Object, len(keys))
	for i, key := range keys {
		object[i] = Member{Key: key, Value: descriptor[key]}
	}
	return object
}

// NewDescriptorRequest is [NewInstanceRequest] for a descriptor of a shell or
// a submodel, whose properties it writes in the order of aas-core3.2.
func NewDescriptorRequest(
	ctx context.Context, method string, url string, descriptor types.IClass,
) (*http.Request, error) {
	jsonable, err := orderedJsonable(descriptor)
	if err != nil {
		return nil, exchange.InvalidArgument("the descriptor can not be serialized to JSON: %v", err)
	}

	body, err := Marshal(jsonable, false)
	if err != nil {
		return nil, exchange.InvalidArgument("the descriptor can not be serialized to JSON: %v", err)
	}
	return NewRequest(ctx, method, url, body)
}

// CheckItems gives an error matching client.ErrInvalidArgument if an item is
// nil, so that the serialization of the items can not panic. what names the
// items in the error, such as "descriptor".
func CheckItems[T types.IClass](items []T, what string) error {
	for i, item := range items {
		if any(item) == nil {
			return exchange.InvalidArgument("expected a %s at index %d, but got nil", what, i)
		}
	}
	return nil
}

// NewArrayRequest builds a request which sends the instances as a JSON
// array; an empty slice is sent as an empty array. A nil item gives an error
// matching client.ErrInvalidArgument; what names the items in the error.
//
// The properties of the descriptors are written in the order of aas-core3.2,
// as [NewDescriptorRequest] does.
func NewArrayRequest[T types.IClass](
	ctx context.Context, method string, url string, instances []T, what string,
) (*http.Request, error) {
	if err := CheckItems(instances, what); err != nil {
		return nil, err
	}

	items := make([]any, len(instances))
	for i, instance := range instances {
		jsonable, err := orderedJsonable(instance)
		if err != nil {
			return nil, exchange.InvalidArgument(
				"the %s at index %d can not be serialized to JSON: %v", what, i, err,
			)
		}
		items[i] = jsonable
	}

	body, err := Marshal(items, false)
	if err != nil {
		return nil, exchange.InvalidArgument("the %ss can not be serialized to JSON: %v", what, err)
	}

	return NewRequest(ctx, method, url, body)
}
