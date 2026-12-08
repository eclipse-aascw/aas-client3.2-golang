// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package client_test

import (
	"errors"
	"reflect"
	"strconv"
	"testing"

	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

func page(ids []string, cursor *string) types.IGetSubmodelsResult {
	pagingMetadata := types.NewPagingMetadata()
	pagingMetadata.SetCursor(cursor)

	result := types.NewGetSubmodelsResult(pagingMetadata)
	if ids != nil {
		submodels := make([]types.ISubmodel, 0, len(ids))
		for _, id := range ids {
			submodels = append(submodels, types.NewSubmodel(id))
		}
		result.SetResult(submodels)
	}
	return result
}

// fakeServer gives the pages by the cursor, and records the cursors.
type fakeServer struct {
	pages   map[string]types.IGetSubmodelsResult
	cursors []string
}

// getAllSubmodels stands for submodelrepository.GetAllSubmodels; the cursor
// nil is recorded as "<nil>".
func (s *fakeServer) getAllSubmodels(cursor *string) (types.IGetSubmodelsResult, error) {
	key := "<nil>"
	if cursor != nil {
		key = *cursor
	}
	s.cursors = append(s.cursors, key)

	result, ok := s.pages[key]
	if !ok {
		return nil, errors.New("no such page: " + key)
	}
	return result, nil
}

// collect follows the pages, and gives the identifiers and the error.
func collect(server *fakeServer) ([]string, error) {
	var ids []string
	// The type arguments are inferred from fetch.
	for aSubmodel, err := range client.All(server.getAllSubmodels) {
		if err != nil {
			return ids, err
		}
		ids = append(ids, aSubmodel.ID())
	}
	return ids, nil
}

func TestAllFollowsTheCursors(t *testing.T) {
	server := &fakeServer{pages: map[string]types.IGetSubmodelsResult{
		"<nil>": page([]string{"1", "2"}, new("c1")),
		"c1":    page([]string{}, new("c2")),
		"c2":    page([]string{"3"}, nil),
	}}

	ids, err := collect(server)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual([]string{"1", "2", "3"}, ids) {
		t.Fatalf("unexpected identifiers: %v", ids)
	}
	if !reflect.DeepEqual([]string{"<nil>", "c1", "c2"}, server.cursors) {
		t.Fatalf("unexpected cursors: %v", server.cursors)
	}
}

func TestAllWithoutResult(t *testing.T) {
	server := &fakeServer{pages: map[string]types.IGetSubmodelsResult{
		"<nil>": page(nil, nil),
	}}

	ids, err := collect(server)
	if err != nil || len(ids) != 0 {
		t.Fatalf("expected no identifiers and no error, but got %v and %v", ids, err)
	}
}

func TestAllStopsAtAnEmptyCursor(t *testing.T) {
	server := &fakeServer{pages: map[string]types.IGetSubmodelsResult{
		"<nil>": page([]string{"1"}, new("")),
	}}

	ids, err := collect(server)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual([]string{"1"}, ids) || !reflect.DeepEqual([]string{"<nil>"}, server.cursors) {
		t.Fatalf("unexpected identifiers %v or cursors %v", ids, server.cursors)
	}
}

func TestAllIsLazy(t *testing.T) {
	server := &fakeServer{pages: map[string]types.IGetSubmodelsResult{
		"<nil>": page([]string{"1"}, new("c1")),
		"c1":    page([]string{"2"}, nil),
	}}

	items := client.All(server.getAllSubmodels)
	if len(server.cursors) != 0 {
		t.Fatalf("expected no fetch before the iteration")
	}

	for _, err := range items {
		if err != nil {
			t.Fatal(err)
		}
		break
	}
	if !reflect.DeepEqual([]string{"<nil>"}, server.cursors) {
		t.Fatalf("expected only the first page, but got the cursors %v", server.cursors)
	}
}

func TestAllReportsARepeatedCursor(t *testing.T) {
	server := &fakeServer{pages: map[string]types.IGetSubmodelsResult{
		"<nil>": page([]string{"1"}, new("c1")),
		"c1":    page([]string{"2"}, new("c2")),
		"c2":    page([]string{"3"}, new("c1")),
	}}

	ids, err := collect(server)

	var repeated *client.RepeatedCursorError
	if !errors.As(err, &repeated) || repeated.Cursor != "c1" {
		t.Fatalf("expected a RepeatedCursorError of c1, but got %v", err)
	}
	if !reflect.DeepEqual([]string{"1", "2", "3"}, ids) {
		t.Fatalf("unexpected identifiers: %v", ids)
	}
}

func TestAllReportsTheErrorOfAPage(t *testing.T) {
	server := &fakeServer{pages: map[string]types.IGetSubmodelsResult{
		"<nil>": page([]string{"1"}, new("missing")),
	}}

	ids, err := collect(server)
	if err == nil || !reflect.DeepEqual([]string{"1"}, ids) {
		t.Fatalf("expected the error after the first page, but got %v and %v", ids, err)
	}
}

func TestAllOverIDs(t *testing.T) {
	pages := []*client.IDsResult{
		client.NewIDsResult(nil, []string{"a"}),
	}
	var got []string
	for id, err := range client.All(func(*string) (*client.IDsResult, error) { return pages[0], nil }) {
		if err != nil {
			t.Fatal(err)
		}
		got = append(got, id)
	}
	if !reflect.DeepEqual([]string{"a"}, got) {
		t.Fatalf("unexpected identifiers: %v", got)
	}
}

func TestAllStopsAfterTooManyEmptyPages(t *testing.T) {
	// endless gives empty pages with new cursors forever, except for an item
	// on the page itemAt.
	endless := func(itemAt int) (func(*string) (types.IGetSubmodelsResult, error), *int) {
		fetches := 0
		return func(*string) (types.IGetSubmodelsResult, error) {
			fetches++
			ids := []string{}
			if fetches == itemAt {
				ids = []string{"1"}
			}
			return page(ids, new(strconv.Itoa(fetches))), nil
		}, &fetches
	}

	fetch, fetches := endless(0)
	var err error
	for _, err = range client.All(fetch) {
		if err != nil {
			break
		}
	}
	if !errors.Is(err, client.ErrTooManyEmptyPages) || *fetches != client.MaxEmptyPages {
		t.Fatalf("expected ErrTooManyEmptyPages after %d pages, but got %v after %d",
			client.MaxEmptyPages, err, *fetches)
	}

	// NOTE: A page with items starts the count again.
	fetch, fetches = endless(client.MaxEmptyPages - 1)
	for _, err = range client.All(fetch) {
		if err != nil {
			break
		}
	}
	if !errors.Is(err, client.ErrTooManyEmptyPages) || *fetches != 2*client.MaxEmptyPages-1 {
		t.Fatalf("expected ErrTooManyEmptyPages after %d pages, but got %v after %d",
			2*client.MaxEmptyPages-1, err, *fetches)
	}
}
