// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package conformance

import (
	"bytes"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"
)

// OpenAPIDir is the directory of the vendored OpenAPI, relative to the root
// of the repository.
const OpenAPIDir = "testdata/openapi"

// Paths of the JSON copies of the OpenAPI documents (see
// _dev_scripts/openapi_to_json.py), relative to the root of the repository.
const (
	EntireAPICollectionPath = OpenAPIDir + "/Entire-API-Collection-V3.2.json"
	Part2APISchemasPath     = OpenAPIDir + "/Part2-API-Schemas-openapi.json"
	ProfilesDir             = OpenAPIDir + "/profiles"
)

// coreModule is the module of aas-core3.2-golang, whose package types gives
// the result types.
const coreModule = "github.com/eclipse-aascw/aas-core3.2-golang"

// resultTypeDeviations are the result types of the client which deviate on
// purpose from the schemas of the success responses, by the operation IDs,
// as in the Python client. All the other result types are derived from the
// schemas; every new deviation needs to be added here deliberately.
var resultTypeDeviations = map[string][]string{
	// The description with all the profiles as strings, including the
	// proprietary ones which aas-core3.2-golang does not know.
	"GetSelfDescription": {"[]string"},
	// The status of a bulk operation tells also when it is finished, since
	// the client does not follow the redirect to the result, which the server
	// may delete once it has been fetched.
	"BulkGetAsyncStatus": {"*asyncbulk.BulkStatus"},
	// The prose of Part 2 lets the query give the descriptors or only their
	// identifiers, but the OpenAPI lists only the descriptors in the result.
	"QueryAssetAdministrationShellDescriptors": {"page of string"},
}

// pathParametersAsGiven are the path parameters which the client takes as
// the path segment, already encoded, by the operation IDs: the handles of
// the asynchronous invocations and of the bulk operations, which the server
// gives in Location and the client sends back as given.
var pathParametersAsGiven = func() map[string][]string {
	result := map[string][]string{
		"BulkGetAsyncStatus": {"handleId"},
		"BulkGetAsyncResult": {"handleId"},
	}
	for _, operation := range []string{
		"GetOperationAsyncStatus", "GetOperationAsyncResult", "GetOperationAsyncResult-ValueOnly",
	} {
		for _, suffix := range []string{"", "_AAS", "_AasRepository", "_SubmodelRepository"} {
			result[operation+suffix] = []string{"handleId"}
		}
	}
	return result
}()

// Parameter is a parameter of an operation in the OpenAPI.
type Parameter struct {
	Name string

	// In is path, query or header.
	In string

	// Base64URL tells whether the description asks for the UTF-8 base64url
	// encoding.
	Base64URL bool

	// Schema is the schema of the parameter, as given in the OpenAPI.
	Schema map[string]any
}

// Operation is an operation of the OpenAPI.
type Operation struct {
	ID     string
	Method string
	Path   string

	// Tag is the API group, such as "Submodel Repository API".
	Tag string

	// Order is the position of the operation in the entire API collection.
	Order int

	Parameters map[string]Parameter

	// PathParameters are the names of the path parameters, in the order of
	// the path.
	PathParameters []string

	// QueryParameters are the names of the query parameters, in the order
	// of the OpenAPI.
	QueryParameters []string

	// RequestContentTypes are the media types of the request body, nil if
	// the operation has no body.
	RequestContentTypes []string

	// MultipartFields are the names of the fields of a multipart body.
	MultipartFields []string

	// ResponseMediaTypes are the media types of all the responses,
	// including the errors.
	ResponseMediaTypes map[string]bool

	// SuccessSchemas describe the schemas of the success responses briefly,
	// "no content" for none.
	SuccessSchemas []string

	// ResultTypes are the descriptions of the Go result types which fit the
	// success responses (see [DescribeResultType]).
	ResultTypes map[string]bool
}

// SingleValue tells whether the query parameter allows only a single value,
// such as the deprecated level of GetAllSubmodels-Reference, which the client
// omits.
func (p Parameter) SingleValue() bool {
	values, ok := p.Schema["enum"].([]any)
	return ok && len(values) == 1
}

var pathParameterRe = regexp.MustCompile(`\{([^}]+)\}`)

func readJSON(path string) (map[string]any, []byte, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, nil, err
	}
	var document map[string]any
	if err := json.Unmarshal(data, &document); err != nil {
		return nil, nil, fmt.Errorf("%s: %w", path, err)
	}
	return document, data, nil
}

func object(value any) map[string]any {
	result, _ := value.(map[string]any)
	return result
}

func list(value any) []any {
	result, _ := value.([]any)
	return result
}

func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for key := range m {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

// refName gives the last segment of the reference of schema, or "".
func refName(schema map[string]any) string {
	reference, _ := schema["$ref"].(string)
	if reference == "" {
		return ""
	}
	return reference[strings.LastIndex(reference, "/")+1:]
}

// isReferenceToPart2 tells whether schema refers to a schema of the Part 2
// schemas: the entire collection refers to them by the relative path of the
// file, and the Part 2 schemas refer to each other locally.
func isReferenceToPart2(schema map[string]any) bool {
	reference, _ := schema["$ref"].(string)
	document, pointer, _ := strings.Cut(reference, "#")
	return strings.HasPrefix(pointer, "/components/schemas/") &&
		(document == "" || strings.HasSuffix(document, "Part2-API-Schemas/openapi.yaml"))
}

// LoadOperations loads the operations of the vendored OpenAPI by their IDs.
//
// root is the root of the repository. The result types are derived with the
// names of the types of aas-core3.2-golang, which are read from its sources,
// located with "go list".
func LoadOperations(root string) (map[string]*Operation, error) {
	spec, specData, err := readJSON(filepath.Join(root, EntireAPICollectionPath))
	if err != nil {
		return nil, err
	}
	schemas, _, err := readJSON(filepath.Join(root, Part2APISchemasPath))
	if err != nil {
		return nil, err
	}
	components := object(schemas["components"])

	classes, err := coreTypeNames(root)
	if err != nil {
		return nil, err
	}
	deriver := resultTypeDeriver{components: components, classes: classes}

	resolve := func(item map[string]any, kind string) map[string]any {
		if name := refName(item); name != "" {
			if resolved := object(object(components[kind])[name]); resolved != nil {
				return resolved
			}
		}
		return item
	}

	operations := map[string]*Operation{}
	for path, pathItemValue := range object(spec["paths"]) {
		pathItem := object(pathItemValue)
		var shared []map[string]any
		for _, parameter := range list(pathItem["parameters"]) {
			shared = append(shared, resolve(object(parameter), "parameters"))
		}

		for method, operationValue := range pathItem {
			if !slices.Contains([]string{"get", "post", "put", "patch", "delete"}, method) {
				continue
			}
			raw := object(operationValue)
			id, _ := raw["operationId"].(string)
			operation := &Operation{
				ID:                 id,
				Method:             strings.ToUpper(method),
				Path:               path,
				Order:              bytes.Index(specData, []byte(`"operationId": "`+id+`"`)),
				Parameters:         map[string]Parameter{},
				ResponseMediaTypes: map[string]bool{},
				ResultTypes:        map[string]bool{},
			}
			var tags []string
			for _, tag := range list(raw["tags"]) {
				tags = append(tags, fmt.Sprint(tag))
			}
			operation.Tag = strings.Join(tags, ", ")

			for _, match := range pathParameterRe.FindAllStringSubmatch(path, -1) {
				operation.PathParameters = append(operation.PathParameters, match[1])
			}

			parameters := slices.Clone(shared)
			for _, parameter := range list(raw["parameters"]) {
				parameters = append(parameters, resolve(object(parameter), "parameters"))
			}
			for _, parameter := range parameters {
				name, _ := parameter["name"].(string)
				in, _ := parameter["in"].(string)
				description, _ := parameter["description"].(string)
				if _, seen := operation.Parameters[name]; !seen && in == "query" {
					operation.QueryParameters = append(operation.QueryParameters, name)
				}
				operation.Parameters[name] = Parameter{
					Name:      name,
					In:        in,
					Base64URL: strings.Contains(strings.ToUpper(description), "BASE64-URL"),
					Schema:    object(parameter["schema"]),
				}
			}

			if body, ok := raw["requestBody"]; ok {
				content := object(resolve(object(body), "requestBodies")["content"])
				operation.RequestContentTypes = sortedKeys(content)
				if multipart := object(content["multipart/form-data"]); multipart != nil {
					operation.MultipartFields = sortedKeys(object(object(multipart["schema"])["properties"]))
				}
				if operation.RequestContentTypes == nil {
					operation.RequestContentTypes = []string{}
				}
			}

			responses := object(raw["responses"])
			for _, code := range sortedKeys(responses) {
				content := object(resolve(object(responses[code]), "responses")["content"])
				for mediaType := range content {
					operation.ResponseMediaTypes[mediaType] = true
				}
				if !strings.HasPrefix(code, "2") {
					continue
				}

				switch {
				case len(content) == 0:
					// The handle of an asynchronous operation is given in
					// Location, without a body.
					operation.SuccessSchemas = append(operation.SuccessSchemas, "no content")
					operation.ResultTypes["none"] = true
					operation.ResultTypes["types.IOperationHandle"] = true
				case len(content) > 1 || content["application/json"] == nil:
					// A response in other media types than JSON, or in
					// several, is streamed, since it can be large, or given
					// as text.
					if len(content) == 1 && content["text/plain"] != nil {
						operation.SuccessSchemas = append(operation.SuccessSchemas, "text")
						operation.ResultTypes["string"] = true
					} else {
						operation.SuccessSchemas = append(operation.SuccessSchemas, "binary")
						operation.ResultTypes["*client.Download"] = true
					}
				default:
					schema := object(object(content["application/json"])["schema"])
					operation.SuccessSchemas = append(operation.SuccessSchemas, describeSchema(schema))
					for _, resultType := range deriver.derive(schema, nil) {
						operation.ResultTypes[resultType] = true
					}
				}
			}
			for _, deviation := range resultTypeDeviations[id] {
				operation.ResultTypes[deviation] = true
			}

			operations[id] = operation
		}
	}
	return operations, nil
}

// describeSchema describes schema of a response briefly, such as "array of X".
func describeSchema(schema map[string]any) string {
	if name := refName(schema); name != "" {
		return name
	}
	if schema["type"] == "array" {
		return "array of " + describeSchema(object(schema["items"]))
	}
	for _, part := range list(schema["allOf"]) {
		if strings.HasSuffix(refName(object(part)), "PagedResult") {
			// The pages of the identifiers are given inline as the paged
			// result with the result of the type string.
			for _, other := range list(schema["allOf"]) {
				if result := object(object(object(other)["properties"])["result"]); result != nil {
					return "page of " + describeSchema(object(result["items"]))
				}
			}
		}
	}
	if schema["type"] == "string" && schema["format"] == "binary" {
		return "binary"
	}
	if kind, ok := schema["type"].(string); ok {
		return kind
	}
	return "unknown"
}

// resultTypeDeriver derives the Go result types which fit a JSON schema.
type resultTypeDeriver struct {
	components map[string]any

	// classes map the lower-case names of the types of aas-core3.2-golang
	// without the prefix I of the interfaces to their descriptions, such as
	// "submodel" to "types.ISubmodel".
	classes map[string]string
}

func (d resultTypeDeriver) resolve(schema map[string]any) map[string]any {
	if isReferenceToPart2(schema) {
		return object(object(d.components["schemas"])[refName(schema)])
	}
	return schema
}

func (d resultTypeDeriver) properties(schema map[string]any) map[string]any {
	result := map[string]any{}
	for key, value := range object(schema["properties"]) {
		result[key] = value
	}
	for _, part := range list(schema["allOf"]) {
		for key, value := range d.properties(d.resolve(object(part))) {
			result[key] = value
		}
	}
	return result
}

// derive gives the descriptions of the Go result types which fit schema, by
// the rules of the Python client:
//
//   - a schema with the name of a type of aas-core3.2-golang (ignoring the
//     case) is that type,
//   - a string is a string,
//   - an array is a slice of its items,
//   - a paged result is any page whose items fit ("page of X"),
//   - oneOf and anyOf are any of the alternatives, and
//   - everything else, which aas-core3.2-golang does not model, such as the
//     ValueOnly serializations, is types.JsonObject for an object and
//     types.JsonValue otherwise.
func (d resultTypeDeriver) derive(schema map[string]any, seen []string) []string {
	if name := refName(schema); name != "" {
		if class, ok := d.classes[strings.ToLower(name)]; ok {
			return []string{class}
		}
		if slices.Contains(seen, name) || !isReferenceToPart2(schema) {
			return []string{"types.JsonValue"}
		}
		return d.derive(d.resolve(schema), append(slices.Clone(seen), name))
	}

	alternatives := append(slices.Clone(list(schema["oneOf"])), list(schema["anyOf"])...)
	if len(alternatives) > 0 {
		var result []string
		anyClass := false
		for _, alternative := range alternatives {
			result = append(result, d.derive(object(alternative), seen)...)
			if _, ok := d.classes[strings.ToLower(refName(object(alternative)))]; ok {
				anyClass = true
			}
		}
		// Alternatives which aas-core3.2-golang does not model as a whole
		// are given as the JSON value.
		if !anyClass {
			result = append(result, "types.JsonValue")
		}
		return result
	}

	properties := d.properties(schema)
	if _, ok := properties["paging_metadata"]; ok {
		items := object(object(properties["result"])["items"])
		var result []string
		for _, item := range d.derive(items, seen) {
			result = append(result, "page of "+item)
		}
		return result
	}

	switch {
	case schema["type"] == "string":
		return []string{"string"}
	case schema["type"] == "array":
		var result []string
		for _, item := range d.derive(object(schema["items"]), seen) {
			result = append(result, "[]"+item)
		}
		return result
	case schema["type"] == "object" || len(properties) > 0:
		return []string{"types.JsonObject"}
	}
	return []string{"types.JsonValue"}
}

// coreTypeNames maps the lower-case names of the types of package types of
// aas-core3.2-golang, without the prefix I of the interfaces, to their
// descriptions, such as "submodel" to "types.ISubmodel".
func coreTypeNames(root string) (map[string]string, error) {
	command := exec.Command("go", "list", "-m", "-f", "{{.Dir}}", coreModule)
	command.Dir = root
	output, err := command.Output()
	if err != nil {
		return nil, fmt.Errorf("locate %s with go list: %w", coreModule, err)
	}
	dir := filepath.Join(strings.TrimSpace(string(output)), "types")

	fset := token.NewFileSet()
	matches, err := filepath.Glob(filepath.Join(dir, "*.go"))
	if err != nil {
		return nil, err
	}
	result := map[string]string{}
	others := map[string]string{}
	for _, path := range matches {
		if strings.HasSuffix(path, "_test.go") {
			continue
		}
		file, err := parser.ParseFile(fset, path, nil, parser.SkipObjectResolution)
		if err != nil {
			return nil, err
		}
		for _, decl := range file.Decls {
			gen, ok := decl.(*ast.GenDecl)
			if !ok || gen.Tok != token.TYPE {
				continue
			}
			for _, spec := range gen.Specs {
				typeSpec := spec.(*ast.TypeSpec)
				name := typeSpec.Name.Name
				if !ast.IsExported(name) {
					continue
				}
				if _, isInterface := typeSpec.Type.(*ast.InterfaceType); isInterface &&
					len(name) > 1 && name[0] == 'I' {
					result[strings.ToLower(name[1:])] = "types." + name
				} else {
					others[strings.ToLower(name)] = "types." + name
				}
			}
		}
	}
	// The interfaces take precedence over the structs which implement them.
	for key, value := range others {
		if _, ok := result[key]; !ok {
			result[key] = value
		}
	}
	return result, nil
}
