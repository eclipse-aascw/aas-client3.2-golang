// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package discovery_test

import (
	"errors"
	"net/http"
	"reflect"
	"slices"
	"testing"

	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	"github.com/eclipse-aascw/aas-client3.2-golang/discovery"
	"github.com/eclipse-aascw/aas-client3.2-golang/internal/golden"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

// aasID contains characters which need encoding.
const aasID = "https://example.com/ids/aas/1?x=ü"

// dir is the directory of the golden files of the small APIs in testdata/;
// only the cases of the discovery are here.
const dir = "small_apis/"

// none adapts an operation without a result to golden.Call.
func none(err error) (struct{}, error) {
	return struct{}{}, err
}

func jsonables(t *testing.T, links []types.ISpecificAssetID) []any {
	t.Helper()
	result := make([]any, len(links))
	for i, link := range links {
		result[i] = golden.Jsonable(t, link)
	}
	return result
}

func TestGetAllAssetAdministrationShellIDsByAssetLink(t *testing.T) {
	got := golden.Call(t, dir+"get_all_asset_administration_shell_ids_by_asset_link",
		golden.RawJSON(t, http.StatusOK, map[string]any{
			"paging_metadata": map[string]any{"cursor": "next"},
			"result":          []any{aasID},
		}),
		func(server client.Server) (*client.IDsResult, error) {
			return discovery.GetAllAssetAdministrationShellIDsByAssetLink(t.Context(), server,
				&discovery.GetAllAssetAdministrationShellIDsByAssetLinkOptions{
					AssetIDs: []types.ISpecificAssetID{
						types.NewSpecificAssetID("globalAssetId", "urn:a:1"),
						types.NewSpecificAssetID("serialNumber", "1"),
					},
					Limit:  new(2),
					Cursor: new("abc"),
				})
		})
	if !slices.Equal(got.Result(), []string{aasID}) {
		t.Fatalf("expected [%s], but got %v", aasID, got.Result())
	}
	if cursor := got.PagingMetadata().Cursor(); cursor == nil || *cursor != "next" {
		t.Fatalf("expected the cursor next, but got %v", cursor)
	}
}

func TestSearchAllAssetAdministrationShellIDsByAssetLink(t *testing.T) {
	got := golden.Call(t, dir+"search_all_asset_administration_shell_ids_by_asset_link",
		golden.RawJSON(t, http.StatusOK, map[string]any{"paging_metadata": map[string]any{}, "result": []any{}}),
		func(server client.Server) (*client.IDsResult, error) {
			return discovery.SearchAllAssetAdministrationShellIDsByAssetLink(t.Context(), server,
				[]types.IAssetLink{types.NewAssetLink("globalAssetId", "urn:a:1")},
				&discovery.SearchAllAssetAdministrationShellIDsByAssetLinkOptions{Limit: new(2)})
		})
	if len(got.Result()) != 0 {
		t.Fatalf("expected no identifiers, but got %v", got.Result())
	}
}

func TestGetAllAssetLinksByID(t *testing.T) {
	links := []types.ISpecificAssetID{types.NewSpecificAssetID("serialNumber", "1")}
	got := golden.Call(t, dir+"get_all_asset_links_by_id",
		golden.RawJSON(t, http.StatusOK, jsonables(t, links)),
		func(server client.Server) ([]types.ISpecificAssetID, error) {
			return discovery.GetAllAssetLinksByID(t.Context(), server, aasID)
		})
	if !reflect.DeepEqual(jsonables(t, links), jsonables(t, got)) {
		t.Fatalf("expected %v, but got %v", jsonables(t, links), jsonables(t, got))
	}
}

func TestPostAllAssetLinksByID(t *testing.T) {
	links := []types.ISpecificAssetID{types.NewSpecificAssetID("globalAssetId", "urn:a:1")}
	got := golden.Call(t, dir+"post_all_asset_links_by_id",
		golden.RawJSON(t, http.StatusCreated, jsonables(t, links)),
		func(server client.Server) ([]types.ISpecificAssetID, error) {
			return discovery.PostAllAssetLinksByID(t.Context(), server, aasID, links)
		})
	if len(got) != 1 {
		t.Fatalf("expected a single link, but got %d", len(got))
	}
}

func TestDeleteAllAssetLinksByID(t *testing.T) {
	golden.Call(t, dir+"delete_all_asset_links_by_id", golden.NoContent(),
		func(server client.Server) (struct{}, error) {
			return none(discovery.DeleteAllAssetLinksByID(t.Context(), server, aasID))
		})
}

func TestInvalidLinksAreRefused(t *testing.T) {
	for _, jsonable := range []any{
		map[string]any{"name": "x", "value": "y"},
		[]any{map[string]any{"name": "x"}},
		[]any{"x"},
	} {
		server, _ := golden.NewServer(golden.RawJSON(t, http.StatusOK, jsonable))
		_, err := discovery.GetAllAssetLinksByID(t.Context(), server, aasID)
		var unexpected *client.UnexpectedResponseError
		if !errors.As(err, &unexpected) {
			t.Fatalf("%v: expected an UnexpectedResponseError, but got %v", jsonable, err)
		}
	}
}

func TestNilLinksAreRefusedBeforeSending(t *testing.T) {
	server, transport := golden.NewServer()

	_, err := discovery.PostAllAssetLinksByID(t.Context(), server, aasID, []types.ISpecificAssetID{nil})
	if !errors.Is(err, client.ErrInvalidArgument) {
		t.Fatalf("expected ErrInvalidArgument, but got %v", err)
	}

	_, err = discovery.SearchAllAssetAdministrationShellIDsByAssetLink(t.Context(), server, []types.IAssetLink{nil}, nil)
	if !errors.Is(err, client.ErrInvalidArgument) {
		t.Fatalf("expected ErrInvalidArgument, but got %v", err)
	}

	_, err = discovery.GetAllAssetAdministrationShellIDsByAssetLink(t.Context(), server,
		&discovery.GetAllAssetAdministrationShellIDsByAssetLinkOptions{AssetIDs: []types.ISpecificAssetID{nil}})
	if !errors.Is(err, client.ErrInvalidArgument) {
		t.Fatalf("expected ErrInvalidArgument, but got %v", err)
	}

	if len(transport.Exchanges()) != 0 {
		t.Fatalf("expected no request, but got %d", len(transport.Exchanges()))
	}
}
