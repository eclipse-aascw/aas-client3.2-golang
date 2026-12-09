// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

// The paths of the Submodel API are relative to the endpoint of the
// submodel, without the prefix /submodel, since a registry lists that
// endpoint as the address of the submodel itself. A Submodel Repository
// serves the same operations under /submodels/{submodelIdentifier}. Hence
// we check every function against its counterpart in the repository: with the
// endpoint as the base URL, both send the very same request.

package submodel_test

import (
	"bytes"
	"encoding/base64"
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"net/http"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	"github.com/eclipse-aascw/aas-client3.2-golang/internal/golden"
	"github.com/eclipse-aascw/aas-client3.2-golang/internal/multipart"
	"github.com/eclipse-aascw/aas-client3.2-golang/submodel"
	"github.com/eclipse-aascw/aas-client3.2-golang/submodelrepository"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

// submodelID is the identifier of the example submodel; it contains
// characters which need encoding.
const submodelID = "https://example.com/ids/sm/1?x=ü"

const idShortPath = "motor.list[0]"

const handleID = "handle/1"

// submodelEndpoint is the endpoint of the example submodel in a repository.
var submodelEndpoint = golden.BaseURL + "/submodels/" + base64.RawURLEncoding.EncodeToString([]byte(submodelID))

// drop drops the result of an operation, so that only its request counts.
func drop[T any](_ T, err error) error {
	return err
}

func exampleProperty() *types.Property {
	property := types.NewProperty(types.DataTypeDefXSDInt)
	property.SetIDShort(new("speed"))
	property.SetValue(new("5"))
	return property
}

func exampleSubmodel() *types.Submodel {
	aSubmodel := types.NewSubmodel(submodelID)
	aSubmodel.SetIDShort(new("motor"))
	aSubmodel.SetSubmodelElements([]types.ISubmodelElement{exampleProperty()})
	return aSubmodel
}

func exampleSubmodelMetadata() *types.SubmodelMetadata {
	submodelMetadata := types.NewSubmodelMetadata(submodelID)
	submodelMetadata.SetIDShort(new("motor"))
	return submodelMetadata
}

func examplePropertyMetadata() *types.PropertyMetadata {
	propertyMetadata := types.NewPropertyMetadata(types.DataTypeDefXSDInt)
	propertyMetadata.SetIDShort(new("speed"))
	return propertyMetadata
}

func exampleOperationRequest() *types.OperationRequest {
	request := types.NewOperationRequest()
	request.SetInputArguments([]types.IOperationVariable{types.NewOperationVariable(exampleProperty())})
	return request
}

func exampleOperationRequestValueOnly() *types.OperationRequestValueOnly {
	request := types.NewOperationRequestValueOnly()
	request.SetInputArguments(types.JsonObject{"count": 5})
	return request
}

func exampleOperationRequestAsync() *types.OperationRequestAsync {
	request := types.NewOperationRequestAsync("PT1S")
	request.SetInputArguments([]types.IOperationVariable{types.NewOperationVariable(exampleProperty())})
	return request
}

func exampleOperationRequestAsyncValueOnly() *types.OperationRequestAsyncValueOnly {
	request := types.NewOperationRequestAsyncValueOnly("PT1S")
	request.SetInputArguments(types.JsonObject{"count": 5})
	return request
}

// record sends the request of call to a fake server at baseURL, and renders
// it as in the golden files.
func record(t *testing.T, baseURL string, call func(client.Server) error) string {
	t.Helper()

	server, transport := golden.NewServer(golden.Response{StatusCode: http.StatusTeapot})
	server.BaseURL = baseURL
	_ = call(server)

	exchanges := transport.Exchanges()
	if len(exchanges) != 1 {
		t.Fatalf("expected a single request, but got %d", len(exchanges))
	}
	rendered, err := golden.Render(exchanges[0])
	if err != nil {
		t.Fatal(err)
	}
	return rendered
}

// fixBoundary fixes the boundary of the multipart bodies, so that the
// requests of the uploads are comparable.
func fixBoundary(t *testing.T) {
	original := multipart.NewBoundary
	multipart.NewBoundary = func() string { return "boundary" }
	t.Cleanup(func() { multipart.NewBoundary = original })
}

// exportedFunctions gives the names of the exported functions of the package
// in the working directory.
func exportedFunctions(t *testing.T) []string {
	t.Helper()

	paths, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}

	var names []string
	for _, path := range paths {
		if strings.HasSuffix(path, "_test.go") {
			continue
		}
		file, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.SkipObjectResolution)
		if err != nil {
			t.Fatal(err)
		}
		for _, decl := range file.Decls {
			if fn, ok := decl.(*ast.FuncDecl); ok && fn.Recv == nil && fn.Name.IsExported() {
				names = append(names, fn.Name.Name)
			}
		}
	}
	slices.Sort(names)
	return names
}

// counterpart pairs a function of the package with its counterpart in the
// repository.
type counterpart struct {
	name       string
	api        func(client.Server) error
	repository func(client.Server) error
}

// counterparts pairs the operations of the Submodel API with those of the
// repository. The query parameters which both have are set.
func counterparts(t *testing.T) []counterpart {
	ctx := t.Context()
	level := new(types.LevelCore)
	extent := new(types.ExtentWithBlobValue)
	limit := new(7)
	cursor := new("abc")
	content := func() *bytes.Reader { return bytes.NewReader([]byte("some content")) }
	fileName := new("manual.pdf")
	contentType := new("application/pdf")

	type s = client.Server
	return []counterpart{
		{"GetSubmodel",
			func(server s) error {
				return drop(submodel.GetSubmodel(ctx, server,
					&submodel.GetSubmodelOptions{Level: level, Extent: extent}))
			},
			func(server s) error {
				return drop(submodelrepository.GetSubmodelByID(ctx, server, submodelID,
					&submodelrepository.GetSubmodelByIDOptions{Level: level, Extent: extent}))
			}},
		{"PutSubmodel",
			func(server s) error { return submodel.PutSubmodel(ctx, server, exampleSubmodel()) },
			func(server s) error {
				return submodelrepository.PutSubmodelByID(ctx, server, submodelID, exampleSubmodel())
			}},
		{"PatchSubmodel",
			func(server s) error { return submodel.PatchSubmodel(ctx, server, exampleSubmodel()) },
			func(server s) error {
				return submodelrepository.PatchSubmodelByID(ctx, server, submodelID, exampleSubmodel())
			}},
		{"GetSubmodelMetadata",
			func(server s) error { return drop(submodel.GetSubmodelMetadata(ctx, server)) },
			func(server s) error { return drop(submodelrepository.GetSubmodelByIDMetadata(ctx, server, submodelID)) }},
		{"PatchSubmodelMetadata",
			func(server s) error {
				return submodel.PatchSubmodelMetadata(ctx, server, exampleSubmodelMetadata())
			},
			func(server s) error {
				return submodelrepository.PatchSubmodelByIDMetadata(ctx, server, submodelID, exampleSubmodelMetadata())
			}},
		{"GetSubmodelValueOnly",
			func(server s) error {
				return drop(submodel.GetSubmodelValueOnly(ctx, server,
					&submodel.GetSubmodelValueOnlyOptions{Level: level, Extent: extent}))
			},
			func(server s) error {
				return drop(submodelrepository.GetSubmodelByIDValueOnly(ctx, server, submodelID,
					&submodelrepository.GetSubmodelByIDValueOnlyOptions{Level: level, Extent: extent}))
			}},
		{"PatchSubmodelValueOnly",
			func(server s) error {
				return submodel.PatchSubmodelValueOnly(ctx, server, exampleSubmodel())
			},
			func(server s) error {
				return submodelrepository.PatchSubmodelByIDValueOnly(ctx, server, submodelID, exampleSubmodel())
			}},
		{"GetSubmodelReference",
			func(server s) error { return drop(submodel.GetSubmodelReference(ctx, server)) },
			func(server s) error {
				return drop(submodelrepository.GetSubmodelByIDReference(ctx, server, submodelID))
			}},
		{"GetSubmodelPath",
			func(server s) error {
				return drop(submodel.GetSubmodelPath(ctx, server,
					&submodel.GetSubmodelPathOptions{Level: level}))
			},
			func(server s) error {
				return drop(submodelrepository.GetSubmodelByIDPath(ctx, server, submodelID,
					&submodelrepository.GetSubmodelByIDPathOptions{Level: level}))
			}},
		{"GetAllSubmodelElements",
			func(server s) error {
				return drop(submodel.GetAllSubmodelElements(ctx, server,
					&submodel.GetAllSubmodelElementsOptions{Limit: limit, Cursor: cursor, Level: level, Extent: extent}))
			},
			func(server s) error {
				return drop(submodelrepository.GetAllSubmodelElements(ctx, server, submodelID,
					&submodelrepository.GetAllSubmodelElementsOptions{
						Limit: limit, Cursor: cursor, Level: level, Extent: extent,
					}))
			}},
		{"PostSubmodelElement",
			func(server s) error {
				return drop(submodel.PostSubmodelElement(ctx, server, exampleProperty()))
			},
			func(server s) error {
				return drop(submodelrepository.PostSubmodelElement(ctx, server, submodelID, exampleProperty()))
			}},
		{"GetAllSubmodelElementsMetadata",
			func(server s) error {
				return drop(submodel.GetAllSubmodelElementsMetadata(ctx, server,
					&submodel.GetAllSubmodelElementsMetadataOptions{Limit: limit, Cursor: cursor}))
			},
			func(server s) error {
				return drop(submodelrepository.GetAllSubmodelElementsMetadata(ctx, server, submodelID,
					&submodelrepository.GetAllSubmodelElementsMetadataOptions{Limit: limit, Cursor: cursor}))
			}},
		{"GetAllSubmodelElementsValueOnly",
			func(server s) error {
				return drop(submodel.GetAllSubmodelElementsValueOnly(ctx, server,
					&submodel.GetAllSubmodelElementsValueOnlyOptions{Limit: limit, Cursor: cursor, Level: level, Extent: extent}))
			},
			func(server s) error {
				return drop(submodelrepository.GetAllSubmodelElementsValueOnly(ctx, server, submodelID,
					&submodelrepository.GetAllSubmodelElementsValueOnlyOptions{
						Limit: limit, Cursor: cursor, Level: level, Extent: extent,
					}))
			}},
		{"GetAllSubmodelElementsReference",
			func(server s) error {
				return drop(submodel.GetAllSubmodelElementsReference(ctx, server,
					&submodel.GetAllSubmodelElementsReferenceOptions{Limit: limit, Cursor: cursor}))
			},
			func(server s) error {
				return drop(submodelrepository.GetAllSubmodelElementsReference(ctx, server, submodelID,
					&submodelrepository.GetAllSubmodelElementsReferenceOptions{Limit: limit, Cursor: cursor}))
			}},
		{"GetAllSubmodelElementsPath",
			func(server s) error {
				return drop(submodel.GetAllSubmodelElementsPath(ctx, server,
					&submodel.GetAllSubmodelElementsPathOptions{Limit: limit, Cursor: cursor, Level: level}))
			},
			func(server s) error {
				return drop(submodelrepository.GetAllSubmodelElementsPath(ctx, server, submodelID,
					&submodelrepository.GetAllSubmodelElementsPathOptions{Limit: limit, Cursor: cursor, Level: level}))
			}},
		{"GetSubmodelElementByPath",
			func(server s) error {
				return drop(submodel.GetSubmodelElementByPath(ctx, server, idShortPath,
					&submodel.GetSubmodelElementByPathOptions{Level: level, Extent: extent}))
			},
			func(server s) error {
				return drop(submodelrepository.GetSubmodelElementByPath(ctx, server, submodelID, idShortPath,
					&submodelrepository.GetSubmodelElementByPathOptions{Level: level, Extent: extent}))
			}},
		{"PostSubmodelElementByPath",
			func(server s) error {
				return drop(submodel.PostSubmodelElementByPath(ctx, server, idShortPath, exampleProperty()))
			},
			func(server s) error {
				return drop(submodelrepository.PostSubmodelElementByPath(
					ctx, server, submodelID, idShortPath, exampleProperty()))
			}},
		{"PutSubmodelElementByPath",
			func(server s) error {
				return submodel.PutSubmodelElementByPath(ctx, server, idShortPath, exampleProperty())
			},
			func(server s) error {
				return submodelrepository.PutSubmodelElementByPath(ctx, server, submodelID, idShortPath, exampleProperty())
			}},
		{"PatchSubmodelElementByPath",
			func(server s) error {
				return submodel.PatchSubmodelElementByPath(ctx, server, idShortPath, exampleProperty())
			},
			func(server s) error {
				return submodelrepository.PatchSubmodelElementByPath(ctx, server, submodelID, idShortPath, exampleProperty())
			}},
		{"DeleteSubmodelElementByPath",
			func(server s) error { return submodel.DeleteSubmodelElementByPath(ctx, server, idShortPath) },
			func(server s) error {
				return submodelrepository.DeleteSubmodelElementByPath(ctx, server, submodelID, idShortPath)
			}},
		{"GetSubmodelElementByPathMetadata",
			func(server s) error {
				return drop(submodel.GetSubmodelElementByPathMetadata(ctx, server, idShortPath))
			},
			func(server s) error {
				return drop(submodelrepository.GetSubmodelElementByPathMetadata(ctx, server, submodelID, idShortPath))
			}},
		{"PatchSubmodelElementByPathMetadata",
			func(server s) error {
				return submodel.PatchSubmodelElementByPathMetadata(
					ctx, server, idShortPath, examplePropertyMetadata())
			},
			func(server s) error {
				return submodelrepository.PatchSubmodelElementByPathMetadata(
					ctx, server, submodelID, idShortPath, examplePropertyMetadata())
			}},
		{"GetSubmodelElementByPathValueOnly",
			func(server s) error {
				return drop(submodel.GetSubmodelElementByPathValueOnly(ctx, server, idShortPath,
					&submodel.GetSubmodelElementByPathValueOnlyOptions{Level: level, Extent: extent}))
			},
			func(server s) error {
				return drop(submodelrepository.GetSubmodelElementByPathValueOnly(ctx, server, submodelID, idShortPath,
					&submodelrepository.GetSubmodelElementByPathValueOnlyOptions{Level: level, Extent: extent}))
			}},
		{"PatchSubmodelElementByPathValueOnly",
			func(server s) error {
				return submodel.PatchSubmodelElementByPathValueOnly(
					ctx, server, idShortPath, exampleProperty())
			},
			func(server s) error {
				return submodelrepository.PatchSubmodelElementByPathValueOnly(
					ctx, server, submodelID, idShortPath, exampleProperty())
			}},
		{"GetSubmodelElementByPathReference",
			func(server s) error {
				return drop(submodel.GetSubmodelElementByPathReference(ctx, server, idShortPath))
			},
			func(server s) error {
				return drop(submodelrepository.GetSubmodelElementByPathReference(ctx, server, submodelID, idShortPath))
			}},
		{"GetSubmodelElementByPathPath",
			func(server s) error {
				return drop(submodel.GetSubmodelElementByPathPath(ctx, server, idShortPath,
					&submodel.GetSubmodelElementByPathPathOptions{Level: level}))
			},
			func(server s) error {
				return drop(submodelrepository.GetSubmodelElementByPathPath(ctx, server, submodelID, idShortPath,
					&submodelrepository.GetSubmodelElementByPathPathOptions{Level: level}))
			}},
		{"GetFileByPath",
			func(server s) error { return drop(submodel.GetFileByPath(ctx, server, idShortPath)) },
			func(server s) error {
				return drop(submodelrepository.GetFileByPath(ctx, server, submodelID, idShortPath))
			}},
		{"PutFileByPath",
			func(server s) error {
				return submodel.PutFileByPath(ctx, server, idShortPath, content(),
					&submodel.PutFileByPathOptions{FileName: fileName, ContentType: contentType})
			},
			func(server s) error {
				return submodelrepository.PutFileByPath(ctx, server, submodelID, idShortPath, content(),
					&submodelrepository.PutFileByPathOptions{FileName: fileName, ContentType: contentType})
			}},
		{"DeleteFileByPath",
			func(server s) error { return submodel.DeleteFileByPath(ctx, server, idShortPath) },
			func(server s) error {
				return submodelrepository.DeleteFileByPath(ctx, server, submodelID, idShortPath)
			}},
		{"InvokeOperation",
			func(server s) error {
				return drop(submodel.InvokeOperation(ctx, server, idShortPath, exampleOperationRequest()))
			},
			func(server s) error {
				return drop(submodelrepository.InvokeOperation(
					ctx, server, submodelID, idShortPath, exampleOperationRequest()))
			}},
		{"InvokeOperationSyncValueOnly",
			func(server s) error {
				return drop(submodel.InvokeOperationSyncValueOnly(
					ctx, server, idShortPath, exampleOperationRequestValueOnly()))
			},
			func(server s) error {
				return drop(submodelrepository.InvokeOperationValueOnly(
					ctx, server, submodelID, idShortPath, exampleOperationRequestValueOnly()))
			}},
		{"InvokeOperationAsync",
			func(server s) error {
				return drop(submodel.InvokeOperationAsync(
					ctx, server, idShortPath, exampleOperationRequestAsync()))
			},
			func(server s) error {
				return drop(submodelrepository.InvokeOperationAsync(
					ctx, server, submodelID, idShortPath, exampleOperationRequestAsync()))
			}},
		{"InvokeOperationAsyncValueOnly",
			func(server s) error {
				return drop(submodel.InvokeOperationAsyncValueOnly(
					ctx, server, idShortPath, exampleOperationRequestAsyncValueOnly()))
			},
			func(server s) error {
				return drop(submodelrepository.InvokeOperationAsyncValueOnly(
					ctx, server, submodelID, idShortPath, exampleOperationRequestAsyncValueOnly()))
			}},
		{"GetOperationAsyncStatus",
			func(server s) error {
				return drop(submodel.GetOperationAsyncStatus(ctx, server, idShortPath, handleID))
			},
			func(server s) error {
				return drop(submodelrepository.GetOperationAsyncStatus(ctx, server, submodelID, idShortPath, handleID))
			}},
		{"GetOperationAsyncResult",
			func(server s) error {
				return drop(submodel.GetOperationAsyncResult(ctx, server, idShortPath, handleID))
			},
			func(server s) error {
				return drop(submodelrepository.GetOperationAsyncResult(ctx, server, submodelID, idShortPath, handleID))
			}},
		{"GetOperationAsyncResultValueOnly",
			func(server s) error {
				return drop(submodel.GetOperationAsyncResultValueOnly(ctx, server, idShortPath, handleID))
			},
			func(server s) error {
				return drop(submodelrepository.GetOperationAsyncResultValueOnly(
					ctx, server, submodelID, idShortPath, handleID))
			}},
	}
}

func TestSameRequestsAsTheRepository(t *testing.T) {
	fixBoundary(t)

	pairs := counterparts(t)
	for _, pair := range pairs {
		t.Run(pair.name, func(t *testing.T) {
			expected := record(t, golden.BaseURL, pair.repository)
			got := record(t, submodelEndpoint, pair.api)
			if got != expected {
				t.Fatalf("expected the request of the repository:\n%s\ngot:\n%s", expected, got)
			}
		})
	}

	var covered []string
	for _, pair := range pairs {
		covered = append(covered, pair.name)
	}
	slices.Sort(covered)

	if exported := exportedFunctions(t); !slices.Equal(exported, covered) {
		t.Fatalf("expected the checked functions to be the exported ones %v, but got %v", exported, covered)
	}
	if len(covered) != 36 {
		t.Fatalf("expected the 36 operations of the Submodel API, but got %d", len(covered))
	}
}

func TestTheEndpointIsTheSubmodel(t *testing.T) {
	server, transport := golden.NewServer(golden.Respond(t, types.NewSubmodel(submodelID), http.StatusOK))
	server.BaseURL = submodelEndpoint

	got, err := submodel.GetSubmodel(t.Context(), server,
		&submodel.GetSubmodelOptions{Level: new(types.LevelCore)})
	if err != nil {
		t.Fatal(err)
	}
	if got.ID() != submodelID {
		t.Fatalf("unexpected identifier: %q", got.ID())
	}

	exchanges := transport.Exchanges()
	if expected := submodelEndpoint + "?level=core"; len(exchanges) != 1 ||
		exchanges[0].Request.URL.String() != expected {
		t.Fatalf("expected a single request to %s, but got %v", expected, exchanges)
	}
}

func TestPutSubmodelOnlyReplaces(t *testing.T) {
	server, _ := golden.NewServer(golden.NoContent())
	if err := submodel.PutSubmodel(t.Context(), server, exampleSubmodel()); err != nil {
		t.Fatal(err)
	}

	server, _ = golden.NewServer(golden.Respond(t, types.NewSubmodel(submodelID), http.StatusCreated))
	err := submodel.PutSubmodel(t.Context(), server, exampleSubmodel())
	var httpError *client.HTTPError
	if !errors.As(err, &httpError) || httpError.StatusCode != http.StatusCreated {
		t.Fatalf("expected an HTTP error with the status 201, but got %v", err)
	}
}
