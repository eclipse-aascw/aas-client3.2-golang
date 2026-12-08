// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package effect

import (
	"crypto/sha256"

	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/internal/snapshot"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

// The effects of the operations on a whole submodel and on the files of its
// elements, which the Submodel API, the Submodel Repository API, the AAS API
// and the AAS Repository API share. Each is, or gives, the post function of
// [RunNone], with the submodel read before and after the call.

// SubmodelPut checks that the server stores the submodel as sent, and
// answers 201 exactly if the submodel did not exist before.
func SubmodelPut(submodel types.ISubmodel) func(*Call, Submodel, Submodel) {
	return func(c *Call, before, after Submodel) {
		c.Created(before.Exists, "submodel")
		SubmodelReplaced(submodel)(c, before, after)
	}
}

// SubmodelReplaced checks that the server stores the submodel as sent, for
// the operations to which the OpenAPI gives only 204.
func SubmodelReplaced(submodel types.ISubmodel) func(*Call, Submodel, Submodel) {
	return func(c *Call, _, after Submodel) {
		c.Ensure(snapshot.Same(submodel, after.Value), "The server stores the submodel as sent")
	}
}

// SubmodelPatched checks that the submodel existed before the patch and
// still exists; Part 2 does not say how a patch merges with the stored
// submodel.
func SubmodelPatched(c *Call, before, after Submodel) {
	c.Ensure(before.Exists, "Part 2 updates an existing submodel with a patch, it does not create one")
	SubmodelStillExists(c, before, after)
}

// SubmodelStillExists checks that the patched submodel still exists, for the
// Submodel API, whose submodel always exists.
func SubmodelStillExists(c *Call, _, after Submodel) {
	c.Ensure(after.Exists, "The patched submodel still exists")
}

// SubmodelDeleted checks that the deleted submodel is gone.
func SubmodelDeleted(c *Call, _, after Submodel) {
	c.Ensure(!after.Exists, "The deleted submodel is gone")
}

// SubmodelMetadataPatched checks that a patch of the metadata leaves the
// submodel elements as they were.
func SubmodelMetadataPatched(c *Call, before, after Submodel) {
	c.Ensure(snapshot.MetadataPatched(before.Value, after.Value, nil),
		"The patch of the metadata leaves the submodel elements as they were")
}

// SubmodelValuesPatched checks that a patch in the ValueOnly format changes
// nothing but the values, and that the normal view of the submodel gives
// back the values which were patched.
func SubmodelValuesPatched(submodel types.ISubmodel) func(*Call, Submodel, Submodel) {
	return func(c *Call, before, after Submodel) {
		c.Ensure(snapshot.ValuesPatched(before.Value, after.Value, nil),
			"The patch of the values changes nothing but the values")
		c.Ensure(snapshot.ValuesStored(submodel, after.Value, nil),
			"The normal view of the submodel gives back the values which were patched")
	}
}

// FilePut checks that the upload changes at most the path and the content
// type of the file element at the ID-short path, and that file, which reads
// the content after the call, gives back the content with the digest.
func FilePut(
	idShortPath string, digest [sha256.Size]byte, file func() ([]byte, error),
) func(*Call, Submodel, Submodel) {
	return func(c *Call, before, after Submodel) {
		c.Ensure(snapshot.ChangedOnlyIn(before.Value, after.Value, idShortPath, "value", "contentType"),
			"The upload changes at most the path and the content type of the file element")
		c.Ensure(snapshot.HasDigest(Read(c, file), digest), "The server gives back the uploaded content")
	}
}

// FileDeleted checks that the deletion changes at most the path and the
// content type of the file element at the ID-short path, and that file,
// which reads the content after the call, finds no content.
func FileDeleted(idShortPath string, file func() ([]byte, error)) func(*Call, Submodel, Submodel) {
	return func(c *Call, before, after Submodel) {
		c.Ensure(snapshot.ChangedOnlyIn(before.Value, after.Value, idShortPath, "value", "contentType"),
			"The deletion changes at most the path and the content type of the file element")
		c.Ensure(!Read(c, file).Exists, "The deleted file is gone")
	}
}
