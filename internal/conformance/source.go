// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

// Package conformance checks the API packages of the client against the
// vendored OpenAPI of Part 2 and the conventions of docs/design.md (see "Cross-checking against the OpenAPI" there).
//
// The static check parses the sources; the dynamic check, in the package
// dynamic, calls the functions and records their requests. The package also
// generates the list of the functions for the dynamic check, the functions of
// the profiles and docs/operations.md (go generate).
package conformance

import (
	"bytes"
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/printer"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// ModulePath is the path of the module of the client.
const ModulePath = "github.com/eclipse-aascw/aas-client3.2-golang"

// ImplementsRe is the format of the line in a doc comment which states the
// implemented operation (see "Operations in the Doc Comments" in
// docs/design.md).
var ImplementsRe = regexp.MustCompile(
	`^Implements (?P<operation_id>[^\s:]+): (?P<method>GET|POST|PUT|PATCH|DELETE) (?P<path>/\S*)$`,
)

// skippedDirs are the directories which hold no API packages: the internal
// packages, the test data, and the testing client, which mirrors the client.
var skippedDirs = map[string]bool{"internal": true, "testdata": true, "testingclient": true, "docs": true}

// FindRoot gives the root of the repository, the directory of the go.mod of
// the client, searched upwards from the working directory.
func FindRoot() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		data, err := os.ReadFile(filepath.Join(dir, "go.mod"))
		if err == nil && bytes.HasPrefix(data, []byte("module "+ModulePath+"\n")) {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", errors.New("no go.mod of " + ModulePath + " above the working directory")
		}
		dir = parent
	}
}

// Implements is a parsed Implements line.
type Implements struct {
	OperationID string
	Method      string
	Path        string
}

// Param is a parameter of a function.
type Param struct {
	Name string

	// Type is the type as written in the source, such as "types.ISubmodel".
	Type string
}

// Func is an exported function of an API package.
type Func struct {
	Package *Package
	Name    string

	// Pos is where the function is declared, as file:line relative to the
	// root of the repository.
	Pos string

	// Doc are the lines of the doc comment.
	Doc []string

	// Implements are the well-formed Implements lines of the doc comment.
	Implements []Implements

	Params  []Param
	Results []string

	// OptionsType is the name of the options struct, if the last parameter
	// is a pointer to a struct of the package.
	OptionsType string

	// OptionsFields are the names of the fields of the options struct.
	OptionsFields []string
}

// QualifiedName is the name of the function with its package, such as
// "submodelrepository.GetSubmodelByID".
func (f *Func) QualifiedName() string {
	return f.Package.Name + "." + f.Name
}

// Line is a comment line which starts with Implements.
type Line struct {
	Pos  string
	Text string
}

// Package is a parsed API package.
type Package struct {
	// Name is the name of the package, such as "submodelrepository".
	Name string

	// Dir is the directory relative to the root, with slashes.
	Dir string

	// Functions are the exported functions, in the order of the sources.
	Functions []*Func

	// ImplementsLines are all the comment lines in the package which start
	// with Implements, also outside the doc comments.
	ImplementsLines []Line

	// Constants maps the exported named types of the package, which are not
	// structs or interfaces, to their first exported constant, such as
	// "Format" to "FormatJSON".
	Constants map[string]string

	// Err is set if the package can not be parsed.
	Err error
}

// ImportPath is the import path of the package.
func (p *Package) ImportPath() string {
	return ModulePath + "/" + p.Dir
}

// DiscoverPackages parses the API packages of the client under root: the
// packages whose exported functions state an operation. A package which can
// not be parsed is given with its Err set, if one of its files states an
// operation.
func DiscoverPackages(root string) ([]*Package, error) {
	var result []*Package
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !entry.IsDir() {
			return nil
		}
		name := entry.Name()
		if path != root && (skippedDirs[name] || strings.HasPrefix(name, ".") || strings.HasPrefix(name, "_")) {
			return filepath.SkipDir
		}

		files, err := filepath.Glob(filepath.Join(path, "*.go"))
		if err != nil {
			return err
		}
		sources := map[string][]byte{}
		for _, file := range files {
			if strings.HasSuffix(file, "_test.go") {
				continue
			}
			data, err := os.ReadFile(file)
			if err != nil {
				return err
			}
			relative, _ := filepath.Rel(root, file)
			sources[filepath.ToSlash(relative)] = data
		}
		if len(sources) == 0 {
			return nil
		}

		relative, _ := filepath.Rel(root, path)
		pkg := ParsePackage(filepath.ToSlash(relative), sources)
		if len(pkg.ImplementsLines) > 0 || (pkg.Err != nil && statesOperation(sources)) {
			result = append(result, pkg)
		}
		return nil
	})
	return result, err
}

func statesOperation(sources map[string][]byte) bool {
	for _, source := range sources {
		if bytes.Contains(source, []byte("// Implements ")) {
			return true
		}
	}
	return false
}

// ParsePackage parses the sources of a package in dir, by their file names.
func ParsePackage(dir string, sources map[string][]byte) *Package {
	pkg := &Package{Name: filepath.Base(dir), Dir: dir, Constants: map[string]string{}}
	fset := token.NewFileSet()

	names := sortedKeys(sources)
	var files []*ast.File
	var errs []error
	for _, name := range names {
		file, err := parser.ParseFile(fset, name, sources[name], parser.ParseComments|parser.SkipObjectResolution)
		if err != nil {
			errs = append(errs, err)
		}
		if file != nil {
			files = append(files, file)
		}
	}
	if len(errs) > 0 {
		pkg.Err = errors.Join(errs...)
	}

	position := func(pos token.Pos) string {
		p := fset.Position(pos)
		return fmt.Sprintf("%s:%d", p.Filename, p.Line)
	}
	text := func(node ast.Node) string {
		var buffer bytes.Buffer
		_ = printer.Fprint(&buffer, fset, node)
		return buffer.String()
	}

	structs := map[string][]string{}
	for _, file := range files {
		for _, group := range file.Comments {
			for _, comment := range group.List {
				for i, line := range strings.Split(comment.Text, "\n") {
					line = strings.TrimSpace(strings.TrimPrefix(strings.TrimPrefix(line, "//"), "/*"))
					if strings.HasPrefix(line, "Implements") {
						pos := fset.Position(comment.Pos())
						pkg.ImplementsLines = append(pkg.ImplementsLines, Line{
							Pos: fmt.Sprintf("%s:%d", pos.Filename, pos.Line+i), Text: line,
						})
					}
				}
			}
		}

		for _, decl := range file.Decls {
			gen, ok := decl.(*ast.GenDecl)
			if !ok {
				continue
			}
			for _, spec := range gen.Specs {
				switch spec := spec.(type) {
				case *ast.TypeSpec:
					if s, ok := spec.Type.(*ast.StructType); ok {
						var fields []string
						for _, field := range s.Fields.List {
							for _, name := range field.Names {
								fields = append(fields, name.Name)
							}
							if len(field.Names) == 0 {
								fields = append(fields, text(field.Type))
							}
						}
						structs[spec.Name.Name] = fields
					}
				case *ast.ValueSpec:
					if gen.Tok != token.CONST || spec.Type == nil {
						continue
					}
					typeName, ok := spec.Type.(*ast.Ident)
					if !ok || !ast.IsExported(typeName.Name) {
						continue
					}
					if _, seen := pkg.Constants[typeName.Name]; seen {
						continue
					}
					for _, name := range spec.Names {
						if ast.IsExported(name.Name) {
							pkg.Constants[typeName.Name] = name.Name
							break
						}
					}
				}
			}
		}
	}

	for _, file := range files {
		for _, decl := range file.Decls {
			declaration, ok := decl.(*ast.FuncDecl)
			if !ok || declaration.Recv != nil || !declaration.Name.IsExported() {
				continue
			}
			function := &Func{Package: pkg, Name: declaration.Name.Name, Pos: position(declaration.Pos())}
			if declaration.Doc != nil {
				function.Doc = strings.Split(strings.TrimRight(declaration.Doc.Text(), "\n"), "\n")
			}
			for _, line := range function.Doc {
				if match := ImplementsRe.FindStringSubmatch(line); match != nil {
					function.Implements = append(function.Implements, Implements{
						OperationID: match[1], Method: match[2], Path: match[3],
					})
				}
			}
			for _, field := range declaration.Type.Params.List {
				names := field.Names
				if len(names) == 0 {
					names = []*ast.Ident{{Name: "_"}}
				}
				for _, name := range names {
					function.Params = append(function.Params, Param{Name: name.Name, Type: text(field.Type)})
				}
			}
			if declaration.Type.Results != nil {
				for _, field := range declaration.Type.Results.List {
					count := max(len(field.Names), 1)
					for range count {
						function.Results = append(function.Results, text(field.Type))
					}
				}
			}
			if n := len(function.Params); n > 0 {
				last := function.Params[n-1].Type
				if strings.HasPrefix(last, "*") {
					if fields, ok := structs[last[1:]]; ok {
						function.OptionsType = last[1:]
						function.OptionsFields = fields
					}
				}
			}
			pkg.Functions = append(pkg.Functions, function)
		}
	}
	return pkg
}
