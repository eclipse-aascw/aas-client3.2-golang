// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package aasrepository_test

import (
	"context"
	"io"
	"testing"

	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	"github.com/eclipse-aascw/aas-client3.2-golang/internal/golden"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/sequential/aasrepository"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/sequential/internal/effecttest"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

const (
	shellID = effecttest.ShellID
	id      = effecttest.SubmodelID
)

func TestSubmodelEffects(t *testing.T) {
	effecttest.Run(t, effecttest.API{
		PutSubmodel: func(ctx context.Context, s client.Server, sm types.ISubmodel) error {
			return aasrepository.PutSubmodelByID(ctx, s, shellID, id, sm)
		},
		PatchSubmodel: func(ctx context.Context, s client.Server, sm types.ISubmodel) error {
			return aasrepository.PatchSubmodel(ctx, s, shellID, id, sm)
		},
		PatchSubmodelMetadata: func(ctx context.Context, s client.Server, m types.ISubmodelMetadata) error {
			return aasrepository.PatchSubmodelByIDMetadata(ctx, s, shellID, id, m)
		},
		PatchSubmodelValueOnly: func(ctx context.Context, s client.Server, sm types.ISubmodel) error {
			return aasrepository.PatchSubmodelByIDValueOnly(ctx, s, shellID, id, sm)
		},
		PostElement: func(ctx context.Context, s client.Server, e types.ISubmodelElement) (types.ISubmodelElement, error) {
			return aasrepository.PostSubmodelElement(ctx, s, shellID, id, e)
		},
		PostElementByPath: func(
			ctx context.Context, s client.Server, path string, e types.ISubmodelElement,
		) (types.ISubmodelElement, error) {
			return aasrepository.PostSubmodelElementByPath(ctx, s, shellID, id, path, e)
		},
		PutElement: func(ctx context.Context, s client.Server, path string, e types.ISubmodelElement) error {
			return aasrepository.PutSubmodelElementByPath(ctx, s, shellID, id, path, e)
		},
		PatchElement: func(ctx context.Context, s client.Server, path string, e types.ISubmodelElement) error {
			return aasrepository.PatchSubmodelElementValueByPath(ctx, s, shellID, id, path, e, nil)
		},
		DeleteElement: func(ctx context.Context, s client.Server, path string) error {
			return aasrepository.DeleteSubmodelElementByPath(ctx, s, shellID, id, path)
		},
		PatchElementMetadata: func(ctx context.Context, s client.Server, path string, m types.ISubmodelElementMetadata) error {
			return aasrepository.PatchSubmodelElementValueByPathMetadata(ctx, s, shellID, id, path, m)
		},
		PatchElementValueOnly: func(ctx context.Context, s client.Server, path string, e types.ISubmodelElement) error {
			return aasrepository.PatchSubmodelElementValueByPathValueOnly(ctx, s, shellID, id, path, e, nil)
		},
		PutFile: func(ctx context.Context, s client.Server, path string, content io.ReadSeeker) error {
			return aasrepository.PutFileByPath(ctx, s, shellID, id, path, content, nil)
		},
		DeleteFile: func(ctx context.Context, s client.Server, path string) error {
			return aasrepository.DeleteFileByPath(ctx, s, shellID, id, path)
		},
		GetOperationAsyncResult: func(ctx context.Context, s client.Server, path string, handleID string) error {
			_, err := aasrepository.GetOperationAsyncResult(ctx, s, shellID, id, path, handleID)
			return err
		},
		PutAnswers201:       true,
		PatchNeedsASubmodel: true,
	})
}

func TestShellEffects(t *testing.T) {
	effecttest.RunShell(t, effecttest.ShellAPI{
		PutShell: func(ctx context.Context, s client.Server, shell types.IAssetAdministrationShell) error {
			return aasrepository.PutAssetAdministrationShellByID(ctx, s, shellID, shell)
		},
		PutAssetInformation: func(ctx context.Context, s client.Server, information types.IAssetInformation) error {
			return aasrepository.PutAssetInformation(ctx, s, shellID, information)
		},
		PutThumbnail: func(ctx context.Context, s client.Server, content io.ReadSeeker) error {
			return aasrepository.PutThumbnail(ctx, s, shellID, content, nil)
		},
		DeleteThumbnail: func(ctx context.Context, s client.Server) error {
			return aasrepository.DeleteThumbnail(ctx, s, shellID)
		},
		PostSubmodelReference: func(ctx context.Context, s client.Server, reference types.IReference) error {
			_, err := aasrepository.PostSubmodelReference(ctx, s, shellID, reference)
			return err
		},
		DeleteSubmodelReference: func(ctx context.Context, s client.Server, submodelIdentifier string) error {
			return aasrepository.DeleteSubmodelReference(ctx, s, shellID, submodelIdentifier)
		},
	})
}

func TestShellsAndSubmodelsOfTheRepository(t *testing.T) {
	postShell := func(ctx context.Context, s client.Server) error {
		_, err := aasrepository.PostAssetAdministrationShell(ctx, s, effecttest.Shell())
		return err
	}
	deleteShell := func(ctx context.Context, s client.Server) error {
		return aasrepository.DeleteAssetAdministrationShellByID(ctx, s, shellID)
	}
	deleteSubmodel := func(ctx context.Context, s client.Server) error {
		return aasrepository.DeleteSubmodelByID(ctx, s, shellID, id)
	}
	renamed := effecttest.Shell()
	renamed.SetIDShort(new("renamed"))

	effecttest.RunCases(t, []effecttest.Case{
		{Name: "post shell", Responses: []golden.Response{
			effecttest.NotFound(), effecttest.Created(t, effecttest.Shell()), effecttest.Respond(t, effecttest.Shell()),
		}, Call: postShell},
		{Name: "post shell not stored", Responses: []golden.Response{
			effecttest.NotFound(), effecttest.Created(t, effecttest.Shell()), effecttest.Respond(t, renamed),
		}, Call: postShell, Want: "stores the shell as sent"},
		{Name: "delete shell", Responses: []golden.Response{
			effecttest.Respond(t, effecttest.Shell()), golden.NoContent(), effecttest.NotFound(),
		}, Call: deleteShell},
		{Name: "delete shell still there", Responses: effecttest.Around(t, effecttest.Shell(), effecttest.Shell()), Call: deleteShell,
			Want: "The deleted shell is gone"},
		{Name: "delete submodel", Responses: []golden.Response{
			effecttest.Respond(t, effecttest.Motor()), golden.NoContent(), effecttest.NotFound(), effecttest.Respond(t, effecttest.Shell()),
		}, Call: deleteSubmodel},
		{Name: "delete submodel still there", Responses: append(effecttest.Around(t, effecttest.Motor(), effecttest.Motor()),
			effecttest.Respond(t, effecttest.Shell())), Call: deleteSubmodel, Want: "The deleted submodel is gone"},
		{Name: "delete submodel still referred to", Responses: []golden.Response{
			effecttest.Respond(t, effecttest.Motor()), golden.NoContent(), effecttest.NotFound(), effecttest.Respond(t, effecttest.Shell(id)),
		}, Call: deleteSubmodel, Want: "the shell no longer refers to it"},
	})
}
