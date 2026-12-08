// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package client

import (
	"errors"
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

// MaxEmptyPages is the number of pages in a row which give no items but
// a cursor, after which [All] stops with [ErrTooManyEmptyPages].
//
// A server which keeps giving empty pages with new cursors would otherwise
// keep the iteration going until the context ends. The limit is generous,
// since a server which filters the items after paging them, for example by
// the access rules, gives empty pages legitimately.
const MaxEmptyPages = 100

// ErrTooManyEmptyPages is yielded by [All] after [MaxEmptyPages] pages in a
// row without items.
var ErrTooManyEmptyPages = errors.New("too many empty pages in a row")

// All iterates over the items of all the pages which fetch gives, starting
// with the cursor nil, and following the cursors of the pages.
//
// Each page is fetched only when the iteration reaches it. The iterator
// yields the error of a page with the zero value of the item, and stops
// after it. It stops at the first page without a cursor, and also at an empty
// cursor, which the specification forbids (Constraint AASa-001), since
// passing it back would most probably restart the listing. If the server
// gives a cursor which it has already given before, the iterator yields a
// [*RepeatedCursorError], and after [MaxEmptyPages] pages in a row without
// items, it yields [ErrTooManyEmptyPages].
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
		emptyPages := 0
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

			emptyPages++
			if len(page.Result()) > 0 {
				emptyPages = 0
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

			if emptyPages >= MaxEmptyPages {
				yield(zero, fmt.Errorf(
					"%w: %d pages without items, the last with the cursor %q",
					ErrTooManyEmptyPages, emptyPages, next,
				))
				return
			}

			cursor = &next
		}
	}
}
