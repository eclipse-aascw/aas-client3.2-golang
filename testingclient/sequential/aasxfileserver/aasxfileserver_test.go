// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package aasxfileserver_test

import (
	"bytes"
	"context"
	"testing"

	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	"github.com/eclipse-aascw/aas-client3.2-golang/internal/golden"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/sequential/aasxfileserver"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/sequential/internal/effecttest"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

const packageID = "package-1"

// aasx is the content of the uploaded package.
const aasx = "PK\x03\x04"

func TestPackageEffects(t *testing.T) {
	post := func(ctx context.Context, s client.Server) error {
		_, err := aasxfileserver.PostAASXPackage(ctx, s, bytes.NewReader([]byte(aasx)), nil)
		return err
	}
	put := func(ctx context.Context, s client.Server) error {
		return aasxfileserver.PutAASXByPackageID(ctx, s, packageID, bytes.NewReader([]byte(aasx)), nil)
	}
	deletePackage := func(ctx context.Context, s client.Server) error {
		return aasxfileserver.DeleteAASXByPackageID(ctx, s, packageID)
	}
	description := types.NewPackageDescription(packageID)
	other := effecttest.Content("PK\x03\x04 but different")

	effecttest.RunCases(t, []effecttest.Case{
		{Name: "post", Responses: []golden.Response{effecttest.Created(t, description), effecttest.Content(aasx)},
			Call: post},
		{Name: "post with other content", Responses: []golden.Response{effecttest.Created(t, description), other},
			Call: post, Want: "gives back the uploaded package"},
		{Name: "put replaced", Responses: []golden.Response{other, golden.NoContent(), effecttest.Content(aasx)},
			Call: put},
		{Name: "put with other content", Responses: []golden.Response{other, golden.NoContent(), other},
			Call: put, Want: "gives back the uploaded package"},
		{Name: "delete", Responses: []golden.Response{effecttest.Content(aasx), golden.NoContent(), effecttest.NotFound()},
			Call: deletePackage},
		{Name: "delete still there", Responses: []golden.Response{effecttest.Content(aasx), golden.NoContent(), effecttest.Content(aasx)},
			Call: deletePackage, Want: "The deleted package is gone"},
	})
}
