// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package submodelrepository_test

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	"github.com/eclipse-aascw/aas-client3.2-golang/internal/golden"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/submodelrepository"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

const submodelID = "urn:example:submodel:1"

const discoveryProfile = "https://admin-shell.io/aas/API/3/2/DiscoveryServiceSpecification/SSP-001"

func server(responses ...golden.Response) client.Server {
	s, _ := golden.NewServer(responses...)
	return s
}

// violation asserts that err is a violation which mentions text.
func violation(t *testing.T, err error, text string) {
	t.Helper()
	_ = violationOf(t, err, text)
}

// violationOf asserts that err is a violation which mentions text, and gives it.
func violationOf(t *testing.T, err error, text string) *testingclient.ViolationError {
	t.Helper()
	var v *testingclient.ViolationError
	if !errors.As(err, &v) {
		t.Fatalf("expected a violation, but got: %v", err)
	}
	if !strings.Contains(v.Error(), text) {
		t.Fatalf("expected the violation to mention %q, but got: %v", text, v)
	}
	return v
}

// noViolation asserts that err is nil.
func noViolation(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func emptyResult(status int) golden.Response {
	return golden.JSON(status, []byte(`{"messages": []}`))
}

func semanticID(value string) types.IReference {
	return types.NewReference(
		types.ReferenceTypesExternalReference,
		[]types.IKey{types.NewKey(types.KeyTypesGlobalReference, value)},
	)
}

func blob(value []byte) *types.Blob {
	b := types.NewBlob()
	b.SetIDShort(new("image"))
	b.SetContentType(new("image/png"))
	b.SetValue(value)
	return b
}

func submodel(id string, semantic types.IReference, supplemental []types.IReference, blobValue []byte) *types.Submodel {
	s := types.NewSubmodel(id)
	s.SetSemanticID(semantic)
	s.SetSupplementalSemanticIDs(supplemental)
	images := types.NewSubmodelElementCollection()
	images.SetIDShort(new("images"))
	images.SetValue([]types.ISubmodelElement{blob(blobValue)})
	s.SetSubmodelElements([]types.ISubmodelElement{images})
	return s
}

func page(submodels ...types.ISubmodel) *types.GetSubmodelsResult {
	p := types.NewGetSubmodelsResult(types.NewPagingMetadata())
	p.SetResult(submodels)
	return p
}

func property(idShort string, value string) *types.Property {
	p := types.NewProperty(types.DataTypeDefXSDInt)
	if idShort != "" {
		p.SetIDShort(new(idShort))
	}
	if value != "" {
		p.SetValue(new(value))
	}
	return p
}

// region Errors

func TestInternalErrorIsAViolation(t *testing.T) {
	_, err := submodelrepository.GetSubmodelByID(t.Context(), server(emptyResult(500)), submodelID, nil)
	v := violationOf(t, err, "failed internally")

	var httpError *client.HTTPError
	if !errors.As(v.Cause, &httpError) {
		t.Fatalf("expected the cause to be an HTTP error, but got: %v", v.Cause)
	}
	if errors.Is(err, client.ErrNotFound) || errors.As(err, &httpError) {
		t.Fatal("expected the violation not to unwrap to the error of the client")
	}
}

func TestGatewayErrorIsAViolation(t *testing.T) {
	err := submodelrepository.DeleteSubmodelByID(t.Context(), server(emptyResult(503)), submodelID)
	violation(t, err, "failed internally")
}

func TestNotImplementedIsAnAnswer(t *testing.T) {
	// Part 2 intends 501 for the operations beyond the service profiles of the
	// server, so a test may expect it.
	_, err := submodelrepository.GetSubmodelByID(t.Context(), server(
		golden.Response{StatusCode: http.StatusNotImplemented},
		golden.JSON(http.StatusOK, []byte(`{"profiles": ["`+discoveryProfile+`"]}`)),
	), submodelID, nil)
	if !errors.Is(err, client.ErrNotImplementedByServer) {
		t.Fatalf("expected ErrNotImplementedByServer, but got: %v", err)
	}
}

// NOTE: A 501 within a declared profile is tested in the package check,
// since the profiles of the client are not mapped to the operations yet.

func TestNotImplementedWithoutADescription(t *testing.T) {
	_, err := submodelrepository.GetSubmodelByID(t.Context(), server(
		golden.Response{StatusCode: http.StatusNotImplemented},
		golden.Response{StatusCode: http.StatusNotImplemented},
	), submodelID, nil)
	if !errors.Is(err, client.ErrNotImplementedByServer) {
		t.Fatalf("expected ErrNotImplementedByServer, but got: %v", err)
	}
}

func TestRejectionWithoutAResultIsAViolation(t *testing.T) {
	_, err := submodelrepository.GetSubmodelByID(t.Context(), server(golden.Response{
		StatusCode: http.StatusNotFound,
		Header:     http.Header{"Content-Type": {"text/html"}},
		Body:       []byte("<html>Not Found</html>"),
	}), submodelID, nil)
	violation(t, err, "not a valid Result")
}

func TestCreatedWithoutALocationIsAViolation(t *testing.T) {
	sent := types.NewSubmodel(submodelID)
	_, err := submodelrepository.PostSubmodel(t.Context(), server(golden.Respond(t, sent, 201)), sent)
	violation(t, err, "Location")
}

func TestRejectionIsStillAnHTTPError(t *testing.T) {
	_, err := submodelrepository.GetSubmodelByID(t.Context(), server(emptyResult(404)), submodelID, nil)
	if !errors.Is(err, client.ErrNotFound) {
		t.Fatalf("expected ErrNotFound, but got: %v", err)
	}
}

func TestDownloadWithAnInternalError(t *testing.T) {
	_, err := submodelrepository.GetFileByPath(t.Context(), server(emptyResult(500)), submodelID, "manual")
	violation(t, err, "failed internally")
}

// endregion

// region GetAllSubmodels

func TestSemanticIDOrSupplementalSemanticID(t *testing.T) {
	wanted := semanticID("urn:example:wanted")
	got, err := submodelrepository.GetAllSubmodels(t.Context(), server(golden.Respond(t, page(
		submodel("urn:x:1", wanted, nil, nil),
		submodel("urn:x:2", semanticID("urn:example:other"), []types.IReference{wanted}, nil),
	), 200)), &submodelrepository.GetAllSubmodelsOptions{SemanticID: wanted})
	noViolation(t, err)
	if len(got.Result()) != 2 {
		t.Fatalf("expected 2 submodels, but got %d", len(got.Result()))
	}
}

func TestSemanticIDNotMatching(t *testing.T) {
	_, err := submodelrepository.GetAllSubmodels(t.Context(), server(golden.Respond(t, page(
		submodel(submodelID, semanticID("urn:x:other"), nil, nil),
	), 200)), &submodelrepository.GetAllSubmodelsOptions{SemanticID: semanticID("urn:example:wanted")})
	violation(t, err, "semantic ID")
}

func TestBlobValuesByDefault(t *testing.T) {
	_, err := submodelrepository.GetAllSubmodels(t.Context(), server(golden.Respond(t, page(
		submodel(submodelID, nil, nil, []byte("\x89PNG")),
	), 200)), nil)
	violation(t, err, "blobs must come without their values")
}

func TestBlobValuesRequested(t *testing.T) {
	_, err := submodelrepository.GetAllSubmodels(t.Context(), server(golden.Respond(t, page(
		submodel(submodelID, nil, nil, []byte("\x89PNG")),
	), 200)), &submodelrepository.GetAllSubmodelsOptions{Extent: new(types.ExtentWithBlobValue)})
	noViolation(t, err)
}

// endregion

// region Level core

func motor(withGrandchildren bool) *types.SubmodelElementCollection {
	gearbox := types.NewSubmodelElementCollection()
	gearbox.SetIDShort(new("gearbox"))
	if withGrandchildren {
		gearbox.SetValue([]types.ISubmodelElement{property("ratio", "")})
	}
	m := types.NewSubmodelElementCollection()
	m.SetIDShort(new("motor"))
	m.SetValue([]types.ISubmodelElement{gearbox})
	return m
}

func getMotor(t *testing.T, withGrandchildren bool, level types.Level) error {
	_, err := submodelrepository.GetSubmodelElementByPath(
		t.Context(), server(golden.Respond(t, motor(withGrandchildren), 200)), submodelID, "motor",
		&submodelrepository.GetSubmodelElementByPathOptions{Level: &level},
	)
	return err
}

func TestDirectChildrenWithoutTheirChildren(t *testing.T) {
	noViolation(t, getMotor(t, false, types.LevelCore))
}

func TestGrandchildren(t *testing.T) {
	violation(t, getMotor(t, true, types.LevelCore), "level core")
}

func TestGrandchildrenWithLevelDeep(t *testing.T) {
	noViolation(t, getMotor(t, true, types.LevelDeep))
}

func TestSubmodelWithLevelCore(t *testing.T) {
	_, err := submodelrepository.GetSubmodelByID(t.Context(),
		server(golden.Respond(t, submodel(submodelID, nil, nil, nil), 200)), submodelID,
		&submodelrepository.GetSubmodelByIDOptions{Level: new(types.LevelCore)})
	violation(t, err, "level core")
}

// endregion

// region Elements

func TestGetSubmodelElementByPathConformant(t *testing.T) {
	got, err := submodelrepository.GetSubmodelElementByPath(
		t.Context(), server(golden.Respond(t, blob(nil), 200)), submodelID, "images.image", nil)
	noViolation(t, err)
	if *got.IDShort() != "image" {
		t.Fatalf("unexpected element: %v", *got.IDShort())
	}
}

func TestGetSubmodelElementByPathOtherElement(t *testing.T) {
	_, err := submodelrepository.GetSubmodelElementByPath(
		t.Context(), server(golden.Respond(t, blob(nil), 200)), submodelID, "images.other", nil)
	violation(t, err, "instead of the one at")
}

func TestGetSubmodelElementOfAList(t *testing.T) {
	// The elements of a list have no ID-short, so there is nothing to compare.
	_, err := submodelrepository.GetSubmodelElementByPath(
		t.Context(), server(golden.Respond(t, property("", "1"), 200)), submodelID, "numbers[0]", nil)
	noViolation(t, err)
}

func TestPostSubmodelElementWithoutIDShort(t *testing.T) {
	s, transport := golden.NewServer()
	_, err := submodelrepository.PostSubmodelElement(t.Context(), s, submodelID, property("", "1"))
	violation(t, err, "AASd-117")
	if len(transport.Exchanges()) != 0 {
		t.Fatal("expected no request after a violated precondition")
	}
}

func TestPutSubmodelElementByPathIDShortMustMatchThePath(t *testing.T) {
	err := submodelrepository.PutSubmodelElementByPath(t.Context(), server(), submodelID, "images.other", blob(nil))
	violation(t, err, "precondition")
}

func TestPatchSubmodelByIDIdentifierMustMatch(t *testing.T) {
	err := submodelrepository.PatchSubmodelByID(
		t.Context(), server(), "urn:example:other", submodel(submodelID, nil, nil, nil))
	violation(t, err, "precondition")
}

func TestPatchSubmodelByIDConformant(t *testing.T) {
	noViolation(t, submodelrepository.PatchSubmodelByID(
		t.Context(), server(golden.NoContent()), submodelID, submodel(submodelID, nil, nil, nil)))
}

// endregion

// region Metadata

func TestGetSubmodelByIDMetadataConformant(t *testing.T) {
	got, err := submodelrepository.GetSubmodelByIDMetadata(
		t.Context(), server(golden.RespondMetadata(t, types.NewSubmodelMetadata(submodelID))), submodelID)
	noViolation(t, err)
	if got.ID() != submodelID {
		t.Fatalf("unexpected identifier: %s", got.ID())
	}
}

func TestGetSubmodelByIDMetadataOfAnotherSubmodel(t *testing.T) {
	_, err := submodelrepository.GetSubmodelByIDMetadata(
		t.Context(), server(golden.RespondMetadata(t, types.NewSubmodelMetadata("urn:example:other"))), submodelID)
	violation(t, err, "instead of the requested")
}

func TestGetAllSubmodelsMetadataIDShortNotMatching(t *testing.T) {
	metadata := types.NewSubmodelMetadata(submodelID)
	metadata.SetIDShort(new("other"))
	p := types.NewGetSubmodelsMetadataResult(types.NewPagingMetadata())
	p.SetResult([]types.ISubmodelMetadata{metadata})

	_, err := submodelrepository.GetAllSubmodelsMetadata(t.Context(), server(golden.RespondMetadataPage(t, p)),
		&submodelrepository.GetAllSubmodelsMetadataOptions{IDShort: new("wanted")})
	violation(t, err, "ID-short")
}

func blobMetadata() *types.BlobMetadata {
	m := types.NewBlobMetadata()
	m.SetIDShort(new("image"))
	return m
}

func TestGetSubmodelElementByPathMetadataOfAnotherElement(t *testing.T) {
	_, err := submodelrepository.GetSubmodelElementByPathMetadata(
		t.Context(), server(golden.RespondMetadata(t, blobMetadata())), submodelID, "images.other")
	violation(t, err, "instead of the one at")
}

func TestPatchSubmodelElementByPathMetadataIDShortMustMatchThePath(t *testing.T) {
	err := submodelrepository.PatchSubmodelElementByPathMetadata(
		t.Context(), server(), submodelID, "images.other", blobMetadata())
	violation(t, err, "precondition")
}

// endregion

// region ValueOnly

func jsonResponse(body string) golden.Response {
	return golden.JSON(http.StatusOK, []byte(body))
}

func TestElementListingValueOnlyConformant(t *testing.T) {
	got, err := submodelrepository.GetAllSubmodelElementsValueOnly(t.Context(), server(jsonResponse(
		`{"paging_metadata": {}, "result": [{"aa": 1}, {"bb": [1, null]}]}`,
	)), submodelID, nil)
	noViolation(t, err)
	if len(got.Result()) != 2 {
		t.Fatalf("expected 2 items, but got %d", len(got.Result()))
	}
}

func TestElementListingValueOnlyWithSeveralElementsInAnItem(t *testing.T) {
	_, err := submodelrepository.GetAllSubmodelElementsValueOnly(t.Context(), server(jsonResponse(
		`{"paging_metadata": {}, "result": [{"aa": 1, "bb": 2}]}`,
	)), submodelID, nil)
	violation(t, err, "each item must map the ID-short")
}

func TestListingValueOnlyOverTheLimit(t *testing.T) {
	_, err := submodelrepository.GetAllSubmodelsValueOnly(t.Context(), server(jsonResponse(
		`{"paging_metadata": {}, "result": [{}, {}]}`,
	)), &submodelrepository.GetAllSubmodelsValueOnlyOptions{Limit: new(1)})
	violation(t, err, "more than the limit")
}

func TestSubmodelValueOnlyWithoutContentType(t *testing.T) {
	_, err := submodelrepository.GetSubmodelByIDValueOnly(t.Context(), server(golden.Response{
		StatusCode: http.StatusOK, Body: []byte("{}"),
	}), submodelID, nil)
	var unexpected *client.UnexpectedResponseError
	if !errors.As(err, &unexpected) {
		t.Fatalf("expected the client to refuse the response, but got: %v", err)
	}
}

func TestPatchValueOnlyOfAnOperation(t *testing.T) {
	operation := types.NewOperation()
	operation.SetIDShort(new("operation"))
	err := submodelrepository.PatchSubmodelElementByPathValueOnly(t.Context(), server(), submodelID, "operation", operation)
	violation(t, err, "ValueOnly")
}

func TestPatchValueOnlyConformant(t *testing.T) {
	noViolation(t, submodelrepository.PatchSubmodelByIDValueOnly(
		t.Context(), server(golden.NoContent()), submodelID, submodel(submodelID, nil, nil, nil)))
}

// endregion

// region Reference and Path

func reference(values ...string) *types.Reference {
	keys := []types.IKey{types.NewKey(types.KeyTypesSubmodel, submodelID)}
	for _, value := range values {
		keys = append(keys, types.NewKey(types.KeyTypesSubmodelElementCollection, value))
	}
	return types.NewReference(types.ReferenceTypesModelReference, keys)
}

func TestElementReferenceConformant(t *testing.T) {
	got, err := submodelrepository.GetSubmodelElementByPathReference(
		t.Context(), server(golden.Respond(t, reference("motor", "gearbox"), 200)), submodelID, "motor.gearbox")
	noViolation(t, err)
	if len(got.Keys()) != 3 {
		t.Fatalf("expected 3 keys, but got %d", len(got.Keys()))
	}
}

func TestElementReferenceToAnotherElement(t *testing.T) {
	_, err := submodelrepository.GetSubmodelElementByPathReference(
		t.Context(), server(golden.Respond(t, reference("motor"), 200)), submodelID, "motor.gearbox")
	violation(t, err, "keys of the reference")
}

func TestElementListingReferenceToANestedElement(t *testing.T) {
	p := types.NewGetReferencesResult(types.NewPagingMetadata())
	p.SetResult([]types.IReference{reference("motor", "gearbox")})
	_, err := submodelrepository.GetAllSubmodelElementsReference(
		t.Context(), server(golden.Respond(t, p, 200)), submodelID, nil)
	violation(t, err, "top-level element")
}

func TestSubmodelPathsConformant(t *testing.T) {
	got, err := submodelrepository.GetSubmodelByIDPath(
		t.Context(), server(jsonResponse(`["motor", "motor.list[0]"]`)), submodelID, nil)
	noViolation(t, err)
	if !slices.Equal(got, []string{"motor", "motor.list[0]"}) {
		t.Fatalf("unexpected paths: %q", got)
	}
}

func TestSubmodelPathWhichIsInvalid(t *testing.T) {
	_, err := submodelrepository.GetSubmodelByIDPath(
		t.Context(), server(jsonResponse(`["motor..speed"]`)), submodelID, nil)
	violation(t, err, "not a valid ID-short path")
}

func TestSubmodelPathsTooDeepForCore(t *testing.T) {
	_, err := submodelrepository.GetSubmodelByIDPath(
		t.Context(), server(jsonResponse(`["motor", "motor.speed"]`)), submodelID,
		&submodelrepository.GetSubmodelByIDPathOptions{Level: new(types.LevelCore)})
	violation(t, err, "level core")
}

func TestListingPathsTooDeepForCore(t *testing.T) {
	_, err := submodelrepository.GetAllSubmodelsPath(
		t.Context(), server(jsonResponse(`{"paging_metadata": {}, "result": ["motor.speed"]}`)),
		&submodelrepository.GetAllSubmodelsPathOptions{Level: new(types.LevelCore)})
	violation(t, err, "level core")
}

func TestListingPathsOverTheLimit(t *testing.T) {
	_, err := submodelrepository.GetAllSubmodelElementsPath(
		t.Context(), server(jsonResponse(`{"paging_metadata": {}, "result": ["motor", "speed"]}`)),
		submodelID, &submodelrepository.GetAllSubmodelElementsPathOptions{Limit: new(1)})
	violation(t, err, "more than the limit")
}

func elementPaths(t *testing.T, body string, level *types.Level) error {
	_, err := submodelrepository.GetSubmodelElementByPathPath(
		t.Context(), server(jsonResponse(body)), submodelID, "motor",
		&submodelrepository.GetSubmodelElementByPathPathOptions{Level: level})
	return err
}

func TestElementPathsConformantForCore(t *testing.T) {
	noViolation(t, elementPaths(t, `["motor", "motor.speed", "motor.list"]`, new(types.LevelCore)))
}

func TestElementPathsWithoutTheElement(t *testing.T) {
	violation(t, elementPaths(t, `["motor.speed"]`, nil), "path of the element itself")
}

func TestElementPathsOutsideOfTheElement(t *testing.T) {
	violation(t, elementPaths(t, `["motor", "motorbike"]`, nil), "descendants")
}

func TestElementPathsTooDeepForCore(t *testing.T) {
	violation(t, elementPaths(t, `["motor", "motor.list", "motor.list[0]"]`, new(types.LevelCore)), "level core")
}

// endregion

// region Files

func TestDownloadConformant(t *testing.T) {
	download, err := submodelrepository.GetFileByPath(t.Context(), server(golden.Response{
		StatusCode: http.StatusOK,
		Header:     http.Header{"Content-Type": {"application/pdf"}},
		Body:       []byte("%PDF"),
	}), submodelID, "manual")
	noViolation(t, err)
	defer func() { _ = download.Close() }()

	content, err := io.ReadAll(download)
	noViolation(t, err)
	if string(content) != "%PDF" {
		t.Fatalf("unexpected content: %q", content)
	}
}

func TestDownloadWithoutContentType(t *testing.T) {
	_, err := submodelrepository.GetFileByPath(t.Context(), server(golden.Response{
		StatusCode: http.StatusOK, Body: []byte("%PDF"),
	}), submodelID, "manual")
	violation(t, err, "content type of the file")
}

func TestUploadAndDeleteConformant(t *testing.T) {
	noViolation(t, submodelrepository.PutFileByPath(
		t.Context(), server(golden.NoContent()), submodelID, "manual", strings.NewReader("%PDF"), nil))
	noViolation(t, submodelrepository.DeleteFileByPath(
		t.Context(), server(golden.Response{StatusCode: http.StatusOK}), submodelID, "manual"))
}

// endregion

// region Invocation

func TestStatusConformant(t *testing.T) {
	running := types.NewBaseOperationResult(types.ExecutionStateRunning)
	running.SetSuccess(new(true))
	got, err := submodelrepository.GetOperationAsyncStatus(
		t.Context(), server(golden.Respond(t, running, 200)), submodelID, "op", "h")
	noViolation(t, err)
	if got.ExecutionState() != types.ExecutionStateRunning {
		t.Fatalf("unexpected state: %v", got.ExecutionState())
	}
}

func TestStatusFollowsTheRedirect(t *testing.T) {
	completed := types.NewOperationResult(types.ExecutionStateCompleted)
	completed.SetSuccess(new(true))
	got, err := submodelrepository.GetOperationAsyncStatus(t.Context(), server(
		golden.Response{StatusCode: http.StatusFound, Header: http.Header{"Location": {"../operation-results/h"}}},
		golden.Respond(t, completed, 200),
	), submodelID, "op", "h")
	noViolation(t, err)
	if got.ExecutionState() != types.ExecutionStateCompleted {
		t.Fatalf("unexpected state: %v", got.ExecutionState())
	}
}

func TestResultWhichIsStillRunning(t *testing.T) {
	running := types.NewOperationResult(types.ExecutionStateRunning)
	_, err := submodelrepository.GetOperationAsyncResult(
		t.Context(), server(golden.Respond(t, running, 200)), submodelID, "op", "h")
	violation(t, err, "must be finished")
}

func TestAcceptedConformant(t *testing.T) {
	handle, err := submodelrepository.InvokeOperationAsync(t.Context(), server(golden.Response{
		StatusCode: http.StatusAccepted, Header: http.Header{"Location": {"/x/op/operation-status/h-1"}},
	}), submodelID, "op", types.NewOperationRequestAsync("PT1S"))
	noViolation(t, err)
	if handle.HandleID() != "h-1" {
		t.Fatalf("unexpected handle: %s", handle.HandleID())
	}
}

func TestAcceptedWithValueSuffixIsAViolation(t *testing.T) {
	// NOTE: The client accepts /$value appended to the location of the
	// status, but Part 2 does not define it.
	_, err := submodelrepository.InvokeOperationAsyncValueOnly(t.Context(), server(golden.Response{
		StatusCode: http.StatusAccepted, Header: http.Header{"Location": {"/x/op/operation-status/h-1/$value"}},
	}), submodelID, "op", types.NewOperationRequestAsyncValueOnly("PT1S"))
	violation(t, err, "/operation-status/{handleId}")
}

func TestRequestWithAnInvalidTimeout(t *testing.T) {
	_, err := submodelrepository.InvokeOperationAsync(
		t.Context(), server(), submodelID, "op", types.NewOperationRequestAsync("1 second"))
	violation(t, err, "precondition")
}

// endregion

// region Signed

func encodeSegment(t *testing.T, jsonable any) string {
	data, err := json.Marshal(jsonable)
	if err != nil {
		t.Fatal(err)
	}
	return base64.RawURLEncoding.EncodeToString(data)
}

// fakeJWS builds a JWS in the compact serialization with a fake signature,
// which the client never verifies.
func fakeJWS(t *testing.T, payload any, header any) string {
	if header == nil {
		header = map[string]any{"alg": "RS256", "typ": "JWS", "x5c": []string{"MIIBfake"}}
	}
	return encodeSegment(t, header) + "." + encodeSegment(t, payload) + ".ZmFrZS1zaWduYXR1cmU"
}

func signed(jws string, contentType string) golden.Response {
	return golden.Response{
		StatusCode: http.StatusOK, Header: http.Header{"Content-Type": {contentType}}, Body: []byte(jws),
	}
}

func submodelPayload(id string) map[string]any {
	return map[string]any{"id": id, "modelType": "Submodel"}
}

func TestSignedConformant(t *testing.T) {
	jws := fakeJWS(t, submodelPayload(submodelID), nil)
	got, err := submodelrepository.GetSubmodelByIDSigned(t.Context(), server(signed(jws, "text/plain")), submodelID)
	noViolation(t, err)
	if got != jws {
		t.Fatalf("unexpected JWS: %s", got)
	}
}

func TestSignedWithAnotherContentType(t *testing.T) {
	_, err := submodelrepository.GetSubmodelByIDSigned(t.Context(),
		server(signed(fakeJWS(t, submodelPayload(submodelID), nil), "application/jwt")), submodelID)
	var unexpected *client.UnexpectedResponseError
	if !errors.As(err, &unexpected) || !strings.Contains(err.Error(), "text/plain") {
		t.Fatalf("expected the client to refuse the content type, but got: %v", err)
	}
}

func TestSignedPayloadOfAnotherSubmodel(t *testing.T) {
	_, err := submodelrepository.GetSubmodelByIDSigned(t.Context(),
		server(signed(fakeJWS(t, submodelPayload("urn:another"), nil), "text/plain")), submodelID)
	violation(t, err, "payload of the JWS")
}

func TestSignedHeaderWithoutTheCertificate(t *testing.T) {
	_, err := submodelrepository.GetSubmodelByIDSigned(t.Context(), server(signed(
		fakeJWS(t, submodelPayload(submodelID), map[string]any{"alg": "RS256"}), "text/plain",
	)), submodelID)
	violation(t, err, "x5c")
}

// endregion

// region History and recent changes

func TestVersionOfAnotherSubmodel(t *testing.T) {
	_, err := submodelrepository.GetSubmodelVersionByIDAndDate(t.Context(),
		server(golden.Respond(t, types.NewSubmodel("urn:another"), 200)), submodelID, nil)
	violation(t, err, "instead of the requested")
}

// NOTE: Python requires a date with a time zone; a time.Time always has one.

func changes(updatedAt string, semantic types.IReference) *types.GetAllSubmodelsRecentChangesResult {
	change := types.NewSubmodelRecentChange("2026-01-01T00:00:00Z", updatedAt, submodelID)
	change.SetSemanticID(semantic)
	p := types.NewGetAllSubmodelsRecentChangesResult(types.NewPagingMetadata())
	p.SetResult([]types.ISubmodelRecentChange{change})
	return p
}

var march = time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC)

func TestCreatedOrUpdated(t *testing.T) {
	// The change was not created after createdFrom, but updated after
	// updatedFrom, which suffices.
	got, err := submodelrepository.GetAllSubmodelsRecentChanges(t.Context(),
		server(golden.Respond(t, changes("2026-06-01T00:00:00Z", nil), 200)),
		&submodelrepository.GetAllSubmodelsRecentChangesOptions{CreatedFrom: &march, UpdatedFrom: &march})
	noViolation(t, err)
	if len(got.Result()) != 1 {
		t.Fatalf("expected 1 change, but got %d", len(got.Result()))
	}
}

func TestChangeBeforeTheDates(t *testing.T) {
	_, err := submodelrepository.GetAllSubmodelsRecentChanges(t.Context(),
		server(golden.Respond(t, changes("2026-02-01T00:00:00Z", nil), 200)),
		&submodelrepository.GetAllSubmodelsRecentChangesOptions{CreatedFrom: &march, UpdatedFrom: &march})
	violation(t, err, "createdFrom or updatedFrom")
}

func TestChangeWithAnotherSemanticID(t *testing.T) {
	_, err := submodelrepository.GetAllSubmodelsRecentChanges(t.Context(),
		server(golden.Respond(t, changes("2026-06-01T00:00:00Z", semanticID("urn:another")), 200)),
		&submodelrepository.GetAllSubmodelsRecentChangesOptions{SemanticID: semanticID("urn:requested")})
	violation(t, err, "semantic ID")
}

// endregion

// region Query

func exampleQuery(selectID bool) *types.Query {
	aQuery := types.NewQuery(types.NewLogicalExpressionFromBooleanLiteral(types.NewBooleanLiteral(true)))
	if selectID {
		aQuery.SetSelect(new(types.QuerySelectID))
	}
	return aQuery
}

func TestQuerySubmodels(t *testing.T) {
	got, err := submodelrepository.QuerySubmodels(t.Context(),
		server(golden.Respond(t, page(submodel(submodelID, nil, nil, nil)), 200)), exampleQuery(false), nil)
	noViolation(t, err)
	if len(got.Result()) != 1 {
		t.Fatalf("expected 1 submodel, but got %d", len(got.Result()))
	}
}

func TestQuerySubmodelWithEmptyElements(t *testing.T) {
	// Part 1 requires at least one submodel element, if the list is given.
	_, err := submodelrepository.QuerySubmodels(t.Context(), server(jsonResponse(
		`{"paging_metadata": {}, "result": [{"modelType": "Submodel", "id": "urn:example:submodel:1", "submodelElements": []}]}`,
	)), exampleQuery(false), nil)
	violation(t, err, "verification")
}

func TestQueryMoreSubmodelsThanTheLimit(t *testing.T) {
	_, err := submodelrepository.QuerySubmodels(t.Context(), server(golden.Respond(t, page(
		submodel("urn:a", nil, nil, nil), submodel("urn:b", nil, nil, nil),
	), 200)), exampleQuery(false), &submodelrepository.QuerySubmodelsOptions{Limit: new(1)})
	violation(t, err, "more than the limit")
}

func TestQueryIDs(t *testing.T) {
	got, err := submodelrepository.QuerySubmodelIDs(t.Context(),
		server(jsonResponse(`{"paging_metadata": {}, "result": ["urn:a", "urn:b"]}`)),
		exampleQuery(true), &submodelrepository.QuerySubmodelIDsOptions{Limit: new(2)})
	noViolation(t, err)
	if !slices.Equal(got.Result(), []string{"urn:a", "urn:b"}) {
		t.Fatalf("unexpected identifiers: %q", got.Result())
	}
}

func TestQueryEmptyID(t *testing.T) {
	_, err := submodelrepository.QuerySubmodelIDs(t.Context(),
		server(jsonResponse(`{"paging_metadata": {}, "result": [""]}`)), exampleQuery(true), nil)
	violation(t, err, "invalid identifiers")
}

func TestQueryMoreIDsThanTheLimit(t *testing.T) {
	_, err := submodelrepository.QuerySubmodelIDs(t.Context(),
		server(jsonResponse(`{"paging_metadata": {}, "result": ["urn:a", "urn:b"]}`)),
		exampleQuery(true), &submodelrepository.QuerySubmodelIDsOptions{Limit: new(1)})
	violation(t, err, "more than the limit")
}

func TestQuerySelectMismatch(t *testing.T) {
	_, err := submodelrepository.QuerySubmodels(t.Context(), server(), exampleQuery(true), nil)
	violation(t, err, "precondition")

	_, err = submodelrepository.QuerySubmodelIDs(t.Context(), server(), exampleQuery(false), nil)
	violation(t, err, "precondition")
}

// endregion

func TestIDShortPathsWhichTheClientRefuses(t *testing.T) {
	for _, idShortPath := range []string{"", ".", ".."} {
		s, transport := golden.NewServer()
		_, err := submodelrepository.GetSubmodelElementByPath(t.Context(), s, submodelID, idShortPath, nil)
		violation(t, err, "precondition: the argument idShortPath must not be empty")
		if len(transport.Exchanges()) != 0 {
			t.Fatalf("%q: expected no request after a violated precondition", idShortPath)
		}
	}
}
