// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package client

import "github.com/eclipse-aascw/aas-core3.2-golang/types"

// IDsResult is a page of identifiers, as given by the queries which select
// the identifiers ("$select": "id") and by the Discovery API.
//
// aas-core3.2-golang formalizes the pages of the objects, such as
// types.IGetSubmodelsResult, but not the pages of the bare identifiers. An
// IDsResult is a [Page], so [All] iterates over it.
type IDsResult struct {
	pagingMetadata types.IPagingMetadata
	result         []string
}

// NewIDsResult creates a page with the identifiers result and the cursor to
// the next page in pagingMetadata.
func NewIDsResult(pagingMetadata types.IPagingMetadata, result []string) *IDsResult {
	return &IDsResult{pagingMetadata: pagingMetadata, result: result}
}

// Result gives the identifiers in the page, or nil if the server gave none.
func (r *IDsResult) Result() []string {
	return r.result
}

// PagingMetadata gives the cursor to the next page.
func (r *IDsResult) PagingMetadata() types.IPagingMetadata {
	return r.pagingMetadata
}
