// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package conformance

import (
	"fmt"
	"slices"
	"sort"
	"strings"
)

// Finding is a disagreement of the client with the OpenAPI or with the
// conventions of docs/design.md.
type Finding struct {
	// Package is the package which the finding concerns.
	Package string

	// Pos is the position in the sources as file:line, if known.
	Pos string

	// Subject is what the finding is about, such as
	// "submodelrepository.GetSubmodelByID".
	Subject string

	Message string
}

func (f Finding) String() string {
	var parts []string
	if f.Pos != "" {
		parts = append(parts, f.Pos)
	}
	if f.Subject != "" {
		parts = append(parts, f.Subject)
	}
	parts = append(parts, f.Message)
	return strings.Join(parts, ": ")
}

// ByPackage groups findings by their packages.
func ByPackage(findings []Finding) map[string][]Finding {
	result := map[string][]Finding{}
	for _, finding := range findings {
		result[finding.Package] = append(result[finding.Package], finding)
	}
	return result
}

// serializationFormatOperation is the operation whose format is an option,
// although it is no query parameter: Part 2 makes it an input, which the HTTP
// API maps to the header Accept.
const serializationFormatOperation = "GenerateSerializationByIds"

func goNames(names []string) []string {
	result := make([]string, 0, len(names))
	for _, name := range names {
		result = append(result, GoName(name))
	}
	return result
}

// expectedOptions gives the names of the fields which the options of
// operation must have, and those which they may have besides.
func expectedOptions(operation *Operation) (required []string, allowed []string) {
	for _, name := range operation.QueryParameters {
		if !operation.Parameters[name].SingleValue() {
			required = append(required, GoName(name))
		}
	}
	for _, name := range operation.MultipartFields {
		// The file is the payload, not an option.
		if name != "file" {
			required = append(required, GoName(name))
		}
	}
	if len(operation.MultipartFields) > 0 {
		// The file name and the content type of an upload are not fields
		// of the multipart body, but attributes of its part file.
		allowed = append(allowed, "FileName", "ContentType")
	}
	if operation.ID == serializationFormatOperation {
		allowed = append(allowed, "SerializationFormat")
	}
	return required, allowed
}

func difference(a []string, b []string) []string {
	var result []string
	for _, item := range a {
		if !slices.Contains(b, item) {
			result = append(result, item)
		}
	}
	return result
}

// CheckStatic checks the parsed API packages against the operations without
// running them, and lists the findings.
func CheckStatic(packages []*Package, operations map[string]*Operation) []Finding {
	var findings []Finding
	for _, pkg := range packages {
		if pkg.Err != nil {
			findings = append(findings, Finding{
				Package: pkg.Name, Subject: pkg.Dir,
				Message: "the package can not be parsed: " + pkg.Err.Error(),
			})
		}
		for _, line := range pkg.ImplementsLines {
			if !ImplementsRe.MatchString(line.Text) {
				findings = append(findings, Finding{
					Package: pkg.Name, Pos: line.Pos,
					Message: fmt.Sprintf(
						"malformed Implements line %q; expected %q", line.Text,
						"Implements <operation ID>: <METHOD> <path>",
					),
				})
			}
		}

		names := map[string]bool{}
		for _, function := range pkg.Functions {
			names[function.Name] = true
		}
		for _, function := range pkg.Functions {
			for _, message := range checkFunction(function, operations, names) {
				findings = append(findings, Finding{
					Package: pkg.Name, Pos: function.Pos, Subject: function.QualifiedName(), Message: message,
				})
			}
		}
	}
	return append(findings, checkOperations(packages, operations)...)
}

func checkFunction(function *Func, operations map[string]*Operation, names map[string]bool) []string {
	if len(function.Implements) != 1 {
		return []string{fmt.Sprintf(
			"expected exactly one Implements line in the doc comment of an exported function, but found %d",
			len(function.Implements),
		)}
	}
	implements := function.Implements[0]

	var messages []string
	report := func(format string, args ...any) {
		messages = append(messages, fmt.Sprintf(format, args...))
	}

	doc := function.Doc
	if !ImplementsRe.MatchString(doc[len(doc)-1]) || (len(doc) > 1 && doc[len(doc)-2] != "") {
		report("the Implements line must be the last paragraph of the doc comment")
	}

	operation := operations[implements.OperationID]
	if operation == nil {
		return append(messages, fmt.Sprintf("the operation %s is not in the OpenAPI", implements.OperationID))
	}
	if implements.Method != operation.Method || implements.Path != operation.Path {
		report("the doc comment states %s %s, but the OpenAPI gives %s %s",
			implements.Method, implements.Path, operation.Method, operation.Path)
	}

	if expected, ok := PackagesByTag[operation.Tag]; !ok {
		report("the API %q of the operation is not assigned to a package", operation.Tag)
	} else if expected != function.Package.Name {
		report("the operation belongs to the %s, which the package %s implements, not %s",
			operation.Tag, expected, function.Package.Name)
	}

	canonical := FunctionName(operation.ID)
	if function.Name != canonical && !(IsVariantName(function.Name, canonical) && names[canonical]) {
		report("expected the name %s, derived from the operation ID %s, or the name of a variant next to it",
			canonical, operation.ID)
	}

	params := function.Params
	if len(params) < 2 || params[0].Type != "context.Context" || params[1].Type != "client.Server" {
		report("expected the parameters to start with a context.Context and a client.Server")
		return messages
	}

	var expectedPath []string
	for _, name := range operation.PathParameters {
		expectedPath = append(expectedPath, GoParameterName(name)+" string")
	}
	var gotPath []string
	for _, param := range params[2:min(len(params), 2+len(expectedPath))] {
		gotPath = append(gotPath, param.Name+" "+param.Type)
	}
	if !slices.Equal(expectedPath, gotPath) {
		report("expected the path parameters [%s] after the server, but got [%s]",
			strings.Join(expectedPath, ", "), strings.Join(gotPath, ", "))
	}

	rest := params[min(len(params), 2+len(expectedPath)):]
	if function.OptionsType != "" {
		rest = rest[:len(rest)-1]
		if function.OptionsType != function.Name+"Options" {
			report("expected the options type %sOptions, but got %s", function.Name, function.OptionsType)
		}
	}
	if len(rest) > 1 {
		var got []string
		for _, param := range rest {
			got = append(got, param.Name+" "+param.Type)
		}
		report("expected at most one payload after the path parameters, but got [%s]", strings.Join(got, ", "))
	}

	required, allowed := expectedOptions(operation)
	var singleValue []string
	for _, name := range operation.QueryParameters {
		if operation.Parameters[name].SingleValue() {
			singleValue = append(singleValue, name)
		}
	}
	switch {
	case function.OptionsType == "" && len(required) > 0:
		report("expected options with the fields %v for the query parameters and the multipart fields", required)
	case function.OptionsType != "" && len(function.OptionsFields) == 0:
		report("the options have no fields; a function without query parameters takes no options")
	case function.OptionsType != "":
		if missing := difference(required, function.OptionsFields); len(missing) > 0 {
			report("the options lack the fields %v for the query parameters and the multipart fields", missing)
		}
		if extra := difference(function.OptionsFields, append(required, allowed...)); len(extra) > 0 {
			note := ""
			if len(singleValue) > 0 {
				note = fmt.Sprintf(" (the query parameters %v allow a single value only, and are omitted)", singleValue)
			}
			report("the options have the fields %v, which are no query parameters or multipart fields of the operation%s",
				extra, note)
		}
	}

	results := function.Results
	if len(results) == 0 || len(results) > 2 || results[len(results)-1] != "error" {
		report("expected the results (T, error) or error, but got (%s)", strings.Join(results, ", "))
	}
	return messages
}

// checkOperations checks the operations across the packages: every
// operation is implemented in a single package, by a function named after
// it (and possibly its variants).
func checkOperations(packages []*Package, operations map[string]*Operation) []Finding {
	byOperation := map[string][]*Func{}
	for _, pkg := range packages {
		for _, function := range pkg.Functions {
			if len(function.Implements) == 1 {
				id := function.Implements[0].OperationID
				byOperation[id] = append(byOperation[id], function)
			}
		}
	}

	var findings []Finding
	for _, id := range sortedKeys(byOperation) {
		var packageNames, canonical []string
		for _, function := range byOperation[id] {
			if !slices.Contains(packageNames, function.Package.Name) {
				packageNames = append(packageNames, function.Package.Name)
			}
			if function.Name == FunctionName(id) {
				canonical = append(canonical, function.QualifiedName())
			}
		}
		sort.Strings(packageNames)
		if len(packageNames) > 1 {
			for _, name := range packageNames {
				findings = append(findings, Finding{
					Package: name, Subject: id,
					Message: fmt.Sprintf("the operation is implemented in more than one package: %v", packageNames),
				})
			}
		}
		if len(canonical) == 0 && operations[id] != nil {
			function := byOperation[id][0]
			findings = append(findings, Finding{
				Package: function.Package.Name, Subject: id,
				Message: fmt.Sprintf("only variants implement the operation; expected a function %s", FunctionName(id)),
			})
		}
	}
	return findings
}

// MissingOperations lists the operations which no function implements, in
// the order of the OpenAPI.
func MissingOperations(packages []*Package, operations map[string]*Operation) []*Operation {
	implemented := map[string]bool{}
	for _, pkg := range packages {
		for _, function := range pkg.Functions {
			for _, implements := range function.Implements {
				implemented[implements.OperationID] = true
			}
		}
	}
	var result []*Operation
	for _, operation := range operations {
		if !implemented[operation.ID] {
			result = append(result, operation)
		}
	}
	SortOperations(result)
	return result
}

// SortOperations sorts operations in the order of the OpenAPI.
func SortOperations(operations []*Operation) {
	sort.Slice(operations, func(i, j int) bool { return operations[i].Order < operations[j].Order })
}
