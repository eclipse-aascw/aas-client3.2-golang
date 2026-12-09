// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package submodelrepository_test

// The tests of the effect checks which the Submodel Repository API shares
// with the other APIs on a submodel; the others are in
// testingclient/sequential.

import (
	"context"
	"io"
	"testing"

	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	"github.com/eclipse-aascw/aas-client3.2-golang/internal/golden"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/sequential/internal/effecttest"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/sequential/submodelrepository"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

const id = effecttest.SubmodelID

func TestSubmodelEffects(t *testing.T) {
	effecttest.Run(t, effecttest.API{
		PutSubmodel: func(ctx context.Context, s client.Server, sm types.ISubmodel) error {
			return submodelrepository.PutSubmodelByID(ctx, s, id, sm)
		},
		PatchSubmodel: func(ctx context.Context, s client.Server, sm types.ISubmodel) error {
			return submodelrepository.PatchSubmodelByID(ctx, s, id, sm)
		},
		PatchSubmodelMetadata: func(ctx context.Context, s client.Server, m types.ISubmodelMetadata) error {
			return submodelrepository.PatchSubmodelByIDMetadata(ctx, s, id, m)
		},
		PatchSubmodelValueOnly: func(ctx context.Context, s client.Server, sm types.ISubmodel) error {
			return submodelrepository.PatchSubmodelByIDValueOnly(ctx, s, id, sm)
		},
		PostElement: func(ctx context.Context, s client.Server, e types.ISubmodelElement) (types.ISubmodelElement, error) {
			return submodelrepository.PostSubmodelElement(ctx, s, id, e)
		},
		PostElementByPath: func(
			ctx context.Context, s client.Server, path string, e types.ISubmodelElement,
		) (types.ISubmodelElement, error) {
			return submodelrepository.PostSubmodelElementByPath(ctx, s, id, path, e)
		},
		PutElement: func(ctx context.Context, s client.Server, path string, e types.ISubmodelElement) error {
			return submodelrepository.PutSubmodelElementByPath(ctx, s, id, path, e)
		},
		PatchElement: func(ctx context.Context, s client.Server, path string, e types.ISubmodelElement) error {
			return submodelrepository.PatchSubmodelElementByPath(ctx, s, id, path, e)
		},
		DeleteElement: func(ctx context.Context, s client.Server, path string) error {
			return submodelrepository.DeleteSubmodelElementByPath(ctx, s, id, path)
		},
		PatchElementMetadata: func(ctx context.Context, s client.Server, path string, m types.ISubmodelElementMetadata) error {
			return submodelrepository.PatchSubmodelElementByPathMetadata(ctx, s, id, path, m)
		},
		PatchElementValueOnly: func(ctx context.Context, s client.Server, path string, e types.ISubmodelElement) error {
			return submodelrepository.PatchSubmodelElementByPathValueOnly(ctx, s, id, path, e)
		},
		PutFile: func(ctx context.Context, s client.Server, path string, content io.ReadSeeker) error {
			return submodelrepository.PutFileByPath(ctx, s, id, path, content, nil)
		},
		DeleteFile: func(ctx context.Context, s client.Server, path string) error {
			return submodelrepository.DeleteFileByPath(ctx, s, id, path)
		},
		GetOperationAsyncResult: func(ctx context.Context, s client.Server, path string, handleID string) error {
			_, err := submodelrepository.GetOperationAsyncResult(ctx, s, id, path, handleID)
			return err
		},
		PutAnswers201:       true,
		PatchNeedsASubmodel: true,
	})
}

func TestPostSubmodelEffects(t *testing.T) {
	post := func(ctx context.Context, s client.Server) error {
		_, err := submodelrepository.PostSubmodel(ctx, s, effecttest.Motor())
		return err
	}
	effecttest.RunCases(t, []effecttest.Case{
		{Name: "post", Responses: []golden.Response{
			effecttest.NotFound(), effecttest.Created(t, effecttest.Motor()), effecttest.Respond(t, effecttest.Motor()),
		}, Call: post},
		{Name: "post not stored", Responses: []golden.Response{
			effecttest.NotFound(), effecttest.Created(t, effecttest.Motor()), effecttest.Respond(t, effecttest.Submodel()),
		}, Call: post, Want: "stores the submodel as sent"},
	})
}
