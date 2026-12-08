// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package livetests

// The invocations, the history, the signatures, the recent changes and the
// queries of the Submodel Repository, as in the second half of
// test_submodel_repository.py of aas-client3.2-python.

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"reflect"
	"slices"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	"github.com/eclipse-aascw/aas-client3.2-golang/submodelrepository"
	aascommon "github.com/eclipse-aascw/aas-core3.2-golang/common"
	"github.com/eclipse-aascw/aas-core3.2-golang/jsonization"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

func smoProperty(idShort *string, value string) types.IProperty {
	property := types.NewProperty(types.DataTypeDefXSDInt)
	property.SetIDShort(idShort)
	property.SetValue(new(value))
	return property
}

func smoSemanticID(value string) types.IReference {
	return types.NewReference(
		types.ReferenceTypesExternalReference,
		[]types.IKey{types.NewKey(types.KeyTypesGlobalReference, value)},
	)
}

// smoSubmodel creates a submodel with a nested collection and a list.
func smoSubmodel(submodelIdentifier string, idShort *string, semanticID types.IReference) types.ISubmodel {
	gearbox := types.NewSubmodelElementCollection()
	gearbox.SetIDShort(new("gearbox"))
	gearbox.SetValue([]types.ISubmodelElement{smoProperty(new("ratio"), "3")})

	motor := types.NewSubmodelElementCollection()
	motor.SetIDShort(new("motor"))
	motor.SetValue([]types.ISubmodelElement{smoProperty(new("temperature"), "20"), gearbox})

	readings := types.NewSubmodelElementList(types.AASSubmodelElementsProperty)
	readings.SetIDShort(new("readings"))
	readings.SetValueTypeListElement(new(types.DataTypeDefXSDInt))
	readings.SetValue([]types.ISubmodelElement{smoProperty(nil, "10"), smoProperty(nil, "11")})

	submodel := types.NewSubmodel(submodelIdentifier)
	submodel.SetIDShort(idShort)
	submodel.SetSemanticID(semanticID)
	submodel.SetSubmodelElements([]types.ISubmodelElement{
		smoProperty(new("speed"), "1"), motor, readings,
	})
	return submodel
}

func smoUniqueIDShort() string {
	return "submodel_" + strings.ReplaceAll(newUUID(), "-", "")
}

// smoNormalized serializes instance to JSON and back, so that it compares
// with reflect.DeepEqual to what json.Unmarshal gives.
func smoNormalized(t testing.TB, instance types.IClass) any {
	t.Helper()
	jsonable, err := jsonization.ToJsonable(instance)
	if err != nil {
		t.Fatalf("Failed to serialize %v: %v", instance, err)
	}
	data, err := json.Marshal(jsonable)
	if err != nil {
		t.Fatal(err)
	}
	var result any
	if err := json.Unmarshal(data, &result); err != nil {
		t.Fatal(err)
	}
	return result
}

// smoUnorderedByModelType are the fields, per model type, whose elements are
// named by their ID-shorts, which the servers may order as they like.
var smoUnorderedByModelType = map[string]string{
	"Submodel":                     "submodelElements",
	"SubmodelElementCollection":    "value",
	"Entity":                       "statements",
	"AnnotatedRelationshipElement": "annotations",
}

// smoCanonical serializes instance to JSON in a form which compares by
// meaning, as canonical of the Python testing client does: the elements named
// by their ID-shorts are sorted, and the optional attributes with a default in
// Part 1 are set to it.
//
// shortcut: only the defaults of kind of a submodel and orderRelevant of a
// list are set, which are all the submodels of these tests have; add the
// others (Qualifier.kind, Extension.valueType) if a test needs them.
func smoCanonical(t testing.TB, instance types.IClass) any {
	t.Helper()
	var canonical func(value any) any
	canonical = func(value any) any {
		switch typed := value.(type) {
		case []any:
			for i, item := range typed {
				typed[i] = canonical(item)
			}
		case map[string]any:
			for key, item := range typed {
				typed[key] = canonical(item)
			}
			modelType, _ := typed["modelType"].(string)
			if _, ok := typed["kind"]; !ok && modelType == "Submodel" {
				typed["kind"] = "Instance"
			}
			if _, ok := typed["orderRelevant"]; !ok && modelType == "SubmodelElementList" {
				typed["orderRelevant"] = true
			}
			if items, ok := typed[smoUnorderedByModelType[modelType]].([]any); ok {
				sort.SliceStable(items, func(i, j int) bool {
					return smoIDShortOf(items[i]) < smoIDShortOf(items[j])
				})
			}
		}
		return value
	}
	return canonical(smoNormalized(t, instance))
}

func smoIDShortOf(item any) string {
	if mapping, ok := item.(map[string]any); ok {
		idShort, _ := mapping["idShort"].(string)
		return idShort
	}
	return ""
}

// smoDeleteLater deletes the submodel at the end of the test, if it still
// exists.
func smoDeleteLater(t *testing.T, server client.Server, submodelIdentifier string) {
	t.Cleanup(func() {
		err := submodelrepository.DeleteSubmodelByID(context.Background(), server, submodelIdentifier)
		if err != nil && !errors.Is(err, client.ErrNotFound) {
			t.Errorf("Failed to delete the submodel %q: %v", submodelIdentifier, err)
		}
	})
}

// smoPost posts the submodel, and deletes it at the end of the test.
func smoPost(t *testing.T, server client.Server, submodel types.ISubmodel) string {
	t.Helper()
	if _, err := submodelrepository.PostSubmodel(t.Context(), server, submodel); err != nil {
		t.Fatalf("Failed to post the submodel %q: %v", submodel.ID(), err)
	}
	smoDeleteLater(t, server, submodel.ID())
	return submodel.ID()
}

// Invocation

const smoOperationDelegateURL = "http://127.0.0.1:8081"

// smoInvocationDeadline is how long we wait at most for an asynchronous
// invocation to finish.
const smoInvocationDeadline = 15 * time.Second

func smoCount(value *string, idShort string) types.IOperationVariable {
	property := types.NewProperty(types.DataTypeDefXSDInt)
	property.SetIDShort(new(idShort))
	property.SetValue(value)
	return types.NewOperationVariable(property)
}

// smoDelegatedOperation builds an operation which the repository delegates to
// behavior. See docker/operation_delegate.py for the behaviors.
func smoDelegatedOperation(behavior string) types.IOperation {
	qualifier := types.NewQualifier("invocationDelegation", types.DataTypeDefXSDString)
	qualifier.SetValue(new(smoOperationDelegateURL + "/" + behavior))

	operation := types.NewOperation()
	operation.SetIDShort(new(behavior))
	operation.SetQualifiers([]types.IQualifier{qualifier})
	operation.SetInputVariables([]types.IOperationVariable{smoCount(nil, "count")})
	// NOTE (mristin):
	// The delegate gives the argument "count" back as "countOut".
	operation.SetOutputVariables([]types.IOperationVariable{smoCount(nil, "countOut")})
	return operation
}

type smoInvocation struct {
	server             client.Server
	submodelIdentifier string
}

func smoSetUpInvocation(t *testing.T) smoInvocation {
	t.Helper()
	server := serverFromEnvironment(t, submodelRepositoryURLVariable)

	submodel := types.NewSubmodel(uniqueIdentifier("sm"))
	var elements []types.ISubmodelElement
	for _, behavior := range []string{"echo", "slow", "failed", "broken"} {
		elements = append(elements, smoDelegatedOperation(behavior))
	}
	submodel.SetSubmodelElements(append(elements, smoProperty(new("speed"), "1")))

	return smoInvocation{server, smoPost(t, server, submodel)}
}

// wait polls the status of the invocation until it is finished.
func (s smoInvocation) wait(t *testing.T, idShortPath, handleID string) types.IBaseOperationResult {
	t.Helper()
	deadline := time.Now().Add(smoInvocationDeadline)
	for {
		status, err := submodelrepository.GetOperationAsyncStatus(
			t.Context(), s.server, s.submodelIdentifier, idShortPath, handleID,
		)
		if err != nil {
			t.Fatalf("Failed to get the status of %s: %v", idShortPath, err)
		}
		if state := status.ExecutionState(); state != types.ExecutionStateInitiated &&
			state != types.ExecutionStateRunning {
			return status
		}
		if time.Now().After(deadline) {
			t.Fatalf("The invocation of %s did not finish in time", idShortPath)
		}
		time.Sleep(200 * time.Millisecond)
	}
}

func smoOutputValues(t *testing.T, result types.IOperationResult) []string {
	t.Helper()
	var values []string
	for _, variable := range result.OutputArguments() {
		property, ok := variable.Value().(types.IProperty)
		if !ok {
			t.Fatalf("Expected a property as the output, got %v", variable.Value())
		}
		values = append(values, smoDeref(property.Value()))
	}
	return values
}

// smoDeref gives the text, or "None" for nil, as str() of Python does.
func smoDeref(text *string) string {
	if text == nil {
		return "None"
	}
	return *text
}

func TestSubmodelInvocation_Invoke(t *testing.T) {
	s := smoSetUpInvocation(t)
	request := types.NewOperationRequest()
	request.SetInputArguments([]types.IOperationVariable{smoCount(new("5"), "count")})
	request.SetClientTimeoutDuration(new("PT10S"))

	result, err := submodelrepository.InvokeOperation(t.Context(), s.server, s.submodelIdentifier, "echo", request)
	if err != nil {
		t.Fatal(err)
	}
	if result.ExecutionState() != types.ExecutionStateCompleted {
		t.Errorf("Expected Completed, got %v", result.ExecutionState())
	}
	if success := result.Success(); success == nil || !*success {
		t.Errorf("Expected success, got %v", success)
	}
	if got := smoOutputValues(t, result); !slices.Equal([]string{"5"}, got) {
		t.Errorf("Expected the outputs [5], got %v", got)
	}
}

func TestSubmodelInvocation_InvokeValueOnly(t *testing.T) {
	s := smoSetUpInvocation(t)
	request := types.NewOperationRequestValueOnly()
	request.SetInputArguments(types.JsonObject{"count": 5})

	result, err := submodelrepository.InvokeOperationValueOnly(
		t.Context(), s.server, s.submodelIdentifier, "echo", request,
	)
	if err != nil {
		t.Fatal(err)
	}
	if result.ExecutionState() != types.ExecutionStateCompleted {
		t.Errorf("Expected Completed, got %v", result.ExecutionState())
	}
	if got := result.OutputArguments(); !reflect.DeepEqual(types.JsonObject{"countOut": 5.0}, got) {
		t.Errorf("Expected the outputs {countOut: 5}, got %v", got)
	}
}

func TestSubmodelInvocation_InvokeAnOperationWhichFails(t *testing.T) {
	s := smoSetUpInvocation(t)
	request := types.NewOperationRequest()
	request.SetInputArguments([]types.IOperationVariable{smoCount(new("5"), "count")})

	result, err := submodelrepository.InvokeOperation(t.Context(), s.server, s.submodelIdentifier, "failed", request)
	if err != nil {
		t.Fatal(err)
	}
	if result.ExecutionState() != types.ExecutionStateFailed {
		t.Errorf("Expected Failed, got %v", result.ExecutionState())
	}
	if success := result.Success(); success != nil && *success {
		t.Errorf("Expected no success")
	}
	var texts []string
	for _, message := range result.Messages() {
		texts = append(texts, message.Text())
	}
	if !slices.Equal([]string{"The operation failed."}, texts) {
		t.Errorf("Expected the message of the failure, got %v", texts)
	}
}

func TestSubmodelInvocation_InvokeAnElementWhichIsNotAnOperation(t *testing.T) {
	s := smoSetUpInvocation(t)
	_, err := submodelrepository.InvokeOperation(
		t.Context(), s.server, s.submodelIdentifier, "speed", types.NewOperationRequest(),
	)
	if !errors.Is(err, client.ErrMethodNotAllowed) {
		t.Fatalf("Expected ErrMethodNotAllowed, got %v", err)
	}
}

func TestSubmodelInvocation_InvokeAsync(t *testing.T) {
	s := smoSetUpInvocation(t)
	request := types.NewOperationRequestAsync("PT10S")
	request.SetInputArguments([]types.IOperationVariable{smoCount(new("5"), "count")})

	handle, err := submodelrepository.InvokeOperationAsync(t.Context(), s.server, s.submodelIdentifier, "slow", request)
	if err != nil {
		t.Fatal(err)
	}

	// NOTE (mristin):
	// The delegate takes a while for "slow", so the invocation still runs.
	status, err := submodelrepository.GetOperationAsyncStatus(
		t.Context(), s.server, s.submodelIdentifier, "slow", handle.HandleID(),
	)
	if err != nil {
		t.Fatal(err)
	}
	if status.ExecutionState() != types.ExecutionStateRunning {
		t.Errorf("Expected Running, got %v", status.ExecutionState())
	}

	if state := s.wait(t, "slow", handle.HandleID()).ExecutionState(); state != types.ExecutionStateCompleted {
		t.Errorf("Expected Completed, got %v", state)
	}

	result, err := submodelrepository.GetOperationAsyncResult(
		t.Context(), s.server, s.submodelIdentifier, "slow", handle.HandleID(),
	)
	if err != nil {
		t.Fatal(err)
	}
	if result.ExecutionState() != types.ExecutionStateCompleted {
		t.Errorf("Expected Completed, got %v", result.ExecutionState())
	}
	if got := smoOutputValues(t, result); !slices.Equal([]string{"5"}, got) {
		t.Errorf("Expected the outputs [5], got %v", got)
	}

	resultValueOnly, err := submodelrepository.GetOperationAsyncResultValueOnly(
		t.Context(), s.server, s.submodelIdentifier, "slow", handle.HandleID(),
	)
	if err != nil {
		t.Fatal(err)
	}
	if got := resultValueOnly.OutputArguments(); !reflect.DeepEqual(types.JsonObject{"countOut": 5.0}, got) {
		t.Errorf("Expected the outputs {countOut: 5}, got %v", got)
	}
}

func TestSubmodelInvocation_InvokeAsyncValueOnly(t *testing.T) {
	s := smoSetUpInvocation(t)
	request := types.NewOperationRequestAsyncValueOnly("PT10S")
	request.SetInputArguments(types.JsonObject{"count": 7})

	handle, err := submodelrepository.InvokeOperationAsyncValueOnly(
		t.Context(), s.server, s.submodelIdentifier, "echo", request,
	)
	if err != nil {
		t.Fatal(err)
	}
	s.wait(t, "echo", handle.HandleID())

	result, err := submodelrepository.GetOperationAsyncResultValueOnly(
		t.Context(), s.server, s.submodelIdentifier, "echo", handle.HandleID(),
	)
	if err != nil {
		t.Fatal(err)
	}
	if result.ExecutionState() != types.ExecutionStateCompleted {
		t.Errorf("Expected Completed, got %v", result.ExecutionState())
	}
	if got := result.OutputArguments(); !reflect.DeepEqual(types.JsonObject{"countOut": 7.0}, got) {
		t.Errorf("Expected the outputs {countOut: 7}, got %v", got)
	}
}

func TestSubmodelInvocation_InvokeAsyncAnOperationWhichFails(t *testing.T) {
	s := smoSetUpInvocation(t)
	handle, err := submodelrepository.InvokeOperationAsync(
		t.Context(), s.server, s.submodelIdentifier, "failed", types.NewOperationRequestAsync("PT10S"),
	)
	if err != nil {
		t.Fatal(err)
	}
	if state := s.wait(t, "failed", handle.HandleID()).ExecutionState(); state != types.ExecutionStateFailed {
		t.Errorf("Expected Failed, got %v", state)
	}

	result, err := submodelrepository.GetOperationAsyncResult(
		t.Context(), s.server, s.submodelIdentifier, "failed", handle.HandleID(),
	)
	if err != nil {
		t.Fatal(err)
	}
	if result.ExecutionState() != types.ExecutionStateFailed {
		t.Errorf("Expected Failed, got %v", result.ExecutionState())
	}
	if success := result.Success(); success != nil && *success {
		t.Errorf("Expected no success")
	}
}

// NOTE (mristin):
// Part 2 V3.2, section "Asynchronous Invocation of the SubmodelElement
// Operation": if the server perceives an error during the processing, it "must
// still provide the OperationResult object with status code 200" with
// the execution state "Failed".
func TestSubmodelInvocation_InvokeAsyncWhenTheServiceBreaks(t *testing.T) {
	s := smoSetUpInvocation(t)
	handle, err := submodelrepository.InvokeOperationAsync(
		t.Context(), s.server, s.submodelIdentifier, "broken", types.NewOperationRequestAsync("PT10S"),
	)
	if err != nil {
		t.Fatal(err)
	}
	s.wait(t, "broken", handle.HandleID())

	result, err := submodelrepository.GetOperationAsyncResult(
		t.Context(), s.server, s.submodelIdentifier, "broken", handle.HandleID(),
	)
	if err != nil {
		t.Fatal(err)
	}
	if result.ExecutionState() != types.ExecutionStateFailed {
		t.Errorf("Expected Failed, got %v", result.ExecutionState())
	}
}

// NOTE (mristin):
// Same as above, but for the timeout: the result has the execution state
// "Timeout" or "Failed".
func TestSubmodelInvocation_InvokeAsyncWhichTimesOut(t *testing.T) {
	s := smoSetUpInvocation(t)
	handle, err := submodelrepository.InvokeOperationAsync(
		t.Context(), s.server, s.submodelIdentifier, "slow", types.NewOperationRequestAsync("PT0.5S"),
	)
	if err != nil {
		t.Fatal(err)
	}
	s.wait(t, "slow", handle.HandleID())

	result, err := submodelrepository.GetOperationAsyncResult(
		t.Context(), s.server, s.submodelIdentifier, "slow", handle.HandleID(),
	)
	if err != nil {
		t.Fatal(err)
	}
	if state := result.ExecutionState(); state != types.ExecutionStateTimeout &&
		state != types.ExecutionStateFailed {
		t.Errorf("Expected Timeout or Failed, got %v", state)
	}
}

func TestSubmodelInvocation_StatusOfAnUnknownHandle(t *testing.T) {
	s := smoSetUpInvocation(t)
	_, err := submodelrepository.GetOperationAsyncStatus(
		t.Context(), s.server, s.submodelIdentifier, "echo", "unknown-handle",
	)
	if !errors.Is(err, client.ErrNotFound) {
		t.Fatalf("Expected ErrNotFound, got %v", err)
	}
}

// History and signed

// smoPayloadOf decodes the payload of jws without verifying the signature.
func smoPayloadOf(t *testing.T, jws string) any {
	t.Helper()
	segments := strings.Split(jws, ".")
	if len(segments) != 3 {
		t.Fatalf("Expected a JWS in the compact serialization, got %q", jws)
	}
	data, err := base64.RawURLEncoding.DecodeString(strings.TrimRight(segments[1], "="))
	if err != nil {
		t.Fatal(err)
	}
	var payload any
	if err := json.Unmarshal(data, &payload); err != nil {
		t.Fatal(err)
	}
	return payload
}

// smoNowBetweenChanges gives the current time, with a margin to the changes
// before and after it.
//
// NOTE (mristin):
// We compare the time of the test machine with the times which the server
// records, so the clocks must agree within the margin. That holds for the
// servers in Docker on the same machine.
func smoNowBetweenChanges() time.Time {
	time.Sleep(500 * time.Millisecond)
	now := time.Now().UTC()
	time.Sleep(500 * time.Millisecond)
	return now
}

type smoHistory struct {
	server             client.Server
	submodelIdentifier string
}

func smoSetUpHistory(t *testing.T) smoHistory {
	t.Helper()
	sinceVersion(t, 3, 2, "$history and $signed of the submodels")
	return smoHistory{
		serverFromEnvironment(t, submodelRepositoryURLVariable),
		uniqueIdentifier("sm"),
	}
}

func (s smoHistory) submodel(speed string) types.ISubmodel {
	submodel := types.NewSubmodel(s.submodelIdentifier)
	submodel.SetIDShort(new("motor"))
	submodel.SetSubmodelElements([]types.ISubmodelElement{smoProperty(new("speed"), speed)})
	return submodel
}

func (s smoHistory) post(t *testing.T, speed string) {
	t.Helper()
	smoPost(t, s.server, s.submodel(speed))
}

func (s smoHistory) put(t *testing.T, speed string) {
	t.Helper()
	err := submodelrepository.PutSubmodelByID(t.Context(), s.server, s.submodelIdentifier, s.submodel(speed))
	if err != nil {
		t.Fatal(err)
	}
}

func (s smoHistory) speedAt(t *testing.T, date *time.Time) (string, error) {
	t.Helper()
	version, err := submodelrepository.GetSubmodelVersionByIDAndDate(
		t.Context(), s.server, s.submodelIdentifier,
		&submodelrepository.GetSubmodelVersionByIDAndDateOptions{Date: date},
	)
	if err != nil {
		return "", err
	}
	elements := version.SubmodelElements()
	if len(elements) != 1 {
		t.Fatalf("Expected a single element, got %d", len(elements))
	}
	speed, ok := elements[0].(types.IProperty)
	if !ok {
		t.Fatalf("Expected a property, got %v", elements[0])
	}
	return smoDeref(speed.Value()), nil
}

func (s smoHistory) assertSpeedAt(t *testing.T, expected string, date *time.Time) {
	t.Helper()
	got, err := s.speedAt(t, date)
	if err != nil {
		t.Fatal(err)
	}
	if got != expected {
		t.Errorf("Expected the speed %s at %v, got %s", expected, date, got)
	}
}

func TestSubmodelHistoryAndSigned_VersionsByDate(t *testing.T) {
	s := smoSetUpHistory(t)
	s.post(t, "1")
	first := smoNowBetweenChanges()

	s.put(t, "2")
	second := smoNowBetweenChanges()

	s.assertSpeedAt(t, "1", &first)
	s.assertSpeedAt(t, "2", &second)
}

func TestSubmodelHistoryAndSigned_VersionInAnotherTimeZone(t *testing.T) {
	s := smoSetUpHistory(t)
	s.post(t, "1")
	first := smoNowBetweenChanges().In(time.FixedZone("UTC+5", 5*60*60))

	s.assertSpeedAt(t, "1", &first)
}

func TestSubmodelHistoryAndSigned_VersionBeforeTheCreation(t *testing.T) {
	s := smoSetUpHistory(t)
	s.post(t, "1")
	if _, err := s.speedAt(t, new(time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC))); !errors.Is(err, client.ErrNotFound) {
		t.Fatalf("Expected ErrNotFound, got %v", err)
	}
}

// NOTE (mristin):
// Part 2 V3.2 says of GetSubmodelVersionByIdAndDate: "If no date is provided,
// the latest version is returned", and the OpenAPI makes the parameter date
// optional.
func TestSubmodelHistoryAndSigned_LatestVersionWithoutADate(t *testing.T) {
	s := smoSetUpHistory(t)
	s.post(t, "1")
	s.put(t, "2")
	s.assertSpeedAt(t, "2", nil)
}

func TestSubmodelHistoryAndSigned_Signed(t *testing.T) {
	s := smoSetUpHistory(t)
	s.post(t, "1")
	jws, err := submodelrepository.GetSubmodelByIDSigned(t.Context(), s.server, s.submodelIdentifier)
	if err != nil {
		t.Fatal(err)
	}

	// NOTE (mristin):
	// The testing client already checks the header and the payload; we check
	// in addition that the payload is exactly the stored submodel.
	if expected, got := smoNormalized(t, s.submodel("1")), smoPayloadOf(t, jws); !reflect.DeepEqual(expected, got) {
		t.Errorf("Expected the payload %v, got %v", expected, got)
	}
}

func TestSubmodelHistoryAndSigned_SignedOfAnUnknownSubmodel(t *testing.T) {
	s := smoSetUpHistory(t)
	_, err := submodelrepository.GetSubmodelByIDSigned(t.Context(), s.server, uniqueIdentifier("sm"))
	if !errors.Is(err, client.ErrNotFound) {
		t.Fatalf("Expected ErrNotFound, got %v", err)
	}
}

// Recent changes

const (
	smoCreatedAt      = "2026-01-01T00:00:00Z"
	smoUpdatedLaterAt = "2026-06-01T00:00:00Z"
)

func smoUTC(year int, month time.Month) *time.Time {
	return new(time.Date(year, month, 1, 0, 0, 0, 0, time.UTC))
}

type smoRecentChanges struct {
	server  client.Server
	idShort string
}

func smoSetUpRecentChanges(t *testing.T) smoRecentChanges {
	t.Helper()
	sinceVersion(t, 3, 2, "$recent-changes of the submodels")
	return smoRecentChanges{serverFromEnvironment(t, submodelRepositoryURLVariable), smoUniqueIDShort()}
}

// NOTE (mristin):
// Part 1 defines createdAt and updatedAt of the administrative information as
// data of the model, and Part 2 does not say whether a server records them
// itself. According to the maintainers of BaSyx Go, the API task force decided
// that they are the data of the users, which a generic server does not set
// (see https://github.com/eclipse-basyx/basyx-go-components/issues/821).
// The filters createdFrom and updatedFrom, and $recent-changes, therefore leave
// out the identifiables without them. We set them to the dates in the past, so
// that the clocks of the server and the tests need not agree.
func (s smoRecentChanges) post(t *testing.T, updatedAt string, semanticID types.IReference) string {
	t.Helper()
	administration := types.NewAdministrativeInformation()
	administration.SetCreatedAt(new(smoCreatedAt))
	administration.SetUpdatedAt(new(updatedAt))

	submodel := types.NewSubmodel(uniqueIdentifier("sm"))
	submodel.SetIDShort(new(s.idShort))
	submodel.SetSemanticID(semanticID)
	submodel.SetAdministration(administration)
	return smoPost(t, s.server, submodel)
}

func (s smoRecentChanges) identifiers(t *testing.T, createdFrom, updatedFrom *time.Time) []string {
	t.Helper()
	page, err := submodelrepository.GetAllSubmodelsRecentChanges(
		t.Context(), s.server, &submodelrepository.GetAllSubmodelsRecentChangesOptions{
			IDShort: new(s.idShort), CreatedFrom: createdFrom, UpdatedFrom: updatedFrom,
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	result := []string{}
	for _, change := range page.Result() {
		result = append(result, change.ID())
	}
	slices.Sort(result)
	return result
}

func smoSorted(values ...string) []string {
	result := append([]string{}, values...)
	slices.Sort(result)
	return result
}

func smoAssertEqual[T any](t *testing.T, expected, got T) {
	t.Helper()
	if !reflect.DeepEqual(expected, got) {
		t.Errorf("Expected %v, got %v", expected, got)
	}
}

func TestSubmodelRecentChanges_ChangeGivesTheTimes(t *testing.T) {
	s := smoSetUpRecentChanges(t)
	submodelIdentifier := s.post(t, smoUpdatedLaterAt, nil)

	page, err := submodelrepository.GetAllSubmodelsRecentChanges(
		t.Context(), s.server, &submodelrepository.GetAllSubmodelsRecentChangesOptions{IDShort: new(s.idShort)},
	)
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Result()) != 1 {
		t.Fatalf("Expected a single change, got %d", len(page.Result()))
	}
	change := page.Result()[0]
	smoAssertEqual(t, submodelIdentifier, change.ID())
	for _, times := range [][2]string{{smoCreatedAt, change.CreatedAt()}, {smoUpdatedLaterAt, change.UpdatedAt()}} {
		expected, _ := time.Parse(time.RFC3339Nano, times[0])
		got, err := time.Parse(time.RFC3339Nano, times[1])
		// A DateTimeUtc of Part 1 is always in UTC.
		if _, offset := got.Zone(); err != nil || offset != 0 || !got.Equal(expected) {
			t.Errorf("Expected the time %s, got %q (%v)", times[0], times[1], err)
		}
	}
}

func TestSubmodelRecentChanges_FilterByDates(t *testing.T) {
	s := smoSetUpRecentChanges(t)
	unchanged := s.post(t, smoCreatedAt, nil)
	updated := s.post(t, smoUpdatedLaterAt, nil)

	smoAssertEqual(t, smoSorted(unchanged, updated), s.identifiers(t, smoUTC(2000, 1), nil))
	smoAssertEqual(t, []string{}, s.identifiers(t, smoUTC(2100, 1), nil))
	smoAssertEqual(t, []string{updated}, s.identifiers(t, nil, smoUTC(2026, 3)))
}

func TestSubmodelRecentChanges_CreatedFromOrUpdatedFrom(t *testing.T) {
	s := smoSetUpRecentChanges(t)
	s.post(t, smoCreatedAt, nil)
	updated := s.post(t, smoUpdatedLaterAt, nil)

	// NOTE (mristin):
	// Nothing was created after 2100, but one was updated after March 2026.
	smoAssertEqual(t, []string{updated}, s.identifiers(t, smoUTC(2100, 1), smoUTC(2026, 3)))
}

func TestSubmodelRecentChanges_FilterBySemanticID(t *testing.T) {
	s := smoSetUpRecentChanges(t)
	semanticID := smoSemanticID(uniqueIdentifier("semantic"))
	withSemanticID := s.post(t, smoCreatedAt, semanticID)
	s.post(t, smoCreatedAt, nil)

	page, err := submodelrepository.GetAllSubmodelsRecentChanges(
		t.Context(), s.server, &submodelrepository.GetAllSubmodelsRecentChangesOptions{SemanticID: semanticID},
	)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, change := range page.Result() {
		got = append(got, change.ID())
	}
	smoAssertEqual(t, []string{withSemanticID}, got)
}

func TestSubmodelRecentChanges_Pagination(t *testing.T) {
	s := smoSetUpRecentChanges(t)
	submodelIdentifiers := smoSorted(
		s.post(t, smoCreatedAt, nil), s.post(t, smoCreatedAt, nil), s.post(t, smoCreatedAt, nil),
	)

	var got []string
	for change, err := range client.All(func(cursor *string) (types.IGetAllSubmodelsRecentChangesResult, error) {
		return submodelrepository.GetAllSubmodelsRecentChanges(
			t.Context(), s.server, &submodelrepository.GetAllSubmodelsRecentChangesOptions{
				IDShort: new(s.idShort), Limit: new(1), Cursor: cursor,
			},
		)
	}) {
		if err != nil {
			t.Fatal(err)
		}
		got = append(got, change.ID())
	}
	smoAssertEqual(t, submodelIdentifiers, smoSorted(got...))
}

// Query

func smoLogical(expression types.IClass) *types.LogicalExpression {
	return types.LogicalExpressionFromUnderlying(expression)
}

func smoPair(left, right types.IClass) aascommon.Tuple2[*types.Value, *types.Value] {
	return aascommon.Tuple2[*types.Value, *types.Value]{
		Item1: types.ValueFromUnderlying(left), Item2: types.ValueFromUnderlying(right),
	}
}

func smoStringPair(left, right types.IClass) aascommon.Tuple2[*types.StringValue, *types.StringValue] {
	return aascommon.Tuple2[*types.StringValue, *types.StringValue]{
		Item1: types.StringValueFromUnderlying(left), Item2: types.StringValueFromUnderlying(right),
	}
}

func smoField(field string) types.IFieldOperand { return types.NewFieldOperand(field) }

func smoNum(value float64) types.INumberLiteral { return types.NewNumberLiteral(value) }

func smoStr(value string) types.IStringLiteral { return types.NewStringLiteral(value) }

func smoEq(left, right types.IClass) *types.LogicalExpression {
	return smoLogical(types.NewEqualComparison(smoPair(left, right)))
}

func smoIDShortIs(idShort string) *types.LogicalExpression {
	return smoEq(smoField("$sm#idShort"), smoStr(idShort))
}

func smoAnd(operands ...*types.LogicalExpression) *types.LogicalExpression {
	return smoLogical(types.NewAndExpression(operands))
}

func smoIDsQuery(condition *types.LogicalExpression) types.IQuery {
	query := types.NewQuery(condition)
	query.SetSelect(new(types.QuerySelectID))
	return query
}

type smoQuery struct {
	server  client.Server
	idShort string
}

func smoSetUpQuery(t *testing.T) smoQuery {
	t.Helper()
	return smoQuery{serverFromEnvironment(t, submodelRepositoryURLVariable), smoUniqueIDShort()}
}

func (s smoQuery) postWithElements(t *testing.T) string {
	t.Helper()
	return smoPost(t, s.server, smoSubmodel(uniqueIdentifier("sm"), new(s.idShort), nil))
}

func (s smoQuery) ids(t *testing.T, condition *types.LogicalExpression) []string {
	t.Helper()
	page, err := submodelrepository.QuerySubmodelIDs(t.Context(), s.server, smoIDsQuery(condition), nil)
	if err != nil {
		t.Fatal(err)
	}
	return smoSorted(page.Result()...)
}

func TestSubmodelQuery_QueryByIDShort(t *testing.T) {
	s := smoSetUpQuery(t)
	submodel := smoSubmodel(uniqueIdentifier("sm"), new(s.idShort), nil)
	smoPost(t, s.server, submodel)
	smoPost(t, s.server, smoSubmodel(uniqueIdentifier("sm"), new(smoUniqueIDShort()), nil))

	page, err := submodelrepository.QuerySubmodels(t.Context(), s.server, types.NewQuery(smoIDShortIs(s.idShort)), nil)
	if err != nil {
		t.Fatal(err)
	}
	var got []any
	for _, aSubmodel := range page.Result() {
		got = append(got, smoCanonical(t, aSubmodel))
	}
	smoAssertEqual(t, []any{smoCanonical(t, submodel)}, got)
}

func TestSubmodelQuery_QueryByValue(t *testing.T) {
	s := smoSetUpQuery(t)
	submodelIdentifier := s.postWithElements(t)

	speedIs := func(value float64) *types.LogicalExpression {
		return smoAnd(smoIDShortIs(s.idShort), smoEq(smoField("$sme.speed#value"), smoNum(value)))
	}

	smoAssertEqual(t, []string{submodelIdentifier}, s.ids(t, speedIs(1)))
	smoAssertEqual(t, []string{}, s.ids(t, speedIs(2)))
}

func TestSubmodelQuery_QueryIDs(t *testing.T) {
	s := smoSetUpQuery(t)
	submodelIdentifiers := smoSorted(s.postWithElements(t), s.postWithElements(t))
	smoAssertEqual(t, submodelIdentifiers, s.ids(t, smoIDShortIs(s.idShort)))
}

func TestSubmodelQuery_Pagination(t *testing.T) {
	s := smoSetUpQuery(t)
	submodelIdentifiers := smoSorted(s.postWithElements(t), s.postWithElements(t), s.postWithElements(t))

	query := types.NewQuery(smoIDShortIs(s.idShort))
	var got []string
	for submodel, err := range client.All(func(cursor *string) (types.IGetSubmodelsResult, error) {
		return submodelrepository.QuerySubmodels(
			t.Context(), s.server, query, &submodelrepository.QuerySubmodelsOptions{Limit: new(1), Cursor: cursor},
		)
	}) {
		if err != nil {
			t.Fatal(err)
		}
		got = append(got, submodel.ID())
	}
	smoAssertEqual(t, submodelIdentifiers, smoSorted(got...))

	idsQuery := smoIDsQuery(smoIDShortIs(s.idShort))
	var gotIDs []string
	for identifier, err := range client.All(func(cursor *string) (*client.IDsResult, error) {
		return submodelrepository.QuerySubmodelIDs(
			t.Context(), s.server, idsQuery, &submodelrepository.QuerySubmodelIDsOptions{Limit: new(1), Cursor: cursor},
		)
	}) {
		if err != nil {
			t.Fatal(err)
		}
		gotIDs = append(gotIDs, identifier)
	}
	smoAssertEqual(t, submodelIdentifiers, smoSorted(gotIDs...))
}

func TestSubmodelQuery_Filters(t *testing.T) {
	s := smoSetUpQuery(t)
	s.postWithElements(t)

	query := types.NewQuery(smoIDShortIs(s.idShort))
	query.SetFilters([]types.IQueryFilter{
		types.NewQueryFilter("$sme.speed", smoLogical(types.NewBooleanLiteral(false))),
	})
	page, err := submodelrepository.QuerySubmodels(t.Context(), s.server, query, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Result()) != 1 {
		t.Fatalf("Expected a single submodel, got %d", len(page.Result()))
	}
	var idShorts []string
	for _, element := range page.Result()[0].SubmodelElements() {
		idShorts = append(idShorts, smoDeref(element.IDShort()))
	}
	smoAssertEqual(t, []string{"motor", "readings"}, smoSorted(idShorts...))
}

func TestSubmodelQuery_QuerySubmodelWithoutElements(t *testing.T) {
	s := smoSetUpQuery(t)
	submodel := types.NewSubmodel(uniqueIdentifier("sm"))
	submodel.SetIDShort(new(s.idShort))
	smoPost(t, s.server, submodel)

	if _, err := submodelrepository.QuerySubmodels(
		t.Context(), s.server, types.NewQuery(smoIDShortIs(s.idShort)), nil,
	); err != nil {
		t.Fatal(err)
	}
}

func TestSubmodelQuery_GetAllSubmodelsWithoutElements(t *testing.T) {
	s := smoSetUpQuery(t)
	submodel := types.NewSubmodel(uniqueIdentifier("sm"))
	submodel.SetIDShort(new(s.idShort))
	smoPost(t, s.server, submodel)

	if _, err := submodelrepository.GetAllSubmodels(
		t.Context(), s.server, &submodelrepository.GetAllSubmodelsOptions{IDShort: new(s.idShort)},
	); err != nil {
		t.Fatal(err)
	}
}

// Query operators: each operator of the query language on a submodel with
// known values.

type smoOperators struct {
	server             client.Server
	idShort            string
	semanticIDValue    string
	submodelIdentifier string
}

func smoSetUpOperators(t *testing.T) smoOperators {
	t.Helper()
	s := smoOperators{
		serverFromEnvironment(t, submodelRepositoryURLVariable),
		smoUniqueIDShort(),
		uniqueIdentifier("semantic"),
		uniqueIdentifier("sm"),
	}
	smoPost(t, s.server, smoSubmodel(s.submodelIdentifier, new(s.idShort), smoSemanticID(s.semanticIDValue)))
	return s
}

type smoCase struct {
	name      string
	condition *types.LogicalExpression
	expected  bool
}

// matches checks whether our submodel matches the condition.
func (s smoOperators) matches(t *testing.T, condition *types.LogicalExpression) bool {
	t.Helper()
	page, err := submodelrepository.QuerySubmodelIDs(
		t.Context(), s.server, smoIDsQuery(smoAnd(smoIDShortIs(s.idShort), condition)), nil,
	)
	if err != nil {
		t.Fatal(err)
	}
	got := page.Result()
	if len(got) > 1 || (len(got) == 1 && got[0] != s.submodelIdentifier) {
		t.Fatalf("Expected nothing or only our submodel, got %v", got)
	}
	return len(got) == 1
}

func (s smoOperators) check(t *testing.T, cases []smoCase) {
	t.Helper()
	for _, aCase := range cases {
		t.Run(aCase.name, func(t *testing.T) {
			if got := s.matches(t, aCase.condition); got != aCase.expected {
				t.Errorf("Expected the match %v, got %v", aCase.expected, got)
			}
		})
	}
}

func TestSubmodelQueryOperators_ComparisonsOfNumbers(t *testing.T) {
	s := smoSetUpOperators(t)
	speed := smoField("$sme.speed#value")
	s.check(t, []smoCase{
		{"eq", smoEq(speed, smoNum(1)), true},
		{"eq other", smoEq(speed, smoNum(2)), false},
		{"ne", smoLogical(types.NewNotEqualComparison(smoPair(speed, smoNum(2)))), true},
		{"ne same", smoLogical(types.NewNotEqualComparison(smoPair(speed, smoNum(1)))), false},
		{"gt", smoLogical(types.NewGreaterThanComparison(smoPair(speed, smoNum(0)))), true},
		{"gt same", smoLogical(types.NewGreaterThanComparison(smoPair(speed, smoNum(1)))), false},
		{"ge same", smoLogical(types.NewGreaterThanOrEqualComparison(smoPair(speed, smoNum(1)))), true},
		{"lt", smoLogical(types.NewLessThanComparison(smoPair(speed, smoNum(1.5)))), true},
		{"le below", smoLogical(types.NewLessThanOrEqualComparison(smoPair(speed, smoNum(0)))), false},
		{"literal on the left", smoLogical(types.NewLessThanComparison(smoPair(smoNum(0), speed))), true},
		{"nested element", smoEq(smoField("$sme.motor.temperature#value"), smoNum(20)), true},
		{"deeply nested element", smoEq(smoField("$sme.motor.gearbox.ratio#value"), smoNum(3)), true},
		{"missing element", smoEq(smoField("$sme.nonexisting#value"), smoNum(1)), false},
	})
}

func TestSubmodelQueryOperators_ComparisonsOfStrings(t *testing.T) {
	s := smoSetUpOperators(t)
	idShort := smoField("$sm#idShort")
	prefix, suffix := s.idShort[:12], s.idShort[len(s.idShort)-8:]
	s.check(t, []smoCase{
		{"contains", smoLogical(types.NewContainsComparison(smoStringPair(idShort, smoStr(suffix[:4])))), true},
		{"contains not", smoLogical(types.NewContainsComparison(smoStringPair(idShort, smoStr("zzz")))), false},
		{"starts-with", smoLogical(types.NewStartsWithComparison(smoStringPair(idShort, smoStr(prefix)))), true},
		{
			"starts-with the suffix",
			smoLogical(types.NewStartsWithComparison(smoStringPair(idShort, smoStr(suffix)))), false,
		},
		{"ends-with", smoLogical(types.NewEndsWithComparison(smoStringPair(idShort, smoStr(suffix)))), true},
		{
			"regex",
			smoLogical(types.NewRegexComparison(smoStringPair(idShort, smoStr("^submodel_[0-9a-f]+$")))), true,
		},
		{"regex not", smoLogical(types.NewRegexComparison(smoStringPair(idShort, smoStr("^[0-9]+$")))), false},
		{"identifier", smoEq(smoField("$sm#id"), smoStr(s.submodelIdentifier)), true},
		{"keys of the semantic ID", smoEq(smoField("$sm#semanticId.keys[].value"), smoStr(s.semanticIDValue)), true},
		{
			"first key of the semantic ID",
			smoEq(smoField("$sm#semanticId.keys[0].value"), smoStr(s.semanticIDValue)), true,
		},
		{"semantic ID as a whole", smoEq(smoField("$sm#semanticId"), smoStr(s.semanticIDValue)), true},
	})
}

func TestSubmodelQueryOperators_Casts(t *testing.T) {
	s := smoSetUpOperators(t)
	speed := smoField("$sme.speed#value")
	s.check(t, []smoCase{
		{
			"number cast of a string",
			smoEq(speed, types.NewNumberCast(types.ValueFromUnderlying(smoStr("1")))), true,
		},
		{
			"string cast of the value",
			smoEq(types.NewStringCast(types.ValueFromUnderlying(speed)), smoStr("1")), true,
		},
		{
			"failed cast excludes",
			smoEq(speed, types.NewNumberCast(types.ValueFromUnderlying(smoStr("abc")))), false,
		},
	})
}

func TestSubmodelQueryOperators_LogicalExpressions(t *testing.T) {
	s := smoSetUpOperators(t)
	speedIs1 := smoEq(smoField("$sme.speed#value"), smoNum(1))
	speedIs2 := smoEq(smoField("$sme.speed#value"), smoNum(2))
	or := func(operands ...*types.LogicalExpression) *types.LogicalExpression {
		return smoLogical(types.NewOrExpression(operands))
	}
	not := func(operand *types.LogicalExpression) *types.LogicalExpression {
		return smoLogical(types.NewNotExpression(operand))
	}
	s.check(t, []smoCase{
		{"true", smoLogical(types.NewBooleanLiteral(true)), true},
		{"false", smoLogical(types.NewBooleanLiteral(false)), false},
		{"or", or(speedIs2, speedIs1), true},
		{"or of false", or(speedIs2, speedIs2), false},
		{"and", smoAnd(speedIs1, speedIs2), false},
		{"not", not(speedIs2), true},
		{"not of not", not(not(speedIs1)), true},
	})
}

func TestSubmodelQueryOperators_MatchOverLists(t *testing.T) {
	s := smoSetUpOperators(t)
	readingIs := func(value float64) types.IEqualComparison {
		return types.NewEqualComparison(smoPair(smoField("$sme.readings[]#value"), smoNum(value)))
	}
	match := func(operands ...types.IClass) *types.LogicalExpression {
		var expressions []*types.MatchExpression
		for _, operand := range operands {
			expressions = append(expressions, types.MatchExpressionFromUnderlying(operand))
		}
		return smoLogical(types.NewMatchClause(expressions))
	}
	s.check(t, []smoCase{
		{"any item", smoLogical(readingIs(11)), true},
		{"no item", smoLogical(readingIs(12)), false},
		{"item by index", smoEq(smoField("$sme.readings[1]#value"), smoNum(11)), true},
		{"item by the wrong index", smoEq(smoField("$sme.readings[0]#value"), smoNum(11)), false},
		{"match of one item", match(readingIs(10)), true},
		{"match needs the same item", match(readingIs(10), readingIs(11)), false},
	})
}

// Query filters, on a submodel with a list "readings" of 10 and 11.

type smoFilters struct {
	server  client.Server
	idShort string
}

func smoSetUpFilters(t *testing.T) smoFilters {
	t.Helper()
	s := smoFilters{serverFromEnvironment(t, submodelRepositoryURLVariable), smoUniqueIDShort()}
	smoPost(t, s.server, smoSubmodel(uniqueIdentifier("sm"), new(s.idShort), nil))
	return s
}

func (s smoFilters) filtered(
	t *testing.T, fragment string, condition *types.LogicalExpression,
) (types.ISubmodel, error) {
	t.Helper()
	query := types.NewQuery(smoIDShortIs(s.idShort))
	query.SetFilters([]types.IQueryFilter{types.NewQueryFilter(fragment, condition)})
	page, err := submodelrepository.QuerySubmodels(t.Context(), s.server, query, nil)
	if err != nil {
		return nil, err
	}
	if len(page.Result()) != 1 {
		t.Fatalf("Expected a single submodel, got %d", len(page.Result()))
	}
	return page.Result()[0], nil
}

func (s smoFilters) mustFiltered(t *testing.T, fragment string, condition *types.LogicalExpression) types.ISubmodel {
	t.Helper()
	submodel, err := s.filtered(t, fragment, condition)
	if err != nil {
		t.Fatal(err)
	}
	return submodel
}

func smoReadingIs(value float64) *types.LogicalExpression {
	return smoEq(smoField("$sme.readings[]#value"), smoNum(value))
}

// smoReadings gives the values of the list "readings", or nil if the
// submodel has no such list.
func smoReadings(t *testing.T, submodel types.ISubmodel) []string {
	t.Helper()
	for _, element := range submodel.SubmodelElements() {
		if smoDeref(element.IDShort()) != "readings" {
			continue
		}
		list, ok := element.(types.ISubmodelElementList)
		if !ok {
			t.Fatalf("Expected a list, got %v", element)
		}
		result := []string{}
		for _, item := range list.Value() {
			if property, ok := item.(types.IProperty); ok {
				result = append(result, smoDeref(property.Value()))
			}
		}
		return result
	}
	return nil
}

func TestSubmodelQueryFilters_WholeListIsKeptIfAnItemMatches(t *testing.T) {
	s := smoSetUpFilters(t)
	submodel := s.mustFiltered(t, "$sme.readings", smoReadingIs(11))
	smoAssertEqual(t, []string{"10", "11"}, smoReadings(t, submodel))
}

func TestSubmodelQueryFilters_WholeListIsRemovedIfNoItemMatches(t *testing.T) {
	s := smoSetUpFilters(t)
	submodel := s.mustFiltered(t, "$sme.readings", smoReadingIs(12))
	if got := smoReadings(t, submodel); got != nil {
		t.Errorf("Expected no list, got %v", got)
	}
}

func TestSubmodelQueryFilters_ValueOfAProperty(t *testing.T) {
	s := smoSetUpFilters(t)
	submodel := s.mustFiltered(t, "$sme.speed#value", smoLogical(types.NewBooleanLiteral(false)))
	var speeds []types.ISubmodelElement
	for _, element := range submodel.SubmodelElements() {
		if smoDeref(element.IDShort()) == "speed" {
			speeds = append(speeds, element)
		}
	}
	if len(speeds) != 1 {
		t.Fatalf("Expected a single speed, got %d", len(speeds))
	}
	speed, ok := speeds[0].(types.IProperty)
	if !ok {
		t.Fatalf("Expected a property, got %v", speeds[0])
	}
	if speed.Value() != nil {
		t.Errorf("Expected no value, got %q", *speed.Value())
	}
}

// NOTE (mristin):
// Part 2 V3.2 (section "Query Filter") says that a fragment ending with []
// filters the items of the list row by row, keeping only the items for which
// the condition holds. This section is a known defect of the specification:
// the condition can not tell whether it should be evaluated on each item or on
// the enclosing object, and both are useful. The fix proposed in
// https://github.com/admin-shell-io/aas-specs-api/issues/700 makes the choice
// explicit with a new property "$match" of the filter.
//
// We follow Eclipse BaSyx Go components (since v1.1.3), which already
// implement this proposal (see
// https://github.com/eclipse-basyx/basyx-go-components/issues/824). Without
// "$match", the condition is evaluated on the enclosing object, so the items
// are either all kept or all removed. Only with "$match": true are the items
// filtered row by row. The class QueryFilter of aas-core3.2 has no "$match",
// since Part 2 V3.2 does not define it, so we test only the behavior without
// it. Revisit the tests once the specification is fixed.
func TestSubmodelQueryFilters_RowWiseFilterKeepsAllTheItemsIfOneMatches(t *testing.T) {
	s := smoSetUpFilters(t)
	submodel := s.mustFiltered(t, "$sme.readings[]", smoReadingIs(11))
	smoAssertEqual(t, []string{"10", "11"}, smoReadings(t, submodel))
}

// NOTE (mristin):
// See the NOTE of TestSubmodelQueryFilters_RowWiseFilterKeepsAllTheItemsIfOneMatches.
func TestSubmodelQueryFilters_RowWiseFilterRemovesAllTheItemsIfNoneMatches(t *testing.T) {
	s := smoSetUpFilters(t)
	submodel := s.mustFiltered(t, "$sme.readings[]", smoReadingIs(12))
	smoAssertEqual(t, []string{}, smoReadings(t, submodel))
}

// NOTE (mristin):
// Filtering out the ID-short of the submodel must not touch the ID-shorts of
// the submodel elements, which are mandatory (Constraint AASd-117).
func TestSubmodelQueryFilters_FilteringTheIDShortOfTheSubmodel(t *testing.T) {
	s := smoSetUpFilters(t)
	submodel := s.mustFiltered(t, "$sm#idShort", smoLogical(types.NewBooleanLiteral(false)))
	if submodel.IDShort() != nil {
		t.Errorf("Expected no ID-short of the submodel, got %q", *submodel.IDShort())
	}
	for _, element := range submodel.SubmodelElements() {
		if element.IDShort() == nil {
			t.Errorf("Expected the ID-shorts of all the elements, got an element without")
		}
	}
}

// NOTE (mristin):
// Part 2 V3.2 (section "Query Filter") prohibits filtering out mandatory
// elements, but does not say how the server should react to such a filter.
// We accept both the rejection of the query with 400 (as BaSyx Go v1.1.3
// does), and a result which keeps the mandatory ID-short. Only a result
// without the ID-short, an invalid submodel, is wrong.
func TestSubmodelQueryFilters_FilteringTheMandatoryIDShortOfAnElement(t *testing.T) {
	s := smoSetUpFilters(t)
	submodel, err := s.filtered(t, "$sme.speed#idShort", smoLogical(types.NewBooleanLiteral(false)))
	if errors.Is(err, client.ErrBadRequest) {
		return
	}
	if err != nil {
		t.Fatal(err)
	}
	var idShorts []string
	for _, element := range submodel.SubmodelElements() {
		idShorts = append(idShorts, smoDeref(element.IDShort()))
	}
	if !slices.Contains(idShorts, "speed") {
		t.Errorf("Expected the element speed, got %v", idShorts)
	}
}
