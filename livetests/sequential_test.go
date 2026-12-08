// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package livetests

// Test sequences of changes against a live server through the sequential
// testing client, as test_sequential.py of aas-client3.2-python.
//
// Each test changes the server step by step. The sequential testing client
// checks the effect of every step, and the tests check on top of it:
//
//   - that PUT and DELETE are idempotent, as HTTP requires (RFC 9110, section
//     9.2.2),
//   - that a rejected request has no effect,
//   - that all the views of a submodel agree with each other after every
//     step, since Part 2 defines them as the serializations of the same
//     submodel,
//   - that a request whose connection drops in the middle leaves either the
//     old or the complete new resource, and
//   - that an asynchronous write, a bulk operation or an asynchronous upload
//     of a package, has its full effect once it succeeded, and none once it
//     failed.

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	clientaasxfileserver "github.com/eclipse-aascw/aas-client3.2-golang/aasxfileserver"
	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	clientsubmodelregistry "github.com/eclipse-aascw/aas-client3.2-golang/submodelregistry"
	clientsubmodelrepository "github.com/eclipse-aascw/aas-client3.2-golang/submodelrepository"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/routes"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/sequential/aasregistry"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/sequential/aasrepository"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/sequential/aasxfileserver"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/sequential/asyncbulk"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/sequential/conceptdescriptionrepository"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/sequential/discovery"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/sequential/interrupted"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/sequential/submodelregistry"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/sequential/submodelrepository"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

// sequentialBulk are the functions of the sequential testing client, which
// check the effect of a bulk operation once they tell its outcome.
var sequentialBulk = bulkFunctions{status: asyncbulk.BulkGetAsyncStatus, result: asyncbulk.BulkGetAsyncResult}

func seqProperty(idShort *string, value string) *types.Property {
	p := types.NewProperty(types.DataTypeDefXSDInt)
	p.SetIDShort(idShort)
	p.SetValue(&value)
	return p
}

// seqSubmodel makes a submodel with a nested collection and a list.
//
// The collections are not empty, since Part 1 is unclear on the ValueOnly
// serialization of an empty collection.
func seqSubmodel(submodelIdentifier string) *types.Submodel {
	limits := types.NewSubmodelElementCollection()
	limits.SetIDShort(new("limits"))
	limits.SetValue([]types.ISubmodelElement{seqProperty(new("maximum"), "100"), seqProperty(new("minimum"), "0")})

	readings := types.NewSubmodelElementList(types.AASSubmodelElementsProperty)
	readings.SetIDShort(new("readings"))
	readings.SetValueTypeListElement(new(types.DataTypeDefXSDInt))
	readings.SetValue([]types.ISubmodelElement{seqProperty(nil, "10"), seqProperty(nil, "11")})

	submodel := types.NewSubmodel(submodelIdentifier)
	submodel.SetIDShort(new("motor"))
	submodel.SetSubmodelElements([]types.ISubmodelElement{seqProperty(new("speed"), "1"), limits, readings})
	return submodel
}

func seqMust(t testing.TB, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

// seqAssertIs checks that err is the rejection target, not a violation.
func seqAssertIs(t testing.TB, err error, target error) {
	t.Helper()
	if !errors.Is(err, target) {
		t.Fatalf("expected an error matching %v, but got: %v", target, err)
	}
}

// seqNewSubmodel posts a new submodel to the Submodel Repository, and
// deletes it at the end of the test.
func seqNewSubmodel(t *testing.T, server client.Server) *types.Submodel {
	t.Helper()
	submodel := seqSubmodel(uniqueIdentifier("submodel"))
	_, err := submodelrepository.PostSubmodel(t.Context(), server, submodel)
	seqMust(t, err)
	t.Cleanup(func() { seqDeleteQuietly(t, server, submodel.ID()) })
	return submodel
}

func seqDeleteQuietly(t testing.TB, server client.Server, submodelIdentifier string) {
	// t.Context() is already canceled when the cleanups run.
	err := clientsubmodelrepository.DeleteSubmodelByID(context.Background(), server, submodelIdentifier)
	if err != nil && !errors.Is(err, client.ErrNotFound) {
		t.Error(err)
	}
}

// seqAssertViewsAgree checks that all the views of the submodel and of its
// elements agree, through the Submodel Repository and through the Submodel
// API at the endpoint of the submodel.
func seqAssertViewsAgree(t testing.TB, server client.Server, submodelIdentifier string) {
	t.Helper()
	disagreements, err := routes.Disagreements(t.Context(), routes.ToSubmodel(server, submodelIdentifier, nil, ""))
	seqMust(t, err)
	if len(disagreements) > 0 {
		t.Fatalf("expected the views to agree, but got:\n%v", disagreements)
	}
}

func seqSubmodelMetadata(submodelIdentifier string, category string) types.ISubmodelMetadata {
	metadata := types.NewSubmodelMetadata(submodelIdentifier)
	metadata.SetIDShort(new("motor"))
	metadata.SetCategory(&category)
	return metadata
}

func seqPropertyMetadata(category string) types.ISubmodelElementMetadata {
	metadata := types.NewPropertyMetadata(types.DataTypeDefXSDInt)
	metadata.SetIDShort(new("speed"))
	metadata.SetCategory(&category)
	return metadata
}

// seqWithSpeed gives the submodel with another value of the speed.
func seqWithSpeed(submodelIdentifier string, speed string) *types.Submodel {
	submodel := seqSubmodel(submodelIdentifier)
	submodel.SubmodelElements()[0].(*types.Property).SetValue(&speed)
	return submodel
}

// region Submodels

func TestSequential_SubmodelCreateReplacePatchAndDelete(t *testing.T) {
	server := serverFromEnvironment(t, submodelRepositoryURLVariable)
	submodel := seqNewSubmodel(t, server)
	seqAssertViewsAgree(t, server, submodel.ID())

	replaced := seqSubmodel(submodel.ID())
	replaced.SetCategory(new("PARAMETER"))
	seqMust(t, submodelrepository.PutSubmodelByID(t.Context(), server, submodel.ID(), replaced))
	seqAssertViewsAgree(t, server, submodel.ID())

	seqMust(t, submodelrepository.PatchSubmodelByIDMetadata(
		t.Context(), server, submodel.ID(), seqSubmodelMetadata(submodel.ID(), "CONSTANT")))
	seqAssertViewsAgree(t, server, submodel.ID())

	seqMust(t, submodelrepository.PatchSubmodelByIDValueOnly(
		t.Context(), server, submodel.ID(), seqWithSpeed(submodel.ID(), "2")))
	seqAssertViewsAgree(t, server, submodel.ID())

	seqMust(t, submodelrepository.DeleteSubmodelByID(t.Context(), server, submodel.ID()))
}

func TestSequential_SubmodelPutIsIdempotent(t *testing.T) {
	server := serverFromEnvironment(t, submodelRepositoryURLVariable)
	submodel := seqNewSubmodel(t, server)

	replaced := seqSubmodel(submodel.ID())
	replaced.SetCategory(new("PARAMETER"))
	for range 2 {
		seqMust(t, submodelrepository.PutSubmodelByID(t.Context(), server, submodel.ID(), replaced))
	}
	seqAssertViewsAgree(t, server, submodel.ID())
}

func TestSequential_SubmodelPutCreatesAfterDelete(t *testing.T) {
	server := serverFromEnvironment(t, submodelRepositoryURLVariable)
	submodel := seqNewSubmodel(t, server)
	seqMust(t, submodelrepository.DeleteSubmodelByID(t.Context(), server, submodel.ID()))

	// The sequential testing client checks that the server answers with 201
	// now.
	seqMust(t, submodelrepository.PutSubmodelByID(t.Context(), server, submodel.ID(), submodel))
	seqAssertViewsAgree(t, server, submodel.ID())
}

func TestSequential_SubmodelDeleteIsIdempotent(t *testing.T) {
	server := serverFromEnvironment(t, submodelRepositoryURLVariable)
	submodel := seqNewSubmodel(t, server)
	seqMust(t, submodelrepository.DeleteSubmodelByID(t.Context(), server, submodel.ID()))

	// The second deletion finds nothing to delete. The sequential testing
	// client checks that the rejection has no effect, so the submodel stays
	// deleted.
	seqAssertIs(t, submodelrepository.DeleteSubmodelByID(t.Context(), server, submodel.ID()), client.ErrNotFound)
}

func TestSequential_SubmodelPostOfAnExistingSubmodelHasNoEffect(t *testing.T) {
	server := serverFromEnvironment(t, submodelRepositoryURLVariable)
	submodel := seqNewSubmodel(t, server)

	other := seqSubmodel(submodel.ID())
	other.SetCategory(new("PARAMETER"))
	_, err := submodelrepository.PostSubmodel(t.Context(), server, other)
	seqAssertIs(t, err, client.ErrConflict)
	seqAssertViewsAgree(t, server, submodel.ID())
}

// endregion

// region Elements

func TestSequential_ElementAddReplacePatchAndDelete(t *testing.T) {
	server := serverFromEnvironment(t, submodelRepositoryURLVariable)
	submodel := seqNewSubmodel(t, server)
	id := submodel.ID()

	_, err := submodelrepository.PostSubmodelElement(t.Context(), server, id, seqProperty(new("torque"), "5"))
	seqMust(t, err)
	seqAssertViewsAgree(t, server, id)

	_, err = submodelrepository.PostSubmodelElementByPath(t.Context(), server, id, "limits", seqProperty(new("nominal"), "50"))
	seqMust(t, err)
	seqAssertViewsAgree(t, server, id)

	seqMust(t, submodelrepository.PutSubmodelElementByPath(t.Context(), server, id, "speed", seqProperty(new("speed"), "3")))
	seqAssertViewsAgree(t, server, id)

	seqMust(t, submodelrepository.PatchSubmodelElementByPathValueOnly(
		t.Context(), server, id, "limits.maximum", seqProperty(new("maximum"), "90")))
	seqAssertViewsAgree(t, server, id)

	seqMust(t, submodelrepository.PatchSubmodelElementByPathMetadata(
		t.Context(), server, id, "speed", seqPropertyMetadata("PARAMETER")))
	seqAssertViewsAgree(t, server, id)

	seqMust(t, submodelrepository.DeleteSubmodelElementByPath(t.Context(), server, id, "limits.minimum"))
	seqAssertViewsAgree(t, server, id)
}

// TestSequential_ElementAddAnItemToAList adds an item to a list. The
// OpenAPI declares Location for the 201 of PostSubmodelElementByPath, and
// without it the created resource would be the list itself (RFC 9110,
// section 15.3.2). BaSyx Go up to v1.1.3 left it out for an item added to
// a list.
func TestSequential_ElementAddAnItemToAList(t *testing.T) {
	server := serverFromEnvironment(t, submodelRepositoryURLVariable)
	submodel := seqNewSubmodel(t, server)

	_, err := submodelrepository.PostSubmodelElementByPath(t.Context(), server, submodel.ID(), "readings", seqProperty(nil, "12"))
	seqMust(t, err)
	seqAssertViewsAgree(t, server, submodel.ID())
}

func TestSequential_ElementPutCreatesAnElement(t *testing.T) {
	server := serverFromEnvironment(t, submodelRepositoryURLVariable)
	submodel := seqNewSubmodel(t, server)

	// The sequential testing client checks that the server answers with 201,
	// since the element did not exist.
	seqMust(t, submodelrepository.PutSubmodelElementByPath(
		t.Context(), server, submodel.ID(), "limits.nominal", seqProperty(new("nominal"), "50")))
	seqAssertViewsAgree(t, server, submodel.ID())
}

func TestSequential_ElementPutIsIdempotent(t *testing.T) {
	server := serverFromEnvironment(t, submodelRepositoryURLVariable)
	submodel := seqNewSubmodel(t, server)

	for range 2 {
		seqMust(t, submodelrepository.PutSubmodelElementByPath(
			t.Context(), server, submodel.ID(), "speed", seqProperty(new("speed"), "3")))
	}
	seqAssertViewsAgree(t, server, submodel.ID())
}

func TestSequential_ElementDeleteIsIdempotent(t *testing.T) {
	server := serverFromEnvironment(t, submodelRepositoryURLVariable)
	submodel := seqNewSubmodel(t, server)
	seqMust(t, submodelrepository.DeleteSubmodelElementByPath(t.Context(), server, submodel.ID(), "limits.minimum"))

	seqAssertIs(t, submodelrepository.DeleteSubmodelElementByPath(t.Context(), server, submodel.ID(), "limits.minimum"),
		client.ErrNotFound)
	seqAssertViewsAgree(t, server, submodel.ID())
}

func TestSequential_ElementRejectedRequestsHaveNoEffect(t *testing.T) {
	server := serverFromEnvironment(t, submodelRepositoryURLVariable)
	submodel := seqNewSubmodel(t, server)

	// The request with a duplicate ID-short is rejected.
	_, err := submodelrepository.PostSubmodelElement(t.Context(), server, submodel.ID(), seqProperty(new("speed"), "7"))
	seqAssertIs(t, err, client.ErrConflict)

	// The request with a missing parent is rejected.
	_, err = submodelrepository.PostSubmodelElementByPath(t.Context(), server, submodel.ID(), "gearbox", seqProperty(new("ratio"), "3"))
	seqAssertIs(t, err, client.ErrNotFound)

	// The patch of a missing element is rejected.
	seqAssertIs(t, submodelrepository.PatchSubmodelElementByPathValueOnly(
		t.Context(), server, submodel.ID(), "torque", seqProperty(new("torque"), "1")), client.ErrNotFound)

	seqAssertViewsAgree(t, server, submodel.ID())
}

// endregion

// region Shells

func seqShell(aasIdentifier string) *types.AssetAdministrationShell {
	information := types.NewAssetInformation(types.AssetKindInstance)
	information.SetGlobalAssetID(new("urn:example:asset:1"))
	shell := types.NewAssetAdministrationShell(aasIdentifier, information)
	shell.SetIDShort(new("machine"))
	return shell
}

func seqSubmodelReference(submodelIdentifier string) types.IReference {
	return types.NewReference(types.ReferenceTypesModelReference,
		[]types.IKey{types.NewKey(types.KeyTypesSubmodel, submodelIdentifier)})
}

// seqThumbnail is the content of a thumbnail; the server does not need to
// decode it.
var seqThumbnail = append([]byte("\x89PNG\r\n\x1a\n"), make([]byte, 16)...)

func seqDeleteShellQuietly(t testing.TB, server client.Server, aasIdentifier string) {
	// t.Context() is already canceled when the cleanups run.
	err := aasrepository.DeleteAssetAdministrationShellByID(context.Background(), server, aasIdentifier)
	if err != nil && !errors.Is(err, client.ErrNotFound) {
		t.Error(err)
	}
}

func TestSequential_ShellCreateChangeAndDelete(t *testing.T) {
	server := serverFromEnvironment(t, aasRepositoryURLVariable)
	shell := seqShell(uniqueIdentifier("aas"))
	_, err := aasrepository.PostAssetAdministrationShell(t.Context(), server, shell)
	seqMust(t, err)
	t.Cleanup(func() { seqDeleteShellQuietly(t, server, shell.ID()) })

	replaced := seqShell(shell.ID())
	replaced.SetIDShort(new("replaced"))
	seqMust(t, aasrepository.PutAssetAdministrationShellByID(t.Context(), server, shell.ID(), replaced))

	information := types.NewAssetInformation(types.AssetKindInstance)
	information.SetGlobalAssetID(new("urn:example:asset:2"))
	seqMust(t, aasrepository.PutAssetInformation(t.Context(), server, shell.ID(), information))

	submodelIdentifier := uniqueIdentifier("submodel")
	_, err = aasrepository.PostSubmodelReference(t.Context(), server, shell.ID(), seqSubmodelReference(submodelIdentifier))
	seqMust(t, err)
	seqMust(t, aasrepository.DeleteSubmodelReference(t.Context(), server, shell.ID(), submodelIdentifier))

	// We give the file name, since BaSyx Go rejects the first upload of
	// a thumbnail without one (see the live tests of the AAS Repository).
	seqMust(t, aasrepository.PutThumbnail(t.Context(), server, shell.ID(), bytes.NewReader(seqThumbnail),
		&aasrepository.PutThumbnailOptions{FileName: new("thumbnail.png"), ContentType: new("image/png")}))
	seqMust(t, aasrepository.DeleteThumbnail(t.Context(), server, shell.ID()))

	seqMust(t, aasrepository.DeleteAssetAdministrationShellByID(t.Context(), server, shell.ID()))
}

func TestSequential_ShellPutCreates(t *testing.T) {
	server := serverFromEnvironment(t, aasRepositoryURLVariable)
	shell := seqShell(uniqueIdentifier("aas"))
	t.Cleanup(func() { seqDeleteShellQuietly(t, server, shell.ID()) })

	// The sequential testing client checks that the server answers with 201
	// now, and with 204 the second time.
	for range 2 {
		seqMust(t, aasrepository.PutAssetAdministrationShellByID(t.Context(), server, shell.ID(), shell))
	}
}

// endregion

// region Superpath

// seqShellWithSubmodel posts a new submodel to the Submodel Repository, and
// a shell which refers to it to the AAS Repository.
func seqShellWithSubmodel(t *testing.T) (submodelServer client.Server, aasServer client.Server, aasIdentifier string, submodel *types.Submodel) {
	t.Helper()
	submodelServer = serverFromEnvironment(t, submodelRepositoryURLVariable)
	aasServer = serverFromEnvironment(t, aasRepositoryURLVariable)
	submodel = seqNewSubmodel(t, submodelServer)

	shell := seqShell(uniqueIdentifier("aas"))
	shell.SetSubmodels([]types.IReference{seqSubmodelReference(submodel.ID())})
	_, err := aasrepository.PostAssetAdministrationShell(t.Context(), aasServer, shell)
	seqMust(t, err)
	t.Cleanup(func() { seqDeleteShellQuietly(t, aasServer, shell.ID()) })
	return submodelServer, aasServer, shell.ID(), submodel
}

// The sequential testing client reads the submodel through the same
// superpath before and after each step. We check on top that the views of
// the Submodel Repository agree at the end, since the superpath and the
// repository serve the same submodel. We compare the views only once per
// test, as the comparison reads every view of every element, which is slow.

func TestSequential_SuperpathReplaceAndPatchTheSubmodel(t *testing.T) {
	submodelServer, aasServer, aasIdentifier, submodel := seqShellWithSubmodel(t)
	id := submodel.ID()

	replaced := seqSubmodel(id)
	replaced.SetCategory(new("PARAMETER"))
	seqMust(t, aasrepository.PutSubmodelByID(t.Context(), aasServer, aasIdentifier, id, replaced))

	patched := seqSubmodel(id)
	patched.SetCategory(new("VARIABLE"))
	seqMust(t, aasrepository.PatchSubmodel(t.Context(), aasServer, aasIdentifier, id, patched))

	seqMust(t, aasrepository.PatchSubmodelByIDMetadata(t.Context(), aasServer, aasIdentifier, id,
		seqSubmodelMetadata(id, "CONSTANT")))
	seqMust(t, aasrepository.PatchSubmodelByIDValueOnly(t.Context(), aasServer, aasIdentifier, id, seqWithSpeed(id, "2")))
	seqAssertViewsAgree(t, submodelServer, id)
}

func TestSequential_SuperpathChangeTheElements(t *testing.T) {
	submodelServer, aasServer, aasIdentifier, submodel := seqShellWithSubmodel(t)
	ctx, id := t.Context(), submodel.ID()

	_, err := aasrepository.PostSubmodelElement(ctx, aasServer, aasIdentifier, id, seqProperty(new("torque"), "5"))
	seqMust(t, err)
	_, err = aasrepository.PostSubmodelElementByPath(ctx, aasServer, aasIdentifier, id, "limits", seqProperty(new("nominal"), "50"))
	seqMust(t, err)
	seqMust(t, aasrepository.PutSubmodelElementByPath(ctx, aasServer, aasIdentifier, id, "speed", seqProperty(new("speed"), "3")))
	seqMust(t, aasrepository.PatchSubmodelElementValueByPath(
		ctx, aasServer, aasIdentifier, id, "speed", seqProperty(new("speed"), "4"), nil))
	seqMust(t, aasrepository.PatchSubmodelElementValueByPathValueOnly(
		ctx, aasServer, aasIdentifier, id, "limits.maximum", seqProperty(new("maximum"), "90"), nil))
	seqMust(t, aasrepository.PatchSubmodelElementValueByPathMetadata(
		ctx, aasServer, aasIdentifier, id, "speed", seqPropertyMetadata("PARAMETER")))
	seqMust(t, aasrepository.DeleteSubmodelElementByPath(ctx, aasServer, aasIdentifier, id, "limits.minimum"))
	seqAssertViewsAgree(t, submodelServer, id)
}

func TestSequential_SuperpathUploadAndDeleteAnAttachment(t *testing.T) {
	submodelServer, aasServer, aasIdentifier, submodel := seqShellWithSubmodel(t)
	ctx, id := t.Context(), submodel.ID()

	file := types.NewFile()
	file.SetIDShort(new("manual"))
	file.SetContentType(new("text/plain"))
	_, err := aasrepository.PostSubmodelElement(ctx, aasServer, aasIdentifier, id, file)
	seqMust(t, err)

	seqMust(t, aasrepository.PutFileByPath(ctx, aasServer, aasIdentifier, id, "manual", bytes.NewReader([]byte("Read me.")),
		&aasrepository.PutFileByPathOptions{FileName: new("manual.txt"), ContentType: new("text/plain")}))
	seqMust(t, aasrepository.DeleteFileByPath(ctx, aasServer, aasIdentifier, id, "manual"))
	seqAssertViewsAgree(t, submodelServer, id)
}

func TestSequential_SuperpathDeleteTheSubmodel(t *testing.T) {
	_, aasServer, aasIdentifier, submodel := seqShellWithSubmodel(t)

	// The sequential testing client checks that the submodel is gone from
	// the shell.
	seqMust(t, aasrepository.DeleteSubmodelByID(t.Context(), aasServer, aasIdentifier, submodel.ID()))
}

// endregion

// region Concept descriptions and descriptors

func TestSequential_ConceptDescriptionCreateReplaceAndDelete(t *testing.T) {
	server := serverFromEnvironment(t, conceptDescriptionRepositoryURLVariable)
	conceptDescription := types.NewConceptDescription(uniqueIdentifier("cd"))
	conceptDescription.SetIDShort(new("speed"))
	_, err := conceptdescriptionrepository.PostConceptDescription(t.Context(), server, conceptDescription)
	seqMust(t, err)

	replaced := types.NewConceptDescription(conceptDescription.ID())
	replaced.SetIDShort(new("rotationSpeed"))
	seqMust(t, conceptdescriptionrepository.PutConceptDescriptionByID(t.Context(), server, replaced.ID(), replaced))
	seqMust(t, conceptdescriptionrepository.DeleteConceptDescriptionByID(t.Context(), server, replaced.ID()))

	// The sequential testing client checks that the server answers with 201
	// now.
	seqMust(t, conceptdescriptionrepository.PutConceptDescriptionByID(t.Context(), server, replaced.ID(), replaced))
	seqMust(t, conceptdescriptionrepository.DeleteConceptDescriptionByID(t.Context(), server, replaced.ID()))
}

func TestSequential_ShellDescriptor(t *testing.T) {
	server := serverFromEnvironment(t, aasRegistryURLVariable)
	descriptor := types.NewAssetAdministrationShellDescriptor(uniqueIdentifier("aas"))
	descriptor.SetIDShort(new("machine"))
	_, err := aasregistry.PostAssetAdministrationShellDescriptor(t.Context(), server, descriptor)
	seqMust(t, err)

	replaced := types.NewAssetAdministrationShellDescriptor(descriptor.ID())
	replaced.SetIDShort(new("replaced"))
	seqMust(t, aasregistry.PutAssetAdministrationShellDescriptorByID(t.Context(), server, descriptor.ID(), replaced))

	submodelDescriptor := submodelDescriptor(uniqueIdentifier("submodel"), nil)
	_, err = aasregistry.PostSubmodelDescriptorThroughSuperpath(t.Context(), server, descriptor.ID(), submodelDescriptor)
	seqMust(t, err)
	seqMust(t, aasregistry.DeleteSubmodelDescriptorByIDThroughSuperpath(
		t.Context(), server, descriptor.ID(), submodelDescriptor.ID()))

	seqMust(t, aasregistry.DeleteAssetAdministrationShellDescriptorByID(t.Context(), server, descriptor.ID()))
}

func TestSequential_SubmodelDescriptor(t *testing.T) {
	server := serverFromEnvironment(t, submodelRegistryURLVariable)
	descriptor := submodelDescriptor(uniqueIdentifier("submodel"), nil)
	_, err := submodelregistry.PostSubmodelDescriptor(t.Context(), server, descriptor)
	seqMust(t, err)

	replaced := submodelDescriptor(descriptor.ID(), new("replaced"))
	seqMust(t, submodelregistry.PutSubmodelDescriptorByID(t.Context(), server, descriptor.ID(), replaced))
	seqMust(t, submodelregistry.DeleteSubmodelDescriptorByID(t.Context(), server, descriptor.ID()))

	// The sequential testing client checks that the server answers with 201
	// now.
	seqMust(t, submodelregistry.PutSubmodelDescriptorByID(t.Context(), server, descriptor.ID(), replaced))
	seqMust(t, submodelregistry.DeleteSubmodelDescriptorByID(t.Context(), server, descriptor.ID()))
}

// endregion

// region Bulk

// The bulk operations are asynchronous, so the sequential testing client
// checks their effect once the result tells their outcome: a successful bulk
// request stored or deleted all the descriptors, and a failed one left all
// of them as they were.

func seqShellDescriptors(idShort string, aasIdentifiers ...string) []types.IAssetAdministrationShellDescriptor {
	var result []types.IAssetAdministrationShellDescriptor
	for _, aasIdentifier := range aasIdentifiers {
		descriptor := types.NewAssetAdministrationShellDescriptor(aasIdentifier)
		descriptor.SetIDShort(&idShort)
		result = append(result, descriptor)
	}
	return result
}

func TestSequential_BulkShellDescriptors(t *testing.T) {
	server := serverFromEnvironment(t, aasRegistryURLVariable)
	ctx := t.Context()
	ids := []string{uniqueIdentifier("aas"), uniqueIdentifier("aas"), uniqueIdentifier("aas")}
	for _, id := range ids {
		t.Cleanup(func() {
			if err := aasregistry.DeleteAssetAdministrationShellDescriptorByID(context.Background(), server, id); err != nil &&
				!errors.Is(err, client.ErrNotFound) {
				t.Error(err)
			}
		})
	}
	wait := func(handle types.IOperationHandle, err error) error {
		seqMust(t, err)
		return waitForBulkWith(ctx, sequentialBulk, server, handle.HandleID(), 30*time.Second)
	}

	seqMust(t, wait(aasregistry.BulkPostAssetAdministrationShellDescriptor(ctx, server, seqShellDescriptors("machine", ids[:2]...))))
	seqMust(t, wait(aasregistry.BulkPutAssetAdministrationShellDescriptorByID(ctx, server, seqShellDescriptors("replaced", ids[:2]...))))

	// The first descriptor exists, so the whole bulk request fails, and the
	// sequential testing client checks that neither descriptor changed.
	conflicting := append(seqShellDescriptors("new", ids[2]), seqShellDescriptors("conflicting", ids[0])...)
	seqAssertIs(t, wait(aasregistry.BulkPostAssetAdministrationShellDescriptor(ctx, server, conflicting)), client.ErrBadRequest)

	seqMust(t, wait(aasregistry.BulkDeleteAssetAdministrationShellDescriptorByID(ctx, server, ids[:2])))
}

func TestSequential_BulkSubmodelDescriptors(t *testing.T) {
	server := serverFromEnvironment(t, submodelRegistryURLVariable)
	ctx := t.Context()
	ids := []string{uniqueIdentifier("submodel"), uniqueIdentifier("submodel"), uniqueIdentifier("submodel")}
	for _, id := range ids {
		t.Cleanup(func() {
			if err := clientsubmodelregistry.DeleteSubmodelDescriptorByID(context.Background(), server, id); err != nil &&
				!errors.Is(err, client.ErrNotFound) {
				t.Error(err)
			}
		})
	}
	wait := func(handle types.IOperationHandle, err error) error {
		seqMust(t, err)
		return waitForBulkWith(ctx, sequentialBulk, server, handle.HandleID(), 30*time.Second)
	}
	descriptors := func(idShort *string, identifiers ...string) []types.ISubmodelDescriptor {
		var result []types.ISubmodelDescriptor
		for _, identifier := range identifiers {
			result = append(result, submodelDescriptor(identifier, idShort))
		}
		return result
	}

	seqMust(t, wait(submodelregistry.BulkPostSubmodel(ctx, server, descriptors(nil, ids[:2]...))))
	seqMust(t, wait(submodelregistry.BulkPutSubmodelDescriptorsByID(ctx, server, descriptors(new("replaced"), ids[:2]...))))

	conflicting := append(descriptors(nil, ids[2]), descriptors(new("conflicting"), ids[0])...)
	seqAssertIs(t, wait(submodelregistry.BulkPostSubmodel(ctx, server, conflicting)), client.ErrBadRequest)

	seqMust(t, wait(submodelregistry.BulkDeleteSubmodelDescriptorsByID(ctx, server, ids[:2])))
}

// endregion

func TestSequential_AssetLinkReplaceAndDelete(t *testing.T) {
	server := serverFromEnvironment(t, discoveryURLVariable)
	aasIdentifier := uniqueIdentifier("aas")

	_, err := discovery.PostAllAssetLinksByID(t.Context(), server, aasIdentifier,
		[]types.ISpecificAssetID{types.NewSpecificAssetID("serialNumber", "1234")})
	seqMust(t, err)
	_, err = discovery.PostAllAssetLinksByID(t.Context(), server, aasIdentifier,
		[]types.ISpecificAssetID{types.NewSpecificAssetID("batch", "42")})
	seqMust(t, err)
	seqMust(t, discovery.DeleteAllAssetLinksByID(t.Context(), server, aasIdentifier))
}

// region Interrupted requests

// seqFractions are where the bodies are cut: right at the start, in the
// middle and right before the end, since a server which parses the body as
// a stream might store a part of it at any point.
var seqFractions = []float64{0, 0.5, 0.99}

func seqLargeSubmodel(submodelIdentifier string) *types.Submodel {
	submodel := types.NewSubmodel(submodelIdentifier)
	submodel.SetIDShort(new("large"))
	var elements []types.ISubmodelElement
	for index := range 2000 {
		elements = append(elements, seqProperty(new(fmt.Sprintf("property%d", index)), fmt.Sprint(index)))
	}
	submodel.SetSubmodelElements(elements)
	return submodel
}

// seqEachFraction runs cut for every fraction in a subtest.
func seqEachFraction(t *testing.T, cut func(t *testing.T, fraction float64) error) {
	for _, fraction := range seqFractions {
		t.Run(fmt.Sprint(fraction), func(t *testing.T) {
			seqMust(t, cut(t, fraction))
		})
	}
}

func TestSequential_InterruptedPutOfASubmodel(t *testing.T) {
	server := serverFromEnvironment(t, submodelRepositoryURLVariable)
	submodel := seqNewSubmodel(t, server)
	seqEachFraction(t, func(t *testing.T, fraction float64) error {
		return interrupted.PutSubmodelByID(t.Context(), server, submodel.ID(), seqLargeSubmodel(submodel.ID()), fraction, nil)
	})
	seqAssertViewsAgree(t, server, submodel.ID())
}

func TestSequential_InterruptedPostOfASubmodel(t *testing.T) {
	server := serverFromEnvironment(t, submodelRepositoryURLVariable)
	submodel := seqLargeSubmodel(uniqueIdentifier("submodel"))
	t.Cleanup(func() { seqDeleteQuietly(t, server, submodel.ID()) })
	seqEachFraction(t, func(t *testing.T, fraction float64) error {
		return interrupted.PostSubmodel(t.Context(), server, submodel, fraction, nil)
	})
}

func TestSequential_InterruptedPutOfAnElement(t *testing.T) {
	server := serverFromEnvironment(t, submodelRepositoryURLVariable)
	submodel := seqNewSubmodel(t, server)
	collection := types.NewSubmodelElementCollection()
	collection.SetIDShort(new("limits"))
	var limits []types.ISubmodelElement
	for index := range 2000 {
		limits = append(limits, seqProperty(new(fmt.Sprintf("limit%d", index)), fmt.Sprint(index)))
	}
	collection.SetValue(limits)

	seqEachFraction(t, func(t *testing.T, fraction float64) error {
		return interrupted.PutSubmodelElementByPath(t.Context(), server, submodel.ID(), "limits", collection, fraction, nil)
	})
	seqAssertViewsAgree(t, server, submodel.ID())
}

func TestSequential_InterruptedUploadOfAnAttachment(t *testing.T) {
	server := serverFromEnvironment(t, submodelRepositoryURLVariable)
	submodel := seqNewSubmodel(t, server)
	file := types.NewFile()
	file.SetIDShort(new("manual"))
	file.SetContentType(new("application/pdf"))
	_, err := submodelrepository.PostSubmodelElement(t.Context(), server, submodel.ID(), file)
	seqMust(t, err)
	options := &clientsubmodelrepository.PutFileByPathOptions{FileName: new("manual.pdf"), ContentType: new("application/pdf")}
	seqMust(t, submodelrepository.PutFileByPath(t.Context(), server, submodel.ID(), "manual",
		bytes.NewReader([]byte("old content")), options))

	content := make([]byte, 256*4096)
	for i := range content {
		content[i] = byte(i)
	}
	seqEachFraction(t, func(t *testing.T, fraction float64) error {
		return interrupted.PutFileByPath(t.Context(), server, submodel.ID(), "manual", content, options, fraction, nil)
	})
}

func TestSequential_InterruptedPutOfAShell(t *testing.T) {
	server := serverFromEnvironment(t, aasRepositoryURLVariable)
	aasIdentifier := uniqueIdentifier("aas")
	_, err := aasrepository.PostAssetAdministrationShell(t.Context(), server, seqShell(aasIdentifier))
	seqMust(t, err)
	t.Cleanup(func() { seqDeleteShellQuietly(t, server, aasIdentifier) })

	large := seqShell(aasIdentifier)
	var references []types.IReference
	for index := range 2000 {
		references = append(references, seqSubmodelReference(fmt.Sprintf("urn:example:submodel:%d", index)))
	}
	large.SetSubmodels(references)

	seqEachFraction(t, func(t *testing.T, fraction float64) error {
		return interrupted.PutAssetAdministrationShellByID(t.Context(), server, aasIdentifier, large, fraction, nil)
	})
}

func TestSequential_InterruptedPutOfAPackage(t *testing.T) {
	server := serverFromEnvironment(t, aasxFileServerURLVariable)
	aasIdentifier := uniqueIdentifier("aas")
	aasx := minimalAASX(aasIdentifier)
	description, err := aasxfileserver.PostAASXPackage(t.Context(), server, bytes.NewReader(aasx),
		&aasxfileserver.PostAASXPackageOptions{AASIDs: []string{aasIdentifier}, FileName: new("machine.aasx")})
	seqMust(t, err)
	t.Cleanup(func() {
		seqMust(t, aasxfileserver.DeleteAASXByPackageID(context.Background(), server, description.PackageID()))
	})

	larger := append(aasx, make([]byte, 100_000)...)
	seqEachFraction(t, func(t *testing.T, fraction float64) error {
		return interrupted.PutAASXByPackageID(t.Context(), server, description.PackageID(), larger,
			&clientaasxfileserver.PutAASXByPackageIDOptions{FileName: new("machine.aasx")}, fraction, nil)
	})
}

// endregion

// region Packages

func TestSequential_PackageUploadReplaceAndDelete(t *testing.T) {
	server := serverFromEnvironment(t, aasxFileServerURLVariable)
	aasIdentifier := uniqueIdentifier("aas")

	description, err := aasxfileserver.PostAASXPackage(t.Context(), server, bytes.NewReader(minimalAASX(aasIdentifier)),
		&aasxfileserver.PostAASXPackageOptions{AASIDs: []string{aasIdentifier}, FileName: new("machine.aasx")})
	seqMust(t, err)
	seqMust(t, aasxfileserver.PutAASXByPackageID(t.Context(), server, description.PackageID(),
		bytes.NewReader(minimalAASX(aasIdentifier)),
		&aasxfileserver.PutAASXByPackageIDOptions{AASIDs: []string{aasIdentifier}, FileName: new("machine.aasx")}))
	seqMust(t, aasxfileserver.DeleteAASXByPackageID(t.Context(), server, description.PackageID()))
}

func TestSequential_PackageAsynchronousUpload(t *testing.T) {
	sinceVersion(t, 3, 2, "The asynchronous upload of the packages")
	server := serverFromEnvironment(t, aasxFileServerURLVariable)
	aasIdentifier := uniqueIdentifier("aas")
	t.Cleanup(func() {
		ctx := context.Background()
		for description, err := range client.All(func(cursor *string) (types.IGetPackageDescriptionsResult, error) {
			return clientaasxfileserver.GetAllAASXPackageIDs(ctx, server,
				&clientaasxfileserver.GetAllAASXPackageIDsOptions{AASID: &aasIdentifier, Cursor: cursor})
		}) {
			if err == nil {
				err = clientaasxfileserver.DeleteAASXByPackageID(ctx, server, description.PackageID())
			}
			if err != nil {
				t.Error(err)
				return
			}
		}
	})

	handle, err := aasxfileserver.PostAsyncAASXPackage(t.Context(), server, bytes.NewReader(minimalAASX(aasIdentifier)),
		&aasxfileserver.PostAsyncAASXPackageOptions{AASIDs: []string{aasIdentifier}, FileName: new("machine.aasx")})
	seqMust(t, err)

	// The sequential testing client checks, once the status tells the
	// outcome, that the server lists a new package with the uploaded content.
	deadline := time.Now().Add(30 * time.Second)
	for {
		status, err := aasxfileserver.GetAASXAsyncStatus(t.Context(), server, handle.HandleID())
		seqMust(t, err)
		if state := status.ExecutionState(); state != types.ExecutionStateInitiated && state != types.ExecutionStateRunning {
			if state != types.ExecutionStateCompleted {
				t.Fatalf("expected the upload to complete, but got the state %v", state)
			}
			return
		}
		if time.Now().After(deadline) {
			t.Fatal("the upload did not finish")
		}
		time.Sleep(100 * time.Millisecond)
	}
}

// endregion
