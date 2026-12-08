// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package check

import (
	"encoding/json"
	"net/url"
	"strings"

	"github.com/eclipse-aascw/aas-client3.2-golang/internal/bulk"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

// The checks of the Discovery API and of the Async Bulk APIs.

// GlobalAssetIDsWithoutExternalSubjectID requires that no specific asset ID
// named globalAssetId has an external subject ID, which Part 2 forbids.
func (c *Call) GlobalAssetIDsWithoutExternalSubjectID(assetIDs []types.ISpecificAssetID) {
	for _, assetID := range assetIDs {
		c.Require(isNil(assetID) || assetID.Name() != "globalAssetId" || isNil(assetID.ExternalSubjectID()),
			"Part 2 forbids an external subject ID for the global asset ID")
	}
}

// RedirectsToTheBulkResult ensures that the response redirects to the result
// of the bulk operation with the handle.
func (c *Call) RedirectsToTheBulkResult(x *Exchange, handleID string) {
	c.Ensure(RedirectsToTheBulkResult(x.Header.Get("Location"), handleID),
		"a finished bulk operation must redirect to %s{handleId} with the same handle, but the location is %q",
		bulk.ResultSegment, x.Header.Get("Location"))
}

// RedirectsToTheBulkResult checks that the location leads to the result of
// the bulk operation with the handle: the specification fixes the result
// endpoint at /bulk/result/{handleId}, so the path of the location must end
// with it.
func RedirectsToTheBulkResult(location string, handleID string) bool {
	if location == "" {
		return false
	}
	parsed, err := url.Parse(location)
	if err != nil {
		return false
	}
	path := parsed.EscapedPath()
	index := strings.LastIndex(path, bulk.ResultSegment)
	if index < 0 {
		return false
	}
	segment := path[index+len(bulk.ResultSegment):]
	unescaped, err := url.PathUnescape(segment)
	return err == nil && !strings.Contains(segment, "/") && unescaped == handleID
}

// SameAssetLinks checks that got links the same asset IDs as expected.
//
// Part 2 lets the server ignore the semantic IDs of the specific asset IDs,
// and does not order the links, so the names, the values and the external
// subject IDs are compared, regardless of the order.
func SameAssetLinks(expected []types.ISpecificAssetID, got []types.ISpecificAssetID) bool {
	keys := func(assetIDs []types.ISpecificAssetID) []string {
		result := make([]string, len(assetIDs))
		for i, assetID := range assetIDs {
			var subject any
			if !isNil(assetID.ExternalSubjectID()) {
				subject, _ = Canonical(assetID.ExternalSubjectID())
			}
			data, _ := json.Marshal([]any{assetID.Name(), assetID.Value(), subject})
			result[i] = string(data)
		}
		return result
	}
	return SameItems(keys(expected), keys(got))
}
