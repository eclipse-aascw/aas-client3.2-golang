// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package snapshot

import (
	"encoding/json"
	"reflect"
	"slices"
	"strconv"
	"strings"

	"github.com/eclipse-aascw/aas-client3.2-golang/internal/jsonbody"
	"github.com/eclipse-aascw/aas-client3.2-golang/internal/valueonly"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/internal/check"
	"github.com/eclipse-aascw/aas-core3.2-golang/jsonization"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

// The submodel trees are changed and compared in their canonical JSON (see
// check.Canonical), since aas-core3.2-golang has no deep copy: a node is
// a map[string]any, the children are a []any.

// childrenKeys gives, per model type, the property which holds the children
// of an element, as an ID-short path navigates them.
var childrenKeys = map[string]string{
	"Submodel":                     "submodelElements",
	"SubmodelElementCollection":    "value",
	"SubmodelElementList":          "value",
	"Entity":                       "statements",
	"AnnotatedRelationshipElement": "annotations",
}

// namedChildrenKeys gives, per model type, the property which holds the
// children named by their ID-shorts, which Part 1 does not order.
var namedChildrenKeys = map[string]string{
	"Submodel":                     "submodelElements",
	"SubmodelElementCollection":    "value",
	"Entity":                       "statements",
	"AnnotatedRelationshipElement": "annotations",
}

// valueKeys gives, per model type, the properties of the JSON serialization
// which hold the value of an element in the sense of the ValueOnly format.
//
// The items of a submodel element list are its value, since a list is
// serialized as an array of the values of its items. The children of the
// other elements are named by their ID-shorts, so they are not a value
// themselves, only their values are.
var valueKeys = map[string][]string{
	"Property":                     {"value"},
	"MultiLanguageProperty":        {"value"},
	"ReferenceElement":             {"value"},
	"Range":                        {"min", "max"},
	"Blob":                         {"contentType", "value"},
	"File":                         {"contentType", "value"},
	"RelationshipElement":          {"first", "second"},
	"AnnotatedRelationshipElement": {"first", "second"},
	"Entity":                       {"entityType", "globalAssetId", "specificAssetIds"},
	"BasicEventElement":            {"observed"},
	"SubmodelElementList":          {"value"},
}

func modelTypeOf(node any) string {
	object, _ := node.(map[string]any)
	modelType, _ := object["modelType"].(string)
	return modelType
}

// canonicalOf gives the canonical JSON of the instance, or false if there
// is none.
func canonicalOf(instance types.IClass) (map[string]any, bool) {
	if isNil(instance) {
		return nil, false
	}
	canonical, err := check.Canonical(instance)
	if err != nil {
		return nil, false
	}
	object, ok := canonical.(map[string]any)
	return object, ok
}

// deepCopy copies a JSON-able value.
func deepCopy(value any) any {
	switch v := value.(type) {
	case map[string]any:
		result := make(map[string]any, len(v))
		for key, item := range v {
			result[key] = deepCopy(item)
		}
		return result
	case []any:
		result := make([]any, len(v))
		for i, item := range v {
			result[i] = deepCopy(item)
		}
		return result
	default:
		return v
	}
}

// sortNamed sorts the children named by their ID-shorts, at all depths, as
// check.Canonical does, after they were changed.
func sortNamed(value any) any {
	switch v := value.(type) {
	case map[string]any:
		for _, item := range v {
			sortNamed(item)
		}
		if key, ok := namedChildrenKeys[modelTypeOf(v)]; ok {
			if items, ok := v[key].([]any); ok {
				slices.SortStableFunc(items, func(a, b any) int {
					return strings.Compare(idShortOf(a), idShortOf(b))
				})
			}
		}
	case []any:
		for _, item := range v {
			sortNamed(item)
		}
	}
	return value
}

func idShortOf(node any) string {
	object, _ := node.(map[string]any)
	idShort, _ := object["idShort"].(string)
	return idShort
}

func childrenOf(node map[string]any) []any {
	children, _ := node[childrenKeys[modelTypeOf(node)]].([]any)
	return children
}

// setChildren sets the children of the node; no children are left out, as
// aas-core3.2 does not allow empty lists.
func setChildren(node map[string]any, children []any) {
	key := childrenKeys[modelTypeOf(node)]
	if len(children) == 0 {
		delete(node, key)
	} else {
		node[key] = children
	}
}

func canHaveChildren(node any) bool {
	_, ok := childrenKeys[modelTypeOf(node)]
	return ok
}

// indexOf finds the child named by the segment, an ID-short or an index; it
// gives -1 if there is none.
//
// An ID-short starts with a letter (Constraint AASd-002), so a segment of
// digits is an index into a submodel element list.
func indexOf(children []any, segment string) int {
	if index, err := strconv.Atoi(segment); err == nil {
		if index >= 0 && index < len(children) {
			return index
		}
		return -1
	}
	for i, child := range children {
		if idShortOf(child) == segment {
			return i
		}
	}
	return -1
}

// locate finds the parent of the element at the path, and the index of the
// element among its children, or -1 if the parent exists but not the
// element; ok is false if the parent does not exist.
func locate(root map[string]any, idShortPath string) (parent map[string]any, index int, ok bool) {
	segments := check.Segments(idShortPath)
	if len(segments) == 0 {
		return nil, -1, false
	}

	parent = root
	for _, segment := range segments[:len(segments)-1] {
		children := childrenOf(parent)
		i := indexOf(children, segment)
		if i < 0 {
			return nil, -1, false
		}
		if parent, ok = children[i].(map[string]any); !ok {
			return nil, -1, false
		}
	}
	if !canHaveChildren(parent) {
		return nil, -1, false
	}
	return parent, indexOf(childrenOf(parent), segments[len(segments)-1]), true
}

// find gives the element at the path, or nil.
func find(root map[string]any, idShortPath string) map[string]any {
	parent, index, ok := locate(root, idShortPath)
	if !ok || index < 0 {
		return nil
	}
	element, _ := childrenOf(parent)[index].(map[string]any)
	return element
}

// at gives the element at the path, or the root if the path is nil.
func at(root map[string]any, idShortPath *string) map[string]any {
	if idShortPath == nil {
		return root
	}
	return find(root, *idShortPath)
}

// withElement gives a copy of root with the element at the path, replacing
// the one there or appended to the children of the parent; ok is false if
// the parent does not exist.
func withElement(root map[string]any, idShortPath string, element map[string]any) (map[string]any, bool) {
	result := deepCopy(root).(map[string]any)
	parent, index, ok := locate(result, idShortPath)
	if !ok {
		return nil, false
	}
	children := childrenOf(parent)
	if index < 0 {
		children = append(children, deepCopy(element))
	} else {
		children[index] = deepCopy(element)
	}
	setChildren(parent, children)
	return sortNamed(result).(map[string]any), true
}

// sameAs checks that the expected JSON is the canonical JSON of got.
func sameAs(expected map[string]any, got map[string]any) bool {
	return expected != nil && got != nil && reflect.DeepEqual(expected, got)
}

// Find gives the element at the ID-short path in the submodel, or nil.
func Find(submodel types.ISubmodel, idShortPath string) types.ISubmodelElement {
	root, ok := canonicalOf(submodel)
	if !ok {
		return nil
	}
	element := find(root, idShortPath)
	if element == nil {
		return nil
	}
	instance, err := jsonization.SubmodelElementFromJsonable(element)
	if err != nil {
		return nil
	}
	return instance
}

func submodelFrom(jsonable map[string]any, ok bool) types.ISubmodel {
	if !ok {
		return nil
	}
	instance, err := jsonization.SubmodelFromJsonable(jsonable)
	if err != nil {
		return nil
	}
	return instance
}

// Without gives a copy of the submodel without the element at the ID-short
// path, or nil if there is no submodel or no element at the path.
func Without(submodel types.ISubmodel, idShortPath string) types.ISubmodel {
	root, ok := canonicalOf(submodel)
	if !ok {
		return nil
	}
	result := deepCopy(root).(map[string]any)
	parent, index, ok := locate(result, idShortPath)
	if !ok || index < 0 {
		return nil
	}
	setChildren(parent, slices.Delete(childrenOf(parent), index, index+1))
	return submodelFrom(result, true)
}

// WithElement gives a copy of the submodel with the element at the ID-short
// path: it replaces the element there, or is appended to the children of the
// parent if there is none yet. It is nil if there is no submodel or no
// parent of the path.
func WithElement(submodel types.ISubmodel, idShortPath string, element types.ISubmodelElement) types.ISubmodel {
	root, okRoot := canonicalOf(submodel)
	canonical, okElement := canonicalOf(element)
	if !okRoot || !okElement {
		return nil
	}
	return submodelFrom(withElement(root, idShortPath, canonical))
}

// Added checks that after is before with the element added among the
// children of the element at parentPath, or among the top-level elements if
// parentPath is nil.
//
// Part 2 does not say where a new item of a submodel element list goes, so
// any position is accepted, as long as the other items keep their order.
func Added(before types.ISubmodel, after types.ISubmodel, parentPath *string, element types.ISubmodelElement) bool {
	b, okB := canonicalOf(before)
	a, okA := canonicalOf(after)
	e, okE := canonicalOf(element)
	if !okB || !okA || !okE {
		return false
	}
	parent := at(b, parentPath)
	if parent == nil || !canHaveChildren(parent) {
		return false
	}

	positions := []int{len(childrenOf(parent))}
	if modelTypeOf(parent) == "SubmodelElementList" {
		positions = positions[:0]
		for position := range len(childrenOf(parent)) + 1 {
			positions = append(positions, position)
		}
	}
	for _, position := range positions {
		candidate := deepCopy(b).(map[string]any)
		candidateParent := at(candidate, parentPath)
		setChildren(candidateParent, slices.Insert(childrenOf(candidateParent), position, deepCopy(e)))
		if sameAs(sortNamed(candidate).(map[string]any), a) {
			return true
		}
	}
	return false
}

// ChangedOnlyAt checks that before and after differ at most at the ID-short
// path. The element must exist in after; if it does not exist in before, it
// must have been added to its parent.
func ChangedOnlyAt(before types.ISubmodel, after types.ISubmodel, idShortPath string) bool {
	b, okB := canonicalOf(before)
	a, okA := canonicalOf(after)
	if !okB || !okA {
		return false
	}
	return changedOnlyAt(b, a, idShortPath)
}

func changedOnlyAt(b map[string]any, a map[string]any, idShortPath string) bool {
	element := find(a, idShortPath)
	if element == nil {
		return false
	}
	expected, ok := withElement(b, idShortPath, element)
	return ok && sameAs(expected, a)
}

// ChangedOnlyIn checks that after differs from before at most in the
// properties of the element at the ID-short path, given as the names of the
// JSON serialization, such as "contentType".
func ChangedOnlyIn(before types.ISubmodel, after types.ISubmodel, idShortPath string, properties ...string) bool {
	b, okB := canonicalOf(before)
	a, okA := canonicalOf(after)
	if !okB || !okA {
		return false
	}
	oldElement, newElement := find(b, idShortPath), find(a, idShortPath)
	if oldElement == nil || newElement == nil {
		return false
	}

	expectedElement := deepCopy(oldElement).(map[string]any)
	for _, property := range properties {
		if value, ok := newElement[property]; ok {
			expectedElement[property] = value
		} else {
			delete(expectedElement, property)
		}
	}
	expected, ok := withElement(b, idShortPath, expectedElement)
	return ok && sameAs(expected, a)
}

// withoutValues removes the values from the JSON of an element, at all
// depths.
func withoutValues(value any) any {
	switch v := value.(type) {
	case []any:
		result := make([]any, len(v))
		for i, item := range v {
			result[i] = withoutValues(item)
		}
		return result

	case map[string]any:
		modelType := modelTypeOf(v)
		children, hasNamedChildren := namedChildrenKeys[modelType]
		result := map[string]any{}
		for key, item := range v {
			if slices.Contains(valueKeys[modelType], key) && (!hasNamedChildren || key != children) {
				continue
			}
			if hasNamedChildren && key == children {
				item = withoutValues(item)
			}
			result[key] = item
		}
		return result

	default:
		return value
	}
}

// contentOf gives the value and the children of the JSON of an element,
// which a patch of its metadata must not change.
func contentOf(element map[string]any) map[string]any {
	modelType := modelTypeOf(element)
	keys := slices.Clone(valueKeys[modelType])
	if key, ok := namedChildrenKeys[modelType]; ok {
		keys = append(keys, key)
	}
	result := map[string]any{}
	for _, key := range keys {
		if value, ok := element[key]; ok {
			result[key] = value
		}
	}
	return result
}

// patched checks that the element at the path (the submodel if nil) is the
// only change, and that the part of it given by part stayed the same.
func patched(before types.ISubmodel, after types.ISubmodel, idShortPath *string, part func(map[string]any) any) bool {
	b, okB := canonicalOf(before)
	a, okA := canonicalOf(after)
	if !okB || !okA {
		return false
	}
	if idShortPath != nil && !changedOnlyAt(b, a, *idShortPath) {
		return false
	}
	oldElement, newElement := at(b, idShortPath), at(a, idShortPath)
	return oldElement != nil && newElement != nil &&
		reflect.DeepEqual(part(oldElement), part(newElement))
}

// MetadataPatched checks that a patch of the metadata of the element at the
// ID-short path, or of the submodel if the path is nil, changed nothing but
// the metadata.
//
// Part 2 notes that "values remain unchanged with content=metadata".
// Moreover, the metadata do not include the children, so the children stay
// as they were, too.
func MetadataPatched(before types.ISubmodel, after types.ISubmodel, idShortPath *string) bool {
	return patched(before, after, idShortPath, func(element map[string]any) any {
		return contentOf(element)
	})
}

// ValuesPatched checks that a patch in the ValueOnly format of the element
// at the ID-short path, or of the whole submodel if the path is nil, changed
// nothing but the values.
func ValuesPatched(before types.ISubmodel, after types.ISubmodel, idShortPath *string) bool {
	return patched(before, after, idShortPath, func(element map[string]any) any {
		return withoutValues(element)
	})
}

// valueOnly gives the ValueOnly serialization of the instance as decoded
// JSON, so that it compares with reflect.DeepEqual.
func valueOnly(instance types.IClass) (any, error) {
	value, err := valueonly.Serialize(instance)
	if err != nil {
		return nil, err
	}
	data, err := jsonbody.Marshal(value, false)
	if err != nil {
		return nil, err
	}
	var result any
	err = json.Unmarshal(data, &result)
	return result, err
}

// contains checks that the ValueOnly stored carries everything in sent.
//
// The objects of the ValueOnly format name the elements by their ID-shorts,
// so stored may have more of them than sent; the arrays, the values of the
// submodel element lists and of the multi-language properties, must match
// item by item.
func contains(sent any, stored any) bool {
	switch s := sent.(type) {
	case nil:
		return true
	case map[string]any:
		object, ok := stored.(map[string]any)
		if !ok {
			return false
		}
		for key, value := range s {
			item, ok := object[key]
			if !ok || !contains(value, item) {
				return false
			}
		}
		return true
	case []any:
		items, ok := stored.([]any)
		if !ok || len(items) != len(s) {
			return false
		}
		for i := range s {
			if !contains(s[i], items[i]) {
				return false
			}
		}
		return true
	default:
		return reflect.DeepEqual(sent, stored)
	}
}

// ValuesStored checks that the normal view after gives back the values of
// a patch, sent in the ValueOnly format for the element at the ID-short
// path, or for the whole submodel if the path is nil.
//
// Part 2 defines the ValueOnly format as a serialization of the same
// submodel, so serializing the stored submodel in the ValueOnly format gives
// back the values which were sent. The elements which the patch does not
// name may keep their values, since Part 2 does not say whether a patch
// removes them.
func ValuesStored(sent types.IClass, after types.ISubmodel, idShortPath *string) bool {
	if isNil(after) {
		return false
	}
	var stored types.IClass = after
	if idShortPath != nil {
		element := Find(after, *idShortPath)
		if element == nil {
			return false
		}
		stored = element
	}

	sentValues, errSent := valueOnly(sent)
	storedValues, errStored := valueOnly(stored)
	if errSent != nil || errStored != nil {
		// The client could not have sent the values, so there is nothing to
		// compare.
		return true
	}
	return contains(sentValues, storedValues)
}
