// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

// Package effecttest runs the effect checks of the sequential testing client
// against a fake server, which answers once as a conformant server would, and
// once as a server which violates the checked effect.
//
// The checks of the operations on a submodel are shared by four APIs: the
// Submodel API, the Submodel Repository API, the AAS API and the AAS
// Repository API, and those on a shell by the last two. The test of each
// package binds its functions to the submodel [SubmodelID] and the shell
// [ShellID] in an [API] or a [ShellAPI], and calls [Run] or [RunShell]; the
// checks of a single package are cases for [RunCases].
package effecttest

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	"github.com/eclipse-aascw/aas-client3.2-golang/internal/golden"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/internal/snapshot"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

// SubmodelID is the identifier of the submodel of the tests.
const SubmodelID = "urn:example:submodel:1"

// API binds the functions of a package to the submodel [SubmodelID], and to
// its shell where the API needs one.
type API struct {
	PutSubmodel            func(ctx context.Context, server client.Server, submodel types.ISubmodel) error
	PatchSubmodel          func(ctx context.Context, server client.Server, submodel types.ISubmodel) error
	PatchSubmodelMetadata  func(ctx context.Context, server client.Server, metadata types.ISubmodelMetadata) error
	PatchSubmodelValueOnly func(ctx context.Context, server client.Server, submodel types.ISubmodel) error

	PostElement func(
		ctx context.Context, server client.Server, element types.ISubmodelElement,
	) (types.ISubmodelElement, error)
	PostElementByPath func(
		ctx context.Context, server client.Server, idShortPath string, element types.ISubmodelElement,
	) (types.ISubmodelElement, error)
	PutElement func(
		ctx context.Context, server client.Server, idShortPath string, element types.ISubmodelElement,
	) error
	PatchElement func(
		ctx context.Context, server client.Server, idShortPath string, element types.ISubmodelElement,
	) error
	DeleteElement        func(ctx context.Context, server client.Server, idShortPath string) error
	PatchElementMetadata func(
		ctx context.Context, server client.Server, idShortPath string, metadata types.ISubmodelElementMetadata,
	) error
	PatchElementValueOnly func(
		ctx context.Context, server client.Server, idShortPath string, element types.ISubmodelElement,
	) error

	PutFile    func(ctx context.Context, server client.Server, idShortPath string, content io.ReadSeeker) error
	DeleteFile func(ctx context.Context, server client.Server, idShortPath string) error

	GetOperationAsyncResult func(ctx context.Context, server client.Server, idShortPath string, handleID string) error

	// PutAnswers201 is set if the API checks that a put of the submodel
	// answers 201 exactly if the submodel did not exist before.
	PutAnswers201 bool

	// PatchNeedsASubmodel is set if the API checks that a patch does not
	// create the submodel.
	PatchNeedsASubmodel bool
}

// region Instances and responses

// Property gives a property of type xs:int.
func Property(idShort *string, value string) *types.Property {
	p := types.NewProperty(types.DataTypeDefXSDInt)
	p.SetIDShort(idShort)
	p.SetValue(&value)
	return p
}

// Submodel gives the submodel with the elements.
func Submodel(elements ...types.ISubmodelElement) *types.Submodel {
	s := types.NewSubmodel(SubmodelID)
	s.SetSubmodelElements(elements)
	return s
}

// Motor gives a submodel with a property speed, a collection limits with
// a property max, and a list readings.
func Motor() *types.Submodel {
	limits := types.NewSubmodelElementCollection()
	limits.SetIDShort(new("limits"))
	limits.SetValue([]types.ISubmodelElement{Property(new("max"), "10")})

	readings := types.NewSubmodelElementList(types.AASSubmodelElementsProperty)
	readings.SetIDShort(new("readings"))
	readings.SetValueTypeListElement(new(types.DataTypeDefXSDInt))
	readings.SetValue([]types.ISubmodelElement{Property(nil, "1"), Property(nil, "2")})

	return Submodel(Property(new("speed"), "1"), limits, readings)
}

// NotFound answers 404 with a valid Result.
func NotFound() golden.Response {
	return golden.JSON(http.StatusNotFound, []byte(`{"messages": []}`))
}

// Respond answers 200 with the instance.
func Respond(t *testing.T, instance types.IClass) golden.Response {
	return golden.Respond(t, instance, http.StatusOK)
}

// Created answers 201 with the instance and a Location.
func Created(t *testing.T, instance types.IClass) golden.Response {
	response := golden.Respond(t, instance, http.StatusCreated)
	response.Header.Set("Location", "http://example.com/created")
	return response
}

// Around answers the read of the submodel before an operation without
// content, the operation, and the read afterwards.
func Around(t *testing.T, before types.IClass, after types.IClass) []golden.Response {
	return []golden.Response{Respond(t, before), golden.NoContent(), Respond(t, after)}
}

// Content answers 200 with the content of a file.
func Content(body string) golden.Response {
	return golden.Response{
		StatusCode: http.StatusOK, Header: http.Header{"Content-Type": {"text/plain"}}, Body: []byte(body),
	}
}

// Check asserts that err is nil if want is empty, and a violation which
// mentions want otherwise, and gives the violation.
func Check(t *testing.T, err error, want string) *testingclient.ViolationError {
	t.Helper()
	if want == "" {
		if err != nil {
			t.Fatal(err)
		}
		return nil
	}
	var v *testingclient.ViolationError
	if !errors.As(err, &v) {
		t.Fatalf("expected a violation, but got: %v", err)
	}
	if !strings.Contains(v.Error(), want) {
		t.Fatalf("expected the violation to mention %q, but got: %v", want, v)
	}
	return v
}

// Call calls a function of the sequential testing client.
type Call = func(ctx context.Context, server client.Server) error

// Case is a server, given by its responses, and the call against it.
type Case struct {
	Name      string
	Responses []golden.Response
	Call      Call

	// Want is empty if the server is conformant, or a part of the violation
	// otherwise.
	Want string
}

// RunCases runs every case against a fake server with its responses, and
// checks that every response was used.
func RunCases(t *testing.T, cases []Case) {
	t.Helper()
	for _, aCase := range cases {
		t.Run(aCase.Name, func(t *testing.T) {
			server, transport := golden.NewServer(aCase.Responses...)
			Check(t, aCase.Call(t.Context(), server), aCase.Want)
			if got, want := len(transport.Exchanges()), len(aCase.Responses); got != want {
				t.Fatalf("expected %d requests, but got %d", want, got)
			}
		})
	}
}

// endregion

func file(value *string) *types.File {
	f := types.NewFile()
	f.SetIDShort(new("manual"))
	f.SetContentType(new("text/plain"))
	f.SetValue(value)
	return f
}

// withSpeed gives the motor with another speed.
func withSpeed(speed string) *types.Submodel {
	return snapshot.WithElement(Motor(), "speed", Property(new("speed"), speed)).(*types.Submodel)
}

// Run runs the cases of the effect checks of the operations on a submodel
// with the functions of api.
func Run(t *testing.T, api API) {
	torque := Property(new("torque"), "1")
	inLimits := Property(new("min"), "0")
	categorized := Motor()
	categorized.SetCategory(new("PARAMETER"))
	speedMetadata := types.NewPropertyMetadata(types.DataTypeDefXSDInt)
	speedMetadata.SetIDShort(new("speed"))
	speedMetadata.SetCategory(new("PARAMETER"))
	categorizedSpeed := Property(new("speed"), "1")
	categorizedSpeed.SetCategory(new("PARAMETER"))
	changedCategory := Property(new("speed"), "9")
	changedCategory.SetCategory(new("PARAMETER"))
	submodelMetadata := types.NewSubmodelMetadata(SubmodelID)
	submodelMetadata.SetCategory(new("PARAMETER"))
	result := func(state types.ExecutionState) golden.Response {
		r := types.NewBaseOperationResult(state)
		r.SetSuccess(new(state == types.ExecutionStateCompleted))
		return Respond(t, r)
	}
	// Part 2 answers the deletion of a file with 200.
	deleted := golden.Response{StatusCode: http.StatusOK}
	reading := func(t *testing.T, value string) golden.Response { return Respond(t, Submodel(file(new(value)))) }
	putFile := func(ctx context.Context, server client.Server) error {
		return api.PutFile(ctx, server, "manual", bytes.NewReader([]byte("Read me.")))
	}
	deleteFile := func(ctx context.Context, server client.Server) error {
		return api.DeleteFile(ctx, server, "manual")
	}
	putSubmodel := func(ctx context.Context, server client.Server) error {
		return api.PutSubmodel(ctx, server, Motor())
	}
	patchSubmodel := func(ctx context.Context, server client.Server) error {
		return api.PatchSubmodel(ctx, server, Motor())
	}
	patchSubmodelMetadata := func(ctx context.Context, server client.Server) error {
		return api.PatchSubmodelMetadata(ctx, server, submodelMetadata)
	}
	patchSubmodelValueOnly := func(ctx context.Context, server client.Server) error {
		return api.PatchSubmodelValueOnly(ctx, server, withSpeed("9"))
	}
	postElement := func(ctx context.Context, server client.Server) error {
		_, err := api.PostElement(ctx, server, torque)
		return err
	}
	postElementByPath := func(ctx context.Context, server client.Server) error {
		_, err := api.PostElementByPath(ctx, server, "limits", inLimits)
		return err
	}
	putElement := func(idShortPath string, element types.ISubmodelElement) func(context.Context, client.Server) error {
		return func(ctx context.Context, server client.Server) error {
			return api.PutElement(ctx, server, idShortPath, element)
		}
	}
	patchElement := func(ctx context.Context, server client.Server) error {
		return api.PatchElement(ctx, server, "speed", Property(new("speed"), "9"))
	}
	deleteElement := func(ctx context.Context, server client.Server) error {
		return api.DeleteElement(ctx, server, "limits.max")
	}
	patchElementMetadata := func(ctx context.Context, server client.Server) error {
		return api.PatchElementMetadata(ctx, server, "speed", speedMetadata)
	}
	patchElementValueOnly := func(ctx context.Context, server client.Server) error {
		return api.PatchElementValueOnly(ctx, server, "speed", Property(new("speed"), "9"))
	}
	twoResults := func(ctx context.Context, server client.Server) error {
		if err := api.GetOperationAsyncResult(ctx, server, "start", "handle"); err != nil {
			return err
		}
		return api.GetOperationAsyncResult(ctx, server, "start", "handle")
	}
	withoutMax := snapshot.Without(Motor(), "limits.max")

	cases := []Case{
		{"put submodel stored", Around(t, Submodel(), Motor()), putSubmodel, ""},
		{"put submodel not stored", Around(t, Submodel(), Submodel()), putSubmodel, "stores the submodel as sent"},
		{"patch submodel", Around(t, Motor(), Motor()), patchSubmodel, ""},
		{"patch submodel gone", []golden.Response{Respond(t, Motor()), golden.NoContent(), NotFound()},
			patchSubmodel, "The patched submodel still exists"},
		{"patch submodel metadata", Around(t, Motor(), categorized), patchSubmodelMetadata, ""},
		{"patch submodel metadata changes an element", Around(t, Motor(), withSpeed("9")), patchSubmodelMetadata,
			"leaves the submodel elements as they were"},
		{"patch submodel values", Around(t, Motor(), withSpeed("9")), patchSubmodelValueOnly, ""},
		{"patch submodel values changes the category", Around(t, Motor(), snapshot.WithElement(withSpeed("9"),
			"speed", changedCategory)), patchSubmodelValueOnly, "changes nothing but the values"},
		{"patch submodel values not stored", Around(t, Motor(), Motor()), patchSubmodelValueOnly,
			"gives back the values which were patched"},

		{"post element", []golden.Response{
			Respond(t, Motor()), Created(t, torque), Respond(t, snapshot.WithElement(Motor(), "torque", torque)),
		}, postElement, ""},
		{"post element not stored", []golden.Response{Respond(t, Motor()), Created(t, torque), Respond(t, Motor())},
			postElement, "The server adds the element, and leaves"},
		{"post element by path", []golden.Response{
			Respond(t, Motor()), Created(t, inLimits),
			Respond(t, snapshot.WithElement(Motor(), "limits.min", inLimits)),
		}, postElementByPath, ""},
		{"post element by path not stored", []golden.Response{
			Respond(t, Motor()), Created(t, inLimits), Respond(t, Motor()),
		}, postElementByPath, "adds the element to its parent"},
		{"put element replaced", Around(t, Motor(), withSpeed("7")),
			putElement("speed", Property(new("speed"), "7")), ""},
		{"put element created with 204", Around(t, Motor(), snapshot.WithElement(Motor(), "torque", torque)),
			putElement("torque", torque), "201 if it created"},
		{"put element not stored", Around(t, Motor(), Motor()),
			putElement("speed", Property(new("speed"), "7")), "stores the element as sent"},
		{"patch element", Around(t, Motor(), withSpeed("9")), patchElement, ""},
		{"patch element changes a sibling", Around(t, Motor(), snapshot.Without(withSpeed("9"), "readings")),
			patchElement, "changes only the element at the path"},
		{"delete element", Around(t, Motor(), withoutMax), deleteElement, ""},
		{"delete element still there", Around(t, Motor(), Motor()), deleteElement, "removes the element"},
		{"patch element metadata", Around(t, Motor(), snapshot.WithElement(Motor(), "speed", categorizedSpeed)),
			patchElementMetadata, ""},
		{"patch element metadata changes the value", Around(t, Motor(), withSpeed("9")), patchElementMetadata,
			"metadata leaves the value"},
		{"patch element values", Around(t, Motor(), withSpeed("9")), patchElementValueOnly, ""},
		{"patch element values changes the category", Around(t, Motor(),
			snapshot.WithElement(Motor(), "speed", changedCategory)), patchElementValueOnly,
			"nothing but the values of the element"},
		{"patch element values not stored", Around(t, Motor(), Motor()), patchElementValueOnly,
			"gives back the values which were patched"},

		{"put file", []golden.Response{
			Respond(t, Submodel(file(nil))), golden.NoContent(), reading(t, "/manual.txt"), Content("Read me."),
		}, putFile, ""},
		{"put file changes another element", []golden.Response{
			Respond(t, Submodel(file(nil))), golden.NoContent(),
			Respond(t, Submodel(file(new("/manual.txt")), Property(new("speed"), "1"))), Content("Read me."),
		}, putFile, "changes at most the path and the content type"},
		{"put file with other content", []golden.Response{
			Respond(t, Submodel(file(nil))), golden.NoContent(), reading(t, "/manual.txt"), Content("Read"),
		}, putFile, "gives back the uploaded content"},
		{"delete file", []golden.Response{
			reading(t, "/manual.txt"), deleted, Respond(t, Submodel(file(nil))), NotFound(),
		}, deleteFile, ""},
		{"delete file changes another element", []golden.Response{
			reading(t, "/manual.txt"), deleted,
			Respond(t, Submodel(file(nil), Property(new("speed"), "1"))), NotFound(),
		}, deleteFile, "changes at most the path and the content type"},
		{"delete file still there", []golden.Response{
			reading(t, "/manual.txt"), deleted, Respond(t, Submodel(file(nil))), Content("Read me."),
		}, deleteFile, "The deleted file is gone"},

		{"operation keeps its outcome", []golden.Response{
			result(types.ExecutionStateCompleted), result(types.ExecutionStateCompleted),
		}, twoResults, ""},
		{"operation changes its outcome", []golden.Response{
			result(types.ExecutionStateCompleted), result(types.ExecutionStateFailed),
		}, twoResults, "outcome of the finished request changed"},
	}

	if api.PutAnswers201 {
		cases = append(cases,
			Case{"put submodel created", []golden.Response{NotFound(), Created(t, Motor()), Respond(t, Motor())},
				putSubmodel, ""},
			Case{"put submodel created with 204", []golden.Response{NotFound(), golden.NoContent(), Respond(t, Motor())},
				putSubmodel, "201 if it created"},
		)
	}
	if api.PatchNeedsASubmodel {
		cases = append(cases, Case{"patch submodel created",
			[]golden.Response{NotFound(), golden.NoContent(), Respond(t, Motor())}, patchSubmodel, "does not create"})
	}
	RunCases(t, cases)
}

// ShellID is the identifier of the shell of the tests.
const ShellID = "urn:example:aas:1"

// ShellAPI binds the functions of a package on the shell [ShellID]: the AAS
// API, or the AAS Repository API.
type ShellAPI struct {
	PutShell                func(ctx context.Context, server client.Server, shell types.IAssetAdministrationShell) error
	PutAssetInformation     func(ctx context.Context, server client.Server, information types.IAssetInformation) error
	PutThumbnail            func(ctx context.Context, server client.Server, content io.ReadSeeker) error
	DeleteThumbnail         func(ctx context.Context, server client.Server) error
	PostSubmodelReference   func(ctx context.Context, server client.Server, reference types.IReference) error
	DeleteSubmodelReference func(ctx context.Context, server client.Server, submodelIdentifier string) error
}

// Reference gives a model reference to the submodel.
func Reference(submodelIdentifier string) types.IReference {
	return types.NewReference(types.ReferenceTypesModelReference,
		[]types.IKey{types.NewKey(types.KeyTypesSubmodel, submodelIdentifier)})
}

// Shell gives the shell with references to the submodels.
func Shell(submodelIdentifiers ...string) *types.AssetAdministrationShell {
	information := types.NewAssetInformation(types.AssetKindInstance)
	information.SetGlobalAssetID(new("urn:example:asset:1"))
	shell := types.NewAssetAdministrationShell(ShellID, information)
	for _, submodelIdentifier := range submodelIdentifiers {
		shell.SetSubmodels(append(shell.Submodels(), Reference(submodelIdentifier)))
	}
	return shell
}

// RunShell runs the cases of the effect checks of the operations on a shell
// with the functions of api.
func RunShell(t *testing.T, api ShellAPI) {
	thumbnailed := Shell()
	thumbnailed.AssetInformation().SetDefaultThumbnail(types.NewResource("/thumbnail.png"))
	renamed := Shell()
	renamed.SetIDShort(new("renamed"))
	renamedWithThumbnail := Shell()
	renamedWithThumbnail.SetIDShort(new("renamed"))
	renamedWithThumbnail.AssetInformation().SetDefaultThumbnail(types.NewResource("/thumbnail.png"))
	information := types.NewAssetInformation(types.AssetKindType)
	information.SetGlobalAssetID(new("urn:example:asset:2"))
	withInformation := Shell()
	withInformation.SetAssetInformation(information)
	thumbnail := func(body string) golden.Response {
		return golden.Response{StatusCode: http.StatusOK, Header: http.Header{"Content-Type": {"image/png"}}, Body: []byte(body)}
	}

	putShell := func(ctx context.Context, server client.Server) error { return api.PutShell(ctx, server, Shell()) }
	putAssetInformation := func(ctx context.Context, server client.Server) error {
		return api.PutAssetInformation(ctx, server, information)
	}
	putThumbnail := func(ctx context.Context, server client.Server) error {
		return api.PutThumbnail(ctx, server, bytes.NewReader([]byte("PNG")))
	}
	deleteThumbnail := func(ctx context.Context, server client.Server) error { return api.DeleteThumbnail(ctx, server) }
	postReference := func(ctx context.Context, server client.Server) error {
		return api.PostSubmodelReference(ctx, server, Reference(SubmodelID))
	}
	deleteReference := func(ctx context.Context, server client.Server) error {
		return api.DeleteSubmodelReference(ctx, server, SubmodelID)
	}

	RunCases(t, []Case{
		{"put shell replaced", Around(t, renamed, Shell()), putShell, ""},
		{"put shell created", []golden.Response{NotFound(), Created(t, Shell()), Respond(t, Shell())}, putShell, ""},
		{"put shell created with 204", []golden.Response{NotFound(), golden.NoContent(), Respond(t, Shell())},
			putShell, "201 if it created"},
		{"put shell not stored", Around(t, renamed, renamed), putShell, "stores the shell as sent"},
		{"put asset information", Around(t, Shell(), withInformation), putAssetInformation, ""},
		{"put asset information not stored", Around(t, Shell(), Shell()), putAssetInformation,
			"replaces the asset information"},
		{"put thumbnail", append(Around(t, Shell(), thumbnailed), thumbnail("PNG")), putThumbnail, ""},
		{"put thumbnail changes the shell", append(Around(t, Shell(), renamedWithThumbnail), thumbnail("PNG")),
			putThumbnail, "The upload changes at most the default thumbnail"},
		{"put thumbnail with other content", append(Around(t, Shell(), thumbnailed), thumbnail("GIF")),
			putThumbnail, "gives back the uploaded thumbnail"},
		{"delete thumbnail", append(Around(t, thumbnailed, Shell()), NotFound()), deleteThumbnail, ""},
		{"delete thumbnail changes the shell", append(Around(t, thumbnailed, renamed), NotFound()),
			deleteThumbnail, "The deletion changes at most the default thumbnail"},
		{"delete thumbnail still there", append(Around(t, thumbnailed, thumbnailed), thumbnail("PNG")),
			deleteThumbnail, "The deleted thumbnail is gone"},
		{"post reference", []golden.Response{
			Respond(t, Shell()), Created(t, Reference(SubmodelID)), Respond(t, Shell(SubmodelID)),
		}, postReference, ""},
		{"post reference not stored", []golden.Response{
			Respond(t, Shell()), Created(t, Reference(SubmodelID)), Respond(t, Shell()),
		}, postReference, "adds the reference"},
		{"delete reference", Around(t, Shell(SubmodelID), Shell()), deleteReference, ""},
		{"delete reference still there", Around(t, Shell(SubmodelID), Shell(SubmodelID)), deleteReference,
			"removes the references to the submodel"},
	})
}
