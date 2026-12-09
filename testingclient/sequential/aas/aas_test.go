// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package aas_test

import (
	"context"
	"io"
	"testing"

	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	"github.com/eclipse-aascw/aas-client3.2-golang/internal/golden"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/sequential/aas"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/sequential/internal/effecttest"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

const id = effecttest.SubmodelID

func TestSubmodelEffects(t *testing.T) {
	effecttest.Run(t, effecttest.API{
		PutSubmodel: func(ctx context.Context, s client.Server, sm types.ISubmodel) error {
			return aas.PutSubmodelByID(ctx, s, id, sm)
		},
		PatchSubmodel: func(ctx context.Context, s client.Server, sm types.ISubmodel) error {
			return aas.PatchSubmodelByID(ctx, s, id, sm)
		},
		PatchSubmodelMetadata: func(ctx context.Context, s client.Server, m types.ISubmodelMetadata) error {
			return aas.PatchSubmodeByIDMetadata(ctx, s, id, m)
		},
		PatchSubmodelValueOnly: func(ctx context.Context, s client.Server, sm types.ISubmodel) error {
			return aas.PatchSubmodelByIDValueOnly(ctx, s, id, sm)
		},
		PostElement: func(ctx context.Context, s client.Server, e types.ISubmodelElement) (types.ISubmodelElement, error) {
			return aas.PostSubmodelElement(ctx, s, id, e)
		},
		PostElementByPath: func(
			ctx context.Context, s client.Server, path string, e types.ISubmodelElement,
		) (types.ISubmodelElement, error) {
			return aas.PostSubmodelElementByPath(ctx, s, id, path, e)
		},
		PutElement: func(ctx context.Context, s client.Server, path string, e types.ISubmodelElement) error {
			return aas.PutSubmodelElementByPath(ctx, s, id, path, e)
		},
		PatchElement: func(ctx context.Context, s client.Server, path string, e types.ISubmodelElement) error {
			return aas.PatchSubmodelElementValueByPath(ctx, s, id, path, e, nil)
		},
		DeleteElement: func(ctx context.Context, s client.Server, path string) error {
			return aas.DeleteSubmodelElementByPath(ctx, s, id, path)
		},
		PatchElementMetadata: func(ctx context.Context, s client.Server, path string, m types.ISubmodelElementMetadata) error {
			return aas.PatchSubmodelElementValueByPathMetadata(ctx, s, id, path, m, nil)
		},
		PatchElementValueOnly: func(ctx context.Context, s client.Server, path string, e types.ISubmodelElement) error {
			return aas.PatchSubmodelElementValueByPathValueOnly(ctx, s, id, path, e, nil)
		},
		PutFile: func(ctx context.Context, s client.Server, path string, content io.ReadSeeker) error {
			return aas.PutFileByPath(ctx, s, id, path, content, nil)
		},
		DeleteFile: func(ctx context.Context, s client.Server, path string) error {
			return aas.DeleteFileByPath(ctx, s, id, path)
		},
		GetOperationAsyncResult: func(ctx context.Context, s client.Server, path string, handleID string) error {
			_, err := aas.GetOperationAsyncResult(ctx, s, id, path, handleID)
			return err
		},
		PatchNeedsASubmodel: true,
	})
}

func TestShellEffects(t *testing.T) {
	effecttest.RunShell(t, effecttest.ShellAPI{
		PutShell: func(ctx context.Context, s client.Server, shell types.IAssetAdministrationShell) error {
			return aas.PutAssetAdministrationShell(ctx, s, shell)
		},
		PutAssetInformation: func(ctx context.Context, s client.Server, information types.IAssetInformation) error {
			return aas.PutAssetInformation(ctx, s, information)
		},
		PutThumbnail: func(ctx context.Context, s client.Server, content io.ReadSeeker) error {
			return aas.PutThumbnail(ctx, s, content, nil)
		},
		DeleteThumbnail: aas.DeleteThumbnail,
		PostSubmodelReference: func(ctx context.Context, s client.Server, reference types.IReference) error {
			_, err := aas.PostSubmodelReference(ctx, s, reference)
			return err
		},
		DeleteSubmodelReference: aas.DeleteSubmodelReference,
	})
}

func TestDeleteSubmodelByID(t *testing.T) {
	deleteSubmodel := func(ctx context.Context, s client.Server) error { return aas.DeleteSubmodelByID(ctx, s, id) }
	effecttest.RunCases(t, []effecttest.Case{
		{Name: "gone", Responses: []golden.Response{effecttest.Respond(t, effecttest.Motor()), golden.NoContent(), effecttest.NotFound()},
			Call: deleteSubmodel},
		{Name: "still there", Responses: effecttest.Around(t, effecttest.Motor(), effecttest.Motor()), Call: deleteSubmodel,
			Want: "The deleted submodel is gone"},
	})
}
