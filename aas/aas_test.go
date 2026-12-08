// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

// The paths of the Asset Administration Shell API are relative to the
// endpoint of the shell, without the prefix /aas, since a registry lists that
// endpoint as the address of the shell itself. An Asset Administration Shell
// Repository serves the same operations under /shells/{aasIdentifier}. Hence
// we check every function against its counterpart in the repository: with the
// endpoint as the base URL, both send the very same request.

package aas_test

import (
	"bytes"
	"encoding/base64"
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"io"
	"net/http"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/eclipse-aascw/aas-client3.2-golang/aas"
	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	"github.com/eclipse-aascw/aas-client3.2-golang/internal/golden"
	"github.com/eclipse-aascw/aas-client3.2-golang/internal/multipart"
	"github.com/eclipse-aascw/aas-client3.2-golang/submodelrepository"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

// aasID is the identifier of the example shell; it contains characters which
// need encoding.
const aasID = "https://example.com/ids/aas/1?x=ü"

// submodelID is the identifier of the example submodel; it contains
// characters which need encoding.
const submodelID = "https://example.com/ids/sm/1?x=ü"

const idShortPath = "motor.list[0]"

const handleID = "handle/1"

// aasEndpoint is the endpoint of the example shell in a repository.
var aasEndpoint = golden.BaseURL + "/shells/" + base64.RawURLEncoding.EncodeToString([]byte(aasID))

// dir is the directory of the golden files of the Asset Administration Shell
// Repository in testdata/; the requests of the shell are the same.
const dir = "aas_repository/"

// goldenEndpoint is the endpoint of the shell urn:example:aas:1 of the golden
// files of the Asset Administration Shell Repository.
const goldenEndpoint = golden.BaseURL + "/shells/dXJuOmV4YW1wbGU6YWFzOjE"

// none adapts an operation without a result to golden.Call.
func none(err error) (struct{}, error) {
	return struct{}{}, err
}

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
	submodel := types.NewSubmodel(submodelID)
	submodel.SetIDShort(new("motor"))
	submodel.SetSubmodelElements([]types.ISubmodelElement{exampleProperty()})
	return submodel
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

func exampleShell() *types.AssetAdministrationShell {
	assetInformation := types.NewAssetInformation(types.AssetKindInstance)
	assetInformation.SetGlobalAssetID(new("urn:example:asset:1"))
	shell := types.NewAssetAdministrationShell("urn:example:aas:1", assetInformation)
	shell.SetIDShort(new("someShell"))
	return shell
}

func exampleAssetInformation() *types.AssetInformation {
	assetInformation := types.NewAssetInformation(types.AssetKindInstance)
	assetInformation.SetGlobalAssetID(new("urn:example:asset:1"))
	return assetInformation
}

func exampleSubmodelReference() *types.Reference {
	return types.NewReference(
		types.ReferenceTypesModelReference,
		[]types.IKey{types.NewKey(types.KeyTypesSubmodel, submodelID)},
	)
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

// submodelCounterparts pairs the operations on the submodels through the
// shell with those of the repository.
//
// The paths of the Asset Administration Shell Repository through the shell,
// /shells/{aasIdentifier}/submodels/{submodelIdentifier}, are those of the
// Submodel Repository below the endpoint of the shell, so the functions of
// submodelrepository with the endpoint as the base URL send the requests of
// the Asset Administration Shell Repository. The query parameters which both
// have are set; those of only one of them are tested separately.
func submodelCounterparts(t *testing.T) []counterpart {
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
		{"GetSubmodelByID",
			func(server s) error {
				return drop(aas.GetSubmodelByID(ctx, server, submodelID,
					&aas.GetSubmodelByIDOptions{Level: level, Extent: extent}))
			},
			func(server s) error {
				return drop(submodelrepository.GetSubmodelByID(ctx, server, submodelID,
					&submodelrepository.GetSubmodelByIDOptions{Level: level, Extent: extent}))
			}},
		{"PutSubmodelByID",
			func(server s) error { return aas.PutSubmodelByID(ctx, server, submodelID, exampleSubmodel()) },
			func(server s) error {
				return submodelrepository.PutSubmodelByID(ctx, server, submodelID, exampleSubmodel())
			}},
		{"PatchSubmodelByID",
			func(server s) error { return aas.PatchSubmodelByID(ctx, server, submodelID, exampleSubmodel()) },
			func(server s) error {
				return submodelrepository.PatchSubmodelByID(ctx, server, submodelID, exampleSubmodel())
			}},
		{"DeleteSubmodelByID",
			func(server s) error { return aas.DeleteSubmodelByID(ctx, server, submodelID) },
			func(server s) error { return submodelrepository.DeleteSubmodelByID(ctx, server, submodelID) }},
		{"GetSubmodelByIDMetadata",
			func(server s) error { return drop(aas.GetSubmodelByIDMetadata(ctx, server, submodelID)) },
			func(server s) error { return drop(submodelrepository.GetSubmodelByIDMetadata(ctx, server, submodelID)) }},
		{"PatchSubmodeByIDMetadata",
			func(server s) error {
				return aas.PatchSubmodeByIDMetadata(ctx, server, submodelID, exampleSubmodelMetadata())
			},
			func(server s) error {
				return submodelrepository.PatchSubmodelByIDMetadata(ctx, server, submodelID, exampleSubmodelMetadata())
			}},
		{"GetSubmodelByIDValueOnly",
			func(server s) error {
				return drop(aas.GetSubmodelByIDValueOnly(ctx, server, submodelID,
					&aas.GetSubmodelByIDValueOnlyOptions{Level: level, Extent: extent}))
			},
			func(server s) error {
				return drop(submodelrepository.GetSubmodelByIDValueOnly(ctx, server, submodelID,
					&submodelrepository.GetSubmodelByIDValueOnlyOptions{Level: level, Extent: extent}))
			}},
		{"PatchSubmodelByIDValueOnly",
			func(server s) error {
				return aas.PatchSubmodelByIDValueOnly(ctx, server, submodelID, exampleSubmodel())
			},
			func(server s) error {
				return submodelrepository.PatchSubmodelByIDValueOnly(ctx, server, submodelID, exampleSubmodel())
			}},
		{"GetSubmodelByIDReference",
			func(server s) error { return drop(aas.GetSubmodelByIDReference(ctx, server, submodelID)) },
			func(server s) error {
				return drop(submodelrepository.GetSubmodelByIDReference(ctx, server, submodelID))
			}},
		{"GetSubmodelByIDPath",
			func(server s) error {
				return drop(aas.GetSubmodelByIDPath(ctx, server, submodelID,
					&aas.GetSubmodelByIDPathOptions{Level: level}))
			},
			func(server s) error {
				return drop(submodelrepository.GetSubmodelByIDPath(ctx, server, submodelID,
					&submodelrepository.GetSubmodelByIDPathOptions{Level: level}))
			}},
		{"GetAllSubmodelElements",
			func(server s) error {
				return drop(aas.GetAllSubmodelElements(ctx, server, submodelID,
					&aas.GetAllSubmodelElementsOptions{Limit: limit, Cursor: cursor, Level: level, Extent: extent}))
			},
			func(server s) error {
				return drop(submodelrepository.GetAllSubmodelElements(ctx, server, submodelID,
					&submodelrepository.GetAllSubmodelElementsOptions{
						Limit: limit, Cursor: cursor, Level: level, Extent: extent,
					}))
			}},
		{"PostSubmodelElement",
			func(server s) error {
				return drop(aas.PostSubmodelElement(ctx, server, submodelID, exampleProperty()))
			},
			func(server s) error {
				return drop(submodelrepository.PostSubmodelElement(ctx, server, submodelID, exampleProperty()))
			}},
		{"GetAllSubmodelElementsMetadata",
			func(server s) error {
				return drop(aas.GetAllSubmodelElementsMetadata(ctx, server, submodelID,
					&aas.GetAllSubmodelElementsMetadataOptions{Limit: limit, Cursor: cursor}))
			},
			func(server s) error {
				return drop(submodelrepository.GetAllSubmodelElementsMetadata(ctx, server, submodelID,
					&submodelrepository.GetAllSubmodelElementsMetadataOptions{Limit: limit, Cursor: cursor}))
			}},
		{"GetAllSubmodelElementsValueOnly",
			func(server s) error {
				return drop(aas.GetAllSubmodelElementsValueOnly(ctx, server, submodelID,
					&aas.GetAllSubmodelElementsValueOnlyOptions{Limit: limit, Cursor: cursor, Level: level, Extent: extent}))
			},
			func(server s) error {
				return drop(submodelrepository.GetAllSubmodelElementsValueOnly(ctx, server, submodelID,
					&submodelrepository.GetAllSubmodelElementsValueOnlyOptions{
						Limit: limit, Cursor: cursor, Level: level, Extent: extent,
					}))
			}},
		{"GetAllSubmodelElementsReference",
			func(server s) error {
				return drop(aas.GetAllSubmodelElementsReference(ctx, server, submodelID,
					&aas.GetAllSubmodelElementsReferenceOptions{Limit: limit, Cursor: cursor}))
			},
			func(server s) error {
				return drop(submodelrepository.GetAllSubmodelElementsReference(ctx, server, submodelID,
					&submodelrepository.GetAllSubmodelElementsReferenceOptions{Limit: limit, Cursor: cursor}))
			}},
		{"GetAllSubmodelElementsPath",
			func(server s) error {
				return drop(aas.GetAllSubmodelElementsPath(ctx, server, submodelID,
					&aas.GetAllSubmodelElementsPathOptions{Limit: limit, Cursor: cursor, Level: level}))
			},
			func(server s) error {
				return drop(submodelrepository.GetAllSubmodelElementsPath(ctx, server, submodelID,
					&submodelrepository.GetAllSubmodelElementsPathOptions{Limit: limit, Cursor: cursor, Level: level}))
			}},
		{"GetSubmodelElementByPath",
			func(server s) error {
				return drop(aas.GetSubmodelElementByPath(ctx, server, submodelID, idShortPath,
					&aas.GetSubmodelElementByPathOptions{Level: level, Extent: extent}))
			},
			func(server s) error {
				return drop(submodelrepository.GetSubmodelElementByPath(ctx, server, submodelID, idShortPath,
					&submodelrepository.GetSubmodelElementByPathOptions{Level: level, Extent: extent}))
			}},
		{"PostSubmodelElementByPath",
			func(server s) error {
				return drop(aas.PostSubmodelElementByPath(ctx, server, submodelID, idShortPath, exampleProperty()))
			},
			func(server s) error {
				return drop(submodelrepository.PostSubmodelElementByPath(
					ctx, server, submodelID, idShortPath, exampleProperty()))
			}},
		{"PutSubmodelElementByPath",
			func(server s) error {
				return aas.PutSubmodelElementByPath(ctx, server, submodelID, idShortPath, exampleProperty())
			},
			func(server s) error {
				return submodelrepository.PutSubmodelElementByPath(ctx, server, submodelID, idShortPath, exampleProperty())
			}},
		{"PatchSubmodelElementValueByPath",
			func(server s) error {
				return aas.PatchSubmodelElementValueByPath(ctx, server, submodelID, idShortPath, exampleProperty(), nil)
			},
			func(server s) error {
				return submodelrepository.PatchSubmodelElementByPath(ctx, server, submodelID, idShortPath, exampleProperty())
			}},
		{"DeleteSubmodelElementByPath",
			func(server s) error { return aas.DeleteSubmodelElementByPath(ctx, server, submodelID, idShortPath) },
			func(server s) error {
				return submodelrepository.DeleteSubmodelElementByPath(ctx, server, submodelID, idShortPath)
			}},
		{"GetSubmodelElementByPathMetadata",
			func(server s) error {
				return drop(aas.GetSubmodelElementByPathMetadata(ctx, server, submodelID, idShortPath))
			},
			func(server s) error {
				return drop(submodelrepository.GetSubmodelElementByPathMetadata(ctx, server, submodelID, idShortPath))
			}},
		{"PatchSubmodelElementValueByPathMetadata",
			func(server s) error {
				return aas.PatchSubmodelElementValueByPathMetadata(
					ctx, server, submodelID, idShortPath, examplePropertyMetadata(), nil)
			},
			func(server s) error {
				return submodelrepository.PatchSubmodelElementByPathMetadata(
					ctx, server, submodelID, idShortPath, examplePropertyMetadata())
			}},
		{"GetSubmodelElementByPathValueOnly",
			func(server s) error {
				return drop(aas.GetSubmodelElementByPathValueOnly(ctx, server, submodelID, idShortPath,
					&aas.GetSubmodelElementByPathValueOnlyOptions{Level: level}))
			},
			func(server s) error {
				return drop(submodelrepository.GetSubmodelElementByPathValueOnly(ctx, server, submodelID, idShortPath,
					&submodelrepository.GetSubmodelElementByPathValueOnlyOptions{Level: level}))
			}},
		{"PatchSubmodelElementValueByPathValueOnly",
			func(server s) error {
				return aas.PatchSubmodelElementValueByPathValueOnly(
					ctx, server, submodelID, idShortPath, exampleProperty(), nil)
			},
			func(server s) error {
				return submodelrepository.PatchSubmodelElementByPathValueOnly(
					ctx, server, submodelID, idShortPath, exampleProperty())
			}},
		{"GetSubmodelElementByPathReference",
			func(server s) error {
				return drop(aas.GetSubmodelElementByPathReference(ctx, server, submodelID, idShortPath))
			},
			func(server s) error {
				return drop(submodelrepository.GetSubmodelElementByPathReference(ctx, server, submodelID, idShortPath))
			}},
		{"GetSubmodelElementByPathPath",
			func(server s) error {
				return drop(aas.GetSubmodelElementByPathPath(ctx, server, submodelID, idShortPath,
					&aas.GetSubmodelElementByPathPathOptions{Level: level}))
			},
			func(server s) error {
				return drop(submodelrepository.GetSubmodelElementByPathPath(ctx, server, submodelID, idShortPath,
					&submodelrepository.GetSubmodelElementByPathPathOptions{Level: level}))
			}},
		{"GetFileByPath",
			func(server s) error { return drop(aas.GetFileByPath(ctx, server, submodelID, idShortPath)) },
			func(server s) error {
				return drop(submodelrepository.GetFileByPath(ctx, server, submodelID, idShortPath))
			}},
		{"PutFileByPath",
			func(server s) error {
				return aas.PutFileByPath(ctx, server, submodelID, idShortPath, content(),
					&aas.PutFileByPathOptions{FileName: fileName, ContentType: contentType})
			},
			func(server s) error {
				return submodelrepository.PutFileByPath(ctx, server, submodelID, idShortPath, content(),
					&submodelrepository.PutFileByPathOptions{FileName: fileName, ContentType: contentType})
			}},
		{"DeleteFileByPath",
			func(server s) error { return aas.DeleteFileByPath(ctx, server, submodelID, idShortPath) },
			func(server s) error {
				return submodelrepository.DeleteFileByPath(ctx, server, submodelID, idShortPath)
			}},
		{"InvokeOperationSync",
			func(server s) error {
				return drop(aas.InvokeOperationSync(ctx, server, submodelID, idShortPath, exampleOperationRequest()))
			},
			func(server s) error {
				return drop(submodelrepository.InvokeOperation(
					ctx, server, submodelID, idShortPath, exampleOperationRequest()))
			}},
		{"InvokeOperationSyncValueOnly",
			func(server s) error {
				return drop(aas.InvokeOperationSyncValueOnly(
					ctx, server, submodelID, idShortPath, exampleOperationRequestValueOnly()))
			},
			func(server s) error {
				return drop(submodelrepository.InvokeOperationValueOnly(
					ctx, server, submodelID, idShortPath, exampleOperationRequestValueOnly()))
			}},
		{"InvokeOperationAsync",
			func(server s) error {
				return drop(aas.InvokeOperationAsync(
					ctx, server, submodelID, idShortPath, exampleOperationRequestAsync()))
			},
			func(server s) error {
				return drop(submodelrepository.InvokeOperationAsync(
					ctx, server, submodelID, idShortPath, exampleOperationRequestAsync()))
			}},
		{"InvokeOperationAsyncValueOnly",
			func(server s) error {
				return drop(aas.InvokeOperationAsyncValueOnly(
					ctx, server, submodelID, idShortPath, exampleOperationRequestAsyncValueOnly()))
			},
			func(server s) error {
				return drop(submodelrepository.InvokeOperationAsyncValueOnly(
					ctx, server, submodelID, idShortPath, exampleOperationRequestAsyncValueOnly()))
			}},
		{"GetOperationAsyncStatus",
			func(server s) error {
				return drop(aas.GetOperationAsyncStatus(ctx, server, submodelID, idShortPath, handleID))
			},
			func(server s) error {
				return drop(submodelrepository.GetOperationAsyncStatus(ctx, server, submodelID, idShortPath, handleID))
			}},
		{"GetOperationAsyncResult",
			func(server s) error {
				return drop(aas.GetOperationAsyncResult(ctx, server, submodelID, idShortPath, handleID))
			},
			func(server s) error {
				return drop(submodelrepository.GetOperationAsyncResult(ctx, server, submodelID, idShortPath, handleID))
			}},
		{"GetOperationAsyncResultValueOnly",
			func(server s) error {
				return drop(aas.GetOperationAsyncResultValueOnly(ctx, server, submodelID, idShortPath, handleID))
			},
			func(server s) error {
				return drop(submodelrepository.GetOperationAsyncResultValueOnly(
					ctx, server, submodelID, idShortPath, handleID))
			}},
	}
}

// shellOperations are the operations on the shell itself, which
// TestShellOperations checks against the golden files of the repository.
var shellOperations = []string{
	"DeleteSubmodelReference",
	"DeleteThumbnail",
	"GetAllSubmodelReferences",
	"GetAssetAdministrationShell",
	"GetAssetAdministrationShellReference",
	"GetAssetInformation",
	"GetThumbnail",
	"PostSubmodelReference",
	"PutAssetAdministrationShell",
	"PutAssetInformation",
	"PutThumbnail",
}

func TestSameRequestsAsTheRepository(t *testing.T) {
	fixBoundary(t)

	counterparts := submodelCounterparts(t)
	for _, pair := range counterparts {
		t.Run(pair.name, func(t *testing.T) {
			expected := record(t, aasEndpoint, pair.repository)
			got := record(t, aasEndpoint, pair.api)
			if got != expected {
				t.Fatalf("expected the request of the repository:\n%s\ngot:\n%s", expected, got)
			}
		})
	}

	var covered []string
	for _, pair := range counterparts {
		covered = append(covered, pair.name)
	}
	covered = append(covered, shellOperations...)
	slices.Sort(covered)

	if exported := exportedFunctions(t); !slices.Equal(exported, covered) {
		t.Fatalf("expected the checked functions to be the exported ones %v, but got %v", exported, covered)
	}
	if len(covered) != 48 {
		t.Fatalf("expected the 48 operations of the Asset Administration Shell API, but got %d", len(covered))
	}
}

func TestShellOperations(t *testing.T) {
	ctx := t.Context()

	t.Run("GetAssetAdministrationShell", func(t *testing.T) {
		got := golden.Call(t, dir+"get_asset_administration_shell_by_id",
			golden.Respond(t, exampleShell(), http.StatusOK),
			func(server client.Server) (types.IAssetAdministrationShell, error) {
				server.BaseURL = goldenEndpoint
				return aas.GetAssetAdministrationShell(ctx, server)
			})
		golden.AssertSameInstance(t, exampleShell(), got)
	})

	t.Run("PutAssetAdministrationShell", func(t *testing.T) {
		golden.Call(t, dir+"put_asset_administration_shell_by_id", golden.NoContent(),
			func(server client.Server) (struct{}, error) {
				server.BaseURL = goldenEndpoint
				return none(aas.PutAssetAdministrationShell(ctx, server, exampleShell()))
			})
	})

	t.Run("GetAssetAdministrationShellReference", func(t *testing.T) {
		reference := types.NewReference(
			types.ReferenceTypesModelReference,
			[]types.IKey{types.NewKey(types.KeyTypesAssetAdministrationShell, "urn:example:aas:1")},
		)
		got := golden.Call(t, dir+"get_asset_administration_shell_by_id_reference",
			golden.Respond(t, reference, http.StatusOK),
			func(server client.Server) (types.IReference, error) {
				server.BaseURL = goldenEndpoint
				return aas.GetAssetAdministrationShellReference(ctx, server)
			})
		golden.AssertSameInstance(t, reference, got)
	})

	t.Run("GetAssetInformation", func(t *testing.T) {
		got := golden.Call(t, dir+"get_asset_information",
			golden.Respond(t, exampleAssetInformation(), http.StatusOK),
			func(server client.Server) (types.IAssetInformation, error) {
				server.BaseURL = goldenEndpoint
				return aas.GetAssetInformation(ctx, server)
			})
		golden.AssertSameInstance(t, exampleAssetInformation(), got)
	})

	t.Run("PutAssetInformation", func(t *testing.T) {
		golden.Call(t, dir+"put_asset_information", golden.NoContent(),
			func(server client.Server) (struct{}, error) {
				server.BaseURL = goldenEndpoint
				return none(aas.PutAssetInformation(ctx, server, exampleAssetInformation()))
			})
	})

	t.Run("GetThumbnail", func(t *testing.T) {
		response := golden.Response{
			StatusCode: http.StatusOK,
			Header:     http.Header{"Content-Type": {"image/png"}},
			Body:       []byte("\x89PNG"),
		}
		download := golden.Call(t, dir+"get_thumbnail", response,
			func(server client.Server) (*client.Download, error) {
				server.BaseURL = goldenEndpoint
				return aas.GetThumbnail(ctx, server)
			})
		defer func() {
			_ = download.Close()
		}()
		content, err := io.ReadAll(download)
		if err != nil {
			t.Fatal(err)
		}
		if string(content) != "\x89PNG" {
			t.Fatalf("unexpected content: %q", content)
		}
	})

	t.Run("PutThumbnail", func(t *testing.T) {
		fixBoundary(t)
		golden.Call(t, dir+"put_thumbnail", golden.NoContent(),
			func(server client.Server) (struct{}, error) {
				server.BaseURL = goldenEndpoint
				return none(aas.PutThumbnail(ctx, server, bytes.NewReader([]byte("\x89PNG")),
					&aas.PutThumbnailOptions{FileName: new("thumbnail.png"), ContentType: new("image/png")}))
			})
	})

	t.Run("DeleteThumbnail", func(t *testing.T) {
		golden.Call(t, dir+"delete_thumbnail", golden.NoContent(),
			func(server client.Server) (struct{}, error) {
				server.BaseURL = goldenEndpoint
				return none(aas.DeleteThumbnail(ctx, server))
			})
	})

	t.Run("GetAllSubmodelReferences", func(t *testing.T) {
		page := types.NewGetReferencesResult(types.NewPagingMetadata())
		page.SetResult([]types.IReference{exampleSubmodelReference()})

		got := golden.Call(t, dir+"get_all_submodel_references", golden.Respond(t, page, http.StatusOK),
			func(server client.Server) (types.IGetReferencesResult, error) {
				server.BaseURL = goldenEndpoint
				return aas.GetAllSubmodelReferences(ctx, server,
					&aas.GetAllSubmodelReferencesOptions{Limit: new(5), Cursor: new("abc")})
			})
		golden.AssertSameInstance(t, page, got)
	})

	t.Run("PostSubmodelReference", func(t *testing.T) {
		got := golden.Call(t, dir+"post_submodel_reference",
			golden.Respond(t, exampleSubmodelReference(), http.StatusCreated),
			func(server client.Server) (types.IReference, error) {
				server.BaseURL = goldenEndpoint
				return aas.PostSubmodelReference(ctx, server, exampleSubmodelReference())
			})
		golden.AssertSameInstance(t, exampleSubmodelReference(), got)
	})

	t.Run("DeleteSubmodelReference", func(t *testing.T) {
		golden.Call(t, dir+"delete_submodel_reference", golden.NoContent(),
			func(server client.Server) (struct{}, error) {
				server.BaseURL = goldenEndpoint
				return none(aas.DeleteSubmodelReference(ctx, server, submodelID))
			})
	})
}

func TestQueryParametersWhichTheRepositoryDoesNotHave(t *testing.T) {
	ctx := t.Context()

	got := record(t, aasEndpoint, func(server client.Server) error {
		return drop(aas.GetAllSubmodelElementsValueOnly(ctx, server, submodelID,
			&aas.GetAllSubmodelElementsValueOnlyOptions{Extent: new(types.ExtentWithBlobValue)}))
	})
	if line, _, _ := strings.Cut(got, "\n"); !strings.HasSuffix(line, "/$value?extent=withBlobValue") {
		t.Fatalf("unexpected request: %s", line)
	}

	got = record(t, aasEndpoint, func(server client.Server) error {
		return aas.PatchSubmodelElementValueByPathMetadata(ctx, server, submodelID, "speed",
			examplePropertyMetadata(),
			&aas.PatchSubmodelElementValueByPathMetadataOptions{Level: new(types.LevelCore)})
	})
	if line, _, _ := strings.Cut(got, "\n"); !strings.HasSuffix(line, "/speed/$metadata?level=core") {
		t.Fatalf("unexpected request: %s", line)
	}
}

func TestQueryParametersWhichOnlyTheRepositoryHas(t *testing.T) {
	for _, options := range []any{
		aas.GetAllSubmodelElementsPathOptions{},
		aas.GetSubmodelElementByPathValueOnlyOptions{},
	} {
		if _, ok := reflect.TypeOf(options).FieldByName("Extent"); ok {
			t.Errorf("expected no Extent in %T", options)
		}
	}
}

func TestTheEndpointIsTheShell(t *testing.T) {
	assetInformation := types.NewAssetInformation(types.AssetKindInstance)
	assetInformation.SetGlobalAssetID(new("urn:example:asset:1"))
	shell := types.NewAssetAdministrationShell(aasID, assetInformation)

	server, transport := golden.NewServer(golden.Respond(t, shell, http.StatusOK))
	server.BaseURL = aasEndpoint + "/"

	got, err := aas.GetAssetAdministrationShell(t.Context(), server)
	if err != nil {
		t.Fatal(err)
	}
	if got.ID() != aasID {
		t.Fatalf("unexpected identifier: %q", got.ID())
	}

	exchanges := transport.Exchanges()
	if len(exchanges) != 1 || exchanges[0].Request.URL.String() != aasEndpoint {
		t.Fatalf("expected a single request to %s, but got %v", aasEndpoint, exchanges)
	}
}

func TestPutSubmodelByIDOnlyReplaces(t *testing.T) {
	server, _ := golden.NewServer(golden.NoContent())
	if err := aas.PutSubmodelByID(t.Context(), server, submodelID, exampleSubmodel()); err != nil {
		t.Fatal(err)
	}

	server, _ = golden.NewServer(golden.Respond(t, exampleSubmodel(), http.StatusCreated))
	err := aas.PutSubmodelByID(t.Context(), server, submodelID, exampleSubmodel())
	var httpError *client.HTTPError
	if !errors.As(err, &httpError) || httpError.StatusCode != http.StatusCreated {
		t.Fatalf("expected an HTTP error with the status 201, but got %v", err)
	}
}

func TestNilPayloadsAreRefused(t *testing.T) {
	ctx := t.Context()
	server, transport := golden.NewServer()

	for name, err := range map[string]error{
		"PutAssetAdministrationShell": aas.PutAssetAdministrationShell(ctx, server, nil),
		"PutAssetInformation":         aas.PutAssetInformation(ctx, server, nil),
		"PostSubmodelReference":       drop(aas.PostSubmodelReference(ctx, server, nil)),
		"PutThumbnail":                aas.PutThumbnail(ctx, server, nil, nil),
	} {
		if !errors.Is(err, client.ErrInvalidArgument) {
			t.Errorf("%s: expected an error matching client.ErrInvalidArgument, but got %v", name, err)
		}
	}
	if exchanges := transport.Exchanges(); len(exchanges) != 0 {
		t.Fatalf("expected no request, but got %d", len(exchanges))
	}
}
