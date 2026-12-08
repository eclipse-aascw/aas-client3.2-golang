// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package livetests

// The settings and helpers shared among the live tests, as in common.py of
// aas-client3.2-python.

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/eclipse-aascw/aas-client3.2-golang/asyncbulk"
	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	"github.com/eclipse-aascw/aas-core3.2-golang/jsonization"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

// The environment variables with the base URLs of the servers under test, the
// same as in aas-client3.2-python, so that one running setup serves both.
const (
	aasRepositoryURLVariable                = "AAS_CLIENT3_2_LIVE_AAS_REPOSITORY_URL"
	submodelRepositoryURLVariable           = "AAS_CLIENT3_2_LIVE_SUBMODEL_REPOSITORY_URL"
	conceptDescriptionRepositoryURLVariable = "AAS_CLIENT3_2_LIVE_CONCEPT_DESCRIPTION_REPOSITORY_URL"
	aasRegistryURLVariable                  = "AAS_CLIENT3_2_LIVE_AAS_REGISTRY_URL"
	submodelRegistryURLVariable             = "AAS_CLIENT3_2_LIVE_SUBMODEL_REGISTRY_URL"
	discoveryURLVariable                    = "AAS_CLIENT3_2_LIVE_DISCOVERY_URL"
	aasxFileServerURLVariable               = "AAS_CLIENT3_2_LIVE_AASX_FILE_SERVER_URL"
	aasEnvironmentURLVariable               = "AAS_CLIENT3_2_LIVE_AAS_ENVIRONMENT_URL"
)

// targetVariable is the environment variable with the name of the target, the
// server under test.
//
// The target selects the expected failures of the known bugs of that server
// (see expectFailureOn), and the version of the API which the server
// implements (see sinceVersion). If it is not set, no test is expected to
// fail, and the server is taken to implement the version of the client.
const targetVariable = "AAS_CLIENT3_2_LIVE_TARGET"

// The targets, as named by the runner.
const (
	// basyxGo are the Eclipse BaSyx Go components, which implement the API
	// version 3.2.
	basyxGo = "basyx-go"

	// faaast31 is FA³ST Service, in the version which implements the API
	// version 3.1.
	faaast31 = "faaast-3.1"

	// aasxServer31 is the Eclipse AASX Server, in the version which
	// implements the API version 3.1.
	aasxServer31 = "aasx-server-3.1"
)

// targetVersions are the versions of the API which the targets implement, as
// major*100 + minor.
var targetVersions = map[string]int{
	basyxGo:      302,
	faaast31:     301,
	aasxServer31: 301,
}

// clientVersion is the version of the API which the client implements, as
// major*100 + minor.
const clientVersion = 302

// target gives the name of the target from targetVariable, or "".
func target() string {
	return strings.TrimSpace(os.Getenv(targetVariable))
}

// targetVersion gives the version of the API which the target implements, as
// major*100 + minor.
func targetVersion() int {
	if version, ok := targetVersions[target()]; ok {
		return version
	}
	return clientVersion
}

// sinceVersion skips the test against a target of an earlier version of the
// API.
//
// A server of an earlier version is not expected to implement feature, which
// is new in the version major.minor, so there is no point in recording the
// failure.
func sinceVersion(t testing.TB, major, minor int, feature string) {
	t.Helper()
	if version := targetVersion(); version < major*100+minor {
		t.Skipf(
			"%s is new in the version %d.%d of the API, but the target %s implements %d.%d",
			feature, major, minor, target(), version/100, version%100,
		)
	}
}

// serverFromEnvironment connects to the server whose base URL is given in the
// environment variable.
//
// The test is skipped if the variable is not set, so that the live tests are
// agnostic of the server, and do not fail without one.
func serverFromEnvironment(t testing.TB, variable string) client.Server {
	t.Helper()
	baseURL := strings.TrimSpace(os.Getenv(variable))
	if baseURL == "" {
		t.Skipf("The environment variable %s with the base URL is not set", variable)
	}

	httpClient := &http.Client{Transport: http.DefaultTransport.(*http.Transport).Clone()}
	t.Cleanup(httpClient.CloseIdleConnections)

	return client.Server{HTTPClient: httpClient, BaseURL: baseURL}
}

// statusRecorder records the status code of the last response, so that the
// tests can tell creating (201) from replacing (204), which the client does
// not report.
type statusRecorder struct {
	next http.RoundTripper

	mu         sync.Mutex
	statusCode int
}

func (r *statusRecorder) RoundTrip(request *http.Request) (*http.Response, error) {
	response, err := r.next.RoundTrip(request)
	if err == nil {
		r.mu.Lock()
		r.statusCode = response.StatusCode
		r.mu.Unlock()
	}
	return response, err
}

// lastStatus gives the status code of the last response, or 0.
func (r *statusRecorder) lastStatus() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.statusCode
}

// recordStatuses gives a copy of server whose HTTP client records the status
// codes of the responses.
func recordStatuses(server client.Server) (client.Server, *statusRecorder) {
	recorder := &statusRecorder{next: server.HTTPClient.Transport}
	httpClient := *server.HTTPClient
	httpClient.Transport = recorder
	server.HTTPClient = &httpClient
	return server, recorder
}

// newUUID generates a random UUID (version 4).
func newUUID() string {
	var b [16]byte
	_, _ = rand.Read(b[:])
	b[6] = b[6]&0x0f | 0x40
	b[8] = b[8]&0x3f | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

// uniqueIdentifier generates an identifier which no other test, nor other
// run, uses.
//
// The identifier contains characters which need encoding, so that every test
// also checks the encoding of the identifiers.
func uniqueIdentifier(kind string) string {
	return fmt.Sprintf("https://example.com/ids/%s/%s?lang=de&x=ä", kind, newUUID())
}

// encodeBase64URL encodes text as UTF-8 in base64url without padding, as
// Part 2 requires for the identifiers in the paths.
func encodeBase64URL(text string) string {
	return base64.RawURLEncoding.EncodeToString([]byte(text))
}

// submodelDescriptor makes a submodel descriptor with an endpoint of the
// Submodel Repository.
func submodelDescriptor(submodelIdentifier string, idShort *string) types.ISubmodelDescriptor {
	protocolInformation := types.NewProtocolInformation(
		"http://localhost:5005/submodels/" + encodeBase64URL(submodelIdentifier),
	)
	protocolInformation.SetEndpointProtocol(new("HTTP"))

	descriptor := types.NewSubmodelDescriptor(
		[]types.IEndpoint{types.NewEndpoint(protocolInformation, "SUBMODEL-3.2")},
		submodelIdentifier,
	)
	descriptor.SetIDShort(idShort)
	return descriptor
}

// waitForBulk polls the status of the bulk operation until it is finished, and
// gets its result.
//
// We ask for the status and the result once more after the operation finished,
// as the Python client does: they must tell the same, or that the result is
// gone, since Part 2 lets a server remove the result once it was retrieved.
//
// It returns the error of the result, matching client.ErrBadRequest, if the
// bulk operation failed.
func waitForBulk(
	ctx context.Context, server client.Server, handleID string, timeout time.Duration,
) error {
	return waitForBulkWith(ctx, clientBulk, server, handleID, timeout)
}

// bulkFunctions are the functions which follow a bulk operation: those of
// the client, or those of the sequential testing client, which check the
// effect of the bulk operation once they tell its outcome.
type bulkFunctions struct {
	status func(ctx context.Context, server client.Server, handleID string) (*asyncbulk.BulkStatus, error)
	result func(ctx context.Context, server client.Server, handleID string) error
}

// clientBulk are the functions of the client.
var clientBulk = bulkFunctions{status: asyncbulk.BulkGetAsyncStatus, result: asyncbulk.BulkGetAsyncResult}

// waitForBulkWith is waitForBulk with the given functions.
func waitForBulkWith(
	ctx context.Context, bulk bulkFunctions, server client.Server, handleID string, timeout time.Duration,
) error {
	deadline := time.Now().Add(timeout)
	for {
		status, err := bulk.status(ctx, server, handleID)
		if err != nil {
			return err
		}
		if status.Finished() {
			break
		}
		if time.Now().After(deadline) {
			return fmt.Errorf(
				"the bulk operation %q did not finish in %s", handleID, timeout,
			)
		}

		wait := 100 * time.Millisecond
		if status.RetryAfter != nil {
			wait = min(*status.RetryAfter, time.Second)
		}
		time.Sleep(wait)
	}

	failure := bulk.result(ctx, server, handleID)
	if failure != nil && !errors.Is(failure, client.ErrBadRequest) {
		return failure
	}

	if _, err := bulk.status(ctx, server, handleID); err != nil &&
		!errors.Is(err, client.ErrNotFound) {
		return err
	}

	if err := bulk.result(ctx, server, handleID); err != nil &&
		!errors.Is(err, client.ErrNotFound) && !errors.Is(err, client.ErrBadRequest) {
		return err
	}

	return failure
}

// xmlEscaper escapes the text of an XML element, as xml.sax.saxutils.escape
// of Python does.
var xmlEscaper = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;")

// minimalAASX makes an AASX package with a single shell, serialized to XML.
//
// We write the environment by hand, as the Python client does, so that both
// clients upload the same package. The parts and the relationships follow
// Part 5, as the packages which the AAS Environment of BaSyx Go generates.
func minimalAASX(aasIdentifier string) []byte {
	const relationships = "http://schemas.openxmlformats.org/package/2006/relationships"
	parts := []struct{ name, content string }{
		{
			"[Content_Types].xml",
			`<?xml version="1.0" encoding="UTF-8"?>` +
				`<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types">` +
				`<Default Extension="rels" ` +
				`ContentType="application/vnd.openxmlformats-package.relationships+xml"/>` +
				`<Default Extension="xml" ContentType="application/xml"/>` +
				`<Override PartName="/aasx/aasx-origin" ContentType="text/plain"/>` +
				`</Types>`,
		},
		{
			"_rels/.rels",
			`<?xml version="1.0" encoding="UTF-8"?><Relationships xmlns="` + relationships + `">` +
				`<Relationship Id="R1" ` +
				`Type="http://admin-shell.io/aasx/relationships/aasx-origin" ` +
				`Target="/aasx/aasx-origin"/></Relationships>`,
		},
		{"aasx/aasx-origin", "Intentionally empty."},
		{
			"aasx/_rels/aasx-origin.rels",
			`<?xml version="1.0" encoding="UTF-8"?><Relationships xmlns="` + relationships + `">` +
				`<Relationship Id="R2" ` +
				`Type="http://admin-shell.io/aasx/relationships/aas-spec" ` +
				`Target="/aasx/xml/content.xml"/></Relationships>`,
		},
		{
			"aasx/xml/content.xml",
			`<environment xmlns="https://admin-shell.io/aas/3/2">` +
				`<assetAdministrationShells><assetAdministrationShell>` +
				`<id>` + xmlEscaper.Replace(aasIdentifier) + `</id>` +
				`<assetInformation><assetKind>Instance</assetKind>` +
				`<globalAssetId>urn:example:asset:1</globalAssetId></assetInformation>` +
				`</assetAdministrationShell></assetAdministrationShells></environment>`,
		},
	}

	var buffer bytes.Buffer
	archive := zip.NewWriter(&buffer)
	for _, part := range parts {
		writer, err := archive.Create(part.name)
		if err != nil {
			panic(err)
		}
		if _, err := writer.Write([]byte(part.content)); err != nil {
			panic(err)
		}
	}
	if err := archive.Close(); err != nil {
		panic(err)
	}
	return buffer.Bytes()
}

// must fails the test on an error.
func must(t testing.TB, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

// mustValue gives the value once the test is passed, and fails the test on an
// error, as in mustValue(f())(t).
func mustValue[T any](value T, err error) func(t testing.TB) T {
	return func(t testing.TB) T {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		return value
	}
}

// assertEqual fails the test if expected and got are not deeply equal.
func assertEqual(t testing.TB, expected, got any) {
	t.Helper()
	if !reflect.DeepEqual(expected, got) {
		t.Fatalf("Expected %#v, got %#v", expected, got)
	}
}

// assertIs fails the test if err does not match target.
func assertIs(t testing.TB, err, target error) {
	t.Helper()
	if !errors.Is(err, target) {
		t.Fatalf("Expected an error matching %v, got %v", target, err)
	}
}

// toJsonable serializes instance to a JSON-able value.
func toJsonable(t testing.TB, instance types.IClass) map[string]any {
	t.Helper()
	jsonable, err := jsonization.ToJsonable(instance)
	if err != nil {
		t.Fatalf("Failed to serialize %T: %v", instance, err)
	}
	return jsonable
}

// collect gives all the items, and fails the test on the error of a page.
func collect[T any](t testing.TB, items func(yield func(T, error) bool)) []T {
	t.Helper()
	result := []T{}
	for item, err := range items {
		if err != nil {
			t.Fatalf("Failed to get a page: %v", err)
		}
		result = append(result, item)
	}
	return result
}

// sorted gives a sorted copy of values, never nil.
func sorted(values ...string) []string {
	result := append([]string{}, values...)
	slices.Sort(result)
	return result
}

// uniqueIDShort generates an ID-short which no other test, nor other run,
// uses. An ID-short must start with a letter, and contain only letters,
// digits and underscores.
func uniqueIDShort(prefix string) string {
	return prefix + "_" + strings.ReplaceAll(newUUID(), "-", "")
}

// utc gives the first day of the month in UTC.
func utc(year int, month time.Month) *time.Time {
	return new(time.Date(year, month, 1, 0, 0, 0, 0, time.UTC))
}

// nowBetweenChanges gives a time between the changes before and after the
// call. The server records the times of the changes, so the clocks must agree
// within the margin.
func nowBetweenChanges() time.Time {
	time.Sleep(500 * time.Millisecond)
	now := time.Now().UTC()
	time.Sleep(500 * time.Millisecond)
	return now
}

// payloadOf decodes the payload of a JWS in the compact serialization.
func payloadOf(t testing.TB, jws string) any {
	t.Helper()
	segments := strings.Split(jws, ".")
	if len(segments) != 3 {
		t.Fatalf("Expected a JWS in the compact serialization, got %q", jws)
	}
	data, err := base64.RawURLEncoding.DecodeString(strings.TrimRight(segments[1], "="))
	must(t, err)
	var payload any
	must(t, json.Unmarshal(data, &payload))
	return payload
}

// waitUntilFinished polls status until the execution state is final, and
// gives the last status. It fails the test if what does not finish in time.
func waitUntilFinished(
	t testing.TB, what string, timeout time.Duration, status func() (types.IBaseOperationResult, error),
) types.IBaseOperationResult {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for {
		result, err := status()
		if err != nil {
			t.Fatalf("Failed to get the status of %s: %v", what, err)
		}
		if state := result.ExecutionState(); state != types.ExecutionStateInitiated &&
			state != types.ExecutionStateRunning {
			return result
		}
		if time.Now().After(deadline) {
			t.Fatalf("%s did not finish in time", what)
		}
		time.Sleep(100 * time.Millisecond)
	}
}
