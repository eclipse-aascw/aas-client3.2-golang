// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package routes

import (
	"testing"

	"github.com/eclipse-aascw/aas-client3.2-golang/internal/valueonly"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

func TestSpecificAssetIDsInBothForms(t *testing.T) {
	robot := types.NewEntity()
	robot.SetIDShort(new("robot"))
	robot.SetEntityType(new(types.EntityTypeSelfManagedEntity))
	robot.SetGlobalAssetID(new("urn:example:asset:1"))
	serial := types.NewSpecificAssetID("serialNumber", "1234")
	serial.SetExternalSubjectID(types.NewReference(types.ReferenceTypesExternalReference,
		[]types.IKey{types.NewKey(types.KeyTypesGlobalReference, "urn:example:maker")}))
	robot.SetSpecificAssetIDs([]types.ISpecificAssetID{serial})

	value, err := valueonly.Serialize(robot)
	if err != nil {
		t.Fatal(err)
	}
	derived, err := floats(value)
	if err != nil {
		t.Fatal(err)
	}

	openAPI := func(serialNumber string) string {
		text, err := floats(map[string]any{
			"entityType":       "SelfManagedEntity",
			"globalAssetId":    "urn:example:asset:1",
			"specificAssetIds": []any{map[string]any{"serialNumber": serialNumber}},
		})
		if err != nil {
			t.Fatal(err)
		}
		return text
	}

	if !sameContent(Value, openAPI("1234"), derived) {
		t.Errorf("expected the form of the OpenAPI to be accepted: %s and %s", openAPI("1234"), derived)
	}
	if !sameContent(Value, derived, derived) {
		t.Error("expected the form of the client to be accepted")
	}
	if sameContent(Value, openAPI("5678"), derived) {
		t.Error("expected another serial number to be detected")
	}
	if sameContent(Normal, openAPI("1234"), derived) {
		t.Error("expected only the values to compare in both forms")
	}
}
