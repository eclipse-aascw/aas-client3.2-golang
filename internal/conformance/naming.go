// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package conformance

import (
	"regexp"
	"strings"
	"unicode"
)

// PackagesByTag maps the API groups of the OpenAPI (the tags) to the packages
// which implement them, as the table in the section "Packages" of
// docs/design.md gives them.
var PackagesByTag = map[string]string{
	"Asset Administration Shell API":                     "aas",
	"Submodel API":                                       "submodel",
	"Asset Administration Shell Repository API":          "aasrepository",
	"Submodel Repository API":                            "submodelrepository",
	"Concept Description Repository API":                 "conceptdescriptionrepository",
	"Asset Administration Shell Registry API":            "aasregistry",
	"Async Bulk Asset Administration Shell Registry API": "aasregistry",
	"Submodel Registry API":                              "submodelregistry",
	"Async Bulk Submodel Registry API":                   "submodelregistry",
	"Async Bulk Status API":                              "asyncbulk",
	"Async Bulk Result API":                              "asyncbulk",
	"Asset Administration Shell Basic Discovery API":     "discovery",
	"AASX File Server API":                               "aasxfileserver",
	"AASX Async File Server API":                         "aasxfileserver",
	"AASX Async File Server Status API":                  "aasxfileserver",
	"AASX Async File Server Result API":                  "aasxfileserver",
	"Serialization API":                                  "serialization",
	"Description API":                                    "description",
}

// apiSuffixRe matches the suffix of an operation ID which tells the API
// apart, such as _AasRepository.
var apiSuffixRe = regexp.MustCompile(`_[A-Za-z]+$`)

// initialisms are the words written in upper case, by their lower case.
var initialisms = map[string]string{
	"id":   "ID",
	"ids":  "IDs",
	"aas":  "AAS",
	"aasx": "AASX",
}

// splitWords splits text into words at the changes of case, where a run of
// capitals forms a single word ("AASXPackage" gives "AASX" and "Package"),
// as the Python client does. Characters other than letters and digits
// separate the words.
func splitWords(text string) []string {
	runes := []rune(text)
	var words []string
	run := func(i int, class func(rune) bool) int {
		for i < len(runes) && class(runes[i]) {
			i++
		}
		return i
	}

	for i := 0; i < len(runes); {
		r := runes[i]
		switch {
		case unicode.IsDigit(r):
			j := run(i, unicode.IsDigit)
			words = append(words, string(runes[i:j]))
			i = j
		case unicode.IsUpper(r):
			j := run(i, unicode.IsUpper)
			if j < len(runes) && unicode.IsLower(runes[j]) {
				if j-i > 1 {
					// The last capital starts the next word.
					words = append(words, string(runes[i:j-1]))
					i = j - 1
					continue
				}
				j = run(j, unicode.IsLower)
			}
			words = append(words, string(runes[i:j]))
			i = j
		case unicode.IsLower(r):
			j := run(i, unicode.IsLower)
			words = append(words, string(runes[i:j]))
			i = j
		default:
			i++
		}
	}
	return words
}

// goWord writes word in Go's mixed caps: an initialism in upper case, any
// other word with a capital first letter and the rest as it is.
func goWord(word string) string {
	if initialism, ok := initialisms[strings.ToLower(word)]; ok {
		return initialism
	}
	runes := []rune(word)
	runes[0] = unicode.ToUpper(runes[0])
	return string(runes)
}

// FunctionName derives the name of the Go function from operationID by the
// rules in the section "Naming Conventions" of docs/design.md, such as
// GetSubmodelByIDValueOnly from GetSubmodelById-ValueOnly.
func FunctionName(operationID string) string {
	return GoName(apiSuffixRe.ReplaceAllString(operationID, ""))
}

// GoName writes name of the specification, such as the name of a query
// parameter (semanticId), as an exported Go identifier (SemanticID).
func GoName(name string) string {
	var builder strings.Builder
	for _, word := range splitWords(name) {
		builder.WriteString(goWord(word))
	}
	return builder.String()
}

// GoParameterName writes the name of a path parameter of the specification,
// such as packageId, as the name of the Go parameter (packageID): the first
// word in lower case, the others as in [GoName].
func GoParameterName(name string) string {
	words := splitWords(name)
	if len(words) == 0 {
		return name
	}
	var builder strings.Builder
	builder.WriteString(strings.ToLower(words[0]))
	for _, word := range words[1:] {
		builder.WriteString(goWord(word))
	}
	return builder.String()
}

// IsVariantName tells whether name is the name of a variant of the function
// named canonical: a variant extends the name in the singular by a suffix,
// such as QuerySubmodelIDs of QuerySubmodels, and
// GetSelfDescriptionProfiles of GetSelfDescription.
func IsVariantName(name string, canonical string) bool {
	stem := strings.TrimSuffix(canonical, "s")
	if name == canonical || !strings.HasPrefix(name, stem) || len(name) == len(stem) {
		return false
	}
	return unicode.IsUpper([]rune(name[len(stem):])[0])
}
