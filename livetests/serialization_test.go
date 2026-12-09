// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package livetests

// The Serialization API against a live server, as test_serialization.py of
// aas-client3.2-python.

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"io"
	"slices"
	"strings"
	"testing"

	"github.com/eclipse-aascw/aas-client3.2-golang/aasrepository"
	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	"github.com/eclipse-aascw/aas-client3.2-golang/conceptdescriptionrepository"
	"github.com/eclipse-aascw/aas-client3.2-golang/serialization"
	"github.com/eclipse-aascw/aas-client3.2-golang/submodelrepository"
	"github.com/eclipse-aascw/aas-core3.2-golang/jsonization"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

// serialCase is the setup of a test: the AAS Environment, and the shell,
// the submodel and the concept description stored in the repositories.
type serialCase struct {
	server             client.Server
	aasIdentifier      string
	submodelIdentifier string
	cdIdentifier       string
}

func serialSetUp(t *testing.T) serialCase {
	t.Helper()
	// NOTE (mristin):
	// The AAS Environment of BaSyx Go shares the database with
	// the repositories, so it serializes what we store there.
	c := serialCase{server: serverFromEnvironment(t, aasEnvironmentURLVariable)}
	aasServer := serverFromEnvironment(t, aasRepositoryURLVariable)
	submodelServer := serverFromEnvironment(t, submodelRepositoryURLVariable)
	cdServer := serverFromEnvironment(t, conceptDescriptionRepositoryURLVariable)

	// t.Context() is already canceled when the cleanups run.
	cleanup := context.Background()

	c.cdIdentifier = uniqueIdentifier("cd")
	_, err := conceptdescriptionrepository.PostConceptDescription(
		t.Context(), cdServer, types.NewConceptDescription(c.cdIdentifier),
	)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := conceptdescriptionrepository.DeleteConceptDescriptionByID(cleanup, cdServer, c.cdIdentifier); err != nil {
			t.Error(err)
		}
	})

	c.submodelIdentifier = uniqueIdentifier("sm")
	speed := types.NewProperty(types.DataTypeDefXSDInt)
	speed.SetIDShort(new("speed"))
	speed.SetValue(new("5"))
	speed.SetSemanticID(types.NewReference(
		types.ReferenceTypesModelReference,
		[]types.IKey{types.NewKey(types.KeyTypesConceptDescription, c.cdIdentifier)},
	))
	submodel := types.NewSubmodel(c.submodelIdentifier)
	submodel.SetSubmodelElements([]types.ISubmodelElement{speed})
	if _, err := submodelrepository.PostSubmodel(t.Context(), submodelServer, submodel); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := submodelrepository.DeleteSubmodelByID(cleanup, submodelServer, c.submodelIdentifier); err != nil {
			t.Error(err)
		}
	})

	c.aasIdentifier = uniqueIdentifier("aas")
	assetInformation := types.NewAssetInformation(types.AssetKindInstance)
	assetInformation.SetGlobalAssetID(new("urn:example:asset:1"))
	_, err = aasrepository.PostAssetAdministrationShell(
		t.Context(), aasServer, types.NewAssetAdministrationShell(c.aasIdentifier, assetInformation),
	)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := aasrepository.DeleteAssetAdministrationShellByID(cleanup, aasServer, c.aasIdentifier); err != nil {
			t.Error(err)
		}
	})

	return c
}

// serialDownload downloads the serialization in the format.
func serialDownload(
	t *testing.T, server client.Server, options serialization.GenerateSerializationByIDsOptions,
) []byte {
	t.Helper()
	download, err := serialization.GenerateSerializationByIDs(t.Context(), server, &options)
	if err != nil {
		t.Fatal(err)
	}
	defer download.Close()
	content, err := io.ReadAll(download)
	if err != nil {
		t.Fatal(err)
	}
	return content
}

func serialEnvironment(t *testing.T, c serialCase, includeConceptDescriptions bool) types.IEnvironment {
	t.Helper()
	content := serialDownload(t, c.server, serialization.GenerateSerializationByIDsOptions{
		AASIDs:                     []string{c.aasIdentifier},
		SubmodelIDs:                []string{c.submodelIdentifier},
		IncludeConceptDescriptions: &includeConceptDescriptions,
		SerializationFormat:        new(serialization.FormatJSON),
	})
	var jsonable any
	if err := json.Unmarshal(content, &jsonable); err != nil {
		t.Fatal(err)
	}
	environment, err := jsonization.EnvironmentFromJsonable(jsonable)
	if err != nil {
		t.Fatal(err)
	}
	return environment
}

func serialIDs[T interface{ ID() string }](items []T) []string {
	var result []string
	for _, item := range items {
		result = append(result, item.ID())
	}
	return result
}

func TestSerialization_JSON(t *testing.T) {
	c := serialSetUp(t)
	environment := serialEnvironment(t, c, true)

	if got := serialIDs(environment.AssetAdministrationShells()); !slices.Equal([]string{c.aasIdentifier}, got) {
		t.Errorf("Expected the shells [%s], got %v", c.aasIdentifier, got)
	}
	if got := serialIDs(environment.Submodels()); !slices.Equal([]string{c.submodelIdentifier}, got) {
		t.Errorf("Expected the submodels [%s], got %v", c.submodelIdentifier, got)
	}
	if got := serialIDs(environment.ConceptDescriptions()); !slices.Equal([]string{c.cdIdentifier}, got) {
		t.Errorf("Expected the concept descriptions [%s], got %v", c.cdIdentifier, got)
	}
}

func TestSerialization_WithoutConceptDescriptions(t *testing.T) {
	c := serialSetUp(t)
	environment := serialEnvironment(t, c, false)

	if got := environment.ConceptDescriptions(); len(got) != 0 {
		t.Fatalf("Expected no concept descriptions, got %v", serialIDs(got))
	}
}

func TestSerialization_XML(t *testing.T) {
	c := serialSetUp(t)
	content := serialDownload(t, c.server, serialization.GenerateSerializationByIDsOptions{
		AASIDs:              []string{c.aasIdentifier},
		SerializationFormat: new(serialization.FormatXML),
	})

	if !strings.Contains(string(content), "https://admin-shell.io/aas/3/2") {
		t.Fatalf("Expected the namespace of AAS 3.2, got %q", content)
	}
}

// NOTE (mristin):
// The OpenAPI gives the AASX package as application/aas+zip, while the table
// of the HTTP API in Part 2 gives application/aasx+xml, and the AASX File
// Server API gives application/asset-administration-shell-package. The client
// follows the OpenAPI.
func TestSerialization_AASX(t *testing.T) {
	c := serialSetUp(t)
	content := serialDownload(t, c.server, serialization.GenerateSerializationByIDsOptions{
		AASIDs:              []string{c.aasIdentifier},
		SerializationFormat: new(serialization.FormatAASX),
	})

	archive, err := zip.NewReader(bytes.NewReader(content), int64(len(content)))
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, file := range archive.File {
		names = append(names, file.Name)
	}
	if !slices.Contains(names, "[Content_Types].xml") {
		t.Fatalf("Expected [Content_Types].xml in the package, got %v", names)
	}
}
