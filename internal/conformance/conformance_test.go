// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package conformance_test

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/eclipse-aascw/aas-client3.2-golang/internal/conformance"
)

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
	return &fixture{root: root, operations: operations, packages: packages}, nil
})

type fixture struct {
	root       string
	operations map[string]*conformance.Operation
	packages   []*conformance.Package
}

func mustLoad(t *testing.T) *fixture {
	t.Helper()
	f, err := load()
	if err != nil {
		t.Fatal(err)
	}
	return f
}

func TestEveryYAMLHasItsJSON(t *testing.T) {
	f := mustLoad(t)
	var yamls []string
	err := filepath.WalkDir(filepath.Join(f.root, conformance.OpenAPIDir), func(path string, _ os.DirEntry, err error) error {
		if err == nil && strings.HasSuffix(path, ".yaml") {
			yamls = append(yamls, path)
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(yamls) != 36 {
		t.Errorf("expected 36 OpenAPI documents, but found %d", len(yamls))
	}
	for _, path := range yamls {
		if _, err := os.Stat(strings.TrimSuffix(path, ".yaml") + ".json"); err != nil {
			t.Errorf("%s has no JSON counterpart; run _dev_scripts/openapi_to_json.py: %v", path, err)
		}
	}
}

func TestTheOpenAPI(t *testing.T) {
	f := mustLoad(t)
	if len(f.operations) != 235 {
		t.Errorf("expected 235 operations, but got %d", len(f.operations))
	}

	// Every API group is assigned to a package, and no two operations of
	// a package get the same name.
	seen := map[string]string{}
	for _, operation := range f.operations {
		pkg, ok := conformance.PackagesByTag[operation.Tag]
		if !ok {
			t.Errorf("%s: the API %q is not assigned to a package", operation.ID, operation.Tag)
			continue
		}
		name := pkg + "." + conformance.FunctionName(operation.ID)
		if other, ok := seen[name]; ok {
			t.Errorf("%s and %s both give the name %s", other, operation.ID, name)
		}
		seen[name] = operation.ID
	}
}

func TestNamingConventions(t *testing.T) {
	for operationID, expected := range map[string]string{
		"GetSubmodelElementByPath_SubmodelRepo":        "GetSubmodelElementByPath",
		"GetSubmodelById-ValueOnly":                    "GetSubmodelByIDValueOnly",
		"GetAllAASXPackageIds":                         "GetAllAASXPackageIDs",
		"PatchSubmodeByIdMetadata_AAS":                 "PatchSubmodeByIDMetadata",
		"InvokeOperationAsync_SubmodelRepository":      "InvokeOperationAsync",
		"GetAllSubmodelReferences_AasRepository":       "GetAllSubmodelReferences",
		"GetAllAssetAdministrationShellIdsByAssetLink": "GetAllAssetAdministrationShellIDsByAssetLink",
		"GetAASXByPackageId":                           "GetAASXByPackageID",
		"GenerateSerializationByIds":                   "GenerateSerializationByIDs",
		"GetSelfDescription":                           "GetSelfDescription",
	} {
		if got := conformance.FunctionName(operationID); got != expected {
			t.Errorf("FunctionName(%q): expected %q, but got %q", operationID, expected, got)
		}
	}
	for name, expected := range map[string]string{
		"semanticId": "SemanticID", "idShort": "IDShort", "assetIds": "AssetIDs",
		"createdFrom": "CreatedFrom", "fileName": "FileName", "aasIds": "AASIDs",
	} {
		if got := conformance.GoName(name); got != expected {
			t.Errorf("GoName(%q): expected %q, but got %q", name, expected, got)
		}
	}
	for name, expected := range map[string]string{
		"aasIdentifier": "aasIdentifier", "idShortPath": "idShortPath", "cdIdentifier": "cdIdentifier",
		"packageId": "packageID", "handleId": "handleID",
	} {
		if got := conformance.GoParameterName(name); got != expected {
			t.Errorf("GoParameterName(%q): expected %q, but got %q", name, expected, got)
		}
	}
	for _, c := range []struct {
		name, canonical string
		expected        bool
	}{
		{"QuerySubmodelIDs", "QuerySubmodels", true},
		{"GetSelfDescriptionProfiles", "GetSelfDescription", true},
		{"QuerySubmodels", "QuerySubmodels", false},
		{"QuerySubmodelsX", "QuerySubmodels", false},
		{"GetSelfDescriptions", "GetSelfDescription", false},
	} {
		if got := conformance.IsVariantName(c.name, c.canonical); got != c.expected {
			t.Errorf("IsVariantName(%q, %q): expected %v", c.name, c.canonical, c.expected)
		}
	}
}

// TestStatic checks the API packages without running them, by package.
func TestStatic(t *testing.T) {
	f := mustLoad(t)
	byPackage := conformance.ByPackage(conformance.CheckStatic(f.packages, f.operations))
	for _, pkg := range f.packages {
		t.Run(pkg.Name, func(t *testing.T) {
			for _, finding := range byPackage[pkg.Name] {
				t.Error(finding)
			}
		})
	}
	for name, findings := range byPackage {
		if !slices.ContainsFunc(f.packages, func(p *conformance.Package) bool { return p.Name == name }) {
			for _, finding := range findings {
				t.Error(finding)
			}
		}
	}
}

// TestEveryOperationIsImplemented lists the operations which no function
// implements, by the packages which should implement them.
func TestEveryOperationIsImplemented(t *testing.T) {
	f := mustLoad(t)
	missing := map[string][]string{}
	for _, operation := range conformance.MissingOperations(f.packages, f.operations) {
		pkg := conformance.PackagesByTag[operation.Tag]
		missing[pkg] = append(missing[pkg], operation.ID+": "+operation.Method+" "+operation.Path)
	}
	for _, pkg := range slices.Sorted(func(yield func(string) bool) {
		for name := range missing {
			if !yield(name) {
				return
			}
		}
	}) {
		t.Run(pkg, func(t *testing.T) {
			t.Errorf("%d operation(s) not implemented:\n  %s", len(missing[pkg]), strings.Join(missing[pkg], "\n  "))
		})
	}
}

// TestTheGeneratedFilesAreUpToDate checks the list of the functions of the
// dynamic part and the index of the operations; the profiles test their own.
func TestTheGeneratedFilesAreUpToDate(t *testing.T) {
	f := mustLoad(t)
	files, err := conformance.Generate(f.root, f.packages, f.operations)
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{conformance.FunctionListPath, conformance.OperationsIndexPath} {
		got, err := os.ReadFile(filepath.Join(f.root, filepath.FromSlash(path)))
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(files[path], got) {
			t.Errorf("%s is out of date; run go generate ./internal/conformance", path)
		}
	}
}
