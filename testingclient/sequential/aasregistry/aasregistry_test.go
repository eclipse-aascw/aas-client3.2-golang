// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package aasregistry_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	"github.com/eclipse-aascw/aas-client3.2-golang/internal/golden"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/sequential/aasregistry"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/sequential/asyncbulk"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/sequential/internal/effecttest"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

const (
	shellID    = effecttest.ShellID
	submodelID = effecttest.SubmodelID
)

func shellDescriptor(idShort string) *types.AssetAdministrationShellDescriptor {
	d := types.NewAssetAdministrationShellDescriptor(shellID)
	d.SetIDShort(&idShort)
	return d
}

func submodelDescriptor(idShort string) *types.SubmodelDescriptor {
	d := types.NewSubmodelDescriptor([]types.IEndpoint{
		types.NewEndpoint(types.NewProtocolInformation("https://example.com/submodels/dXJuOmV4YW1wbGU6c3VibW9kZWw6MQ"), "SUBMODEL-3.2"),
	}, submodelID)
	d.SetIDShort(&idShort)
	return d
}

func TestShellDescriptorEffects(t *testing.T) {
	post := func(ctx context.Context, s client.Server) error {
		_, err := aasregistry.PostAssetAdministrationShellDescriptor(ctx, s, shellDescriptor("motor"))
		return err
	}
	put := func(ctx context.Context, s client.Server) error {
		return aasregistry.PutAssetAdministrationShellDescriptorByID(ctx, s, shellID, shellDescriptor("motor"))
	}
	deleteDescriptor := func(ctx context.Context, s client.Server) error {
		return aasregistry.DeleteAssetAdministrationShellDescriptorByID(ctx, s, shellID)
	}
	motor, other := shellDescriptor("motor"), shellDescriptor("other")

	effecttest.RunCases(t, []effecttest.Case{
		{Name: "post", Responses: []golden.Response{effecttest.NotFound(), effecttest.Created(t, motor), effecttest.Respond(t, motor)},
			Call: post},
		{Name: "post not stored", Responses: []golden.Response{effecttest.NotFound(), effecttest.Created(t, motor), effecttest.Respond(t, other)},
			Call: post, Want: "stores the shell descriptor as sent"},
		{Name: "put replaced", Responses: effecttest.Around(t, other, motor), Call: put},
		{Name: "put created with 204", Responses: []golden.Response{effecttest.NotFound(), golden.NoContent(), effecttest.Respond(t, motor)},
			Call: put, Want: "201 if it created"},
		{Name: "put not stored", Responses: effecttest.Around(t, other, other), Call: put,
			Want: "stores the shell descriptor as sent"},
		{Name: "delete", Responses: []golden.Response{effecttest.Respond(t, motor), golden.NoContent(), effecttest.NotFound()},
			Call: deleteDescriptor},
		{Name: "delete still there", Responses: effecttest.Around(t, motor, motor), Call: deleteDescriptor,
			Want: "The deleted shell descriptor is gone"},
	})
}

func TestSubmodelDescriptorThroughSuperpathEffects(t *testing.T) {
	post := func(ctx context.Context, s client.Server) error {
		_, err := aasregistry.PostSubmodelDescriptorThroughSuperpath(ctx, s, shellID, submodelDescriptor("motor"))
		return err
	}
	put := func(ctx context.Context, s client.Server) error {
		return aasregistry.PutSubmodelDescriptorByIDThroughSuperpath(ctx, s, shellID, submodelID, submodelDescriptor("motor"))
	}
	deleteDescriptor := func(ctx context.Context, s client.Server) error {
		return aasregistry.DeleteSubmodelDescriptorByIDThroughSuperpath(ctx, s, shellID, submodelID)
	}
	motor, other := submodelDescriptor("motor"), submodelDescriptor("other")

	effecttest.RunCases(t, []effecttest.Case{
		{Name: "post", Responses: []golden.Response{effecttest.NotFound(), effecttest.Created(t, motor), effecttest.Respond(t, motor)},
			Call: post},
		{Name: "post not stored", Responses: []golden.Response{effecttest.NotFound(), effecttest.Created(t, motor), effecttest.Respond(t, other)},
			Call: post, Want: "stores the submodel descriptor as sent"},
		{Name: "put replaced", Responses: effecttest.Around(t, other, motor), Call: put},
		{Name: "put created with 204", Responses: []golden.Response{effecttest.NotFound(), golden.NoContent(), effecttest.Respond(t, motor)},
			Call: put, Want: "201 if it created"},
		{Name: "put not stored", Responses: effecttest.Around(t, other, other), Call: put,
			Want: "stores the submodel descriptor as sent"},
		{Name: "delete", Responses: []golden.Response{effecttest.Respond(t, motor), golden.NoContent(), effecttest.NotFound()},
			Call: deleteDescriptor},
		{Name: "delete still there", Responses: effecttest.Around(t, motor, motor), Call: deleteDescriptor,
			Want: "The deleted submodel descriptor is gone"},
	})
}

func TestBulkEffects(t *testing.T) {
	accepted := golden.Response{StatusCode: http.StatusAccepted, Header: http.Header{"Location": {"/bulk/status/handle"}}}
	// The bulk operation is submitted, and its effect is checked once its
	// result tells the outcome.
	bulk := func(submit func(ctx context.Context, s client.Server) (types.IOperationHandle, error)) effecttest.Call {
		return func(ctx context.Context, s client.Server) error {
			handle, err := submit(ctx, s)
			if err != nil {
				return err
			}
			return asyncbulk.BulkGetAsyncResult(ctx, s, handle.HandleID())
		}
	}
	post := bulk(func(ctx context.Context, s client.Server) (types.IOperationHandle, error) {
		return aasregistry.BulkPostAssetAdministrationShellDescriptor(ctx, s,
			[]types.IAssetAdministrationShellDescriptor{shellDescriptor("motor")})
	})
	put := bulk(func(ctx context.Context, s client.Server) (types.IOperationHandle, error) {
		return aasregistry.BulkPutAssetAdministrationShellDescriptorByID(ctx, s,
			[]types.IAssetAdministrationShellDescriptor{shellDescriptor("motor")})
	})
	deleteDescriptors := bulk(func(ctx context.Context, s client.Server) (types.IOperationHandle, error) {
		return aasregistry.BulkDeleteAssetAdministrationShellDescriptorByID(ctx, s, []string{shellID})
	})
	motor, other := shellDescriptor("motor"), shellDescriptor("other")

	// The read before, the submission, the result, the read afterwards.
	effecttest.RunCases(t, []effecttest.Case{
		{Name: "post", Responses: []golden.Response{
			effecttest.NotFound(), accepted, golden.NoContent(), effecttest.Respond(t, motor),
		}, Call: post},
		{Name: "post not stored", Responses: []golden.Response{
			effecttest.NotFound(), accepted, golden.NoContent(), effecttest.NotFound(),
		}, Call: post, Want: "does not store the resource"},
		{Name: "put", Responses: []golden.Response{
			effecttest.Respond(t, other), accepted, golden.NoContent(), effecttest.Respond(t, motor),
		}, Call: put},
		{Name: "put not stored", Responses: []golden.Response{
			effecttest.Respond(t, other), accepted, golden.NoContent(), effecttest.Respond(t, other),
		}, Call: put, Want: "does not store the resource"},
		{Name: "delete", Responses: []golden.Response{
			effecttest.Respond(t, motor), accepted, golden.NoContent(), effecttest.NotFound(),
		}, Call: deleteDescriptors},
		{Name: "delete still there", Responses: []golden.Response{
			effecttest.Respond(t, motor), accepted, golden.NoContent(), effecttest.Respond(t, motor),
		}, Call: deleteDescriptors, Want: "is still there"},
	})
}
