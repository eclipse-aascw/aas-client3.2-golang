// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package submodelregistry_test

import (
	"context"
	"testing"

	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	"github.com/eclipse-aascw/aas-client3.2-golang/internal/golden"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/sequential/internal/effecttest"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/sequential/submodelregistry"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

const id = effecttest.SubmodelID

func descriptor(idShort string) *types.SubmodelDescriptor {
	d := types.NewSubmodelDescriptor([]types.IEndpoint{
		types.NewEndpoint(types.NewProtocolInformation("https://example.com/submodels/dXJuOmV4YW1wbGU6c3VibW9kZWw6MQ"), "SUBMODEL-3.2"),
	}, id)
	d.SetIDShort(&idShort)
	return d
}

func TestSubmodelDescriptorEffects(t *testing.T) {
	post := func(ctx context.Context, s client.Server) error {
		_, err := submodelregistry.PostSubmodelDescriptor(ctx, s, descriptor("motor"))
		return err
	}
	put := func(ctx context.Context, s client.Server) error {
		return submodelregistry.PutSubmodelDescriptorByID(ctx, s, id, descriptor("motor"))
	}
	deleteDescriptor := func(ctx context.Context, s client.Server) error {
		return submodelregistry.DeleteSubmodelDescriptorByID(ctx, s, id)
	}
	motor, other := descriptor("motor"), descriptor("other")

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
