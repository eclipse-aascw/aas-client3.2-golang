// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

// Package routes reads the same submodel through every route which reaches
// it, and compares the answers.
//
// A submodel can be read through several APIs: from the Submodel Repository
// by its identifier, through the superpath of a shell in the AAS Repository,
// through the AAS API at the endpoint of the shell, and through the Submodel
// API at the endpoint of the submodel. Each of them gives the same views of
// the submodel and of its elements: the normal one, the metadata, the
// values, the reference and the paths.
//
// All the routes read the same stored submodel, so they must agree.
// Moreover, all the views are serializations of the same submodel, so the
// metadata, the values, the reference and the paths follow from the normal
// view. A bug which only shows in one route, or in one view, under some
// condition, such as an access rule which breaks only the superpath, makes
// the routes disagree, while every single answer might look fine on its own.
//
// The routes of [ToSubmodel] read through the testing client, so every
// single call is checked as well: a violation, such as a server error, is
// returned as the error of [Disagreements]. A rejection, such as 403 or 404,
// is recorded as the outcome of the route.
package routes

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strconv"

	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	"github.com/eclipse-aascw/aas-client3.2-golang/internal/exchange"
	"github.com/eclipse-aascw/aas-client3.2-golang/internal/jsonbody"
	"github.com/eclipse-aascw/aas-client3.2-golang/internal/valueonly"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/aas"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/aasrepository"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/internal/check"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/submodel"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/submodelrepository"
	"github.com/eclipse-aascw/aas-core3.2-golang/jsonization"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

// View is one of the views which every route gives of a submodel and of its
// elements.
type View string

// The views, named as the modifiers of Part 2.
const (
	Normal    View = "normal"
	Metadata  View = "$metadata"
	Value     View = "$value"
	Reference View = "$reference"
	Path      View = "$path"
)

// views lists all the views in the order they are read.
var views = []View{Normal, Metadata, Value, Reference, Path}

// Reader reads a view of the submodel, or of the element at the ID-short
// path if not nil.
//
// The value of the normal view is a types.ISubmodel or
// a types.ISubmodelElement, of the metadata a types.ISubmodelMetadata or
// a types.ISubmodelElementMetadata, of the values a types.JsonObject or
// a types.JsonValue, of the reference a types.IReference, and of the paths
// a []string, as the functions of the client give them.
type Reader func(ctx context.Context, view View, idShortPath *string) (any, error)

// Route is a way to read the submodel.
type Route struct {
	// Name is the name of the route in the reports.
	Name string

	// Read reads a view.
	Read Reader
}

// endpoint gives the server at the endpoint of the identifier in the
// collection below server, as the registries give it (see "Navigating from
// a Registry" in docs/design.md).
func endpoint(server client.Server, collection string, identifier string) client.Server {
	return client.Server{
		HTTPClient: server.HTTPClient,
		BaseURL:    exchange.URL(server.BaseURL, "/"+collection+"/"+exchange.EncodeID(identifier), ""),
	}
}

// result gives the value as any, and nil on an error, so that a typed nil
// does not pass as a value.
func result[T any](value T, err error) (any, error) {
	if err != nil {
		return nil, err
	}
	return value, nil
}

func repositoryReader(server client.Server, submodelIdentifier string) Reader {
	return func(ctx context.Context, view View, idShortPath *string) (any, error) {
		if idShortPath == nil {
			switch view {
			case Normal:
				return result(submodelrepository.GetSubmodelByID(ctx, server, submodelIdentifier, nil))
			case Metadata:
				return result(submodelrepository.GetSubmodelByIDMetadata(ctx, server, submodelIdentifier))
			case Value:
				return result(submodelrepository.GetSubmodelByIDValueOnly(ctx, server, submodelIdentifier, nil))
			case Reference:
				return result(submodelrepository.GetSubmodelByIDReference(ctx, server, submodelIdentifier))
			default:
				return result(submodelrepository.GetSubmodelByIDPath(ctx, server, submodelIdentifier, nil))
			}
		}

		path := *idShortPath
		switch view {
		case Normal:
			return result(submodelrepository.GetSubmodelElementByPath(ctx, server, submodelIdentifier, path, nil))
		case Metadata:
			return result(submodelrepository.GetSubmodelElementByPathMetadata(ctx, server, submodelIdentifier, path))
		case Value:
			return result(submodelrepository.GetSubmodelElementByPathValueOnly(ctx, server, submodelIdentifier, path, nil))
		case Reference:
			return result(submodelrepository.GetSubmodelElementByPathReference(ctx, server, submodelIdentifier, path))
		default:
			return result(submodelrepository.GetSubmodelElementByPathPath(ctx, server, submodelIdentifier, path, nil))
		}
	}
}

func superpathReader(server client.Server, aasIdentifier string, submodelIdentifier string) Reader {
	return func(ctx context.Context, view View, idShortPath *string) (any, error) {
		if idShortPath == nil {
			switch view {
			case Normal:
				return result(aasrepository.GetSubmodelByID(ctx, server, aasIdentifier, submodelIdentifier, nil))
			case Metadata:
				return result(aasrepository.GetSubmodelByIDMetadata(ctx, server, aasIdentifier, submodelIdentifier))
			case Value:
				return result(aasrepository.GetSubmodelByIDValueOnly(ctx, server, aasIdentifier, submodelIdentifier, nil))
			case Reference:
				return result(aasrepository.GetSubmodelByIDReference(ctx, server, aasIdentifier, submodelIdentifier))
			default:
				return result(aasrepository.GetSubmodelByIDPath(ctx, server, aasIdentifier, submodelIdentifier, nil))
			}
		}

		path := *idShortPath
		switch view {
		case Normal:
			return result(aasrepository.GetSubmodelElementByPath(
				ctx, server, aasIdentifier, submodelIdentifier, path, nil))
		case Metadata:
			return result(aasrepository.GetSubmodelElementByPathMetadata(
				ctx, server, aasIdentifier, submodelIdentifier, path))
		case Value:
			return result(aasrepository.GetSubmodelElementByPathValueOnly(
				ctx, server, aasIdentifier, submodelIdentifier, path, nil))
		case Reference:
			return result(aasrepository.GetSubmodelElementByPathReference(
				ctx, server, aasIdentifier, submodelIdentifier, path))
		default:
			return result(aasrepository.GetSubmodelElementByPathPath(
				ctx, server, aasIdentifier, submodelIdentifier, path, nil))
		}
	}
}

func aasAPIReader(shell client.Server, submodelIdentifier string) Reader {
	return func(ctx context.Context, view View, idShortPath *string) (any, error) {
		if idShortPath == nil {
			switch view {
			case Normal:
				return result(aas.GetSubmodelByID(ctx, shell, submodelIdentifier, nil))
			case Metadata:
				return result(aas.GetSubmodelByIDMetadata(ctx, shell, submodelIdentifier))
			case Value:
				return result(aas.GetSubmodelByIDValueOnly(ctx, shell, submodelIdentifier, nil))
			case Reference:
				return result(aas.GetSubmodelByIDReference(ctx, shell, submodelIdentifier))
			default:
				return result(aas.GetSubmodelByIDPath(ctx, shell, submodelIdentifier, nil))
			}
		}

		path := *idShortPath
		switch view {
		case Normal:
			return result(aas.GetSubmodelElementByPath(ctx, shell, submodelIdentifier, path, nil))
		case Metadata:
			return result(aas.GetSubmodelElementByPathMetadata(ctx, shell, submodelIdentifier, path))
		case Value:
			return result(aas.GetSubmodelElementByPathValueOnly(ctx, shell, submodelIdentifier, path, nil))
		case Reference:
			return result(aas.GetSubmodelElementByPathReference(ctx, shell, submodelIdentifier, path))
		default:
			return result(aas.GetSubmodelElementByPathPath(ctx, shell, submodelIdentifier, path, nil))
		}
	}
}

func submodelAPIReader(endpoint client.Server) Reader {
	return func(ctx context.Context, view View, idShortPath *string) (any, error) {
		if idShortPath == nil {
			switch view {
			case Normal:
				return result(submodel.GetSubmodel(ctx, endpoint, nil))
			case Metadata:
				return result(submodel.GetSubmodelMetadata(ctx, endpoint))
			case Value:
				return result(submodel.GetSubmodelValueOnly(ctx, endpoint, nil))
			case Reference:
				return result(submodel.GetSubmodelReference(ctx, endpoint))
			default:
				return result(submodel.GetSubmodelPath(ctx, endpoint, nil))
			}
		}

		path := *idShortPath
		switch view {
		case Normal:
			return result(submodel.GetSubmodelElementByPath(ctx, endpoint, path, nil))
		case Metadata:
			return result(submodel.GetSubmodelElementByPathMetadata(ctx, endpoint, path))
		case Value:
			return result(submodel.GetSubmodelElementByPathValueOnly(ctx, endpoint, path, nil))
		case Reference:
			return result(submodel.GetSubmodelElementByPathReference(ctx, endpoint, path))
		default:
			return result(submodel.GetSubmodelElementByPathPath(ctx, endpoint, path, nil))
		}
	}
}

// ToSubmodel lists the routes which reach the submodel.
//
// The endpoints of the AAS API and of the Submodel API are derived from the
// base URLs of the repositories, as BaSyx and the other servers give them in
// their descriptors: /shells/{aasIdentifier} and
// /submodels/{submodelIdentifier}, each identifier in base64url.
//
// If aasRepository is not nil and aasIdentifier is not empty, the routes
// through the shell with the identifier in the AAS Repository, which refers
// to the submodel, are listed as well.
func ToSubmodel(
	submodelRepository client.Server,
	submodelIdentifier string,
	aasRepository *client.Server,
	aasIdentifier string,
) []Route {
	routes := []Route{
		{
			Name: "Submodel Repository",
			Read: repositoryReader(submodelRepository, submodelIdentifier),
		},
		{
			Name: "Submodel API in the Submodel Repository",
			Read: submodelAPIReader(endpoint(submodelRepository, "submodels", submodelIdentifier)),
		},
	}

	if aasRepository != nil && aasIdentifier != "" {
		shell := endpoint(*aasRepository, "shells", aasIdentifier)
		routes = append(routes,
			Route{
				Name: "superpath of the AAS Repository",
				Read: superpathReader(*aasRepository, aasIdentifier, submodelIdentifier),
			},
			Route{
				Name: "AAS API in the AAS Repository",
				Read: aasAPIReader(shell, submodelIdentifier),
			},
			Route{
				Name: "Submodel API through the superpath",
				Read: submodelAPIReader(endpoint(shell, "submodels", submodelIdentifier)),
			},
		)
	}
	return routes
}

// region Comparison

// outcome is the answer of a route, as it compares with the answers of
// others.
type outcome struct {
	// statusCode is 200 for any successful read.
	statusCode int

	// content is the content of a successful read, serialized so that it
	// compares by meaning; empty otherwise.
	content string
}

func (o outcome) String() string {
	if o.content == "" {
		return strconv.Itoa(o.statusCode)
	}
	return fmt.Sprintf("%d %s", o.statusCode, o.content)
}

// floats serializes the JSON-able value with all its numbers as floats, and
// the keys of the objects sorted: the client parses the numbers of
// a ValueOnly serialization by their lexical form, while it serializes the
// integral numbers without a fraction.
func floats(jsonable any) (string, error) {
	data, err := jsonbody.Marshal(jsonable, false)
	if err != nil {
		return "", err
	}
	var parsed any
	if err := json.Unmarshal(data, &parsed); err != nil {
		return "", err
	}
	return marshal(parsed)
}

func marshal(value any) (string, error) {
	data, err := json.Marshal(value)
	return string(data), err
}

// referenceKeys gives the keys of the reference from the submodel on: Part 2
// does not say whether a reference read through a shell starts with the key
// of the shell.
func referenceKeys(reference types.IReference) (string, error) {
	jsonable, err := jsonization.ToJsonable(reference)
	if err != nil {
		return "", err
	}
	keys, _ := jsonable["keys"].([]any)
	if len(reference.Keys()) > 0 && reference.Keys()[0].Type() == types.KeyTypesAssetAdministrationShell {
		keys = keys[1:]
	}
	return marshal(map[string]any{"type": jsonable["type"], "keys": keys})
}

// sortedPaths serializes the paths sorted, an empty list as [].
func sortedPaths(paths []string) (string, error) {
	return marshal(append([]string{}, slices.Sorted(slices.Values(paths))...))
}

// content serializes the value of the view, so that it compares by meaning.
func content(view View, value any) (string, error) {
	switch view {
	case Normal, Metadata:
		instance, ok := value.(types.IClass)
		if !ok {
			return "", fmt.Errorf("expected an instance as the %s view, but got %T", view, value)
		}
		canonical, err := check.Canonical(instance)
		if err != nil {
			return "", err
		}
		return marshal(canonical)
	case Value:
		return floats(value)
	case Reference:
		reference, ok := value.(types.IReference)
		if !ok {
			return "", fmt.Errorf("expected a reference as the %s view, but got %T", view, value)
		}
		return referenceKeys(reference)
	default:
		paths, ok := value.([]string)
		if !ok {
			return "", fmt.Errorf("expected the paths as the %s view, but got %T", view, value)
		}
		return sortedPaths(paths)
	}
}

// sameContent compares the contents of the view.
//
// The ValueOnly serialization of the specific asset IDs of an entity comes in
// two forms: the client follows the prose of Part 1, and gives them in their
// normal serialization, while the OpenAPI of Part 2 and aas-core give an
// object {name: value} per specific asset ID. Both are accepted, so the
// values compare also in the OpenAPI form, which drops the other attributes.
func sameContent(view View, a string, b string) bool {
	if a == b {
		return true
	}
	if view != Value {
		return false
	}
	namedA, errA := namedSpecificAssetIDs(a)
	namedB, errB := namedSpecificAssetIDs(b)
	return errA == nil && errB == nil && namedA == namedB
}

// namedSpecificAssetIDs gives the serialized ValueOnly value with the
// specific asset IDs in the form of the OpenAPI, [{name: value}, …].
func namedSpecificAssetIDs(serialized string) (string, error) {
	var value any
	if err := json.Unmarshal([]byte(serialized), &value); err != nil {
		return "", err
	}
	var name func(value any)
	name = func(value any) {
		switch casted := value.(type) {
		case []any:
			for _, item := range casted {
				name(item)
			}
		case map[string]any:
			for key, item := range casted {
				name(item)
				items, ok := item.([]any)
				if key != "specificAssetIds" || !ok {
					continue
				}
				for i, specificAssetID := range items {
					object, _ := specificAssetID.(map[string]any)
					n, nameOK := object["name"].(string)
					v, valueOK := object["value"].(string)
					if nameOK && valueOK {
						items[i] = map[string]any{n: v}
					}
				}
			}
		}
	}
	name(value)
	return marshal(value)
}

// read reads the view through the route; a rejection by the server is an
// outcome, any other error is returned.
func read(ctx context.Context, route Route, view View, idShortPath *string) (outcome, error) {
	value, err := route.Read(ctx, view, idShortPath)
	var httpError *client.HTTPError
	if errors.As(err, &httpError) {
		return outcome{statusCode: httpError.StatusCode}, nil
	}
	if err != nil {
		return outcome{}, fmt.Errorf("%s of %s through the %s: %w", view, where(idShortPath), route.Name, err)
	}

	text, err := content(view, value)
	if err != nil {
		return outcome{}, fmt.Errorf("%s of %s through the %s: %w", view, where(idShortPath), route.Name, err)
	}
	return outcome{statusCode: 200, content: text}, nil
}

// submodelMetadata keeps the attributes of a serialized submodel which its
// metadata give: the submodel without its elements. The model type and the
// default kind are left out, since the views give them differently.
func submodelMetadata(serialized string) (string, error) {
	var object map[string]any
	if err := json.Unmarshal([]byte(serialized), &object); err != nil {
		return "", err
	}
	delete(object, "modelType")
	delete(object, "submodelElements")
	if object["kind"] == "Instance" {
		delete(object, "kind")
	}
	return marshal(object)
}

// pathsBelow lists the ID-short paths of the children of the instance, at
// all depths.
func pathsBelow(instance types.IClass, prefix *string) []string {
	var result []string
	for index, child := range check.Children(instance) {
		var path string
		switch {
		case instance.ModelType() == types.ModelTypeSubmodelElementList:
			path = fmt.Sprintf("%s[%d]", *prefix, index)
		case prefix == nil:
			path = *child.(types.IReferable).IDShort()
		default:
			path = *prefix + "." + *child.(types.IReferable).IDShort()
		}

		result = append(result, path)
		result = append(result, pathsBelow(child, &path)...)
	}
	return result
}

// derived derives the views of the instance which follow from its normal
// view.
//
// The values follow from the ValueOnly format of Part 1, and the paths are
// the ones of the instance (for an element) and of all its descendants. The
// metadata are derived only for the submodel itself; the metadata of the
// elements are compared among the routes.
func derived(instance types.IClass, idShortPath *string) (map[View]string, error) {
	result := map[View]string{}

	modelType := instance.ModelType()
	// Operations and capabilities have no ValueOnly serialization.
	if (modelType == types.ModelTypeSubmodel || types.IsSubmodelElement(instance)) &&
		modelType != types.ModelTypeOperation && modelType != types.ModelTypeCapability {
		value, err := valueonly.Serialize(instance)
		switch {
		case errors.Is(err, client.ErrInvalidArgument):
			// shortcut: a value which JSON can not carry exactly, such as an
			// xs:double INF, leaves the Value view of the instance and of its
			// parents unchecked; the other views are still compared.
		case err != nil:
			return nil, err
		default:
			if result[Value], err = floats(value); err != nil {
				return nil, err
			}
		}
	}

	paths := pathsBelow(instance, idShortPath)
	if idShortPath != nil {
		paths = append(paths, *idShortPath)
	}
	text, err := sortedPaths(paths)
	if err != nil {
		return nil, err
	}
	result[Path] = text
	return result, nil
}

// find gives the element at the ID-short path in the submodel, or nil.
func find(stored types.ISubmodel, idShortPath string) types.IClass {
	var instance types.IClass = stored
	for _, segment := range check.Segments(idShortPath) {
		children := check.Children(instance)
		if index, err := strconv.Atoi(segment); err == nil {
			if index >= len(children) {
				return nil
			}
			instance = children[index]
			continue
		}

		var found types.IClass
		for _, child := range children {
			if referable, ok := child.(types.IReferable); ok &&
				referable.IDShort() != nil && *referable.IDShort() == segment {
				found = child
			}
		}
		if found == nil {
			return nil
		}
		instance = found
	}
	return instance
}

func where(idShortPath *string) string {
	if idShortPath == nil {
		return "the submodel"
	}
	return strconv.Quote(*idShortPath)
}

// Disagreements reads every view through every route, and reports where
// they do not agree.
//
// The first route is the reference. Its normal view gives the elements to
// read, and the views which follow from it. Every other route must give the
// same outcome as the first one for every view of the submodel and of every
// element: the same status code, and, if the read succeeded, the same
// content.
//
// The result is empty if all the routes agree. An error other than
// a rejection by the server, such as a violation of the testing client, is
// returned as the error.
func Disagreements(ctx context.Context, routes []Route) ([]string, error) {
	if len(routes) == 0 {
		return nil, errors.New("expected at least one route, but got none")
	}
	first := routes[0]
	value, err := first.Read(ctx, Normal, nil)
	if err != nil {
		return nil, fmt.Errorf("the submodel through the %s: %w", first.Name, err)
	}
	stored, ok := value.(types.ISubmodel)
	if !ok {
		return nil, fmt.Errorf("expected a submodel through the %s, but got %T", first.Name, value)
	}

	var result []string
	paths := []*string{nil}
	for _, path := range pathsBelow(stored, nil) {
		paths = append(paths, &path)
	}

	for _, idShortPath := range paths {
		var instance types.IClass = stored
		if idShortPath != nil {
			instance = find(stored, *idShortPath)
		}
		if instance == nil {
			return nil, fmt.Errorf("the element %s is not in the submodel", where(idShortPath))
		}
		derivedViews, err := derived(instance, idShortPath)
		if err != nil {
			return nil, fmt.Errorf("the views of %s can not be derived: %w", where(idShortPath), err)
		}

		for _, view := range views {
			expected, err := read(ctx, first, view, idShortPath)
			if err != nil {
				return nil, err
			}

			if expected.statusCode != 200 {
				result = append(result, fmt.Sprintf("%s of %s through the %s: %d, although its normal view is given",
					view, where(idShortPath), first.Name, expected.statusCode))
			} else if want, ok := derivedViews[view]; ok && !sameContent(view, expected.content, want) {
				result = append(result, fmt.Sprintf(
					"%s of %s through the %s does not follow from its normal view: %s instead of %s",
					view, where(idShortPath), first.Name, expected.content, want))
			}

			if idShortPath == nil && view == Metadata && expected.content != "" {
				got, err := submodelMetadata(expected.content)
				if err != nil {
					return nil, err
				}
				normal, err := content(Normal, stored)
				if err != nil {
					return nil, err
				}
				want, err := submodelMetadata(normal)
				if err != nil {
					return nil, err
				}
				if got != want {
					result = append(result, fmt.Sprintf(
						"%s of the submodel through the %s does not follow from its normal view: %s instead of %s",
						view, first.Name, got, want))
				}
			}

			for _, route := range routes[1:] {
				got, err := read(ctx, route, view, idShortPath)
				if err != nil {
					return nil, err
				}
				if got.statusCode != expected.statusCode || !sameContent(view, got.content, expected.content) {
					result = append(result, fmt.Sprintf("%s of %s: the %s gives %v, but the %s gives %v",
						view, where(idShortPath), route.Name, got, first.Name, expected))
				}
			}
		}
	}
	return result, nil
}

// endregion
