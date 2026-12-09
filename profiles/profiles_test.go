// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package profiles

import (
	"bytes"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sync"
	"testing"

	"github.com/eclipse-aascw/aas-client3.2-golang/internal/conformance"
)

// The profiles are tested against their normative OpenAPI documents of
// Part 2, copied in testdata/openapi/profiles. Their operations are matched
// with those of the entire API collection by the methods and the paths, since
// the documents of the profiles re-use some operation IDs for other paths
// (for example, GetSubmodelById for /aas/submodels/{submodelIdentifier}).

type fixture struct {
	root       string
	operations map[string]*conformance.Operation
	packages   []*conformance.Package
	profiles   []conformance.Profile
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
	profiles, err := conformance.LoadProfiles(root, operations)
	if err != nil {
		return nil, err
	}
	return &fixture{root: root, operations: operations, packages: packages, profiles: profiles}, nil
})

func mustLoad(t *testing.T) *fixture {
	t.Helper()
	f, err := load()
	if err != nil {
		t.Fatal(err)
	}
	return f
}

func TestTheProfilesOfTheSpecification(t *testing.T) {
	f := mustLoad(t)
	if len(f.profiles) != 34 {
		t.Errorf("expected 34 profiles, but got %d", len(f.profiles))
	}
	var identifiers []string
	for _, profile := range f.profiles {
		identifiers = append(identifiers, profile.Identifier)
	}
	slices.Sort(identifiers)
	if got := slices.Sorted(maps.Keys(functions)); !slices.Equal(identifiers, got) {
		t.Errorf("expected the profiles %v, but got %v", identifiers, got)
	}
}

func TestTheDocumentsOfTheProfiles(t *testing.T) {
	for _, profile := range mustLoad(t).profiles {
		t.Run(profile.Document, func(t *testing.T) {
			if profile.DocumentIdentifier != profile.Identifier {
				t.Errorf("expected the identifier %s, but the document gives %s",
					profile.Identifier, profile.DocumentIdentifier)
			}
			version := regexp.MustCompile(`^V3\.2\.[0-9]+_SSP-` + profile.Number + `$`)
			if !version.MatchString(profile.Version) {
				t.Errorf("unexpected version %q", profile.Version)
			}
		})
	}
}

// TestTheFunctionsOfEachProfile checks that every operation of a profile is
// implemented, and that the profile lists exactly the functions which
// implement them.
func TestTheFunctionsOfEachProfile(t *testing.T) {
	f := mustLoad(t)
	implementers := map[string][]string{}
	for _, pkg := range f.packages {
		for _, function := range pkg.Functions {
			for _, implements := range function.Implements {
				implementers[implements.OperationID] = append(implementers[implements.OperationID], function.QualifiedName())
			}
		}
	}

	for _, profile := range f.profiles {
		t.Run(profile.Constant(), func(t *testing.T) {
			var expected []string
			for _, id := range profile.OperationIDs {
				if len(implementers[id]) == 0 {
					t.Errorf("no function implements the operation %s", id)
				}
				expected = append(expected, implementers[id]...)
			}
			slices.Sort(expected)
			expected = slices.Compact(expected)
			if got := functions[profile.Identifier]; !slices.Equal(expected, got) {
				t.Errorf("expected the functions\n  %v\nbut got\n  %v", expected, got)
			}
		})
	}
}

func TestTheFileIsUpToDate(t *testing.T) {
	f := mustLoad(t)
	expected, err := conformance.GenerateProfiles(f.root, f.packages, f.operations)
	if err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(filepath.Join(f.root, conformance.ProfilesPath))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(expected, got) {
		t.Errorf("%s is out of date; run go generate ./internal/conformance", conformance.ProfilesPath)
	}
}

func TestFunctionsOfIgnoresTheUnknownProfiles(t *testing.T) {
	got := FunctionsOf([]string{
		SubmodelRepositoryServiceSpecificationSSP002,
		"https://basyx.org/aas/API/3/2/SubmodelRepositoryServiceSpecification/SSP-001",
		"https://admin-shell.io/aas/API/3/1/SubmodelRepositoryServiceSpecification/SSP-001",
	})
	if len(got) != len(functions[SubmodelRepositoryServiceSpecificationSSP002]) {
		t.Errorf("expected only the functions of the read profile, but got %v", got)
	}
	for name, expected := range map[string]bool{
		"submodelrepository.GetSubmodelByID":     true,
		"submodelrepository.PutSubmodelByID":     false,
		"description.GetSelfDescription":         true,
		"description.GetSelfDescriptionProfiles": true,
	} {
		if got[name] != expected {
			t.Errorf("%s: expected %v", name, expected)
		}
	}
}

func TestFunctionsOfUnitesTheProfiles(t *testing.T) {
	got := FunctionsOf([]string{SubmodelRepositoryServiceSpecificationSSP002, SubmodelRepositoryServiceSpecificationSSP005})
	for _, name := range []string{
		"submodelrepository.GetSubmodelByID", "submodelrepository.QuerySubmodels", "submodelrepository.QuerySubmodelIDs",
	} {
		if !got[name] {
			t.Errorf("expected %s", name)
		}
	}
}
