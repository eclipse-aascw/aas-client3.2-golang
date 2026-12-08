// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

// Package generator generates the packages of the concurrent testing client
// (testingclient/concurrent/<dir>) from the API packages of the client.
//
// Every exported function of the client gets a function with the same doc
// comment and signature, which calls the testing client, and every other
// exported name an alias. The functions are the same as in the testing
// client, except for the resources which the history tracks (see [tracked]):
//
//   - the writes of a whole resource are recorded in the history,
//   - the reads of a resource by its identifier are checked against the
//     history, and
//   - the writes which change a resource only in part stop tracking it.
//
// Every write operation (POST, PUT, PATCH or DELETE) of a tracked package
// must be classified, or else the generation fails: as one of the above, as
// a query, or as a write which does not change the tracked resource (see
// [resource]). An unclassified write would leave a resource tracked which the
// write changes, and the next read of it would be reported as a violation.
//
// For every package, the generator also writes a test which calls every
// function, and checks that it calls the testing client.
//
// Run it after changing the functions of the client:
//
//	go generate ./testingclient/concurrent
//
// A unit test of testingclient/concurrent checks that the packages are up to
// date. It is the counterpart of dev_scripts/generate_concurrent_testing_client.py
// of aas-client3.2-python.
package generator

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"maps"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/eclipse-aascw/aas-client3.2-golang/internal/conformance"
)

// write is a write of a whole resource: the expression of its identifier,
// and the written instance, or "nil" for a deletion.
type write struct{ identifier, instance string }

// read is a read of a resource by its identifier: the expression of the
// identifier, the expression which gives the representation of the read
// (nil if the read is not checked), and a note for the doc comment.
type read struct{ identifier, represent, note string }

// bulk is a bulk operation: the parameter with the resources, and whether
// they are identifiables or identifiers.
type bulk struct {
	collection    string
	identifiables bool
}

// resource is the resource which the history tracks in a package, and how
// the operations relate to it.
type resource struct {
	kind   string
	writes map[string]write
	reads  map[string]read

	// untrackAllOthers is the parameter with the identifier, if all the
	// other operations which change the server change a resource in part.
	untrackAllOthers string

	untrack map[string]string
	bulk    map[string]bulk

	// submodelThroughShell are the prefixes of the paths of the writes which
	// change a submodel through the shell. The package submodelrepository
	// tracks the submodel, and serves it at the same base URL in an AAS
	// environment, so these writes stop checking the reads of the submodel.
	submodelThroughShell []string
}

// representation is the representation of a read without options.
const representation = "tracking.Representation(nil, nil)"

// tracked are the resources tracked per package, as in aas-client3.2-python.
var tracked = map[string]resource{
	"submodelrepository": {
		kind: "submodel",
		writes: map[string]write{
			"PostSubmodel":       {"tracking.ID(submodel)", "submodel"},
			"PutSubmodelByID":    {"submodelIdentifier", "submodel"},
			"DeleteSubmodelByID": {"submodelIdentifier", "nil"},
		},
		reads: map[string]read{
			"GetSubmodelByID": {
				"submodelIdentifier",
				"tracking.Representation(check.Options(options).Level, check.Options(options).Extent)",
				"A read with a level other than Deep is not checked, since it does not compare with the writes.",
			},
		},
		untrackAllOthers: "submodelIdentifier",
	},
	"aasrepository": {
		kind: "shell",
		writes: map[string]write{
			"PostAssetAdministrationShell":       {"tracking.ID(assetAdministrationShell)", "assetAdministrationShell"},
			"PutAssetAdministrationShellByID":    {"aasIdentifier", "assetAdministrationShell"},
			"DeleteAssetAdministrationShellByID": {"aasIdentifier", "nil"},
		},
		reads: map[string]read{
			"GetAssetAdministrationShellByID": {"aasIdentifier", representation, ""},
		},
		untrack: map[string]string{
			"PutAssetInformation":     "aasIdentifier",
			"PostSubmodelReference":   "aasIdentifier",
			"DeleteSubmodelReference": "aasIdentifier",
			"PutThumbnail":            "aasIdentifier",
			"DeleteThumbnail":         "aasIdentifier",
			"PutSubmodelByID":         "aasIdentifier",
			"DeleteSubmodelByID":      "aasIdentifier",
		},
		submodelThroughShell: []string{"/shells/{aasIdentifier}/submodels/{submodelIdentifier}"},
	},
	"conceptdescriptionrepository": {
		kind: "concept description",
		writes: map[string]write{
			"PostConceptDescription":       {"tracking.ID(conceptDescription)", "conceptDescription"},
			"PutConceptDescriptionByID":    {"cdIdentifier", "conceptDescription"},
			"DeleteConceptDescriptionByID": {"cdIdentifier", "nil"},
		},
		reads: map[string]read{
			"GetConceptDescriptionByID": {"cdIdentifier", representation, ""},
		},
	},
	"aasregistry": {
		kind: "shell descriptor",
		writes: map[string]write{
			"PostAssetAdministrationShellDescriptor": {
				"tracking.ID(assetAdministrationShellDescriptor)", "assetAdministrationShellDescriptor",
			},
			"PutAssetAdministrationShellDescriptorByID":    {"aasIdentifier", "assetAdministrationShellDescriptor"},
			"DeleteAssetAdministrationShellDescriptorByID": {"aasIdentifier", "nil"},
		},
		reads: map[string]read{
			"GetAssetAdministrationShellDescriptorByID": {"aasIdentifier", representation, ""},
		},
		untrack: map[string]string{
			"PostSubmodelDescriptorThroughSuperpath":       "aasIdentifier",
			"PutSubmodelDescriptorByIDThroughSuperpath":    "aasIdentifier",
			"DeleteSubmodelDescriptorByIDThroughSuperpath": "aasIdentifier",
		},
		bulk: map[string]bulk{
			"BulkPostAssetAdministrationShellDescriptor":       {"assetAdministrationShellDescriptors", true},
			"BulkPutAssetAdministrationShellDescriptorByID":    {"assetAdministrationShellDescriptors", true},
			"BulkDeleteAssetAdministrationShellDescriptorByID": {"aasIdentifiers", false},
		},
	},
	"submodelregistry": {
		kind: "submodel descriptor",
		writes: map[string]write{
			"PostSubmodelDescriptor":       {"tracking.ID(submodelDescriptor)", "submodelDescriptor"},
			"PutSubmodelDescriptorByID":    {"submodelIdentifier", "submodelDescriptor"},
			"DeleteSubmodelDescriptorByID": {"submodelIdentifier", "nil"},
		},
		reads: map[string]read{
			"GetSubmodelDescriptorByID": {"submodelIdentifier", representation, ""},
		},
		bulk: map[string]bulk{
			"BulkPostSubmodel":                  {"submodelDescriptors", true},
			"BulkPutSubmodelDescriptorsByID":    {"submodelDescriptors", true},
			"BulkDeleteSubmodelDescriptorsByID": {"submodelIdentifiers", false},
		},
	},
}

// implementsPattern matches the line of the doc comment which tells the
// implemented operation, with its method and path.
var implementsPattern = regexp.MustCompile(`(?m)^// Implements [^:]+: ([A-Z]+) (\S+)$`)

// isWrite checks that the method changes the server.
func isWrite(method string) bool {
	return slices.Contains([]string{"POST", "PUT", "PATCH", "DELETE"}, method)
}

// queryPrefix is the prefix of the paths of the queries, which Part 2 sends
// with POST, but which change nothing.
const queryPrefix = "/query/"

const historyPath = conformance.ModulePath + "/testingclient/concurrent/history"

const generatedNote = "Code generated by go generate ./testingclient/concurrent; DO NOT EDIT."

// REUSE-IgnoreStart
const header = "// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS\n" +
	"//\n" +
	"// SPDX-License-Identifier: MIT\n\n" +
	"// " + generatedNote + "\n\n"

// REUSE-IgnoreEnd

// PathOf gives the path of the generated file of the client package in dir,
// relative to the root of the repository.
func PathOf(dir string) string {
	return path.Join("testingclient/concurrent", dir, path.Base(dir)+".go")
}

// TestPathOf gives the path of the generated test of the client package in
// dir, relative to the root of the repository.
func TestPathOf(dir string) string {
	return path.Join("testingclient/concurrent", dir, "forward_test.go")
}

// Generate gives the contents of the generated files by their paths
// relative to root.
func Generate(root string) (map[string][]byte, error) {
	packages, err := conformance.DiscoverPackages(root)
	if err != nil {
		return nil, err
	}
	result := map[string][]byte{}
	seen := map[string]bool{}
	for _, pkg := range packages {
		if pkg.Err != nil {
			return nil, pkg.Err
		}
		seen[pkg.Name] = true
		code, test, err := generatePackage(root, pkg.Dir)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", pkg.Dir, err)
		}
		result[PathOf(pkg.Dir)] = code
		result[TestPathOf(pkg.Dir)] = test
	}
	for name := range tracked {
		if !seen[name] {
			return nil, fmt.Errorf("the tracked package %s is not an API package of the client", name)
		}
	}
	return result, nil
}

// WriteGenerated writes the generated files under root.
func WriteGenerated(root string) error {
	files, err := Generate(root)
	if err != nil {
		return err
	}
	for relative, code := range files {
		target := filepath.Join(root, filepath.FromSlash(relative))
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(target, code, 0o644); err != nil {
			return err
		}
	}
	return nil
}

// generator holds the state of the generation of one package.
type generator struct {
	pkg      string
	config   *resource
	used     map[string]bool // functions of the table which were generated
	imports  map[string]string
	packages []string // package doc comments of the client
	decls    bytes.Buffer

	unclassified []string // write operations of a tracked package without a classification
	calls        []string // the calls of the functions for the test, by their names
}

func generatePackage(root string, dir string) (code []byte, test []byte, err error) {
	g := &generator{pkg: path.Base(dir), used: map[string]bool{}, imports: map[string]string{}}
	if config, ok := tracked[g.pkg]; ok {
		g.config = &config
	}

	paths, err := filepath.Glob(filepath.Join(root, filepath.FromSlash(dir), "*.go"))
	if err != nil {
		return nil, nil, err
	}
	slices.Sort(paths)
	for _, p := range paths {
		if strings.HasSuffix(p, "_test.go") {
			continue
		}
		if err := g.file(p); err != nil {
			return nil, nil, err
		}
	}
	if len(g.unclassified) > 0 {
		return nil, nil, fmt.Errorf("the write operations %s of the tracked package %s are not classified; "+
			"add them to the table tracked of the generator", strings.Join(g.unclassified, ", "), g.pkg)
	}

	if g.config != nil {
		var names []string
		names = slices.AppendSeq(names, maps.Keys(g.config.writes))
		names = slices.AppendSeq(names, maps.Keys(g.config.reads))
		names = slices.AppendSeq(names, maps.Keys(g.config.untrack))
		names = slices.AppendSeq(names, maps.Keys(g.config.bulk))
		for _, name := range names {
			if !g.used[name] {
				return nil, nil, fmt.Errorf("the tracked function %s is missing", name)
			}
		}
	}

	if code, err = g.render(dir); err != nil {
		return nil, nil, err
	}
	if test, err = g.renderTest(); err != nil {
		return nil, nil, err
	}
	return code, test, nil
}

// source is a parsed file of the client.
type source struct {
	fset    *token.FileSet
	file    *ast.File
	data    []byte
	imports map[string]string // by the name in the file
}

func (s *source) text(from token.Pos, to token.Pos) string {
	return string(s.data[s.fset.Position(from).Offset:s.fset.Position(to).Offset])
}

// doc gives the doc comment as in the source, with a trailing newline, or ""
// if there is none.
func (s *source) doc(group *ast.CommentGroup) string {
	if group == nil {
		return ""
	}
	return s.text(group.Pos(), group.End()) + "\n"
}

func (g *generator) file(p string) error {
	data, err := os.ReadFile(p)
	if err != nil {
		return err
	}
	s := &source{fset: token.NewFileSet(), data: data, imports: map[string]string{}}
	s.file, err = parser.ParseFile(s.fset, p, data, parser.ParseComments|parser.SkipObjectResolution)
	if err != nil {
		return err
	}
	for _, spec := range s.file.Imports {
		importPath, _ := strconv.Unquote(spec.Path.Value)
		name := path.Base(importPath)
		if spec.Name != nil {
			name = spec.Name.Name
		}
		s.imports[name] = importPath
	}
	if s.file.Doc != nil {
		g.packages = append(g.packages, s.file.Doc.Text())
	}

	for _, decl := range s.file.Decls {
		switch decl := decl.(type) {
		case *ast.FuncDecl:
			if decl.Recv == nil && decl.Name.IsExported() {
				if err := g.function(s, decl); err != nil {
					return err
				}
			}
		case *ast.GenDecl:
			if err := g.alias(s, decl); err != nil {
				return err
			}
		}
	}
	return nil
}

// alias aliases the exported types and constants of the client.
func (g *generator) alias(s *source, decl *ast.GenDecl) error {
	var lines []string
	for _, spec := range decl.Specs {
		switch spec := spec.(type) {
		case *ast.TypeSpec:
			if !spec.Name.IsExported() {
				continue
			}
			doc := spec.Doc
			if doc == nil && len(decl.Specs) == 1 {
				doc = decl.Doc
			}
			fmt.Fprintf(&g.decls, "%stype %s = base.%s\n\n", s.doc(doc), spec.Name.Name, spec.Name.Name)
		case *ast.ValueSpec:
			for _, name := range spec.Names {
				if !name.IsExported() {
					continue
				}
				if decl.Tok != token.CONST {
					return fmt.Errorf("the exported variable %s can not be aliased", name.Name)
				}
				lines = append(lines, fmt.Sprintf("%s%s = base.%s\n", s.doc(spec.Doc), name.Name, name.Name))
			}
		}
	}
	if len(lines) > 0 {
		fmt.Fprintf(&g.decls, "%sconst (\n%s)\n\n", s.doc(decl.Doc), strings.Join(lines, "\n"))
	}
	return nil
}

// function generates the mirror of an exported function of the client.
func (g *generator) function(s *source, decl *ast.FuncDecl) error {
	name := decl.Name.Name
	var names []string
	for _, field := range decl.Type.Params.List {
		for _, ident := range field.Names {
			names = append(names, ident.Name)
		}
		if _, ok := field.Type.(*ast.Ellipsis); ok {
			names[len(names)-1] += "..."
		}
	}
	arguments := strings.Join(names, ", ")
	onlyError := len(decl.Type.Results.List) == 1 && s.text(decl.Type.Results.Pos(), decl.Type.Results.End()) == "error"
	call := fmt.Sprintf("base.%s(%s)", name, arguments)

	// Imports of the signature.
	var missing error
	ast.Inspect(decl.Type, func(node ast.Node) bool {
		if selector, ok := node.(*ast.SelectorExpr); ok {
			if ident, ok := selector.X.(*ast.Ident); ok {
				importPath, ok := s.imports[ident.Name]
				if !ok {
					missing = fmt.Errorf("%s: no import of %s", name, ident.Name)
				}
				g.imports[ident.Name] = importPath
			}
		}
		return true
	})
	if missing != nil {
		return missing
	}

	valueType := s.text(decl.Type.Results.List[0].Type.Pos(), decl.Type.Results.List[0].Type.End())
	doc := s.doc(decl.Doc)
	var method, operationPath string
	if match := implementsPattern.FindStringSubmatch(doc); match != nil {
		method, operationPath = match[1], match[2]
	}
	body, note := g.body(name, call, onlyError, valueType, isWrite(method), operationPath)
	g.calls = append(g.calls, g.testCall(s, decl, onlyError))
	if note != "" {
		doc += "//\n" + wrap(note)
	}
	fmt.Fprintf(&g.decls, "%s%s {\n%s\n}\n\n", doc, s.text(decl.Pos(), decl.Type.End()), body)
	return nil
}

// body gives the body of the function, and the note on the tracking for its
// doc comment.
func (g *generator) body(
	name string, call string, onlyError bool, valueType string, write bool, operationPath string,
) (string, string) {
	forward := "return " + call
	c := g.config
	if c == nil {
		return forward, ""
	}
	key := func(identifier string) string { return "key(server, " + identifier + ")" }
	afterwards := func(prefix string) string { return prefix + "\n" + forward }

	if w, ok := c.writes[name]; ok {
		g.used[name] = true
		var body string
		if onlyError {
			body = fmt.Sprintf("done := tracking.Writing(server, %s, %s)\nerr := %s\ndone(err)\nreturn err",
				key(w.identifier), w.instance, call)
		} else {
			body = fmt.Sprintf("done := tracking.Writing(server, %s, %s)\ngot, err := %s\ndone(err)\nreturn got, err",
				key(w.identifier), w.instance, call)
		}
		return body, fmt.Sprintf(
			"The concurrent testing client records the write of the whole %s in the history of the server, "+
				"if it carries one (see the package history).", c.kind)
	}

	if r, ok := c.reads[name]; ok {
		g.used[name] = true
		note := fmt.Sprintf(
			"The concurrent testing client checks the read against the writes in the history of the server, "+
				"if it carries one (see the package history). %s", r.note)
		return fmt.Sprintf("return tracking.Reading(server, %q, %s, func() (%s, error) {\nreturn %s\n}, %s)",
			g.pkg+"."+name, key(r.identifier), valueType, call, r.represent), strings.TrimSpace(note)
	}

	if b, ok := c.bulk[name]; ok {
		g.used[name] = true
		item := "item"
		if b.identifiables {
			item = "tracking.ID(item)"
		}
		return afterwards(fmt.Sprintf("for _, item := range %s {\ntracking.Untrack(server, %s)\n}",
				b.collection, key(item))),
			fmt.Sprintf("The concurrent testing client stops checking the reads of the %ss, "+
				"since the bulk operation changes them asynchronously.", c.kind)
	}

	untrackSubmodel := ""
	if write && slices.ContainsFunc(c.submodelThroughShell, func(prefix string) bool {
		return strings.HasPrefix(operationPath, prefix)
	}) {
		g.imports["history"] = historyPath
		untrackSubmodel = "tracking.Untrack(server, " +
			"history.Key{Kind: \"submodel\", BaseURL: server.BaseURL, ID: submodelIdentifier})"
	}

	identifier, ok := c.untrack[name]
	switch {
	case ok:
		g.used[name] = true
	case untrackSubmodel != "":
		return afterwards(untrackSubmodel),
			"The concurrent testing client stops checking the reads of the submodel, " +
				"which the operation changes through the shell."
	case !write || strings.HasPrefix(operationPath, queryPrefix):
		return forward, ""
	case c.untrackAllOthers != "":
		identifier = c.untrackAllOthers
	default:
		g.unclassified = append(g.unclassified, name)
		return forward, ""
	}
	untrack := fmt.Sprintf("tracking.Untrack(server, %s)", key(identifier))
	note := fmt.Sprintf("The concurrent testing client stops checking the reads of the %s, "+
		"since the operation changes it only in part", c.kind)
	if untrackSubmodel != "" {
		untrack = untrackSubmodel + "\n" + untrack
		note += ", and of the submodel, which it changes through the shell"
	}
	return afterwards(untrack), note + "."
}

// testCall gives the entry of the function in the table of the test: its
// name, and a call with the zero values of the parameters.
func (g *generator) testCall(s *source, decl *ast.FuncDecl, onlyError bool) string {
	var arguments []string
	for _, field := range decl.Type.Params.List {
		typeText := s.text(field.Type.Pos(), field.Type.End())
		if _, variadic := field.Type.(*ast.Ellipsis); variadic {
			continue
		}
		for range field.Names {
			switch typeText {
			case "context.Context":
				arguments = append(arguments, "t.Context()")
			case "client.Server":
				arguments = append(arguments, "server")
			default:
				arguments = append(arguments, zero(field.Type, typeText))
			}
		}
	}
	call := fmt.Sprintf("%s(%s)", decl.Name.Name, strings.Join(arguments, ", "))
	if onlyError {
		return fmt.Sprintf("{%q, func(server client.Server) error {\nreturn %s\n}},", decl.Name.Name, call)
	}
	return fmt.Sprintf("{%q, func(server client.Server) error {\n_, err := %s\nreturn err\n}},", decl.Name.Name, call)
}

// instances are the arguments of the test for the parameters which the
// client refuses if nil: minimal instances which serialize. The other
// interfaces are nil, which the testing client refuses as a precondition.
var instances = map[string]string{
	"types.ISubmodel":         `types.NewSubmodel("urn:x")`,
	"types.ISubmodelMetadata": `types.NewSubmodelMetadata("urn:x")`,
	"types.ISubmodelElement":  `types.NewProperty(0)`,
	"types.IAssetAdministrationShell": `types.NewAssetAdministrationShell(` +
		`"urn:x", types.NewAssetInformation(types.AssetKindInstance))`,
	"types.IAssetInformation":                   `types.NewAssetInformation(0)`,
	"types.IConceptDescription":                 `types.NewConceptDescription("urn:x")`,
	"types.IAssetAdministrationShellDescriptor": `types.NewAssetAdministrationShellDescriptor("urn:x")`,
	"types.ISubmodelDescriptor":                 `types.NewSubmodelDescriptor(nil, "urn:x")`,
	"types.IReference":                          `types.NewReference(0, nil)`,
	"types.IQuery":                              `types.NewQuery(types.NewLogicalExpressionFromBooleanLiteral(types.NewBooleanLiteral(true)))`,
	"io.ReadSeeker":                             `strings.NewReader("")`,
}

// zero gives the argument of the test for a parameter: an instance of
// [instances], or the zero value of its type.
func zero(expr ast.Expr, typeText string) string {
	if instance, ok := instances[typeText]; ok {
		return instance
	}
	switch expr := expr.(type) {
	case *ast.StarExpr, *ast.MapType, *ast.FuncType, *ast.InterfaceType:
		return "nil"
	case *ast.ArrayType:
		if expr.Len == nil {
			return "nil"
		}
	case *ast.SelectorExpr:
		// The interfaces of aas-core3.2-golang, such as types.ISubmodel, and
		// io.Reader.
		if strings.HasPrefix(typeText, "io.") || regexp.MustCompile(`^types\.I[A-Z]`).MatchString(typeText) {
			return "nil"
		}
	}
	if typeText == "string" {
		return `""`
	}
	return "*new(" + typeText + ")"
}

// renderTest gives the formatted test of the package.
func (g *generator) renderTest() ([]byte, error) {
	code := fmt.Sprintf(`// TestEveryFunctionCallsTheTestingClient checks that every function calls
// the testing client: called with minimal instances or the zero values,
// against a server which fails internally, each one gives a violation of its
// operation, either of a precondition or of the server error.
func TestEveryFunctionCallsTheTestingClient(t *testing.T) {
for _, function := range []struct {
name string
call func(server client.Server) error
}{
%s
} {
internalError := golden.JSON(http.StatusInternalServerError, []byte(%s))
server, _ := golden.NewServer(internalError, internalError)
server.HTTPClient = history.New(history.Regular).Client(server.HTTPClient)
var violation *testingclient.ViolationError
err := function.call(server)
if !errors.As(err, &violation) || violation.Operation != %q+function.name {
t.Errorf("%%s: expected a violation of the operation, but got: %%v", function.name, err)
}
}
}
`, strings.Join(g.calls, "\n"), "`{\"messages\": []}`", g.pkg+".")

	imports := map[string]string{
		"errors":        "errors",
		"http":          "net/http",
		"testing":       "testing",
		"client":        conformance.ModulePath + "/client",
		"golden":        conformance.ModulePath + "/internal/golden",
		"testingclient": conformance.ModulePath + "/testingclient",
		"history":       historyPath,
	}
	for name, importPath := range g.imports {
		if regexp.MustCompile(`\b` + name + `\.`).MatchString(code) {
			imports[name] = importPath
		}
	}
	if strings.Contains(code, "strings.NewReader") {
		imports["strings"] = "strings"
	}

	var out bytes.Buffer
	out.WriteString(header)
	fmt.Fprintf(&out, "package %s\n\n", g.pkg)
	out.WriteString(importBlock(imports))
	out.WriteString(code)
	formatted, err := format.Source(out.Bytes())
	if err != nil {
		return nil, fmt.Errorf("%w\n%s", err, out.String())
	}
	return formatted, nil
}

// importBlock gives the imports by their names, the standard library first.
func importBlock(imports map[string]string) string {
	var std, own []string
	for name, importPath := range imports {
		line := strconv.Quote(importPath)
		if path.Base(importPath) != name {
			line = name + " " + line
		}
		if strings.Contains(importPath, ".") {
			own = append(own, line)
		} else {
			std = append(std, line)
		}
	}
	slices.Sort(std)
	slices.Sort(own)
	return "import (\n" + strings.Join(std, "\n") + "\n\n" + strings.Join(own, "\n") + "\n)\n\n"
}

// render gives the formatted file of the package.
func (g *generator) render(dir string) ([]byte, error) {
	var out bytes.Buffer
	out.WriteString(header)
	out.WriteString(wrap(g.packageDoc()))
	fmt.Fprintf(&out, "package %s\n\n", g.pkg)

	code := g.decls.String()
	if g.config != nil {
		code += fmt.Sprintf("// key identifies the %s in the history of the server.\n"+
			"func key(server client.Server, identifier string) history.Key {\n"+
			"return history.Key{Kind: %q, BaseURL: server.BaseURL, ID: identifier}\n}\n",
			g.config.kind, g.config.kind)
		g.imports["client"] = conformance.ModulePath + "/client"
		g.imports["history"] = historyPath
	}
	if strings.Contains(code, "tracking.") {
		g.imports["tracking"] = conformance.ModulePath + "/testingclient/concurrent/internal/tracking"
	}
	if strings.Contains(code, "check.") {
		g.imports["check"] = conformance.ModulePath + "/testingclient/internal/check"
	}
	if strings.Contains(code, "base.") {
		g.imports["base"] = conformance.ModulePath + "/testingclient/" + dir
	}

	out.WriteString(importBlock(g.imports))
	out.WriteString(code)

	formatted, err := format.Source(out.Bytes())
	if err != nil {
		return nil, fmt.Errorf("%w\n%s", err, out.String())
	}
	return formatted, nil
}

// packageDoc gives the doc comment of the package, from the first sentence of
// the one of the client.
func (g *generator) packageDoc() string {
	first := fmt.Sprintf("Package %s tests the operations of the package %s of the client.", g.pkg, g.pkg)
	if len(g.packages) > 0 {
		text := strings.Join(strings.Fields(g.packages[0]), " ")
		if end := strings.Index(text, ". "); end >= 0 {
			text = text[:end+1]
		}
		first = strings.Replace(text, " implements ", " tests ", 1)
	}
	first = strings.TrimSuffix(first, ".") + ", from several goroutines at once."

	second := fmt.Sprintf("It mirrors the package %s of the client with the same function names and signatures, "+
		"and calls the package %s of the testing client, with the same checks of each single call, "+
		"which hold also when the calls overlap. ", g.pkg, g.pkg)
	if g.config != nil {
		second += fmt.Sprintf("If the *http.Client of the server carries a history (see the package "+
			"[%s]), the writes of whole %ss are recorded in it, and every read of a %s by its identifier "+
			"is checked against them.", historyPath, g.config.kind, g.config.kind)
	} else {
		second += "The resources of this API are not tracked in a history, so the functions are the same as there."
	}
	return first + "\n\n" + second
}

// wrap gives the text as a comment wrapped at 80 columns; paragraphs are
// separated by empty lines.
func wrap(text string) string {
	var out strings.Builder
	for i, paragraph := range strings.Split(text, "\n\n") {
		if i > 0 {
			out.WriteString("//\n")
		}
		line := "//"
		for _, word := range strings.Fields(paragraph) {
			if len(line)+1+len(word) > 80 && line != "//" {
				out.WriteString(line + "\n")
				line = "//"
			}
			line += " " + word
		}
		out.WriteString(line + "\n")
	}
	return out.String()
}
