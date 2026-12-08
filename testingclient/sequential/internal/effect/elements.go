// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package effect

import (
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/internal/snapshot"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

// The effects of the operations on the submodel elements, which the Submodel
// API, the Submodel Repository API, the AAS API and the AAS Repository API
// share. Each gives the post function of [Run] or [RunNone], with the
// submodel read before and after the call.

// Submodel is the state of the submodel around a call.
type Submodel = snapshot.State[types.ISubmodel]

// ElementPosted checks that the server adds the top-level element, and
// leaves the rest of the submodel as it was.
func ElementPosted(element types.ISubmodelElement) func(*Call, types.ISubmodelElement, Submodel, Submodel) {
	return func(c *Call, _ types.ISubmodelElement, before, after Submodel) {
		c.Ensure(snapshot.Added(before.Value, after.Value, nil, element),
			"The server adds the element, and leaves the rest of the submodel as it was")
	}
}

// ElementPostedByPath checks that the server adds the element to its parent
// at the ID-short path, and leaves the rest of the submodel as it was.
func ElementPostedByPath(
	idShortPath string, element types.ISubmodelElement,
) func(*Call, types.ISubmodelElement, Submodel, Submodel) {
	return func(c *Call, _ types.ISubmodelElement, before, after Submodel) {
		c.Ensure(snapshot.Added(before.Value, after.Value, &idShortPath, element),
			"The server adds the element to its parent, and leaves the rest of the submodel as it was")
	}
}

// ElementPut checks that the server answers 201 exactly if the element did
// not exist before, stores the element as sent, and leaves the rest of the
// submodel as it was.
func ElementPut(idShortPath string, element types.ISubmodelElement) func(*Call, Submodel, Submodel) {
	return func(c *Call, before, after Submodel) {
		c.Created(snapshot.Find(before.Value, idShortPath) != nil, "element")
		c.Ensure(snapshot.Same(snapshot.WithElement(before.Value, idShortPath, element), after.Value),
			"The server stores the element as sent, and leaves the rest of the submodel as it was")
	}
}

// ElementPatched checks that the patch changes only the element at the
// ID-short path; Part 2 does not say how a patch merges with the stored
// element.
func ElementPatched(idShortPath string) func(*Call, Submodel, Submodel) {
	return func(c *Call, before, after Submodel) {
		c.Ensure(snapshot.ChangedOnlyAt(before.Value, after.Value, idShortPath),
			"The patch changes only the element at the path")
	}
}

// ElementDeleted checks that the server removes the element, and leaves the
// rest of the submodel as it was.
func ElementDeleted(idShortPath string) func(*Call, Submodel, Submodel) {
	return func(c *Call, before, after Submodel) {
		c.Ensure(snapshot.Same(snapshot.Without(before.Value, idShortPath), after.Value),
			"The server removes the element, and leaves the rest of the submodel as it was")
	}
}

// ElementMetadataPatched checks that a patch of the metadata leaves the value
// and the children of the element, and the rest of the submodel, as they
// were.
func ElementMetadataPatched(idShortPath string) func(*Call, Submodel, Submodel) {
	return func(c *Call, before, after Submodel) {
		c.Ensure(snapshot.MetadataPatched(before.Value, after.Value, &idShortPath),
			"The patch of the metadata leaves the value and the children of the element, "+
				"and the rest of the submodel, as they were")
	}
}

// ElementValuesPatched checks that a patch in the ValueOnly format changes
// nothing but the values of the element, and that its normal view gives back
// the values which were patched.
func ElementValuesPatched(idShortPath string, element types.ISubmodelElement) func(*Call, Submodel, Submodel) {
	return func(c *Call, before, after Submodel) {
		c.Ensure(snapshot.ValuesPatched(before.Value, after.Value, &idShortPath),
			"The patch of the values changes nothing but the values of the element")
		c.Ensure(snapshot.ValuesStored(element, after.Value, &idShortPath),
			"The normal view of the element gives back the values which were patched")
	}
}
