// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package livetests

import (
	"fmt"
	"iter"
	"strconv"
	"testing"

	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

// maxEmptyPagesInARow is the number of empty pages in a row after which
// followCursors gives up.
const maxEmptyPagesInARow = 100

// followCursors iterates over the items of all the pages as [client.All]
// does, but yields an error after maxEmptyPagesInARow empty pages in a row.
//
// The client follows the cursors also through empty pages, since a server
// which filters the items after paging them gives empty pages legitimately.
// A server which gives a new cursor on every empty page would keep the live
// tests running until the timeout of go test, though, as the AASX Server does
// for the shell descriptors.
func followCursors[T any, P client.Page[T]](fetch func(cursor *string) (P, error)) iter.Seq2[T, error] {
	emptyInARow := 0
	return client.All(func(cursor *string) (P, error) {
		page, err := fetch(cursor)
		if err != nil {
			return page, err
		}
		if len(page.Result()) == 0 {
			emptyInARow++
		} else {
			emptyInARow = 0
		}
		if emptyInARow >= maxEmptyPagesInARow {
			var zero P
			return zero, fmt.Errorf(
				"the server gave %d empty pages in a row, each with a new cursor", emptyInARow)
		}
		return page, nil
	})
}

func idsPage(ids []string, cursor *string) *client.IDsResult {
	metadata := types.NewPagingMetadata()
	metadata.SetCursor(cursor)
	return client.NewIDsResult(metadata, ids)
}

func TestFollowCursorsGivesUpOnEndlessEmptyPages(t *testing.T) {
	var lastErr error
	for _, err := range followCursors(func(cursor *string) (*client.IDsResult, error) {
		next := 1
		if cursor != nil {
			next, _ = strconv.Atoi(*cursor)
			next++
		}
		return idsPage(nil, new(strconv.Itoa(next))), nil
	}) {
		lastErr = err
	}
	if lastErr == nil {
		t.Fatal("expected an error after the empty pages")
	}
}

func TestFollowCursorsThroughEmptyPagesBetweenItems(t *testing.T) {
	pages := []*client.IDsResult{idsPage([]string{"a"}, new("1"))}
	for index := range maxEmptyPagesInARow - 1 {
		pages = append(pages, idsPage(nil, new(strconv.Itoa(index+2))))
	}
	pages = append(pages, idsPage([]string{"b"}, nil))

	var got []string
	for id, err := range followCursors(func(cursor *string) (*client.IDsResult, error) {
		if cursor == nil {
			return pages[0], nil
		}
		index, _ := strconv.Atoi(*cursor)
		return pages[index], nil
	}) {
		if err != nil {
			t.Fatal(err)
		}
		got = append(got, id)
	}
	if fmt.Sprint(got) != "[a b]" {
		t.Fatalf("expected [a b], but got %v", got)
	}
}
