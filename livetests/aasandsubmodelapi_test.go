// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package livetests

// The Asset Administration Shell API and the Submodel API against a live
// server, as test_aas_and_submodel_api.py of aas-client3.2-python.
//
// These APIs are relative to the endpoint of a single shell or submodel, as
// a registry lists it. Eclipse BaSyx Go serves them through its repositories,
// and registers the endpoints as {externalUrl}/shells/{aasIdentifier} and
// {externalUrl}/submodels/{submodelIdentifier}, with the identifiers in
// base64url. We construct the endpoints the same way, and check the results
// against the repositories.

import (
	"bytes"
	"context"
	"errors"
	"io"
	"strings"
	"testing"

	"github.com/eclipse-aascw/aas-client3.2-golang/aas"
	"github.com/eclipse-aascw/aas-client3.2-golang/aasrepository"
	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	"github.com/eclipse-aascw/aas-client3.2-golang/submodel"
	"github.com/eclipse-aascw/aas-client3.2-golang/submodelrepository"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

func apiIntProperty(idShort string, value string) types.IProperty {
	property := types.NewProperty(types.DataTypeDefXSDInt)
	property.SetIDShort(&idShort)
	property.SetValue(&value)
	return property
}

func apiSubmodelReference(submodelIdentifier string) types.IReference {
	return types.NewReference(
		types.ReferenceTypesModelReference,
		[]types.IKey{types.NewKey(types.KeyTypesSubmodel, submodelIdentifier)},
	)
}

// apiEndpoint gives the server of the endpoint as BaSyx Go registers it.
func apiEndpoint(server client.Server, segment string, identifier string) client.Server {
	server.BaseURL = strings.TrimRight(server.BaseURL, "/") + "/" + segment + "/" + encodeBase64URL(identifier)
	return server
}

// apiCase is the setup of a test: a submodel in the Submodel Repository, and
// its endpoint.
type apiCase struct {
	aasRepositoryServer      client.Server
	submodelRepositoryServer client.Server
	submodelIdentifier       string
	submodelInstance         types.ISubmodel
	submodelServer           client.Server
}

func apiSetUp(t *testing.T) *apiCase {
	t.Helper()
	c := &apiCase{
		aasRepositoryServer:      serverFromEnvironment(t, aasRepositoryURLVariable),
		submodelRepositoryServer: serverFromEnvironment(t, submodelRepositoryURLVariable),
		submodelIdentifier:       uniqueIdentifier("sm"),
	}

	motor := types.NewSubmodelElementCollection()
	motor.SetIDShort(new("motor"))
	motor.SetValue([]types.ISubmodelElement{apiIntProperty("temperature", "20")})
	manual := types.NewFile()
	manual.SetIDShort(new("manual"))
	manual.SetContentType(new("text/plain"))

	instance := types.NewSubmodel(c.submodelIdentifier)
	instance.SetIDShort(new("submodel_" + strings.ReplaceAll(newUUID(), "-", "")))
	instance.SetSubmodelElements([]types.ISubmodelElement{apiIntProperty("speed", "1"), motor, manual})
	c.submodelInstance = instance

	mustValue(submodelrepository.PostSubmodel(t.Context(), c.submodelRepositoryServer, instance))(t)
	t.Cleanup(func() {
		// t.Context() is already canceled when the cleanups run.
		err := submodelrepository.DeleteSubmodelByID(
			context.Background(), c.submodelRepositoryServer, c.submodelIdentifier,
		)
		if err != nil && !errors.Is(err, client.ErrNotFound) {
			t.Error(err)
		}
	})

	c.submodelServer = apiEndpoint(c.submodelRepositoryServer, "submodels", c.submodelIdentifier)
	return c
}

// valueOf reads the value directly from the Submodel Repository.
func (c *apiCase) valueOf(t *testing.T, idShortPath string) (types.JsonValue, error) {
	return submodelrepository.GetSubmodelElementByPathValueOnly(
		t.Context(), c.submodelRepositoryServer, c.submodelIdentifier, idShortPath, nil,
	)
}

func (c *apiCase) assertValue(t *testing.T, idShortPath string, want float64) {
	t.Helper()
	assertEqual(t, want, mustValue(c.valueOf(t, idShortPath))(t))
}

func TestSubmodelAPI_ReadsGiveTheSameAsTheRepository(t *testing.T) {
	c := apiSetUp(t)
	ctx, repository, identifier := t.Context(), c.submodelRepositoryServer, c.submodelIdentifier

	assertEqual(t,
		toJsonable(t, mustValue(submodelrepository.GetSubmodelByID(ctx, repository, identifier, nil))(t)),
		toJsonable(t, mustValue(submodel.GetSubmodel(ctx, c.submodelServer, nil))(t)),
	)
	assertEqual(t,
		toJsonable(t, mustValue(submodelrepository.GetSubmodelByIDMetadata(ctx, repository, identifier))(t)),
		toJsonable(t, mustValue(submodel.GetSubmodelMetadata(ctx, c.submodelServer))(t)),
	)
	assertEqual(t,
		mustValue(submodelrepository.GetSubmodelByIDValueOnly(ctx, repository, identifier, nil))(t),
		mustValue(submodel.GetSubmodelValueOnly(ctx, c.submodelServer, nil))(t),
	)
	assertEqual(t,
		toJsonable(t, mustValue(submodelrepository.GetSubmodelByIDReference(ctx, repository, identifier))(t)),
		toJsonable(t, mustValue(submodel.GetSubmodelReference(ctx, c.submodelServer))(t)),
	)
	assertEqual(t,
		mustValue(submodelrepository.GetSubmodelByIDPath(ctx, repository, identifier, nil))(t),
		mustValue(submodel.GetSubmodelPath(ctx, c.submodelServer, nil))(t),
	)
	assertEqual(t,
		toJsonable(t, mustValue(submodelrepository.GetAllSubmodelElements(ctx, repository, identifier, nil))(t)),
		toJsonable(t, mustValue(submodel.GetAllSubmodelElements(ctx, c.submodelServer, nil))(t)),
	)
	assertEqual(t,
		toJsonable(t, mustValue(submodelrepository.GetSubmodelElementByPath(
			ctx, repository, identifier, "motor.temperature", nil,
		))(t)),
		toJsonable(t, mustValue(submodel.GetSubmodelElementByPath(
			ctx, c.submodelServer, "motor.temperature", nil,
		))(t)),
	)
}

func TestSubmodelAPI_PutReplacesTheSubmodel(t *testing.T) {
	c := apiSetUp(t)
	replacement := types.NewSubmodel(c.submodelIdentifier)
	replacement.SetIDShort(c.submodelInstance.IDShort())
	replacement.SetSubmodelElements([]types.ISubmodelElement{apiIntProperty("speed", "8")})

	must(t, submodel.PutSubmodel(t.Context(), c.submodelServer, replacement))

	c.assertValue(t, "speed", 8)
	_, err := c.valueOf(t, "motor")
	assertIs(t, err, client.ErrNotFound)
}

func TestSubmodelAPI_Patches(t *testing.T) {
	c := apiSetUp(t)
	patch := types.NewSubmodel(c.submodelIdentifier)
	patch.SetSubmodelElements([]types.ISubmodelElement{apiIntProperty("speed", "2")})
	must(t, submodel.PatchSubmodelValueOnly(t.Context(), c.submodelServer, patch))
	c.assertValue(t, "speed", 2)

	must(t, submodel.PatchSubmodelElementByPathValueOnly(
		t.Context(), c.submodelServer, "speed", apiIntProperty("speed", "3"),
	))
	c.assertValue(t, "speed", 3)

	metadata := types.NewSubmodelMetadata(c.submodelIdentifier)
	metadata.SetIDShort(c.submodelInstance.IDShort())
	metadata.SetCategory(new("PARAMETER"))
	must(t, submodel.PatchSubmodelMetadata(t.Context(), c.submodelServer, metadata))
	got := mustValue(submodel.GetSubmodelMetadata(t.Context(), c.submodelServer))(t)
	if got.Category() == nil || *got.Category() != "PARAMETER" {
		t.Fatalf("Expected the category PARAMETER, got %v", got.Category())
	}
}

func TestSubmodelAPI_WritesOfTheElements(t *testing.T) {
	c := apiSetUp(t)
	ctx := t.Context()

	mustValue(submodel.PostSubmodelElement(ctx, c.submodelServer, apiIntProperty("pressure", "7")))(t)
	c.assertValue(t, "pressure", 7)

	mustValue(submodel.PostSubmodelElementByPath(ctx, c.submodelServer, "motor", apiIntProperty("rpm", "900")))(t)
	c.assertValue(t, "motor.rpm", 900)

	must(t, submodel.PutSubmodelElementByPath(ctx, c.submodelServer, "pressure", apiIntProperty("pressure", "8")))
	c.assertValue(t, "pressure", 8)

	must(t, submodel.DeleteSubmodelElementByPath(ctx, c.submodelServer, "pressure"))
	_, err := c.valueOf(t, "pressure")
	assertIs(t, err, client.ErrNotFound)
}

func TestSubmodelAPI_Attachment(t *testing.T) {
	c := apiSetUp(t)
	ctx := t.Context()

	must(t, submodel.PutFileByPath(
		ctx, c.submodelServer, "manual", bytes.NewReader([]byte("Read me.")),
		&submodel.PutFileByPathOptions{FileName: new("manual.txt"), ContentType: new("text/plain")},
	))
	download := mustValue(submodel.GetFileByPath(ctx, c.submodelServer, "manual"))(t)
	content, err := io.ReadAll(download)
	download.Close()
	must(t, err)
	assertEqual(t, "Read me.", string(content))

	must(t, submodel.DeleteFileByPath(ctx, c.submodelServer, "manual"))
	download, err = submodel.GetFileByPath(ctx, c.submodelServer, "manual")
	if err == nil {
		download.Close()
	}
	assertIs(t, err, client.ErrNotFound)
}

func TestSubmodelAPI_EndpointOfAnUnknownSubmodelIsNotFound(t *testing.T) {
	c := apiSetUp(t)
	unknown := apiEndpoint(c.submodelRepositoryServer, "submodels", uniqueIdentifier("sm"))

	_, err := submodel.GetSubmodel(t.Context(), unknown, nil)
	assertIs(t, err, client.ErrNotFound)
}

// apiShellCase is the setup of a test of the shell: a shell in the AAS
// Repository which refers to the submodel, and its endpoint.
type apiShellCase struct {
	*apiCase
	aasIdentifier string
	shell         types.IAssetAdministrationShell
	aasServer     client.Server
}

func apiShellSetUp(t *testing.T) *apiShellCase {
	t.Helper()
	c := &apiShellCase{apiCase: apiSetUp(t), aasIdentifier: uniqueIdentifier("aas")}

	assetInformation := types.NewAssetInformation(types.AssetKindInstance)
	assetInformation.SetGlobalAssetID(new("urn:example:asset:" + newUUID()))
	shell := types.NewAssetAdministrationShell(c.aasIdentifier, assetInformation)
	shell.SetSubmodels([]types.IReference{apiSubmodelReference(c.submodelIdentifier)})
	c.shell = shell

	mustValue(aasrepository.PostAssetAdministrationShell(t.Context(), c.aasRepositoryServer, shell))(t)
	t.Cleanup(func() {
		// t.Context() is already canceled when the cleanups run.
		err := aasrepository.DeleteAssetAdministrationShellByID(
			context.Background(), c.aasRepositoryServer, c.aasIdentifier,
		)
		if err != nil && !errors.Is(err, client.ErrNotFound) {
			t.Error(err)
		}
	})

	c.aasServer = apiEndpoint(c.aasRepositoryServer, "shells", c.aasIdentifier)
	return c
}

func (c *apiShellCase) submodelReferenceCount(t *testing.T) int {
	t.Helper()
	return len(mustValue(aas.GetAllSubmodelReferences(t.Context(), c.aasServer, nil))(t).Result())
}

func TestAssetAdministrationShellAPI_TheShell(t *testing.T) {
	c := apiShellSetUp(t)
	ctx := t.Context()

	assertEqual(t,
		toJsonable(t, c.shell),
		toJsonable(t, mustValue(aas.GetAssetAdministrationShell(ctx, c.aasServer))(t)),
	)
	assertEqual(t,
		toJsonable(t, mustValue(aasrepository.GetAssetAdministrationShellByIDReference(
			ctx, c.aasRepositoryServer, c.aasIdentifier,
		))(t)),
		toJsonable(t, mustValue(aas.GetAssetAdministrationShellReference(ctx, c.aasServer))(t)),
	)
}

func TestAssetAdministrationShellAPI_PutReplacesTheShell(t *testing.T) {
	c := apiShellSetUp(t)
	changed := types.NewAssetAdministrationShell(c.aasIdentifier, c.shell.AssetInformation())
	changed.SetIDShort(new("changed"))
	changed.SetSubmodels(c.shell.Submodels())

	must(t, aas.PutAssetAdministrationShell(t.Context(), c.aasServer, changed))

	got := mustValue(aasrepository.GetAssetAdministrationShellByID(
		t.Context(), c.aasRepositoryServer, c.aasIdentifier,
	))(t)
	if got.IDShort() == nil || *got.IDShort() != "changed" {
		t.Fatalf("Expected the ID-short changed, got %v", got.IDShort())
	}
}

func TestAssetAdministrationShellAPI_AssetInformation(t *testing.T) {
	c := apiShellSetUp(t)
	changed := types.NewAssetInformation(types.AssetKindInstance)
	changed.SetGlobalAssetID(new("urn:example:asset:" + newUUID()))

	must(t, aas.PutAssetInformation(t.Context(), c.aasServer, changed))

	got := mustValue(aas.GetAssetInformation(t.Context(), c.aasServer))(t)
	assertEqual(t, changed.GlobalAssetID(), got.GlobalAssetID())
}

func TestAssetAdministrationShellAPI_SubmodelReferences(t *testing.T) {
	c := apiShellSetUp(t)
	ctx := t.Context()

	page := mustValue(aas.GetAllSubmodelReferences(ctx, c.aasServer, nil))(t)
	var got []map[string]any
	for _, reference := range page.Result() {
		got = append(got, toJsonable(t, reference))
	}
	assertEqual(t, []map[string]any{toJsonable(t, apiSubmodelReference(c.submodelIdentifier))}, got)

	other := uniqueIdentifier("sm")
	mustValue(aas.PostSubmodelReference(ctx, c.aasServer, apiSubmodelReference(other)))(t)
	assertEqual(t, 2, c.submodelReferenceCount(t))

	must(t, aas.DeleteSubmodelReference(ctx, c.aasServer, other))
	assertEqual(t, 1, c.submodelReferenceCount(t))
}

func TestAssetAdministrationShellAPI_Thumbnail(t *testing.T) {
	c := apiShellSetUp(t)
	ctx := t.Context()
	content := []byte("\x89PNG\r\n\x1a\nthumbnail")

	must(t, aas.PutThumbnail(
		ctx, c.aasServer, bytes.NewReader(content),
		&aas.PutThumbnailOptions{FileName: new("thumbnail.png"), ContentType: new("image/png")},
	))
	download := mustValue(aas.GetThumbnail(ctx, c.aasServer))(t)
	got, err := io.ReadAll(download)
	download.Close()
	must(t, err)
	assertEqual(t, content, got)

	must(t, aas.DeleteThumbnail(ctx, c.aasServer))
	download, err = aas.GetThumbnail(ctx, c.aasServer)
	if err == nil {
		download.Close()
	}
	assertIs(t, err, client.ErrNotFound)
}

func TestAssetAdministrationShellAPI_ReadsOfTheSubmodelGiveTheSameAsTheSubmodelAPI(t *testing.T) {
	c := apiShellSetUp(t)
	ctx := t.Context()

	assertEqual(t,
		toJsonable(t, mustValue(submodel.GetSubmodel(ctx, c.submodelServer, nil))(t)),
		toJsonable(t, mustValue(aas.GetSubmodelByID(ctx, c.aasServer, c.submodelIdentifier, nil))(t)),
	)
	assertEqual(t,
		mustValue(submodel.GetSubmodelValueOnly(ctx, c.submodelServer, nil))(t),
		mustValue(aas.GetSubmodelByIDValueOnly(ctx, c.aasServer, c.submodelIdentifier, nil))(t),
	)
	assertEqual(t,
		toJsonable(t, mustValue(submodel.GetAllSubmodelElements(ctx, c.submodelServer, nil))(t)),
		toJsonable(t, mustValue(aas.GetAllSubmodelElements(ctx, c.aasServer, c.submodelIdentifier, nil))(t)),
	)
}

func TestAssetAdministrationShellAPI_WritesOfTheSubmodel(t *testing.T) {
	c := apiShellSetUp(t)
	ctx := t.Context()

	replacement := types.NewSubmodel(c.submodelIdentifier)
	replacement.SetIDShort(c.submodelInstance.IDShort())
	replacement.SetSubmodelElements([]types.ISubmodelElement{apiIntProperty("speed", "8")})
	must(t, aas.PutSubmodelByID(ctx, c.aasServer, c.submodelIdentifier, replacement))
	c.assertValue(t, "speed", 8)

	must(t, aas.PatchSubmodelElementValueByPathValueOnly(
		ctx, c.aasServer, c.submodelIdentifier, "speed", apiIntProperty("speed", "9"), nil,
	))
	c.assertValue(t, "speed", 9)

	mustValue(aas.PostSubmodelElement(ctx, c.aasServer, c.submodelIdentifier, apiIntProperty("pressure", "7")))(t)
	c.assertValue(t, "pressure", 7)

	must(t, aas.DeleteSubmodelElementByPath(ctx, c.aasServer, c.submodelIdentifier, "pressure"))
	_, err := c.valueOf(t, "pressure")
	assertIs(t, err, client.ErrNotFound)
}

func TestAssetAdministrationShellAPI_EndpointOfAnUnknownShellIsNotFound(t *testing.T) {
	c := apiShellSetUp(t)
	unknown := apiEndpoint(c.aasRepositoryServer, "shells", uniqueIdentifier("aas"))

	_, err := aas.GetAssetAdministrationShell(t.Context(), unknown)
	assertIs(t, err, client.ErrNotFound)
}
