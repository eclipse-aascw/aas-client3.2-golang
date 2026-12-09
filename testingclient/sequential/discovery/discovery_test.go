// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package discovery_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	"github.com/eclipse-aascw/aas-client3.2-golang/internal/golden"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/sequential/discovery"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/sequential/internal/effecttest"
	"github.com/eclipse-aascw/aas-core3.2-golang/jsonization"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

// links answers with the specific asset IDs of the values.
func links(t *testing.T, statusCode int, values ...string) golden.Response {
	jsonables := []any{}
	for _, value := range values {
		jsonable, err := jsonization.ToJsonable(types.NewSpecificAssetID("serialNumber", value))
		if err != nil {
			t.Fatal(err)
		}
		jsonables = append(jsonables, jsonable)
	}
	return golden.RawJSON(t, statusCode, jsonables)
}

func TestAssetLinkEffects(t *testing.T) {
	post := func(ctx context.Context, s client.Server) error {
		_, err := discovery.PostAllAssetLinksByID(ctx, s, effecttest.ShellID,
			[]types.ISpecificAssetID{types.NewSpecificAssetID("serialNumber", "1")})
		return err
	}
	deleteLinks := func(ctx context.Context, s client.Server) error {
		return discovery.DeleteAllAssetLinksByID(ctx, s, effecttest.ShellID)
	}

	effecttest.RunCases(t, []effecttest.Case{
		{Name: "post replaces", Responses: []golden.Response{
			links(t, http.StatusOK, "0"), links(t, http.StatusCreated, "1"), links(t, http.StatusOK, "1"),
		}, Call: post},
		{Name: "post adds", Responses: []golden.Response{
			links(t, http.StatusOK, "0"), links(t, http.StatusCreated, "1"), links(t, http.StatusOK, "0", "1"),
		}, Call: post, Want: "exactly the sent ones"},
		{Name: "delete gives no links", Responses: []golden.Response{
			links(t, http.StatusOK, "1"), golden.NoContent(), links(t, http.StatusOK),
		}, Call: deleteLinks},
		{Name: "delete gives 404", Responses: []golden.Response{
			links(t, http.StatusOK, "1"), golden.NoContent(), effecttest.NotFound(),
		}, Call: deleteLinks},
		{Name: "delete keeps the links", Responses: []golden.Response{
			links(t, http.StatusOK, "1"), golden.NoContent(), links(t, http.StatusOK, "1"),
		}, Call: deleteLinks, Want: "The deleted asset links are gone"},
	})
}
