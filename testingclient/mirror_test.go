// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package testingclient_test

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/parser"
	"go/printer"
	"go/token"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/eclipse-aascw/aas-client3.2-golang/internal/conformance"
)

// declarations are the exported functions and the other exported names of
// a package.
type declarations struct {
	functions map[string]*ast.FuncDecl
	names     map[string]bool
}

func parsePackage(t *testing.T, dir string) declarations {
	t.Helper()

	result := declarations{functions: map[string]*ast.FuncDecl{}, names: map[string]bool{}}
	paths, err := filepath.Glob(filepath.Join(dir, "*.go"))
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range paths {
		if strings.HasSuffix(path, "_test.go") {
			continue
		}
		file, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.ParseComments)
		if err != nil {
			t.Fatal(err)
		}
		for _, decl := range file.Decls {
			switch decl := decl.(type) {
			case *ast.FuncDecl:
				if decl.Recv == nil && decl.Name.IsExported() {
					result.functions[decl.Name.Name] = decl
				}
			case *ast.GenDecl:
				for _, spec := range decl.Specs {
					switch spec := spec.(type) {
					case *ast.TypeSpec:
						result.names[spec.Name.Name] = spec.Name.IsExported()
					case *ast.ValueSpec:
						for _, name := range spec.Names {
							result.names[name.Name] = name.IsExported()
						}
					}
				}
			}
		}
	}
	return result
}

func render(t *testing.T, node any) string {
	t.Helper()
	var buffer bytes.Buffer
	if err := printer.Fprint(&buffer, token.NewFileSet(), node); err != nil {
		t.Fatal(err)
	}
	return buffer.String()
}

// repositoryRoot is the root of the module, the parent of this package.
func repositoryRoot(t *testing.T) string {
	t.Helper()
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	return filepath.Dir(wd)
}

// TestEveryFunctionIsMirrored checks that every API package of the client
// (as the conformance check discovers them: the packages whose functions
// state an operation) has a mirror with every exported function of the
// client with the same signature and doc comment, that every function goes
// through check.Begin with its own name, and that the exported types and
// constants are there as well.
func TestEveryFunctionIsMirrored(t *testing.T) {
	root := repositoryRoot(t)
	packages, err := conformance.DiscoverPackages(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(packages) == 0 {
		t.Fatal("expected to discover the API packages of the client, but found none")
	}

	for _, discovered := range packages {
		pkg := discovered.Name
		t.Run(discovered.Dir, func(t *testing.T) {
			original := parsePackage(t, filepath.Join(root, filepath.FromSlash(discovered.Dir)))
			mirror := parsePackage(t, filepath.Join(root, "testingclient", filepath.FromSlash(discovered.Dir)))

			if got, want := slices.Sorted(maps.Keys(mirror.functions)),
				slices.Sorted(maps.Keys(original.functions)); !slices.Equal(got, want) {
				t.Fatalf("the exported functions differ:\nmirror: %v\nclient: %v", got, want)
			}

			for name, want := range original.functions {
				got := mirror.functions[name]
				if render(t, got.Type) != render(t, want.Type) {
					t.Errorf("%s: the signature differs:\n%s\n%s", name, render(t, got.Type), render(t, want.Type))
				}
				if got.Doc.Text() != want.Doc.Text() {
					t.Errorf("%s: the doc comment differs", name)
				}

				begin := fmt.Sprintf(`check.Begin(ctx, server, "%s.%s")`, pkg, name)
				if len(got.Body.List) == 0 || !strings.Contains(render(t, got.Body.List[0]), begin) {
					t.Errorf("%s: expected the function to start with %s", name, begin)
				}
			}

			for name, exported := range original.names {
				if exported && !mirror.names[name] {
					t.Errorf("the exported name %s of the client is missing", name)
				}
			}
		})
	}
}

// TestEverySequentialFunctionIsMirrored checks that every API package of the
// client has a mirror in testingclient/sequential with every exported
// function of the client with the same signature, whose doc comment starts
// with the one of the client, and with the exported types and constants.
func TestEverySequentialFunctionIsMirrored(t *testing.T) {
	checkVariantMirrors(t, "sequential")
}

// TestEveryConcurrentFunctionIsMirrored checks the same as
// TestEverySequentialFunctionIsMirrored for testingclient/concurrent.
func TestEveryConcurrentFunctionIsMirrored(t *testing.T) {
	checkVariantMirrors(t, "concurrent")
}

// checkVariantMirrors checks that every API package of the client has
// a mirror in testingclient/<variant> with every exported function of the
// client with the same signature, whose doc comment starts with the one of
// the client, and with the exported types and constants.
func checkVariantMirrors(t *testing.T, variant string) {
	root := repositoryRoot(t)
	packages, err := conformance.DiscoverPackages(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(packages) == 0 {
		t.Fatal("expected to discover the API packages of the client, but found none")
	}

	for _, discovered := range packages {
		t.Run(discovered.Dir, func(t *testing.T) {
			original := parsePackage(t, filepath.Join(root, filepath.FromSlash(discovered.Dir)))
			mirror := parsePackage(t, filepath.Join(root, "testingclient", variant, filepath.FromSlash(discovered.Dir)))

			if got, want := slices.Sorted(maps.Keys(mirror.functions)),
				slices.Sorted(maps.Keys(original.functions)); !slices.Equal(got, want) {
				t.Fatalf("the exported functions differ:\nmirror: %v\nclient: %v", got, want)
			}

			for name, want := range original.functions {
				got := mirror.functions[name]
				if render(t, got.Type) != render(t, want.Type) {
					t.Errorf("%s: the signature differs:\n%s\n%s", name, render(t, got.Type), render(t, want.Type))
				}
				if !strings.HasPrefix(got.Doc.Text(), want.Doc.Text()) {
					t.Errorf("%s: the doc comment does not start with the one of the client", name)
				}
			}

			for name, exported := range original.names {
				if exported && !mirror.names[name] {
					t.Errorf("the exported name %s of the client is missing", name)
				}
			}
		})
	}
}
