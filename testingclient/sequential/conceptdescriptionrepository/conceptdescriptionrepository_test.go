// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package conceptdescriptionrepository_test

import (
	"context"
	"testing"

	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	"github.com/eclipse-aascw/aas-client3.2-golang/internal/golden"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/sequential/conceptdescriptionrepository"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/sequential/internal/effecttest"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

const cdID = "urn:example:cd:1"

func conceptDescription(idShort string) *types.ConceptDescription {
	cd := types.NewConceptDescription(cdID)
	cd.SetIDShort(&idShort)
	return cd
}

func TestConceptDescriptionEffects(t *testing.T) {
	post := func(ctx context.Context, s client.Server) error {
		_, err := conceptdescriptionrepository.PostConceptDescription(ctx, s, conceptDescription("speed"))
		return err
	}
	put := func(ctx context.Context, s client.Server) error {
		return conceptdescriptionrepository.PutConceptDescriptionByID(ctx, s, cdID, conceptDescription("speed"))
	}
	deleteCD := func(ctx context.Context, s client.Server) error {
		return conceptdescriptionrepository.DeleteConceptDescriptionByID(ctx, s, cdID)
	}
	speed, other := conceptDescription("speed"), conceptDescription("other")

	effecttest.RunCases(t, []effecttest.Case{
		{Name: "post", Responses: []golden.Response{effecttest.NotFound(), effecttest.Created(t, speed), effecttest.Respond(t, speed)},
			Call: post},
		{Name: "post not stored", Responses: []golden.Response{effecttest.NotFound(), effecttest.Created(t, speed), effecttest.Respond(t, other)},
			Call: post, Want: "stores the concept description as sent"},
		{Name: "put replaced", Responses: effecttest.Around(t, other, speed), Call: put},
		{Name: "put created", Responses: []golden.Response{effecttest.NotFound(), effecttest.Created(t, speed), effecttest.Respond(t, speed)},
			Call: put},
		{Name: "put created with 204", Responses: []golden.Response{effecttest.NotFound(), golden.NoContent(), effecttest.Respond(t, speed)},
			Call: put, Want: "201 if it created"},
		{Name: "put not stored", Responses: effecttest.Around(t, other, other), Call: put,
			Want: "stores the concept description as sent"},
		{Name: "delete", Responses: []golden.Response{effecttest.Respond(t, speed), golden.NoContent(), effecttest.NotFound()},
			Call: deleteCD},
		{Name: "delete still there", Responses: effecttest.Around(t, speed, speed), Call: deleteCD,
			Want: "The deleted concept description is gone"},
	})
}
