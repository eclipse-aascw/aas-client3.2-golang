// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package sequential_test

// The tests of the effect checks of the sequential testing client, as
// test_testing_client_sequential.py and the progress part of
// test_testing_client_contracts.py of aas-client3.2-python.
//
// The sequential testing client reads the resource once before a call, where
// the Python one reads it twice (once to check a rejection, once for the
// snapshot), so the prepared responses here have one read less.

import (
	"bytes"
	"errors"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	"github.com/eclipse-aascw/aas-client3.2-golang/internal/golden"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/internal/snapshot"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/sequential/aasxfileserver"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/sequential/asyncbulk"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/sequential/submodelregistry"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/sequential/submodelrepository"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

const submodelID = "urn:example:submodel:1"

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

func noViolation(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

// methods asserts the methods of the requests, and that every prepared
// response was used.
func methods(t *testing.T, transport *golden.Transport, want ...string) {
	t.Helper()
	var got []string
	for _, exchange := range transport.Exchanges() {
		got = append(got, exchange.Request.Method)
	}
	if !slices.Equal(got, want) {
		t.Fatalf("expected the requests %v, but got %v", want, got)
	}
}

func property(idShort *string, value string) *types.Property {
	p := types.NewProperty(types.DataTypeDefXSDInt)
	p.SetIDShort(idShort)
	p.SetValue(&value)
	return p
}

func submodel(elements ...types.ISubmodelElement) *types.Submodel {
	s := types.NewSubmodel(submodelID)
	s.SetSubmodelElements(elements)
	return s
}

func motor() *types.Submodel {
	limits := types.NewSubmodelElementCollection()
	limits.SetIDShort(new("limits"))
	limits.SetValue([]types.ISubmodelElement{property(new("max"), "10")})

	readings := types.NewSubmodelElementList(types.AASSubmodelElementsProperty)
	readings.SetIDShort(new("readings"))
	readings.SetValueTypeListElement(new(types.DataTypeDefXSDInt))
	readings.SetValue([]types.ISubmodelElement{property(nil, "1"), property(nil, "2")})

	return submodel(property(new("speed"), "1"), limits, readings)
}

func notFound() golden.Response {
	return golden.JSON(http.StatusNotFound, []byte(`{"messages": []}`))
}

func badRequest() golden.Response {
	return golden.JSON(http.StatusBadRequest, []byte(`{"messages": []}`))
}

func respond(t *testing.T, instance types.IClass) golden.Response {
	return golden.Respond(t, instance, http.StatusOK)
}

func created(t *testing.T, instance types.IClass) golden.Response {
	response := golden.Respond(t, instance, http.StatusCreated)
	response.Header.Set("Location", "http://example.com/created")
	return response
}

// region Submodels

func TestDeleteSubmodelByIDGone(t *testing.T) {
	server, transport := golden.NewServer(respond(t, motor()), golden.NoContent(), notFound())
	noViolation(t, submodelrepository.DeleteSubmodelByID(t.Context(), server, submodelID))
	methods(t, transport, "GET", "DELETE", "GET")
}

func TestDeleteSubmodelByIDStillThere(t *testing.T) {
	server, _ := golden.NewServer(respond(t, motor()), golden.NoContent(), respond(t, motor()))
	violation(t, submodelrepository.DeleteSubmodelByID(t.Context(), server, submodelID),
		"The deleted submodel is gone")
}

func TestPutSubmodelByIDCreated(t *testing.T) {
	server, transport := golden.NewServer(notFound(), created(t, motor()), respond(t, motor()))
	noViolation(t, submodelrepository.PutSubmodelByID(t.Context(), server, submodelID, motor()))
	methods(t, transport, "GET", "PUT", "GET")
}

func TestPutSubmodelByIDReplaced(t *testing.T) {
	server, _ := golden.NewServer(respond(t, submodel()), golden.NoContent(), respond(t, motor()))
	noViolation(t, submodelrepository.PutSubmodelByID(t.Context(), server, submodelID, motor()))
}

func TestPutSubmodelByID204AlthoughCreated(t *testing.T) {
	server, _ := golden.NewServer(notFound(), golden.NoContent(), respond(t, motor()))
	violation(t, submodelrepository.PutSubmodelByID(t.Context(), server, submodelID, motor()),
		"201 if it created")
}

func TestPutSubmodelByIDNotStoredAsSent(t *testing.T) {
	server, _ := golden.NewServer(respond(t, submodel()), golden.NoContent(), respond(t, submodel()))
	violation(t, submodelrepository.PutSubmodelByID(t.Context(), server, submodelID, motor()),
		"stores the submodel as sent")
}

func TestPutSubmodelByIDRejectedWithoutEffect(t *testing.T) {
	server, transport := golden.NewServer(respond(t, submodel()), badRequest(), respond(t, submodel()))
	err := submodelrepository.PutSubmodelByID(t.Context(), server, submodelID, motor())
	var v *testingclient.ViolationError
	if errors.As(err, &v) || !errors.Is(err, client.ErrBadRequest) {
		t.Fatalf("expected the rejection, but got: %v", err)
	}
	methods(t, transport, "GET", "PUT", "GET")
}

func TestPutSubmodelByIDRejectedWithEffect(t *testing.T) {
	server, _ := golden.NewServer(respond(t, submodel()), badRequest(), respond(t, motor()))
	v := violationOf(t, submodelrepository.PutSubmodelByID(t.Context(), server, submodelID, motor()),
		"rejected the request")
	if !errors.Is(v.Cause, client.ErrBadRequest) {
		t.Fatalf("expected the rejection as the cause, but got: %v", v.Cause)
	}
}

func TestPatchSubmodelByIDCreatedByPatch(t *testing.T) {
	server, _ := golden.NewServer(notFound(), golden.NoContent(), respond(t, motor()))
	violation(t, submodelrepository.PatchSubmodelByID(t.Context(), server, submodelID, motor()),
		"does not create")
}

func TestReadFailingWithAServerError(t *testing.T) {
	server, transport := golden.NewServer(golden.JSON(http.StatusInternalServerError, []byte(`{}`)))
	violation(t, submodelrepository.DeleteSubmodelByID(t.Context(), server, submodelID), "failed internally")
	methods(t, transport, "GET")
}

func TestPostSubmodelStored(t *testing.T) {
	server, _ := golden.NewServer(notFound(), created(t, motor()), respond(t, motor()))
	_, err := submodelrepository.PostSubmodel(t.Context(), server, motor())
	noViolation(t, err)
}

// endregion

// region Elements

// around prepares the reads around an operation which gives no content.
func around(t *testing.T, before types.ISubmodel, after types.ISubmodel) []golden.Response {
	return []golden.Response{respond(t, before), golden.NoContent(), respond(t, after)}
}

func TestDeleteElement(t *testing.T) {
	server, transport := golden.NewServer(around(t, motor(), snapshot.Without(motor(), "limits.max"))...)
	noViolation(t, submodelrepository.DeleteSubmodelElementByPath(t.Context(), server, submodelID, "limits.max"))
	methods(t, transport, "GET", "DELETE", "GET")
}

func TestDeleteElementAlsoChangesASibling(t *testing.T) {
	after := snapshot.WithElement(snapshot.Without(motor(), "limits.max"), "speed", property(new("speed"), "2"))
	server, _ := golden.NewServer(around(t, motor(), after)...)
	violation(t, submodelrepository.DeleteSubmodelElementByPath(t.Context(), server, submodelID, "limits.max"),
		"removes the element")
}

func TestPostElement(t *testing.T) {
	element := property(new("torque"), "1")
	server, _ := golden.NewServer(
		respond(t, motor()), created(t, element), respond(t, snapshot.WithElement(motor(), "torque", element)))
	_, err := submodelrepository.PostSubmodelElement(t.Context(), server, submodelID, element)
	noViolation(t, err)
}

func TestPostElementNotStored(t *testing.T) {
	element := property(new("torque"), "1")
	server, _ := golden.NewServer(respond(t, motor()), created(t, element), respond(t, motor()))
	_, err := submodelrepository.PostSubmodelElement(t.Context(), server, submodelID, element)
	violation(t, err, "adds the element")
}

func TestPutElementCreatedWith204(t *testing.T) {
	element := property(new("torque"), "1")
	server, _ := golden.NewServer(around(t, motor(), snapshot.WithElement(motor(), "torque", element))...)
	violation(t, submodelrepository.PutSubmodelElementByPath(t.Context(), server, submodelID, "torque", element),
		"201 if it created")
}

func TestPutElementReplaced(t *testing.T) {
	element := property(new("speed"), "7")
	server, _ := golden.NewServer(around(t, motor(), snapshot.WithElement(motor(), "speed", element))...)
	noViolation(t, submodelrepository.PutSubmodelElementByPath(t.Context(), server, submodelID, "speed", element))
}

func TestPatchMetadataChangesTheValue(t *testing.T) {
	server, _ := golden.NewServer(
		around(t, motor(), snapshot.WithElement(motor(), "speed", property(new("speed"), "9")))...)
	metadata := types.NewPropertyMetadata(types.DataTypeDefXSDInt)
	metadata.SetIDShort(new("speed"))
	metadata.SetCategory(new("PARAMETER"))
	violation(t, submodelrepository.PatchSubmodelElementByPathMetadata(t.Context(), server, submodelID, "speed", metadata),
		"metadata leaves the value")
}

func TestPatchValueChangesTheValue(t *testing.T) {
	server, _ := golden.NewServer(
		around(t, motor(), snapshot.WithElement(motor(), "speed", property(new("speed"), "9")))...)
	noViolation(t, submodelrepository.PatchSubmodelElementByPathValueOnly(
		t.Context(), server, submodelID, "speed", property(new("speed"), "9")))
}

func TestPatchValueChangesTheCategory(t *testing.T) {
	changed := property(new("speed"), "9")
	changed.SetCategory(new("PARAMETER"))
	server, _ := golden.NewServer(around(t, motor(), snapshot.WithElement(motor(), "speed", changed))...)
	violation(t, submodelrepository.PatchSubmodelElementByPathValueOnly(
		t.Context(), server, submodelID, "speed", property(new("speed"), "9")),
		"nothing but the values")
}

func TestElementOfAMissingSubmodel(t *testing.T) {
	server, _ := golden.NewServer(notFound(), golden.NoContent(), notFound())
	violation(t, submodelrepository.DeleteSubmodelElementByPath(t.Context(), server, submodelID, "speed"),
		"removes the element")
}

func TestPutFileByPath(t *testing.T) {
	file := types.NewFile()
	file.SetIDShort(new("manual"))
	file.SetContentType(new("text/plain"))
	before := submodel(file)
	stored := types.NewFile()
	stored.SetIDShort(new("manual"))
	stored.SetContentType(new("text/plain"))
	stored.SetValue(new("/manual.txt"))
	after := submodel(stored)

	content := bytes.NewReader([]byte("Read me."))
	server, _ := golden.NewServer(respond(t, before), golden.NoContent(), respond(t, after),
		golden.Response{StatusCode: http.StatusOK, Header: http.Header{"Content-Type": {"text/plain"}}, Body: []byte("Read me.")})
	noViolation(t, submodelrepository.PutFileByPath(t.Context(), server, submodelID, "manual", content, nil))

	content = bytes.NewReader([]byte("Read me."))
	server, _ = golden.NewServer(respond(t, before), golden.NoContent(), respond(t, after),
		golden.Response{StatusCode: http.StatusOK, Header: http.Header{"Content-Type": {"text/plain"}}, Body: []byte("Read")})
	violation(t, submodelrepository.PutFileByPath(t.Context(), server, submodelID, "manual", content, nil),
		"gives back the uploaded content")
}

// endregion

// region Bulk

func descriptor(idShort string) *types.SubmodelDescriptor {
	d := types.NewSubmodelDescriptor([]types.IEndpoint{
		types.NewEndpoint(types.NewProtocolInformation("https://example.com/submodels/dXJuOmV4YW1wbGU6c3VibW9kZWw6MQ"), "SUBMODEL-3.2"),
	}, submodelID)
	d.SetIDShort(&idShort)
	return d
}

func accepted() golden.Response {
	return golden.Response{StatusCode: http.StatusAccepted, Header: http.Header{"Location": {"/bulk/status/some%2Fhandle"}}}
}

func finished(handle string) golden.Response {
	return golden.Response{StatusCode: http.StatusFound, Header: http.Header{"Location": {"/bulk/result/" + handle}}}
}

func running() golden.Response {
	return golden.JSON(http.StatusOK, []byte(`{"executionState": "Running"}`))
}

func descriptors(idShorts ...string) []types.ISubmodelDescriptor {
	var result []types.ISubmodelDescriptor
	for _, idShort := range idShorts {
		result = append(result, descriptor(idShort))
	}
	return result
}

func TestBulkPostStored(t *testing.T) {
	// The read before, the submission, the status, the result, the read
	// afterwards.
	server, transport := golden.NewServer(
		notFound(), accepted(), finished("some%2Fhandle"), golden.NoContent(), respond(t, descriptor("motor")))
	handle, err := submodelregistry.BulkPostSubmodel(t.Context(), server, descriptors("motor"))
	noViolation(t, err)
	_, err = asyncbulk.BulkGetAsyncStatus(t.Context(), server, handle.HandleID())
	noViolation(t, err)
	noViolation(t, asyncbulk.BulkGetAsyncResult(t.Context(), server, handle.HandleID()))
	methods(t, transport, "GET", "POST", "GET", "GET", "GET")
}

func TestBulkPostNotStored(t *testing.T) {
	server, _ := golden.NewServer(notFound(), accepted(), golden.NoContent(), notFound())
	handle, err := submodelregistry.BulkPostSubmodel(t.Context(), server, descriptors("motor"))
	noViolation(t, err)
	err = asyncbulk.BulkGetAsyncResult(t.Context(), server, handle.HandleID())
	violation(t, err, `"succeeded"`)
	violation(t, err, "does not store the resource")
}

func TestBulkPutStoredDifferently(t *testing.T) {
	server, _ := golden.NewServer(respond(t, descriptor("motor")), accepted(), golden.NoContent(), respond(t, descriptor("motor")))
	handle, err := submodelregistry.BulkPutSubmodelDescriptorsByID(t.Context(), server, descriptors("replaced"))
	noViolation(t, err)
	violation(t, asyncbulk.BulkGetAsyncResult(t.Context(), server, handle.HandleID()), "does not store the resource")
}

func TestBulkDuplicatesAreNotCompared(t *testing.T) {
	server, transport := golden.NewServer(respond(t, descriptor("motor")), accepted(), golden.NoContent())
	handle, err := submodelregistry.BulkPutSubmodelDescriptorsByID(t.Context(), server, descriptors("first", "second"))
	noViolation(t, err)
	noViolation(t, asyncbulk.BulkGetAsyncResult(t.Context(), server, handle.HandleID()))
	methods(t, transport, "GET", "PUT", "GET")
}

func TestBulkDeleteStillThere(t *testing.T) {
	server, _ := golden.NewServer(respond(t, descriptor("motor")), accepted(), golden.NoContent(), respond(t, descriptor("motor")))
	handle, err := submodelregistry.BulkDeleteSubmodelDescriptorsByID(t.Context(), server, []string{submodelID})
	noViolation(t, err)
	violation(t, asyncbulk.BulkGetAsyncResult(t.Context(), server, handle.HandleID()), "is still there")
}

func TestBulkFailedWithoutEffect(t *testing.T) {
	server, transport := golden.NewServer(notFound(), accepted(), badRequest(), notFound())
	handle, err := submodelregistry.BulkPostSubmodel(t.Context(), server, descriptors("motor"))
	noViolation(t, err)
	err = asyncbulk.BulkGetAsyncResult(t.Context(), server, handle.HandleID())
	var v *testingclient.ViolationError
	if errors.As(err, &v) || !errors.Is(err, client.ErrBadRequest) {
		t.Fatalf("expected the failure of the bulk operation, but got: %v", err)
	}
	methods(t, transport, "GET", "POST", "GET", "GET")
}

func TestBulkFailedWithEffect(t *testing.T) {
	server, _ := golden.NewServer(notFound(), accepted(), badRequest(), respond(t, descriptor("motor")))
	handle, err := submodelregistry.BulkPostSubmodel(t.Context(), server, descriptors("motor"))
	noViolation(t, err)
	err = asyncbulk.BulkGetAsyncResult(t.Context(), server, handle.HandleID())
	violation(t, err, `"failed"`)
	if v := violationOf(t, err, "changed from nothing"); !errors.Is(v.Cause, client.ErrBadRequest) {
		t.Fatalf("expected the failure as the cause, but got: %v", v.Cause)
	}
}

func TestBulkRejectedSubmissionWithEffect(t *testing.T) {
	server, _ := golden.NewServer(notFound(), badRequest(), respond(t, descriptor("motor")))
	_, err := submodelregistry.BulkPostSubmodel(t.Context(), server, descriptors("motor"))
	violation(t, err, "rejected the request")
}

func TestBulkEffectCheckedOnce(t *testing.T) {
	server, transport := golden.NewServer(
		notFound(), accepted(), golden.NoContent(), respond(t, descriptor("motor")),
		// The result once more, without reading the descriptor again
		golden.NoContent(),
	)
	handle, err := submodelregistry.BulkPostSubmodel(t.Context(), server, descriptors("motor"))
	noViolation(t, err)
	noViolation(t, asyncbulk.BulkGetAsyncResult(t.Context(), server, handle.HandleID()))
	noViolation(t, asyncbulk.BulkGetAsyncResult(t.Context(), server, handle.HandleID()))
	methods(t, transport, "GET", "POST", "GET", "GET", "GET")
}

// endregion

// region Progress

func TestBulkProgressForward(t *testing.T) {
	server, _ := golden.NewServer(running(), finished("handle"), golden.NoContent(), notFound())
	status, err := asyncbulk.BulkGetAsyncStatus(t.Context(), server, "handle")
	noViolation(t, err)
	if status.Finished() {
		t.Fatal("expected the bulk operation to run")
	}
	status, err = asyncbulk.BulkGetAsyncStatus(t.Context(), server, "handle")
	noViolation(t, err)
	if !status.Finished() {
		t.Fatal("expected the bulk operation to be finished")
	}
	noViolation(t, asyncbulk.BulkGetAsyncResult(t.Context(), server, "handle"))

	// Part 2 lets a server remove the result once it was retrieved.
	if err := asyncbulk.BulkGetAsyncResult(t.Context(), server, "handle"); !errors.Is(err, client.ErrNotFound) {
		t.Fatalf("expected the result to be gone, but got: %v", err)
	}
}

func TestBulkRunningAgainAfterFinished(t *testing.T) {
	server, _ := golden.NewServer(finished("handle"), running())
	_, err := asyncbulk.BulkGetAsyncStatus(t.Context(), server, "handle")
	noViolation(t, err)
	_, err = asyncbulk.BulkGetAsyncStatus(t.Context(), server, "handle")
	violation(t, err, "went back from FINISHED to RUNNING")
}

func TestBulkOutcomeChanges(t *testing.T) {
	server, _ := golden.NewServer(golden.NoContent(), badRequest())
	noViolation(t, asyncbulk.BulkGetAsyncResult(t.Context(), server, "handle"))
	violation(t, asyncbulk.BulkGetAsyncResult(t.Context(), server, "handle"), "outcome of the finished request changed")
}

func TestBulkGoneResultComesBack(t *testing.T) {
	server, _ := golden.NewServer(golden.NoContent(), notFound(), golden.NoContent())
	noViolation(t, asyncbulk.BulkGetAsyncResult(t.Context(), server, "handle"))
	if err := asyncbulk.BulkGetAsyncResult(t.Context(), server, "handle"); !errors.Is(err, client.ErrNotFound) {
		t.Fatalf("expected the result to be gone, but got: %v", err)
	}
	violation(t, asyncbulk.BulkGetAsyncResult(t.Context(), server, "handle"), "went back from GONE to FINISHED")
}

func TestBulkStatusRedirectsAfterTheResultIsGone(t *testing.T) {
	server, _ := golden.NewServer(finished("handle"), golden.NoContent(), notFound(), finished("handle"))
	_, err := asyncbulk.BulkGetAsyncStatus(t.Context(), server, "handle")
	noViolation(t, err)
	noViolation(t, asyncbulk.BulkGetAsyncResult(t.Context(), server, "handle"))
	if err := asyncbulk.BulkGetAsyncResult(t.Context(), server, "handle"); !errors.Is(err, client.ErrNotFound) {
		t.Fatalf("expected the result to be gone, but got: %v", err)
	}
	// Part 2 does not say when the status goes away.
	_, err = asyncbulk.BulkGetAsyncStatus(t.Context(), server, "handle")
	noViolation(t, err)
}

func TestBulkNotFoundBeforeTheEndTellsNothing(t *testing.T) {
	server, _ := golden.NewServer(notFound(), running())
	if err := asyncbulk.BulkGetAsyncResult(t.Context(), server, "handle"); !errors.Is(err, client.ErrNotFound) {
		t.Fatalf("expected the result to be missing, but got: %v", err)
	}
	_, err := asyncbulk.BulkGetAsyncStatus(t.Context(), server, "handle")
	noViolation(t, err)
}

func TestBulkHandlesAreSeparate(t *testing.T) {
	server, _ := golden.NewServer(finished("one"), running())
	_, err := asyncbulk.BulkGetAsyncStatus(t.Context(), server, "one")
	noViolation(t, err)
	_, err = asyncbulk.BulkGetAsyncStatus(t.Context(), server, "another")
	noViolation(t, err)
}

func TestBulkSessionsAreSeparate(t *testing.T) {
	first, _ := golden.NewServer(finished("handle"))
	_, err := asyncbulk.BulkGetAsyncStatus(t.Context(), first, "handle")
	noViolation(t, err)

	second, _ := golden.NewServer(running())
	_, err = asyncbulk.BulkGetAsyncStatus(t.Context(), second, "handle")
	noViolation(t, err)
}

func TestOperationFailedAfterCompleted(t *testing.T) {
	server, _ := golden.NewServer(
		golden.JSON(http.StatusOK, []byte(`{"executionState": "Completed", "success": true}`)),
		golden.JSON(http.StatusOK, []byte(`{"executionState": "Failed", "success": false}`)),
	)
	_, err := submodelrepository.GetOperationAsyncResult(t.Context(), server, submodelID, "start", "handle")
	noViolation(t, err)
	_, err = submodelrepository.GetOperationAsyncResult(t.Context(), server, submodelID, "start", "handle")
	violation(t, err, "outcome of the finished request changed")
}

// endregion

// region Asynchronous upload

var aasxPackage = []byte("PK\x03\x04")

func packages(t *testing.T, packageIDs ...string) golden.Response {
	result := types.NewGetPackageDescriptionsResult(types.NewPagingMetadata())
	var descriptions []types.IPackageDescription
	for _, packageID := range packageIDs {
		descriptions = append(descriptions, types.NewPackageDescription(packageID))
	}
	result.SetResult(descriptions)
	return respond(t, result)
}

func uploadAccepted() golden.Response {
	return golden.JSON(http.StatusAccepted, []byte(`{"handleId": "handle/1"}`))
}

func uploadResult(t *testing.T, state types.ExecutionState) golden.Response {
	result := types.NewBaseOperationResult(state)
	result.SetSuccess(new(state == types.ExecutionStateCompleted))
	return respond(t, result)
}

func packageContent(content []byte) golden.Response {
	return golden.Response{
		StatusCode: http.StatusOK,
		Header:     http.Header{"Content-Type": {aasxfileserver.ContentType}},
		Body:       content,
	}
}

func upload(t *testing.T, responses ...golden.Response) error {
	server, _ := golden.NewServer(responses...)
	handle, err := aasxfileserver.PostAsyncAASXPackage(t.Context(), server, bytes.NewReader(aasxPackage), nil)
	noViolation(t, err)
	_, err = aasxfileserver.GetAASXAsyncResult(t.Context(), server, handle.HandleID())
	return err
}

func TestAsyncUploadCompleted(t *testing.T) {
	noViolation(t, upload(t,
		// The listing before, the upload, the result, the listing and the
		// content
		packages(t, "old"), uploadAccepted(), uploadResult(t, types.ExecutionStateCompleted),
		packages(t, "old", "new"), packageContent(aasxPackage),
	))
}

func TestAsyncUploadCompletedWithoutANewPackage(t *testing.T) {
	violation(t, upload(t,
		packages(t, "old"), uploadAccepted(), uploadResult(t, types.ExecutionStateCompleted), packages(t, "old"),
	), "no new package")
}

func TestAsyncUploadCompletedWithOtherContent(t *testing.T) {
	violation(t, upload(t,
		packages(t), uploadAccepted(), uploadResult(t, types.ExecutionStateCompleted),
		packages(t, "new"), packageContent([]byte("PK\x03\x04 but different")),
	), "gives back the uploaded content")
}

func TestAsyncUploadFailedWithANewPackage(t *testing.T) {
	violation(t, upload(t,
		packages(t), uploadAccepted(), uploadResult(t, types.ExecutionStateFailed), packages(t, "new"),
	), `lists the new packages ["new"]`)
}

// endregion
