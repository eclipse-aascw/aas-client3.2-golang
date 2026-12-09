// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package conformance

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"net/url"
	"path"
	"reflect"
	"regexp"
	"slices"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

// BaseURL is the base URL on which the functions are called.
const BaseURL = "https://example.com/api/v3.2"

// Function is an exported function of an API package, as the generator
// lists it for the dynamic part.
type Function struct {
	Package string
	Name    string

	// Value is the function itself.
	Value any
}

// Recording is the request which a function sent, or why it sent none.
type Recording struct {
	Func *Func

	// Request is the recorded request, nil if the function sent none.
	Request *http.Request

	// Body is the body of the request.
	Body []byte

	// Error tells why no request was recorded.
	Error string

	// PathTemplate is derived from the recorded path by replacing the
	// encoded sentinels with the names of the path parameters.
	PathTemplate string

	// PathParametersEncoded tells for each path parameter whether it was
	// encoded in base64url.
	PathParametersEncoded map[string]bool

	// EndpointPrefix is the prefix which the function leaves to the
	// endpoint, such as /aas, or empty.
	EndpointPrefix string

	// ResultTypes describe the result type of the function (see
	// [DescribeResultType]).
	ResultTypes []string
}

var errRecorded = errors.New("conformance: the request has been recorded")

// recorder records the request, and stops the execution with an error.
type recorder struct {
	request *http.Request
	body    []byte
}

func (r *recorder) RoundTrip(request *http.Request) (*http.Response, error) {
	if r.request == nil {
		r.request = request
		if request.Body != nil && request.Body != http.NoBody {
			r.body, _ = io.ReadAll(request.Body)
			_ = request.Body.Close()
		}
	}
	return nil, errRecorded
}

// Sentinel gives the sentinel string of the parameter or field name, which
// tells it apart in the recorded request.
func Sentinel(name string) string {
	return "Sentinel" + strings.ToUpper(name[:1]) + name[1:]
}

var exampleTime = time.Date(2020, 1, 2, 3, 4, 5, 0, time.UTC)

// payloads are example payloads of the types of aas-core3.2-golang, by the
// types of the parameters, given the name of the function. Add an example
// here when an API function takes a new type.
var payloads = map[reflect.Type]func(function string) any{
	reflect.TypeFor[types.ISubmodel](): func(string) any {
		submodel := types.NewSubmodel("urn:example:submodel")
		submodel.SetIDShort(new("example"))
		return submodel
	},
	reflect.TypeFor[types.ISubmodelElement](): func(string) any {
		property := types.NewProperty(types.DataTypeDefXSDString)
		property.SetIDShort(new("example"))
		property.SetValue(new("example"))
		return property
	},
	reflect.TypeFor[types.IAssetAdministrationShell](): func(string) any {
		return types.NewAssetAdministrationShell("urn:example:aas", types.NewAssetInformation(types.AssetKindInstance))
	},
	reflect.TypeFor[types.IAssetInformation](): func(string) any {
		return types.NewAssetInformation(types.AssetKindInstance)
	},
	reflect.TypeFor[types.IConceptDescription](): func(string) any {
		return types.NewConceptDescription("urn:example:concept-description")
	},
	reflect.TypeFor[types.IReference](): func(string) any {
		return types.NewReference(
			types.ReferenceTypesExternalReference,
			[]types.IKey{types.NewKey(types.KeyTypesGlobalReference, "urn:example:reference")},
		)
	},
	reflect.TypeFor[types.ISubmodelMetadata](): func(string) any {
		return types.NewSubmodelMetadata("urn:example:submodel")
	},
	reflect.TypeFor[types.ISubmodelElementMetadata](): func(string) any {
		metadata := types.NewPropertyMetadata(types.DataTypeDefXSDString)
		metadata.SetIDShort(new("example"))
		return metadata
	},
	reflect.TypeFor[types.IOperationRequest](): func(string) any { return types.NewOperationRequest() },
	reflect.TypeFor[types.IOperationRequestValueOnly](): func(string) any {
		return types.NewOperationRequestValueOnly()
	},
	reflect.TypeFor[types.IOperationRequestAsync](): func(string) any {
		return types.NewOperationRequestAsync("PT1S")
	},
	reflect.TypeFor[types.IOperationRequestAsyncValueOnly](): func(string) any {
		return types.NewOperationRequestAsyncValueOnly("PT1S")
	},
	reflect.TypeFor[types.IQuery](): func(function string) any {
		// The logical expressions are recursive, so we give the simplest
		// one; the functions of the identifiers need the selection.
		query := types.NewQuery(types.NewLogicalExpressionFromBooleanLiteral(types.NewBooleanLiteral(true)))
		if strings.HasSuffix(function, "IDs") {
			query.SetSelect(new(types.QuerySelectID))
		}
		return query
	},
	reflect.TypeFor[types.IAssetAdministrationShellDescriptor](): func(string) any {
		return types.NewAssetAdministrationShellDescriptor("urn:example:aas")
	},
	reflect.TypeFor[types.ISubmodelDescriptor](): func(string) any {
		return types.NewSubmodelDescriptor(
			[]types.IEndpoint{types.NewEndpoint(
				types.NewProtocolInformation("https://example.com/submodel"), "SUBMODEL-3.2",
			)},
			"urn:example:submodel",
		)
	},
	reflect.TypeFor[types.ISpecificAssetID](): func(string) any {
		return types.NewSpecificAssetID("globalAssetId", "urn:example:asset")
	},
	reflect.TypeFor[types.IAssetLink](): func(string) any {
		return types.NewAssetLink("globalAssetId", "urn:example:asset")
	},
	reflect.TypeFor[types.IResource](): func(string) any {
		return types.NewResource("file:///example.png")
	},
}

var (
	timeType   = reflect.TypeFor[time.Time]()
	readerType = reflect.TypeFor[*bytes.Reader]()
)

// example gives an example value of the type t, for the parameter or the
// field named name of function. The strings are the sentinels of their
// names, so that we recognize them in the recorded request, and all the
// fields of the structs are set.
func example(t reflect.Type, name string, function string, constants map[reflect.Type]any) (reflect.Value, error) {
	value := reflect.New(t).Elem()
	if constant, ok := constants[t]; ok {
		value.Set(reflect.ValueOf(constant))
		return value, nil
	}
	if payload, ok := payloads[t]; ok {
		value.Set(reflect.ValueOf(payload(function)))
		return value, nil
	}

	switch t.Kind() {
	case reflect.String:
		if t.PkgPath() != "" {
			return value, fmt.Errorf("no example of the type %s of %s; give it a constant", t, name)
		}
		value.SetString(Sentinel(name))
	case reflect.Bool:
		value.SetBool(true)
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		// The zero value of an enumeration of aas-core3.2-golang is its
		// first literal.
		if t.PkgPath() == "" {
			value.SetInt(1)
		}
	case reflect.Pointer:
		element, err := example(t.Elem(), name, function, constants)
		if err != nil {
			return value, err
		}
		pointer := reflect.New(t.Elem())
		pointer.Elem().Set(element)
		value.Set(pointer)
	case reflect.Slice:
		if t.Elem().Kind() == reflect.Uint8 {
			value.SetBytes([]byte("sentinel content"))
			break
		}
		element, err := example(t.Elem(), name, function, constants)
		if err != nil {
			return value, err
		}
		value.Set(reflect.Append(value, element))
	case reflect.Map:
		value.Set(reflect.ValueOf(types.JsonObject{"example": "value"}))
	case reflect.Interface:
		switch {
		case t.NumMethod() == 0:
			value.Set(reflect.ValueOf(types.JsonObject{"example": "value"}))
		case readerType.Implements(t):
			value.Set(reflect.ValueOf(bytes.NewReader([]byte("sentinel content"))))
		default:
			return value, fmt.Errorf("no example of the type %s of %s; add one to the payloads of internal/conformance", t, name)
		}
	case reflect.Struct:
		if t == timeType {
			value.Set(reflect.ValueOf(exampleTime))
			break
		}
		for i := range t.NumField() {
			field := t.Field(i)
			if !field.IsExported() {
				continue
			}
			fieldValue, err := example(field.Type, field.Name, function, constants)
			if err != nil {
				return value, err
			}
			value.Field(i).Set(fieldValue)
		}
	default:
		return value, fmt.Errorf("no example of the type %s of %s", t, name)
	}
	return value, nil
}

// DescribeType describes the Go type t briefly, as [Operation.ResultTypes]
// does: the types of packages by the name of the package ("types.ISubmodel",
// "*client.Download"), and the JSON values of aas-core3.2-golang as
// "types.JsonValue" and "types.JsonObject".
func DescribeType(t reflect.Type) string {
	if t == nil {
		return "none"
	}
	if t.Name() == "" {
		switch t.Kind() {
		case reflect.Pointer:
			return "*" + DescribeType(t.Elem())
		case reflect.Slice:
			return "[]" + DescribeType(t.Elem())
		case reflect.Interface:
			if t.NumMethod() == 0 {
				return "types.JsonValue"
			}
		case reflect.Map:
			if t.Key().Kind() == reflect.String && t.Elem().Kind() == reflect.Interface && t.Elem().NumMethod() == 0 {
				return "types.JsonObject"
			}
		}
		return t.String()
	}
	if t.PkgPath() == "" {
		return t.Name()
	}
	return path.Base(t.PkgPath()) + "." + t.Name()
}

// DescribeResultType describes the result type t of a function: its
// description by [DescribeType], and for a page (a type with the methods
// PagingMetadata and Result) also "page of" its items, which fits the paged
// results given inline in the OpenAPI.
func DescribeResultType(t reflect.Type) []string {
	result := []string{DescribeType(t)}
	if t == nil {
		return result
	}
	if items, ok := t.MethodByName("Result"); ok {
		if _, ok := t.MethodByName("PagingMetadata"); ok &&
			items.Type.NumOut() == 1 && items.Type.Out(0).Kind() == reflect.Slice {
			result = append(result, "page of "+DescribeType(items.Type.Out(0).Elem()))
		}
	}
	return result
}

// Record calls value, the function described by function, with sentinel
// strings, example payloads and all the options set, on an *http.Client
// which records the request and stops with an error.
func Record(function *Func, value any, operation *Operation, constants map[reflect.Type]any) Recording {
	recording := Recording{Func: function}

	fn := reflect.ValueOf(value)
	if fn.Kind() != reflect.Func {
		recording.Error = fmt.Sprintf("%s is not a function", function.QualifiedName())
		return recording
	}
	t := fn.Type()
	if t.NumIn() != len(function.Params) {
		recording.Error = fmt.Sprintf(
			"the function takes %d parameters, but its source %d; regenerate the list of the functions",
			t.NumIn(), len(function.Params),
		)
		return recording
	}
	switch t.NumOut() {
	case 1:
		recording.ResultTypes = DescribeResultType(nil)
	case 2:
		recording.ResultTypes = DescribeResultType(t.Out(0))
	default:
		recording.ResultTypes = []string{t.String()}
	}

	transport := &recorder{}
	server := client.Server{HTTPClient: &http.Client{Transport: transport}, BaseURL: BaseURL}

	args := make([]reflect.Value, t.NumIn())
	sentinels := map[string]string{}
	for i := range t.NumIn() {
		in := t.In(i)
		switch {
		case i == 0 && reflect.TypeFor[context.Context]() == in:
			args[i] = reflect.ValueOf(context.Background())
		case i == 1 && reflect.TypeFor[client.Server]() == in:
			args[i] = reflect.ValueOf(server)
		default:
			arg, err := example(in, function.Params[i].Name, function.Name, constants)
			if err != nil {
				recording.Error = err.Error()
				return recording
			}
			args[i] = arg
			if in.Kind() == reflect.String {
				sentinels[arg.String()] = function.Params[i].Name
			}
		}
	}

	var err error
	func() {
		defer func() {
			if recovered := recover(); recovered != nil {
				err = fmt.Errorf("panic: %v", recovered)
			}
		}()
		results := fn.Call(args)
		if last := results[len(results)-1]; !last.IsNil() {
			err, _ = last.Interface().(error)
		}
	}()

	switch {
	case transport.request != nil:
		recording.Request = transport.request
		recording.Body = transport.body
	case err != nil:
		recording.Error = fmt.Sprintf("the function failed before sending: %v", err)
		return recording
	default:
		recording.Error = "the function returned without sending a request"
		return recording
	}

	u := recording.Request.URL
	base, _ := url.Parse(BaseURL)
	escaped := u.EscapedPath()
	if u.Scheme != base.Scheme || u.Host != base.Host || !strings.HasPrefix(escaped, base.Path) {
		recording.Error = "the request is not relative to the base URL: " + u.String()
		recording.Request = nil
		return recording
	}

	// The placeholders take the names of the OpenAPI, such as handleId for
	// the parameter handleID.
	names := map[string]string{}
	if operation != nil {
		for _, name := range operation.PathParameters {
			names[GoParameterName(name)] = name
		}
	}
	for sentinel, name := range sentinels {
		if openAPIName, ok := names[name]; ok {
			sentinels[sentinel] = openAPIName
		}
	}

	recording.PathTemplate, recording.PathParametersEncoded = derivePathTemplate(
		strings.TrimPrefix(escaped, base.Path), sentinels,
	)
	if len(function.Implements) == 1 {
		recording.EndpointPrefix = endpointPrefix(function.Implements[0].Path, recording.PathTemplate)
		recording.PathTemplate = recording.EndpointPrefix + recording.PathTemplate
	}
	return recording
}

// derivePathTemplate replaces the encoded sentinels in the escaped path with
// the names of the parameters, and tells whether each was encoded in
// base64url.
func derivePathTemplate(escapedPath string, sentinels map[string]string) (string, map[string]bool) {
	type parameter struct {
		name      string
		base64URL bool
	}
	byEncoded := map[string]parameter{}
	for value, name := range sentinels {
		byEncoded[base64.RawURLEncoding.EncodeToString([]byte(value))] = parameter{name, true}
		byEncoded[url.PathEscape(value)] = parameter{name, false}
	}

	encoded := map[string]bool{}
	segments := strings.Split(escapedPath, "/")
	for i, segment := range segments {
		if p, ok := byEncoded[segment]; ok {
			segments[i] = "{" + p.name + "}"
			encoded[p.name] = p.base64URL
		} else if unescaped, err := url.PathUnescape(segment); err == nil {
			segments[i] = unescaped
		}
	}
	return strings.Join(segments, "/"), encoded
}

var endpointPrefixRe = regexp.MustCompile(`^(/[a-z][a-z-]*)?$`)

// endpointPrefix infers the prefix which a function leaves to the endpoint:
// what the declared path of the operation (/aas/asset-information) has
// before the recorded one (/asset-information). It is inferred only if it is
// a single literal segment, so that a wrong path can not be explained away
// as a prefix; [CheckDynamic] checks that all the functions of a package
// share the same prefix.
func endpointPrefix(declared string, recorded string) string {
	if recorded == declared || !strings.HasSuffix(declared, recorded) {
		return ""
	}
	prefix := declared[:len(declared)-len(recorded)]
	if !endpointPrefixRe.MatchString(prefix) || (recorded != "" && !strings.HasPrefix(recorded, "/")) {
		return ""
	}
	return prefix
}

var (
	dateTimeRe = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}(\.\d+)?(Z|[+-]\d{2}:\d{2})$`)
	integerRe  = regexp.MustCompile(`^-?\d+$`)
)

func checkQueryValue(parameter Parameter, value string) string {
	if parameter.Base64URL {
		if strings.Contains(value, "=") {
			return fmt.Sprintf("expected base64url without padding, but got %q", value)
		}
		decoded, err := base64.RawURLEncoding.Strict().DecodeString(value)
		if err != nil || !utf8.Valid(decoded) {
			return fmt.Sprintf("expected UTF-8 base64url, but got %q", value)
		}
		return ""
	}

	schema := parameter.Schema
	if values, ok := schema["enum"].([]any); ok && !slices.Contains(values, any(value)) {
		return fmt.Sprintf("expected one of %v, but got %q", values, value)
	}
	switch {
	case schema["format"] == "date-time" && !dateTimeRe.MatchString(value):
		return fmt.Sprintf("expected a date-time, but got %q", value)
	case schema["type"] == "integer" && !integerRe.MatchString(value):
		return fmt.Sprintf("expected an integer, but got %q", value)
	case schema["type"] == "boolean" && value != "true" && value != "false":
		return fmt.Sprintf("expected a boolean, but got %q", value)
	}
	return ""
}

func mediaTypes(header string) []string {
	var result []string
	for _, part := range strings.Split(header, ",") {
		if strings.TrimSpace(part) == "" {
			continue
		}
		mediaType, _, err := mime.ParseMediaType(part)
		if err != nil {
			mediaType = strings.ToLower(strings.TrimSpace(strings.Split(part, ";")[0]))
		}
		result = append(result, mediaType)
	}
	return result
}

// Check checks recording against the operations, and lists the errors.
func Check(recording Recording, operations map[string]*Operation) []string {
	function := recording.Func
	if len(function.Implements) != 1 {
		return []string{"the function states no single operation"}
	}
	implements := function.Implements[0]
	operation := operations[implements.OperationID]
	if operation == nil {
		return []string{fmt.Sprintf("the operation %s is not in the OpenAPI", implements.OperationID)}
	}
	if recording.Request == nil {
		return []string{recording.Error}
	}
	request := recording.Request

	var errs []string
	report := func(format string, args ...any) {
		errs = append(errs, fmt.Sprintf(format, args...))
	}

	if request.Method != operation.Method {
		report("expected the method %s, but got %s", operation.Method, request.Method)
	}
	if recording.PathTemplate != operation.Path {
		report("expected the path %s, but got %s", operation.Path, recording.PathTemplate)
	}
	if implements.Method != operation.Method || implements.Path != operation.Path {
		report("the doc comment states %s %s, but the OpenAPI gives %s %s",
			implements.Method, implements.Path, operation.Method, operation.Path)
	}

	asGiven := pathParametersAsGiven[operation.ID]
	for _, name := range sortedKeys(recording.PathParametersEncoded) {
		isBase64URL := recording.PathParametersEncoded[name]
		parameter, ok := operation.Parameters[name]
		if !ok {
			continue
		}
		expected := parameter.Base64URL && !slices.Contains(asGiven, name)
		describe := func(base64URL bool) string {
			if base64URL {
				return "base64url-encoded"
			}
			return "as it is"
		}
		if expected != isBase64URL {
			report("expected the path parameter %s %s, but got it %s", name, describe(expected), describe(isBase64URL))
		}
	}

	query, err := url.ParseQuery(request.URL.RawQuery)
	if err != nil {
		report("the query %q can not be parsed: %v", request.URL.RawQuery, err)
	}
	for _, name := range sortedKeys(query) {
		parameter, ok := operation.Parameters[name]
		if !ok || parameter.In != "query" {
			report("the query parameter %s is not in the OpenAPI", name)
			continue
		}
		for _, value := range query[name] {
			if message := checkQueryValue(parameter, value); message != "" {
				report("query parameter %s: %s", name, message)
			}
		}
	}

	contentType := request.Header.Get("Content-Type")
	hasBody := len(recording.Body) > 0
	switch {
	case operation.RequestContentTypes == nil && hasBody:
		report("the OpenAPI defines no request body, but the function sent one")
	case operation.RequestContentTypes != nil && !hasBody:
		report("the OpenAPI defines a request body, but the function sent none")
	case operation.RequestContentTypes != nil:
		got := mediaTypes(contentType)
		if len(got) == 0 || !slices.Contains(operation.RequestContentTypes, got[0]) {
			report("expected the Content-Type in %v, but got %q", operation.RequestContentTypes, contentType)
		}
	}

	for _, mediaType := range mediaTypes(request.Header.Get("Accept")) {
		if mediaType != "*/*" && !operation.ResponseMediaTypes[mediaType] {
			report("Accept gives %s, which is not among the media types of the responses %v",
				mediaType, sortedKeys(operation.ResponseMediaTypes))
		}
	}

	if !slices.ContainsFunc(recording.ResultTypes, func(t string) bool { return operation.ResultTypes[t] }) {
		report("expected the result type in %v for the success responses %v, but got %s",
			sortedKeys(operation.ResultTypes), operation.SuccessSchemas, strings.Join(recording.ResultTypes, ", "))
	}
	return errs
}

// CheckDynamic checks all the recordings, and lists the findings: those of
// [Check] for each, and the packages whose functions are relative to
// different endpoints.
func CheckDynamic(recordings []Recording, operations map[string]*Operation) []Finding {
	var findings []Finding
	prefixes := map[string]map[string]bool{}
	for _, recording := range recordings {
		function := recording.Func
		for _, message := range Check(recording, operations) {
			findings = append(findings, Finding{
				Package: function.Package.Name, Pos: function.Pos, Subject: function.QualifiedName(), Message: message,
			})
		}
		if recording.Request != nil {
			if prefixes[function.Package.Name] == nil {
				prefixes[function.Package.Name] = map[string]bool{}
			}
			prefixes[function.Package.Name][recording.EndpointPrefix] = true
		}
	}
	for _, name := range sortedKeys(prefixes) {
		if len(prefixes[name]) > 1 {
			found := sortedKeys(prefixes[name])
			sort.Strings(found)
			findings = append(findings, Finding{
				Package: name, Subject: name,
				Message: fmt.Sprintf("the functions of the package are relative to different endpoints: %q", found),
			})
		}
	}
	return findings
}
