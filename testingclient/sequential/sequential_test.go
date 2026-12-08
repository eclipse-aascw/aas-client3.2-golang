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
	"testing"

	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	"github.com/eclipse-aascw/aas-client3.2-golang/internal/golden"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/internal/snapshot"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/sequential/aasxfileserver"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/sequential/asyncbulk"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/sequential/internal/effecttest"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/sequential/submodelregistry"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/sequential/submodelrepository"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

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

func badRequest() golden.Response {
	return golden.JSON(http.StatusBadRequest, []byte(`{"messages": []}`))
}

// region Submodels

func TestDeleteSubmodelByIDGone(t *testing.T) {
	server, transport := golden.NewServer(effecttest.Respond(t, effecttest.Motor()), golden.NoContent(), effecttest.NotFound())
	effecttest.Check(t, submodelrepository.DeleteSubmodelByID(t.Context(), server, effecttest.SubmodelID), "")
	methods(t, transport, "GET", "DELETE", "GET")
}

func TestDeleteSubmodelByIDStillThere(t *testing.T) {
	server, _ := golden.NewServer(effecttest.Respond(t, effecttest.Motor()), golden.NoContent(), effecttest.Respond(t, effecttest.Motor()))
	effecttest.Check(t, submodelrepository.DeleteSubmodelByID(t.Context(), server, effecttest.SubmodelID),
		"The deleted submodel is gone")
}

func TestPutSubmodelByIDRejectedWithoutEffect(t *testing.T) {
	server, transport := golden.NewServer(effecttest.Respond(t, effecttest.Submodel()), badRequest(), effecttest.Respond(t, effecttest.Submodel()))
	err := submodelrepository.PutSubmodelByID(t.Context(), server, effecttest.SubmodelID, effecttest.Motor())
	var v *testingclient.ViolationError
	if errors.As(err, &v) || !errors.Is(err, client.ErrBadRequest) {
		t.Fatalf("expected the rejection, but got: %v", err)
	}
	methods(t, transport, "GET", "PUT", "GET")
}

func TestPutSubmodelByIDRejectedWithEffect(t *testing.T) {
	server, _ := golden.NewServer(effecttest.Respond(t, effecttest.Submodel()), badRequest(), effecttest.Respond(t, effecttest.Motor()))
	v := effecttest.Check(t, submodelrepository.PutSubmodelByID(t.Context(), server, effecttest.SubmodelID, effecttest.Motor()),
		"rejected the request")
	if !errors.Is(v.Cause, client.ErrBadRequest) {
		t.Fatalf("expected the rejection as the cause, but got: %v", v.Cause)
	}
}

func TestReadFailingWithAServerError(t *testing.T) {
	server, transport := golden.NewServer(golden.JSON(http.StatusInternalServerError, []byte(`{}`)))
	effecttest.Check(t, submodelrepository.DeleteSubmodelByID(t.Context(), server, effecttest.SubmodelID), "failed internally")
	methods(t, transport, "GET")
}

func TestPostSubmodelStored(t *testing.T) {
	server, _ := golden.NewServer(effecttest.NotFound(), effecttest.Created(t, effecttest.Motor()), effecttest.Respond(t, effecttest.Motor()))
	_, err := submodelrepository.PostSubmodel(t.Context(), server, effecttest.Motor())
	effecttest.Check(t, err, "")
}

// endregion

// region Elements

func TestDeleteElementAlsoChangesASibling(t *testing.T) {
	after := snapshot.WithElement(snapshot.Without(effecttest.Motor(), "limits.max"), "speed", effecttest.Property(new("speed"), "2"))
	server, _ := golden.NewServer(effecttest.Around(t, effecttest.Motor(), after)...)
	effecttest.Check(t, submodelrepository.DeleteSubmodelElementByPath(t.Context(), server, effecttest.SubmodelID, "limits.max"),
		"removes the element")
}

func TestElementOfAMissingSubmodel(t *testing.T) {
	server, _ := golden.NewServer(effecttest.NotFound(), golden.NoContent(), effecttest.NotFound())
	effecttest.Check(t, submodelrepository.DeleteSubmodelElementByPath(t.Context(), server, effecttest.SubmodelID, "speed"),
		"removes the element")
}

// endregion

// region Bulk

func descriptor(idShort string) *types.SubmodelDescriptor {
	d := types.NewSubmodelDescriptor([]types.IEndpoint{
		types.NewEndpoint(types.NewProtocolInformation("https://example.com/submodels/dXJuOmV4YW1wbGU6c3VibW9kZWw6MQ"), "SUBMODEL-3.2"),
	}, effecttest.SubmodelID)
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
		effecttest.NotFound(), accepted(), finished("some%2Fhandle"), golden.NoContent(), effecttest.Respond(t, descriptor("motor")))
	handle, err := submodelregistry.BulkPostSubmodel(t.Context(), server, descriptors("motor"))
	effecttest.Check(t, err, "")
	_, err = asyncbulk.BulkGetAsyncStatus(t.Context(), server, handle.HandleID())
	effecttest.Check(t, err, "")
	effecttest.Check(t, asyncbulk.BulkGetAsyncResult(t.Context(), server, handle.HandleID()), "")
	methods(t, transport, "GET", "POST", "GET", "GET", "GET")
}

func TestBulkPostNotStored(t *testing.T) {
	server, _ := golden.NewServer(effecttest.NotFound(), accepted(), golden.NoContent(), effecttest.NotFound())
	handle, err := submodelregistry.BulkPostSubmodel(t.Context(), server, descriptors("motor"))
	effecttest.Check(t, err, "")
	err = asyncbulk.BulkGetAsyncResult(t.Context(), server, handle.HandleID())
	effecttest.Check(t, err, `"succeeded"`)
	effecttest.Check(t, err, "does not store the resource")
}

func TestBulkPutStoredDifferently(t *testing.T) {
	server, _ := golden.NewServer(effecttest.Respond(t, descriptor("motor")), accepted(), golden.NoContent(), effecttest.Respond(t, descriptor("motor")))
	handle, err := submodelregistry.BulkPutSubmodelDescriptorsByID(t.Context(), server, descriptors("replaced"))
	effecttest.Check(t, err, "")
	effecttest.Check(t, asyncbulk.BulkGetAsyncResult(t.Context(), server, handle.HandleID()), "does not store the resource")
}

func TestBulkDuplicatesAreNotCompared(t *testing.T) {
	server, transport := golden.NewServer(effecttest.Respond(t, descriptor("motor")), accepted(), golden.NoContent())
	handle, err := submodelregistry.BulkPutSubmodelDescriptorsByID(t.Context(), server, descriptors("first", "second"))
	effecttest.Check(t, err, "")
	effecttest.Check(t, asyncbulk.BulkGetAsyncResult(t.Context(), server, handle.HandleID()), "")
	methods(t, transport, "GET", "PUT", "GET")
}

func TestBulkDeleteStillThere(t *testing.T) {
	server, _ := golden.NewServer(effecttest.Respond(t, descriptor("motor")), accepted(), golden.NoContent(), effecttest.Respond(t, descriptor("motor")))
	handle, err := submodelregistry.BulkDeleteSubmodelDescriptorsByID(t.Context(), server, []string{effecttest.SubmodelID})
	effecttest.Check(t, err, "")
	effecttest.Check(t, asyncbulk.BulkGetAsyncResult(t.Context(), server, handle.HandleID()), "is still there")
}

func TestBulkFailedWithoutEffect(t *testing.T) {
	server, transport := golden.NewServer(effecttest.NotFound(), accepted(), badRequest(), effecttest.NotFound())
	handle, err := submodelregistry.BulkPostSubmodel(t.Context(), server, descriptors("motor"))
	effecttest.Check(t, err, "")
	err = asyncbulk.BulkGetAsyncResult(t.Context(), server, handle.HandleID())
	var v *testingclient.ViolationError
	if errors.As(err, &v) || !errors.Is(err, client.ErrBadRequest) {
		t.Fatalf("expected the failure of the bulk operation, but got: %v", err)
	}
	methods(t, transport, "GET", "POST", "GET", "GET")
}

func TestBulkFailedWithEffect(t *testing.T) {
	server, _ := golden.NewServer(effecttest.NotFound(), accepted(), badRequest(), effecttest.Respond(t, descriptor("motor")))
	handle, err := submodelregistry.BulkPostSubmodel(t.Context(), server, descriptors("motor"))
	effecttest.Check(t, err, "")
	err = asyncbulk.BulkGetAsyncResult(t.Context(), server, handle.HandleID())
	effecttest.Check(t, err, `"failed"`)
	if v := effecttest.Check(t, err, "changed from nothing"); !errors.Is(v.Cause, client.ErrBadRequest) {
		t.Fatalf("expected the failure as the cause, but got: %v", v.Cause)
	}
}

func TestBulkRejectedSubmissionWithEffect(t *testing.T) {
	server, _ := golden.NewServer(effecttest.NotFound(), badRequest(), effecttest.Respond(t, descriptor("motor")))
	_, err := submodelregistry.BulkPostSubmodel(t.Context(), server, descriptors("motor"))
	effecttest.Check(t, err, "rejected the request")
}

func TestBulkEffectCheckedOnce(t *testing.T) {
	server, transport := golden.NewServer(
		effecttest.NotFound(), accepted(), golden.NoContent(), effecttest.Respond(t, descriptor("motor")),
		// The result once more, without reading the descriptor again
		golden.NoContent(),
	)
	handle, err := submodelregistry.BulkPostSubmodel(t.Context(), server, descriptors("motor"))
	effecttest.Check(t, err, "")
	effecttest.Check(t, asyncbulk.BulkGetAsyncResult(t.Context(), server, handle.HandleID()), "")
	effecttest.Check(t, asyncbulk.BulkGetAsyncResult(t.Context(), server, handle.HandleID()), "")
	methods(t, transport, "GET", "POST", "GET", "GET", "GET")
}

// endregion

// region Progress

func TestBulkProgressForward(t *testing.T) {
	server, _ := golden.NewServer(running(), finished("handle"), golden.NoContent(), effecttest.NotFound())
	status, err := asyncbulk.BulkGetAsyncStatus(t.Context(), server, "handle")
	effecttest.Check(t, err, "")
	if status.Finished() {
		t.Fatal("expected the bulk operation to run")
	}
	status, err = asyncbulk.BulkGetAsyncStatus(t.Context(), server, "handle")
	effecttest.Check(t, err, "")
	if !status.Finished() {
		t.Fatal("expected the bulk operation to be finished")
	}
	effecttest.Check(t, asyncbulk.BulkGetAsyncResult(t.Context(), server, "handle"), "")

	// Part 2 lets a server remove the result once it was retrieved.
	if err := asyncbulk.BulkGetAsyncResult(t.Context(), server, "handle"); !errors.Is(err, client.ErrNotFound) {
		t.Fatalf("expected the result to be gone, but got: %v", err)
	}
}

func TestBulkRunningAgainAfterFinished(t *testing.T) {
	server, _ := golden.NewServer(finished("handle"), running())
	_, err := asyncbulk.BulkGetAsyncStatus(t.Context(), server, "handle")
	effecttest.Check(t, err, "")
	_, err = asyncbulk.BulkGetAsyncStatus(t.Context(), server, "handle")
	effecttest.Check(t, err, "went back from FINISHED to RUNNING")
}

func TestBulkOutcomeChanges(t *testing.T) {
	server, _ := golden.NewServer(golden.NoContent(), badRequest())
	effecttest.Check(t, asyncbulk.BulkGetAsyncResult(t.Context(), server, "handle"), "")
	effecttest.Check(t, asyncbulk.BulkGetAsyncResult(t.Context(), server, "handle"), "outcome of the finished request changed")
}

func TestBulkGoneResultComesBack(t *testing.T) {
	server, _ := golden.NewServer(golden.NoContent(), effecttest.NotFound(), golden.NoContent())
	effecttest.Check(t, asyncbulk.BulkGetAsyncResult(t.Context(), server, "handle"), "")
	if err := asyncbulk.BulkGetAsyncResult(t.Context(), server, "handle"); !errors.Is(err, client.ErrNotFound) {
		t.Fatalf("expected the result to be gone, but got: %v", err)
	}
	effecttest.Check(t, asyncbulk.BulkGetAsyncResult(t.Context(), server, "handle"), "went back from GONE to FINISHED")
}

func TestBulkStatusRedirectsAfterTheResultIsGone(t *testing.T) {
	server, _ := golden.NewServer(finished("handle"), golden.NoContent(), effecttest.NotFound(), finished("handle"))
	_, err := asyncbulk.BulkGetAsyncStatus(t.Context(), server, "handle")
	effecttest.Check(t, err, "")
	effecttest.Check(t, asyncbulk.BulkGetAsyncResult(t.Context(), server, "handle"), "")
	if err := asyncbulk.BulkGetAsyncResult(t.Context(), server, "handle"); !errors.Is(err, client.ErrNotFound) {
		t.Fatalf("expected the result to be gone, but got: %v", err)
	}
	// Part 2 does not say when the status goes away.
	_, err = asyncbulk.BulkGetAsyncStatus(t.Context(), server, "handle")
	effecttest.Check(t, err, "")
}

func TestBulkNotFoundBeforeTheEndTellsNothing(t *testing.T) {
	server, _ := golden.NewServer(effecttest.NotFound(), running())
	if err := asyncbulk.BulkGetAsyncResult(t.Context(), server, "handle"); !errors.Is(err, client.ErrNotFound) {
		t.Fatalf("expected the result to be missing, but got: %v", err)
	}
	_, err := asyncbulk.BulkGetAsyncStatus(t.Context(), server, "handle")
	effecttest.Check(t, err, "")
}

func TestBulkHandlesAreSeparate(t *testing.T) {
	server, _ := golden.NewServer(finished("one"), running())
	_, err := asyncbulk.BulkGetAsyncStatus(t.Context(), server, "one")
	effecttest.Check(t, err, "")
	_, err = asyncbulk.BulkGetAsyncStatus(t.Context(), server, "another")
	effecttest.Check(t, err, "")
}

func TestBulkSessionsAreSeparate(t *testing.T) {
	first, _ := golden.NewServer(finished("handle"))
	_, err := asyncbulk.BulkGetAsyncStatus(t.Context(), first, "handle")
	effecttest.Check(t, err, "")

	second, _ := golden.NewServer(running())
	_, err = asyncbulk.BulkGetAsyncStatus(t.Context(), second, "handle")
	effecttest.Check(t, err, "")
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
	return effecttest.Respond(t, result)
}

func uploadAccepted() golden.Response {
	return golden.JSON(http.StatusAccepted, []byte(`{"handleId": "handle/1"}`))
}

func uploadResult(t *testing.T, state types.ExecutionState) golden.Response {
	result := types.NewBaseOperationResult(state)
	result.SetSuccess(new(state == types.ExecutionStateCompleted))
	return effecttest.Respond(t, result)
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
	effecttest.Check(t, err, "")
	_, err = aasxfileserver.GetAASXAsyncResult(t.Context(), server, handle.HandleID())
	return err
}

func TestAsyncUploadCompleted(t *testing.T) {
	effecttest.Check(t, upload(t,
		// The listing before, the upload, the result, the listing and the
		// content
		packages(t, "old"), uploadAccepted(), uploadResult(t, types.ExecutionStateCompleted),
		packages(t, "old", "new"), packageContent(aasxPackage),
	), "")
}

func TestAsyncUploadCompletedWithoutANewPackage(t *testing.T) {
	effecttest.Check(t, upload(t,
		packages(t, "old"), uploadAccepted(), uploadResult(t, types.ExecutionStateCompleted), packages(t, "old"),
	), "no new package")
}

func TestAsyncUploadCompletedWithOtherContent(t *testing.T) {
	effecttest.Check(t, upload(t,
		packages(t), uploadAccepted(), uploadResult(t, types.ExecutionStateCompleted),
		packages(t, "new"), packageContent([]byte("PK\x03\x04 but different")),
	), "gives back the uploaded content")
}

func TestAsyncUploadFailedWithANewPackage(t *testing.T) {
	effecttest.Check(t, upload(t,
		packages(t), uploadAccepted(), uploadResult(t, types.ExecutionStateFailed), packages(t, "new"),
	), `lists the new packages ["new"]`)
}

// endregion
