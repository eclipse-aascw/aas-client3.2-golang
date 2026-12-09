// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package generator

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/eclipse-aascw/aas-client3.2-golang/internal/conformance"
)

func root(t *testing.T) string {
	t.Helper()
	root, err := conformance.FindRoot()
	if err != nil {
		t.Fatal(err)
	}
	return root
}

// TestTheGeneratedPackagesAreUpToDate checks the packages of the concurrent
// testing client, and their tests, against the generator.
func TestTheGeneratedPackagesAreUpToDate(t *testing.T) {
	root := root(t)
	files, err := Generate(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 24 {
		t.Errorf("expected 12 generated packages with a test each, but got %d files", len(files))
	}
	for path, want := range files {
		got, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(path)))
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(got, want) {
			t.Errorf("%s is out of date; run go generate ./testingclient/concurrent", path)
		}
	}
}

// copyPackage copies the client package dir under root into a new root.
func copyPackage(t *testing.T, root string, dir string) string {
	t.Helper()
	copied := t.TempDir()
	if err := os.CopyFS(filepath.Join(copied, dir), os.DirFS(filepath.Join(root, dir))); err != nil {
		t.Fatal(err)
	}
	return copied
}

func TestAnUnclassifiedWriteOfATrackedPackageFails(t *testing.T) {
	copied := copyPackage(t, root(t), "conceptdescriptionrepository")
	extra := `package conceptdescriptionrepository

import (
	"context"

	"github.com/eclipse-aascw/aas-client3.2-golang/client"
)

// RenameConceptDescriptionByID renames the concept description.
//
// Implements RenameConceptDescriptionById: PATCH /concept-descriptions/{cdIdentifier}/name
func RenameConceptDescriptionByID(ctx context.Context, server client.Server, cdIdentifier string) error {
	return nil
}

// QueryConceptDescriptionNames gives the names of the concept descriptions.
//
// Implements QueryConceptDescriptionNames: POST /query/concept-description-names
func QueryConceptDescriptionNames(ctx context.Context, server client.Server) error {
	return nil
}
`
	path := filepath.Join(copied, "conceptdescriptionrepository", "rename.go")
	if err := os.WriteFile(path, []byte(extra), 0o644); err != nil {
		t.Fatal(err)
	}
	_, _, err := generatePackage(copied, "conceptdescriptionrepository")
	if err == nil || !strings.Contains(err.Error(), "the write operations RenameConceptDescriptionByID of the tracked package") {
		t.Fatalf("expected the unclassified write to fail the generation, but got: %v", err)
	}
}

func TestAWriteOfAnUntrackedPackageNeedsNoClassification(t *testing.T) {
	if _, _, err := generatePackage(copyPackage(t, root(t), "discovery"), "discovery"); err != nil {
		t.Fatal(err)
	}
}

func TestPutSubmodelByIDThroughTheShellStopsTrackingTheShell(t *testing.T) {
	code, _, err := generatePackage(root(t), "aasrepository")
	if err != nil {
		t.Fatal(err)
	}
	text := string(code)
	start := strings.Index(text, "func PutSubmodelByID(")
	end := strings.Index(text[start:], "\n}\n")
	if start < 0 || !strings.Contains(text[start:start+end], "tracking.Untrack(server, key(server, aasIdentifier))") {
		t.Fatal("expected PutSubmodelByID to stop tracking the shell")
	}
}

func TestWritesThroughTheShellStopTrackingTheSubmodel(t *testing.T) {
	code, _, err := generatePackage(root(t), "aasrepository")
	if err != nil {
		t.Fatal(err)
	}
	text := string(code)
	const untrack = `tracking.Untrack(server, history.Key{Kind: "submodel", BaseURL: server.BaseURL, ID: submodelIdentifier})`
	for _, name := range []string{"PutSubmodelByID", "DeleteSubmodelElementByPath", "PutFileByPath"} {
		start := strings.Index(text, "func "+name+"(")
		if start < 0 {
			t.Fatalf("expected a function %s", name)
		}
		end := strings.Index(text[start:], "\n}\n")
		if !strings.Contains(text[start:start+end], untrack) {
			t.Fatalf("expected %s to stop tracking the submodel", name)
		}
	}

	// NOTE: The reads through the shell change nothing.
	start := strings.Index(text, "func GetSubmodelByID(")
	end := strings.Index(text[start:], "\n}\n")
	if strings.Contains(text[start:start+end], "tracking.Untrack") {
		t.Fatal("expected GetSubmodelByID to keep the tracking")
	}
}
