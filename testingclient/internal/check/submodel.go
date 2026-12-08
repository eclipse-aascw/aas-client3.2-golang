// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package check

import (
	"slices"

	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

// The postconditions of the operations on a submodel, which the Submodel
// Repository API, the Asset Administration Shell Repository API, the Submodel
// API and the Asset Administration Shell API share. The submodel identifier
// is nil where the client does not know it, as at the endpoint of the
// Submodel API.

// GotSubmodel checks a returned submodel: GetSubmodelByID and
// GetSubmodelVersionByIDAndDate.
func (c *Call) GotSubmodel(
	x *Exchange, submodelIdentifier *string, level *types.Level, extent *types.Extent, got types.ISubmodel,
) {
	c.JSON(x)
	c.Verifies("submodel", got)
	if submodelIdentifier != nil {
		c.ID("submodel", got.ID(), *submodelIdentifier)
	}
	c.BlobValuesOmitted(extent, got)
	c.RespectsLevel(level, got)
}

// GotSubmodelMetadata checks the returned metadata of a submodel.
func (c *Call) GotSubmodelMetadata(x *Exchange, submodelIdentifier *string, got types.ISubmodelMetadata) {
	c.JSON(x)
	c.Verifies("metadata of the submodel", got)
	if submodelIdentifier != nil {
		c.ID("submodel", got.ID(), *submodelIdentifier)
	}
}

// GotSubmodelReference checks the returned reference to a submodel.
func (c *Call) GotSubmodelReference(x *Exchange, submodelIdentifier *string, got types.IReference) {
	c.JSON(x)
	c.Verifies("reference", got)
	c.ModelReferenceTo(got, types.KeyTypesSubmodel, submodelIdentifier)
}

// GotPaths checks the returned ID-short paths of a submodel (idShortPath is
// nil) or of an element.
func (c *Call) GotPaths(x *Exchange, level *types.Level, idShortPath *string, got []string) {
	c.JSON(x)
	c.PathItems(got)
	if idShortPath != nil {
		c.Ensure(slices.Contains(got, *idShortPath), "the paths must include the path of the element itself")
		for _, path := range got {
			c.Ensure(IsWithin(path, *idShortPath),
				"the paths must be those of the element and of its descendants, but got %q", path)
		}
	}
	c.RespectsLevelOfPaths(level, got, idShortPath)
}

// GotElements checks a returned page of submodel elements.
func (c *Call) GotElements(x *Exchange, limit *int, extent *types.Extent, got types.IGetSubmodelElementsResult) {
	c.JSON(x)
	c.Verifies("page", got)
	c.AtMost(len(got.Result()), limit)
	c.BlobValuesOmitted(extent, got)
}

// GotElementsValueOnly checks a returned page of the values of submodel
// elements.
func (c *Call) GotElementsValueOnly(x *Exchange, limit *int, got types.IGetSubmodelElementsValueResult) {
	c.JSON(x)
	c.Verifies("page", got)
	c.AtMost(len(got.Result()), limit)
	c.Ensure(SingleEntryObjects(got.Result()),
		"each item must map the ID-short of a submodel element to its value")
}

// GotElementsReference checks a returned page of references to the
// top-level elements of a submodel.
func (c *Call) GotElementsReference(
	x *Exchange, submodelIdentifier *string, limit *int, got types.IGetReferencesResult,
) {
	c.JSON(x)
	c.Verifies("page", got)
	c.AtMost(len(got.Result()), limit)
	for _, reference := range got.Result() {
		keys := reference.Keys()
		c.Ensure(
			reference.Type() == types.ReferenceTypesModelReference && len(keys) == 2 &&
				keys[0].Type() == types.KeyTypesSubmodel &&
				(submodelIdentifier == nil || keys[0].Value() == *submodelIdentifier),
			"each reference must refer to a top-level element of the submodel")
	}
}

// GotPage checks a returned page by its content type, its verification and
// its limit.
func (c *Call) GotPage(x *Exchange, limit *int, count int, page types.IClass) {
	c.JSON(x)
	c.Verifies("page", page)
	c.AtMost(count, limit)
}

// PostedElement checks a created submodel element.
func (c *Call) PostedElement(x *Exchange, sent types.ISubmodelElement, got types.ISubmodelElement) {
	c.JSON(x)
	c.Verifies("submodel element", got)
	c.Same("submodel element", sent, got)
}

// GotElement checks a returned submodel element at the ID-short path.
func (c *Call) GotElement(
	x *Exchange, idShortPath string, level *types.Level, extent *types.Extent, got types.ISubmodelElement,
) {
	c.JSON(x)
	c.Verifies("submodel element", got)
	c.idShortAtEnd(idShortPath, got.IDShort())
	c.BlobValuesOmitted(extent, got)
	c.RespectsLevel(level, got)
}

// GotElementMetadata checks the returned metadata of a submodel element.
func (c *Call) GotElementMetadata(x *Exchange, idShortPath string, got types.ISubmodelElementMetadata) {
	c.JSON(x)
	c.Verifies("metadata of the submodel element", got)
	c.idShortAtEnd(idShortPath, got.IDShort())
}

// GotElementReference checks the returned reference to a submodel element.
func (c *Call) GotElementReference(
	x *Exchange, submodelIdentifier *string, idShortPath string, got types.IReference,
) {
	c.JSON(x)
	c.Verifies("reference", got)
	c.Ensure(IsModelReferenceToElement(got, submodelIdentifier, idShortPath),
		"the keys of the reference must follow the submodel and the ID-short path %q", idShortPath)
}

// GotOperationStatus checks the status of an asynchronous invocation; if the
// client followed the redirect, the last exchange is the result, which must
// be finished.
func (c *Call) GotOperationStatus(got types.IBaseOperationResult) {
	exchanges := c.Exchanges()
	last := c.recorder.last()
	c.JSON(last)
	c.Verifies("status", got)
	if len(exchanges) > 1 {
		c.Finished(got.ExecutionState())
	}
}

// GotOperationResult checks the result of an asynchronous invocation.
func (c *Call) GotOperationResult(x *Exchange, got types.IClass, state types.ExecutionState) {
	c.JSON(x)
	c.Verifies("result", got)
	c.Finished(state)
}

// idShortAtEnd ensures that the ID-short is the end of the ID-short path,
// unless the path ends with an index.
func (c *Call) idShortAtEnd(idShortPath string, idShort *string) {
	last, ok := LastIDShort(idShortPath)
	c.Ensure(!ok || (idShort != nil && *idShort == last),
		"the server returned the element %v instead of the one at %q", deref(idShort), idShortPath)
}
