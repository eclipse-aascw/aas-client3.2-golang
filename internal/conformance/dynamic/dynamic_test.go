// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package dynamic_test

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/eclipse-aascw/aas-client3.2-golang/internal/conformance"
)

type fixture struct {
	operations map[string]*conformance.Operation
	packages   []*conformance.Package

	// broken are the functions of broken_test.go by their names.
	broken map[string]*conformance.Func
}

var load = sync.OnceValues(func() (*fixture, error) {
	root, err := conformance.FindRoot()
	if err != nil {
		return nil, err
	}
	operations, err := conformance.LoadOperations(root)
	if err != nil {
		return nil, err
	}
	packages, err := conformance.DiscoverPackages(root)
	if err != nil {
		return nil, err
	}
	source, err := os.ReadFile(filepath.Join(root, "internal", "conformance", "dynamic", "broken_test.go"))
	if err != nil {
		return nil, err
	}
	broken := map[string]*conformance.Func{}
	for _, function := range conformance.ParsePackage("broken", map[string][]byte{"broken_test.go": source}).Functions {
		broken[function.Name] = function
	}
	return &fixture{operations: operations, packages: packages, broken: broken}, nil
})

func mustLoad(t *testing.T) *fixture {
	t.Helper()
	f, err := load()
	if err != nil {
		t.Fatal(err)
	}
	return f
}

func (f *fixture) record(function *conformance.Func, value any) conformance.Recording {
	var operation *conformance.Operation
	if len(function.Implements) == 1 {
		operation = f.operations[function.Implements[0].OperationID]
	}
	return conformance.Record(function, value, operation, constants)
}

// TestDynamic calls every exported function of the API packages, and checks
// the recorded requests against the OpenAPI, by package.
func TestDynamic(t *testing.T) {
	f := mustLoad(t)
	byName := map[string]*conformance.Func{}
	for _, pkg := range f.packages {
		for _, function := range pkg.Functions {
			byName[function.QualifiedName()] = function
		}
	}

	var recordings []conformance.Recording
	var findings []conformance.Finding
	for _, listed := range functions {
		function := byName[listed.Package+"."+listed.Name]
		if function == nil {
			findings = append(findings, conformance.Finding{
				Package: listed.Package, Subject: listed.Package + "." + listed.Name,
				Message: "the function is listed, but not in the sources; run go generate ./internal/conformance",
			})
			continue
		}
		if len(function.Implements) != 1 {
			// The static part reports it.
			continue
		}
		recordings = append(recordings, f.record(function, listed.Value))
	}
	findings = append(findings, conformance.CheckDynamic(recordings, f.operations)...)

	byPackage := conformance.ByPackage(findings)
	var names []string
	for _, pkg := range f.packages {
		names = append(names, pkg.Name)
	}
	for name := range byPackage {
		if !slices.Contains(names, name) {
			names = append(names, name)
		}
	}
	slices.Sort(names)
	for _, name := range names {
		t.Run(name, func(t *testing.T) {
			for _, finding := range byPackage[name] {
				t.Error(finding)
			}
		})
	}
}

func assertReported(t *testing.T, name string, expected string) {
	t.Helper()
	f := mustLoad(t)
	function, value := f.broken[name], brokenFunctions[name]
	if function == nil || value == nil {
		t.Fatalf("no broken function %s", name)
	}
	errs := conformance.Check(f.record(function, value), f.operations)
	if !slices.ContainsFunc(errs, func(err string) bool { return strings.Contains(err, expected) }) {
		t.Errorf("expected an error with %q, but got: %q", expected, errs)
	}
}

func TestReportsAWrongPath(t *testing.T) {
	assertReported(t, "GetSubmodelByIDWithAWrongPath",
		"expected the path /submodels/{submodelIdentifier}, but got /submodel/{submodelIdentifier}")
}

func TestReportsAWrongMethod(t *testing.T) {
	assertReported(t, "GetSubmodelByIDWithAWrongMethod", "expected the method GET, but got POST")
}

func TestReportsAPathParameterWithoutEncoding(t *testing.T) {
	assertReported(t, "GetSubmodelByIDWithoutEncoding",
		"expected the path parameter submodelIdentifier base64url-encoded, but got it as it is")
}

func TestReportsAnEncodedHandle(t *testing.T) {
	assertReported(t, "GetOperationAsyncStatusWithAnEncodedHandle",
		"expected the path parameter handleId as it is, but got it base64url-encoded")
}

func TestReportsAnUnknownQueryParameter(t *testing.T) {
	assertReported(t, "GetSubmodelByIDWithAnUnknownQueryParameter", "the query parameter depth is not in the OpenAPI")
}

func TestReportsAValueOutsideOfTheEnumeration(t *testing.T) {
	assertReported(t, "GetSubmodelByIDWithAnInvalidLevel",
		`query parameter level: expected one of [deep core], but got "Deep"`)
}

func TestReportsAQueryParameterWithoutEncoding(t *testing.T) {
	assertReported(t, "GenerateSerializationByIDsWithoutEncoding", "query parameter aasIds: expected")
}

func TestReportsAnUnknownMediaTypeInAccept(t *testing.T) {
	assertReported(t, "GenerateSerializationByIDsWithAnUnknownMediaType",
		"Accept gives application/aasx+xml, which is not among the media types")
}

func TestReportsAMissingBody(t *testing.T) {
	assertReported(t, "PostSubmodelWithoutABody", "the OpenAPI defines a request body, but the function sent none")
}

func TestReportsAnUnexpectedBody(t *testing.T) {
	assertReported(t, "DeleteSubmodelByIDWithABody", "the OpenAPI defines no request body, but the function sent one")
}

func TestReportsAWrongResultType(t *testing.T) {
	assertReported(t, "GetSubmodelByIDWithAWrongResultType", "but got types.IAssetAdministrationShell")
}

func TestReportsAFailureBeforeSending(t *testing.T) {
	assertReported(t, "GetSubmodelByIDWhichFailsBeforeSending",
		"the function failed before sending: failed before sending")
}

func TestReportsAFunctionWhichSendsNothing(t *testing.T) {
	assertReported(t, "GetSubmodelByIDWhichSendsNothing", "the function returned without sending a request")
}

func TestReportsAPanic(t *testing.T) {
	assertReported(t, "GetSubmodelByIDWhichPanics", "the function failed before sending: panic: unexpected")
}

func TestReportsAPathWithoutItsPrefix(t *testing.T) {
	assertReported(t, "GetAssetInformationWithoutTheShell",
		"expected the path /shells/{aasIdentifier}/asset-information, but got /asset-information")
}

func TestReportsADeviationOfAnotherOperation(t *testing.T) {
	assertReported(t, "GetOperationAsyncStatusWithTheBulkStatus", "but got asyncbulk.BulkStatus")
}

func TestReportsAnUnknownOperation(t *testing.T) {
	assertReported(t, "GetSubmodelByIDOfAnUnknownOperation", "the operation GetSubmodelByIdentifier is not in the OpenAPI")
}

func TestInfersThePrefixOfAnEndpoint(t *testing.T) {
	f := mustLoad(t)
	name := "GetAssetInformationRelativeToTheEndpoint"
	recording := f.record(f.broken[name], brokenFunctions[name])
	if recording.EndpointPrefix != "/aas" {
		t.Errorf("expected the prefix /aas, but got %q", recording.EndpointPrefix)
	}
	if errs := conformance.Check(recording, f.operations); len(errs) > 0 {
		t.Errorf("expected no errors, but got %q", errs)
	}
}

func TestReportsAPackageRelativeToDifferentEndpoints(t *testing.T) {
	f := mustLoad(t)
	var recordings []conformance.Recording
	for _, name := range []string{"GetAssetInformationRelativeToTheEndpoint", "GetSubmodelByIDWithAWrongPath"} {
		recordings = append(recordings, f.record(f.broken[name], brokenFunctions[name]))
	}
	expected := `the functions of the package are relative to different endpoints: ["" "/aas"]`
	findings := conformance.CheckDynamic(recordings, f.operations)
	if !slices.ContainsFunc(findings, func(finding conformance.Finding) bool { return finding.Message == expected }) {
		t.Errorf("expected %q, but got %v", expected, findings)
	}
}
