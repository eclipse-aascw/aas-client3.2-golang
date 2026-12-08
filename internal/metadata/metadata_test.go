// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package metadata_test

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/eclipse-aascw/aas-client3.2-golang/internal/metadata"
	"github.com/eclipse-aascw/aas-core3.2-golang/jsonization"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

func TestSentWithTheModelTypeOfTheNormalClass(t *testing.T) {
	data, err := metadata.Serialize(types.NewPropertyMetadata(types.DataTypeDefXSDDouble))
	if err != nil {
		t.Fatal(err)
	}

	var jsonable map[string]any
	if err := json.Unmarshal(data, &jsonable); err != nil {
		t.Fatal(err)
	}
	if jsonable["modelType"] != "Property" {
		t.Fatalf("expected the model type Property, but got %v", jsonable["modelType"])
	}
}

func TestRoundTrip(t *testing.T) {
	submodelMetadata := types.NewSubmodelMetadata("urn:sm")
	submodelMetadata.SetIDShort(new("someSubmodel"))

	expected, err := jsonization.ToJsonable(submodelMetadata)
	if err != nil {
		t.Fatal(err)
	}
	jsonable, err := jsonization.ToJsonable(submodelMetadata)
	if err != nil {
		t.Fatal(err)
	}

	metadata.StripSuffix(jsonable)
	if jsonable["modelType"] != "Submodel" {
		t.Fatalf("expected the model type Submodel, but got %v", jsonable["modelType"])
	}
	if err := metadata.AppendSuffix(jsonable); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(expected, jsonable) {
		t.Fatalf("expected %v, but got %v", expected, jsonable)
	}
}
