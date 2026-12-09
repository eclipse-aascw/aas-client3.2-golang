// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package client

import (
	"fmt"
	"iter"

	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

// Page is a paged result, such as types.IGetSubmodelsResult or [*IDsResult].
//
// All the paged results of aas-core3.2-golang implement it.
type Page[T any] interface {
	// Result gives the items of the page.
	Result() []T

	// PagingMetadata gives the cursor to the next page.
	PagingMetadata() types.IPagingMetadata
}

// RepeatedCursorError signals that the server gave a cursor which it has
// already given before, so that following it would never end.
type RepeatedCursorError struct {
	// Cursor is the repeated cursor.
	Cursor string
}

// Error describes the repeated cursor.
func (e *RepeatedCursorError) Error() string {
	return fmt.Sprintf(
		"the server gave the cursor %q for the second time, "+
			"so following it would never end",
		e.Cursor,
	)
}

// All iterates over the items of all the pages which fetch gives, starting
// with the cursor nil, and following the cursors of the pages.
//
// Each page is fetched only when the iteration reaches it. The iterator
// yields the error of a page with the zero value of the item, and stops
// after it. It stops at the first page without a cursor, and also at an empty
// cursor, which the specification forbids (Constraint AASa-001), since
// passing it back would most probably restart the listing. If the server
// gives a cursor which it has already given before, the iterator yields a
// [*RepeatedCursorError].
//
// A page may have fewer items than the limit, even none: a server which
// filters the items by the access rules after paging them gives empty pages
// legitimately. Hence a server which keeps giving empty pages with ever new
// cursors keeps the iteration going; a deadline in the context of the calls
// in fetch bounds it. Set one when the server is not known to end its
// listings: the Eclipse AASX Server 3.1, for example, lists no shell
// descriptors, but gives a new cursor on every empty page.
//
// For example:
//
//	pages := client.All(func(cursor *string) (types.IGetSubmodelsResult, error) {
//		return submodelrepository.GetAllSubmodels(
//			ctx, server, &submodelrepository.GetAllSubmodelsOptions{Cursor: cursor},
//		)
//	})
//	for aSubmodel, err := range pages {
//		if err != nil {
//			return err
//		}
//		fmt.Println(aSubmodel.ID())
//	}
func All[T any, P Page[T]](fetch func(cursor *string) (P, error)) iter.Seq2[T, error] {
	return func(yield func(T, error) bool) {
		var zero T
		seen := make(map[string]struct{})

		var cursor *string
		for {
			page, err := fetch(cursor)
			if err != nil {
				yield(zero, err)
				return
			}

			for _, item := range page.Result() {
				if !yield(item, nil) {
					return
				}
			}

			metadata := page.PagingMetadata()
			if metadata == nil || metadata.Cursor() == nil || *metadata.Cursor() == "" {
				return
			}

			next := *metadata.Cursor()
			if _, ok := seen[next]; ok {
				yield(zero, &RepeatedCursorError{Cursor: next})
				return
			}
			seen[next] = struct{}{}

			cursor = &next
		}
	}
}
