// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package aasrepository_test

// The operations on a submodel at
// /shells/{aasIdentifier}/submodels/{submodelIdentifier} mirror those of the
// Submodel Repository at /submodels/{submodelIdentifier}, and share their
// implementation in internal/submodelops; only the thin exported functions
// differ, each named after its own operation ID. Hence we check every
// variant against its counterpart: with the same arguments, both send the
// same request, except for the prefix of the path. The requests of the
// variants are also checked against the golden files.

import (
	"bytes"
	"context"
	"go/ast"
	"go/parser"
	"go/token"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"

	"github.com/eclipse-aascw/aas-client3.2-golang/aasrepository"
	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	"github.com/eclipse-aascw/aas-client3.2-golang/internal/exchange"
	"github.com/eclipse-aascw/aas-client3.2-golang/internal/golden"
	"github.com/eclipse-aascw/aas-client3.2-golang/internal/multipart"
	"github.com/eclipse-aascw/aas-client3.2-golang/submodelrepository"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

const superpathIDShortPath = "motor.list[0]"

const superpathHandleID = "handle/1"

func superpathProperty() *types.Property {
	property := types.NewProperty(types.DataTypeDefXSDInt)
	property.SetIDShort(new("speed"))
	property.SetValue(new("5"))
	return property
}

func superpathSubmodel() *types.Submodel {
	submodel := types.NewSubmodel(submodelID)
	submodel.SetIDShort(new("motor"))
	submodel.SetSubmodelElements([]types.ISubmodelElement{superpathProperty()})
	return submodel
}

func superpathSubmodelMetadata() *types.SubmodelMetadata {
	submodelMetadata := types.NewSubmodelMetadata(submodelID)
	submodelMetadata.SetIDShort(new("motor"))
	return submodelMetadata
}

func superpathPropertyMetadata() *types.PropertyMetadata {
	propertyMetadata := types.NewPropertyMetadata(types.DataTypeDefXSDInt)
	propertyMetadata.SetIDShort(new("speed"))
	return propertyMetadata
}

func superpathVariables() []types.IOperationVariable {
	return []types.IOperationVariable{types.NewOperationVariable(superpathProperty())}
}

func superpathRequest() *types.OperationRequest {
	request := types.NewOperationRequest()
	request.SetInputArguments(superpathVariables())
	return request
}

func superpathRequestValueOnly() *types.OperationRequestValueOnly {
	request := types.NewOperationRequestValueOnly()
	request.SetInputArguments(types.JsonObject{"count": 5})
	return request
}

func superpathRequestAsync() *types.OperationRequestAsync {
	request := types.NewOperationRequestAsync("PT1S")
	request.SetInputArguments(superpathVariables())
	return request
}

func superpathRequestAsyncValueOnly() *types.OperationRequestAsyncValueOnly {
	request := types.NewOperationRequestAsyncValueOnly("PT1S")
	request.SetInputArguments(types.JsonObject{"count": 5})
	return request
}

// variant pairs an operation of the Submodel Repository with its variant in
// the Asset Administration Shell Repository. Both are called with the same
// arguments, and with only the query parameters which both have; the
// errors are ignored, since only the requests are compared.
type variant struct {
	// name is the function of aasrepository.
	name string

	// golden is the directory of the golden file under superpaths/.
	golden string

	submodelRepository func(ctx context.Context, server client.Server) error
	aasRepository      func(ctx context.Context, server client.Server) error
}

// ignore drops the result of an operation.
func ignore[T any](_ T, err error) error {
	return err
}

// closeDownload closes the download, if any.
func closeDownload(download *client.Download, err error) error {
	if download != nil {
		_ = download.Close()
	}
	return err
}

func variants() []variant {
	const (
		sm   = submodelID
		path = superpathIDShortPath
		h    = superpathHandleID
	)
	limit, cursor := new(7), new("abc")
	level, extent := new(types.LevelCore), new(types.ExtentWithBlobValue)

	type ctx = context.Context
	type server = client.Server

	return []variant{
		{"GetSubmodelByID", "get_submodel_by_id",
			func(c ctx, s server) error {
				return ignore(submodelrepository.GetSubmodelByID(c, s, sm,
					&submodelrepository.GetSubmodelByIDOptions{Level: level, Extent: extent}))
			},
			func(c ctx, s server) error {
				return ignore(aasrepository.GetSubmodelByID(c, s, aasID, sm,
					&aasrepository.GetSubmodelByIDOptions{Level: level, Extent: extent}))
			}},
		{"PutSubmodelByID", "put_submodel_by_id",
			func(c ctx, s server) error { return submodelrepository.PutSubmodelByID(c, s, sm, superpathSubmodel()) },
			func(c ctx, s server) error {
				return aasrepository.PutSubmodelByID(c, s, aasID, sm, superpathSubmodel())
			}},
		{"PatchSubmodel", "patch_submodel",
			func(c ctx, s server) error {
				return submodelrepository.PatchSubmodelByID(c, s, sm, superpathSubmodel())
			},
			func(c ctx, s server) error {
				return aasrepository.PatchSubmodel(c, s, aasID, sm, superpathSubmodel())
			}},
		{"DeleteSubmodelByID", "delete_submodel_by_id",
			func(c ctx, s server) error { return submodelrepository.DeleteSubmodelByID(c, s, sm) },
			func(c ctx, s server) error { return aasrepository.DeleteSubmodelByID(c, s, aasID, sm) }},
		{"GetSubmodelByIDMetadata", "get_submodel_by_id_metadata",
			func(c ctx, s server) error { return ignore(submodelrepository.GetSubmodelByIDMetadata(c, s, sm)) },
			func(c ctx, s server) error { return ignore(aasrepository.GetSubmodelByIDMetadata(c, s, aasID, sm)) }},
		{"PatchSubmodelByIDMetadata", "patch_submodel_by_id_metadata",
			func(c ctx, s server) error {
				return submodelrepository.PatchSubmodelByIDMetadata(c, s, sm, superpathSubmodelMetadata())
			},
			func(c ctx, s server) error {
				return aasrepository.PatchSubmodelByIDMetadata(c, s, aasID, sm, superpathSubmodelMetadata())
			}},
		{"GetSubmodelByIDValueOnly", "get_submodel_by_id_value_only",
			func(c ctx, s server) error {
				return ignore(submodelrepository.GetSubmodelByIDValueOnly(c, s, sm,
					&submodelrepository.GetSubmodelByIDValueOnlyOptions{Level: level, Extent: extent}))
			},
			func(c ctx, s server) error {
				return ignore(aasrepository.GetSubmodelByIDValueOnly(c, s, aasID, sm,
					&aasrepository.GetSubmodelByIDValueOnlyOptions{Level: level, Extent: extent}))
			}},
		{"PatchSubmodelByIDValueOnly", "patch_submodel_by_id_value_only",
			func(c ctx, s server) error {
				return submodelrepository.PatchSubmodelByIDValueOnly(c, s, sm, superpathSubmodel())
			},
			func(c ctx, s server) error {
				return aasrepository.PatchSubmodelByIDValueOnly(c, s, aasID, sm, superpathSubmodel())
			}},
		{"GetSubmodelByIDReference", "get_submodel_by_id_reference",
			func(c ctx, s server) error { return ignore(submodelrepository.GetSubmodelByIDReference(c, s, sm)) },
			func(c ctx, s server) error { return ignore(aasrepository.GetSubmodelByIDReference(c, s, aasID, sm)) }},
		{"GetSubmodelByIDPath", "get_submodel_by_id_path",
			func(c ctx, s server) error {
				return ignore(submodelrepository.GetSubmodelByIDPath(c, s, sm,
					&submodelrepository.GetSubmodelByIDPathOptions{Level: level}))
			},
			func(c ctx, s server) error {
				return ignore(aasrepository.GetSubmodelByIDPath(c, s, aasID, sm,
					&aasrepository.GetSubmodelByIDPathOptions{Level: level}))
			}},
		{"GetAllSubmodelElements", "get_all_submodel_elements",
			func(c ctx, s server) error {
				return ignore(submodelrepository.GetAllSubmodelElements(c, s, sm,
					&submodelrepository.GetAllSubmodelElementsOptions{Limit: limit, Cursor: cursor, Level: level, Extent: extent}))
			},
			func(c ctx, s server) error {
				return ignore(aasrepository.GetAllSubmodelElements(c, s, aasID, sm,
					&aasrepository.GetAllSubmodelElementsOptions{Limit: limit, Cursor: cursor, Level: level, Extent: extent}))
			}},
		{"PostSubmodelElement", "post_submodel_element",
			func(c ctx, s server) error {
				return ignore(submodelrepository.PostSubmodelElement(c, s, sm, superpathProperty()))
			},
			func(c ctx, s server) error {
				return ignore(aasrepository.PostSubmodelElement(c, s, aasID, sm, superpathProperty()))
			}},
		{"GetAllSubmodelElementsMetadata", "get_all_submodel_elements_metadata",
			func(c ctx, s server) error {
				return ignore(submodelrepository.GetAllSubmodelElementsMetadata(c, s, sm,
					&submodelrepository.GetAllSubmodelElementsMetadataOptions{Limit: limit, Cursor: cursor}))
			},
			func(c ctx, s server) error {
				return ignore(aasrepository.GetAllSubmodelElementsMetadata(c, s, aasID, sm,
					&aasrepository.GetAllSubmodelElementsMetadataOptions{Limit: limit, Cursor: cursor}))
			}},
		{"GetAllSubmodelElementsValueOnly", "get_all_submodel_elements_value_only",
			func(c ctx, s server) error {
				return ignore(submodelrepository.GetAllSubmodelElementsValueOnly(c, s, sm,
					&submodelrepository.GetAllSubmodelElementsValueOnlyOptions{Limit: limit, Cursor: cursor, Level: level}))
			},
			func(c ctx, s server) error {
				return ignore(aasrepository.GetAllSubmodelElementsValueOnly(c, s, aasID, sm,
					&aasrepository.GetAllSubmodelElementsValueOnlyOptions{Limit: limit, Cursor: cursor, Level: level}))
			}},
		{"GetAllSubmodelElementsReference", "get_all_submodel_elements_reference",
			func(c ctx, s server) error {
				return ignore(submodelrepository.GetAllSubmodelElementsReference(c, s, sm,
					&submodelrepository.GetAllSubmodelElementsReferenceOptions{Limit: limit, Cursor: cursor}))
			},
			func(c ctx, s server) error {
				return ignore(aasrepository.GetAllSubmodelElementsReference(c, s, aasID, sm,
					&aasrepository.GetAllSubmodelElementsReferenceOptions{Limit: limit, Cursor: cursor}))
			}},
		{"GetAllSubmodelElementsPath", "get_all_submodel_elements_path",
			func(c ctx, s server) error {
				return ignore(submodelrepository.GetAllSubmodelElementsPath(c, s, sm,
					&submodelrepository.GetAllSubmodelElementsPathOptions{Limit: limit, Cursor: cursor, Level: level}))
			},
			func(c ctx, s server) error {
				return ignore(aasrepository.GetAllSubmodelElementsPath(c, s, aasID, sm,
					&aasrepository.GetAllSubmodelElementsPathOptions{Limit: limit, Cursor: cursor, Level: level}))
			}},
		{"GetSubmodelElementByPath", "get_submodel_element_by_path",
			func(c ctx, s server) error {
				return ignore(submodelrepository.GetSubmodelElementByPath(c, s, sm, path,
					&submodelrepository.GetSubmodelElementByPathOptions{Level: level, Extent: extent}))
			},
			func(c ctx, s server) error {
				return ignore(aasrepository.GetSubmodelElementByPath(c, s, aasID, sm, path,
					&aasrepository.GetSubmodelElementByPathOptions{Level: level, Extent: extent}))
			}},
		{"PostSubmodelElementByPath", "post_submodel_element_by_path",
			func(c ctx, s server) error {
				return ignore(submodelrepository.PostSubmodelElementByPath(c, s, sm, path, superpathProperty()))
			},
			func(c ctx, s server) error {
				return ignore(aasrepository.PostSubmodelElementByPath(c, s, aasID, sm, path, superpathProperty()))
			}},
		{"PutSubmodelElementByPath", "put_submodel_element_by_path",
			func(c ctx, s server) error {
				return submodelrepository.PutSubmodelElementByPath(c, s, sm, path, superpathProperty())
			},
			func(c ctx, s server) error {
				return aasrepository.PutSubmodelElementByPath(c, s, aasID, sm, path, superpathProperty())
			}},
		{"PatchSubmodelElementValueByPath", "patch_submodel_element_value_by_path",
			func(c ctx, s server) error {
				return submodelrepository.PatchSubmodelElementByPath(c, s, sm, path, superpathProperty())
			},
			func(c ctx, s server) error {
				return aasrepository.PatchSubmodelElementValueByPath(c, s, aasID, sm, path, superpathProperty(), nil)
			}},
		{"DeleteSubmodelElementByPath", "delete_submodel_element_by_path",
			func(c ctx, s server) error { return submodelrepository.DeleteSubmodelElementByPath(c, s, sm, path) },
			func(c ctx, s server) error {
				return aasrepository.DeleteSubmodelElementByPath(c, s, aasID, sm, path)
			}},
		{"GetSubmodelElementByPathMetadata", "get_submodel_element_by_path_metadata",
			func(c ctx, s server) error {
				return ignore(submodelrepository.GetSubmodelElementByPathMetadata(c, s, sm, path))
			},
			func(c ctx, s server) error {
				return ignore(aasrepository.GetSubmodelElementByPathMetadata(c, s, aasID, sm, path))
			}},
		{"PatchSubmodelElementValueByPathMetadata", "patch_submodel_element_value_by_path_metadata",
			func(c ctx, s server) error {
				return submodelrepository.PatchSubmodelElementByPathMetadata(c, s, sm, path, superpathPropertyMetadata())
			},
			func(c ctx, s server) error {
				return aasrepository.PatchSubmodelElementValueByPathMetadata(
					c, s, aasID, sm, path, superpathPropertyMetadata())
			}},
		{"GetSubmodelElementByPathValueOnly", "get_submodel_element_by_path_value_only",
			func(c ctx, s server) error {
				return ignore(submodelrepository.GetSubmodelElementByPathValueOnly(c, s, sm, path,
					&submodelrepository.GetSubmodelElementByPathValueOnlyOptions{Level: level, Extent: extent}))
			},
			func(c ctx, s server) error {
				return ignore(aasrepository.GetSubmodelElementByPathValueOnly(c, s, aasID, sm, path,
					&aasrepository.GetSubmodelElementByPathValueOnlyOptions{Level: level, Extent: extent}))
			}},
		{"PatchSubmodelElementValueByPathValueOnly", "patch_submodel_element_value_by_path_value_only",
			func(c ctx, s server) error {
				return submodelrepository.PatchSubmodelElementByPathValueOnly(c, s, sm, path, superpathProperty())
			},
			func(c ctx, s server) error {
				return aasrepository.PatchSubmodelElementValueByPathValueOnly(
					c, s, aasID, sm, path, superpathProperty(), nil)
			}},
		{"GetSubmodelElementByPathReference", "get_submodel_element_by_path_reference",
			func(c ctx, s server) error {
				return ignore(submodelrepository.GetSubmodelElementByPathReference(c, s, sm, path))
			},
			func(c ctx, s server) error {
				return ignore(aasrepository.GetSubmodelElementByPathReference(c, s, aasID, sm, path))
			}},
		{"GetSubmodelElementByPathPath", "get_submodel_element_by_path_path",
			func(c ctx, s server) error {
				return ignore(submodelrepository.GetSubmodelElementByPathPath(c, s, sm, path,
					&submodelrepository.GetSubmodelElementByPathPathOptions{Level: level}))
			},
			func(c ctx, s server) error {
				return ignore(aasrepository.GetSubmodelElementByPathPath(c, s, aasID, sm, path,
					&aasrepository.GetSubmodelElementByPathPathOptions{Level: level}))
			}},
		{"GetFileByPath", "get_file_by_path",
			func(c ctx, s server) error { return closeDownload(submodelrepository.GetFileByPath(c, s, sm, path)) },
			func(c ctx, s server) error {
				return closeDownload(aasrepository.GetFileByPath(c, s, aasID, sm, path))
			}},
		{"PutFileByPath", "put_file_by_path",
			func(c ctx, s server) error {
				return submodelrepository.PutFileByPath(c, s, sm, path, bytes.NewReader([]byte("some content")),
					&submodelrepository.PutFileByPathOptions{FileName: new("manual.pdf"), ContentType: new("application/pdf")})
			},
			func(c ctx, s server) error {
				return aasrepository.PutFileByPath(c, s, aasID, sm, path, bytes.NewReader([]byte("some content")),
					&aasrepository.PutFileByPathOptions{FileName: new("manual.pdf"), ContentType: new("application/pdf")})
			}},
		{"DeleteFileByPath", "delete_file_by_path",
			func(c ctx, s server) error { return submodelrepository.DeleteFileByPath(c, s, sm, path) },
			func(c ctx, s server) error { return aasrepository.DeleteFileByPath(c, s, aasID, sm, path) }},
		{"InvokeOperation", "invoke_operation",
			func(c ctx, s server) error {
				return ignore(submodelrepository.InvokeOperation(c, s, sm, path, superpathRequest()))
			},
			func(c ctx, s server) error {
				return ignore(aasrepository.InvokeOperation(c, s, aasID, sm, path, superpathRequest()))
			}},
		{"InvokeOperationValueOnly", "invoke_operation_value_only",
			func(c ctx, s server) error {
				return ignore(submodelrepository.InvokeOperationValueOnly(c, s, sm, path, superpathRequestValueOnly()))
			},
			func(c ctx, s server) error {
				return ignore(aasrepository.InvokeOperationValueOnly(c, s, aasID, sm, path, superpathRequestValueOnly()))
			}},
		{"InvokeOperationAsync", "invoke_operation_async",
			func(c ctx, s server) error {
				return ignore(submodelrepository.InvokeOperationAsync(c, s, sm, path, superpathRequestAsync()))
			},
			func(c ctx, s server) error {
				return ignore(aasrepository.InvokeOperationAsync(c, s, aasID, sm, path, superpathRequestAsync()))
			}},
		{"InvokeOperationAsyncValueOnly", "invoke_operation_async_value_only",
			func(c ctx, s server) error {
				return ignore(submodelrepository.InvokeOperationAsyncValueOnly(
					c, s, sm, path, superpathRequestAsyncValueOnly()))
			},
			func(c ctx, s server) error {
				return ignore(aasrepository.InvokeOperationAsyncValueOnly(
					c, s, aasID, sm, path, superpathRequestAsyncValueOnly()))
			}},
		{"GetOperationAsyncStatus", "get_operation_async_status",
			func(c ctx, s server) error {
				return ignore(submodelrepository.GetOperationAsyncStatus(c, s, sm, path, h))
			},
			func(c ctx, s server) error {
				return ignore(aasrepository.GetOperationAsyncStatus(c, s, aasID, sm, path, h))
			}},
		{"GetOperationAsyncResult", "get_operation_async_result",
			func(c ctx, s server) error {
				return ignore(submodelrepository.GetOperationAsyncResult(c, s, sm, path, h))
			},
			func(c ctx, s server) error {
				return ignore(aasrepository.GetOperationAsyncResult(c, s, aasID, sm, path, h))
			}},
		{"GetOperationAsyncResultValueOnly", "get_operation_async_result_value_only",
			func(c ctx, s server) error {
				return ignore(submodelrepository.GetOperationAsyncResultValueOnly(c, s, sm, path, h))
			},
			func(c ctx, s server) error {
				return ignore(aasrepository.GetOperationAsyncResultValueOnly(c, s, aasID, sm, path, h))
			}},
	}
}

// sent calls the operation against a fake server, and gives the single
// exchange.
func sent(t *testing.T, operation func(ctx context.Context, server client.Server) error) golden.Exchange {
	t.Helper()

	server, transport := golden.NewServer(golden.NoContent())
	_ = operation(t.Context(), server)

	exchanges := transport.Exchanges()
	if len(exchanges) != 1 {
		t.Fatalf("expected a single request, but got %d", len(exchanges))
	}
	return exchanges[0]
}

func TestSameRequestsExceptForThePath(t *testing.T) {
	// The boundary of the multipart bodies is fixed, so that the requests of
	// the uploads are comparable and the golden files stable.
	original := multipart.NewBoundary
	multipart.NewBoundary = func() string { return "boundary" }
	t.Cleanup(func() { multipart.NewBoundary = original })

	prefixOfTheShell := golden.BaseURL + "/shells/" + exchange.EncodeID(aasID)
	for _, aVariant := range variants() {
		t.Run(aVariant.name, func(t *testing.T) {
			submodelExchange := sent(t, aVariant.submodelRepository)
			aasExchange := sent(t, aVariant.aasRepository)

			if submodelExchange.Request.Method != aasExchange.Request.Method {
				t.Errorf("expected the method %s, but got %s",
					submodelExchange.Request.Method, aasExchange.Request.Method)
			}
			if !reflect.DeepEqual(submodelExchange.Request.Header, aasExchange.Request.Header) {
				t.Errorf("expected the header %v, but got %v",
					submodelExchange.Request.Header, aasExchange.Request.Header)
			}
			if !bytes.Equal(submodelExchange.Body, aasExchange.Body) {
				t.Errorf("expected the body %q, but got %q", submodelExchange.Body, aasExchange.Body)
			}

			aasURL := aasExchange.Request.URL.String()
			rest, ok := strings.CutPrefix(aasURL, prefixOfTheShell)
			if !ok {
				t.Fatalf("expected the URL to start with %s, but got %s", prefixOfTheShell, aasURL)
			}
			if submodelURL := submodelExchange.Request.URL.String(); submodelURL != golden.BaseURL+rest {
				t.Errorf("expected the URL %s after the shell, but got %s", submodelURL, aasURL)
			}

			rendered, err := golden.Render(aasExchange)
			if err != nil {
				t.Fatal(err)
			}
			golden.Assert(t, rendered, dir+"superpaths/"+aVariant.golden+"/request.txt")
		})
	}
}

func TestQueryParametersOnlyOfTheAASRepository(t *testing.T) {
	cases := []struct {
		name          string
		operation     func(ctx context.Context, server client.Server) error
		expectedQuery string
	}{
		{
			"PatchSubmodelElementValueByPath",
			func(ctx context.Context, server client.Server) error {
				return aasrepository.PatchSubmodelElementValueByPath(
					ctx, server, aasID, submodelID, superpathIDShortPath, superpathProperty(),
					&aasrepository.PatchSubmodelElementValueByPathOptions{Level: new(types.LevelCore)})
			},
			"?level=core",
		},
		{
			"PatchSubmodelElementValueByPathValueOnly",
			func(ctx context.Context, server client.Server) error {
				return aasrepository.PatchSubmodelElementValueByPathValueOnly(
					ctx, server, aasID, submodelID, superpathIDShortPath, superpathProperty(),
					&aasrepository.PatchSubmodelElementValueByPathValueOnlyOptions{Level: new(types.LevelDeep)})
			},
			"?level=deep",
		},
		{
			"GetAllSubmodelElementsPath",
			func(ctx context.Context, server client.Server) error {
				return ignore(aasrepository.GetAllSubmodelElementsPath(ctx, server, aasID, submodelID,
					&aasrepository.GetAllSubmodelElementsPathOptions{Extent: new(types.ExtentWithBlobValue)}))
			},
			"?extent=withBlobValue",
		},
	}
	for _, aCase := range cases {
		t.Run(aCase.name, func(t *testing.T) {
			url := sent(t, aCase.operation).Request.URL.String()
			if !strings.HasSuffix(url, aCase.expectedQuery) {
				t.Fatalf("expected the URL to end with %s, but got %s", aCase.expectedQuery, url)
			}
		})
	}
}

func TestExtentIsNotAParameterOfTheValueOnlyListing(t *testing.T) {
	if _, ok := reflect.TypeFor[aasrepository.GetAllSubmodelElementsValueOnlyOptions]().FieldByName("Extent"); ok {
		t.Errorf("expected no Extent in aasrepository.GetAllSubmodelElementsValueOnlyOptions")
	}
	if _, ok := reflect.TypeFor[submodelrepository.GetAllSubmodelElementsValueOnlyOptions]().FieldByName("Extent"); !ok {
		t.Errorf("expected Extent in submodelrepository.GetAllSubmodelElementsValueOnlyOptions")
	}
}

// TestExportedFunctionsSendThroughTheShell does one round trip per kind of
// the result, since the exported functions only chain building, sending and
// parsing.
func TestExportedFunctionsSendThroughTheShell(t *testing.T) {
	submodel := types.NewSubmodel(submodelID)
	submodel.SetSubmodelElements([]types.ISubmodelElement{superpathProperty()})

	server, transport := golden.NewServer(
		golden.Respond(t, submodel, http.StatusOK),
		golden.Respond(t, superpathProperty(), http.StatusCreated),
		golden.JSON(http.StatusOK, []byte("5")),
		golden.NoContent(),
	)
	ctx := t.Context()

	gotSubmodel, err := aasrepository.GetSubmodelByID(ctx, server, aasID, submodelID, nil)
	if err != nil {
		t.Fatal(err)
	}
	golden.AssertSameInstance(t, submodel, gotSubmodel)

	gotElement, err := aasrepository.PostSubmodelElement(ctx, server, aasID, submodelID, superpathProperty())
	if err != nil {
		t.Fatal(err)
	}
	golden.AssertSameInstance(t, superpathProperty(), gotElement)

	value, err := aasrepository.GetSubmodelElementByPathValueOnly(ctx, server, aasID, submodelID, "speed", nil)
	if err != nil {
		t.Fatal(err)
	}
	if value != 5.0 {
		t.Fatalf("expected 5.0, but got %v", value)
	}

	if err := aasrepository.DeleteSubmodelByID(ctx, server, aasID, submodelID); err != nil {
		t.Fatal(err)
	}

	shellPath := "/shells/" + exchange.EncodeID(aasID) + "/submodels/"
	for _, anExchange := range transport.Exchanges() {
		if !strings.Contains(anExchange.Request.URL.String(), shellPath) {
			t.Errorf("expected %s in the URL, but got %s", shellPath, anExchange.Request.URL)
		}
	}
}

func TestDownloadThroughTheShell(t *testing.T) {
	server, transport := golden.NewServer(golden.Response{
		StatusCode: http.StatusOK,
		Header:     http.Header{"Content-Type": {"application/pdf"}},
		Body:       []byte("%PDF"),
	})

	download, err := aasrepository.GetFileByPath(t.Context(), server, aasID, submodelID, "manual")
	if err != nil {
		t.Fatal(err)
	}
	defer download.Close()

	content, err := io.ReadAll(download)
	if err != nil {
		t.Fatal(err)
	}
	if string(content) != "%PDF" {
		t.Fatalf("unexpected content: %q", content)
	}

	exchanges := transport.Exchanges()
	if len(exchanges) != 1 ||
		!strings.HasSuffix(exchanges[0].Request.URL.String(), "/submodel-elements/manual/attachment") {
		t.Fatalf("unexpected requests: %v", exchanges)
	}
}

// TestAllTheVariantsAreCovered checks that the variants above are exactly
// the exported functions whose Implements line has a path through the shell
// to a submodel.
func TestAllTheVariantsAreCovered(t *testing.T) {
	superpath := regexp.MustCompile(
		`(?m)^Implements [^:]+: [A-Z]+ /shells/\{aasIdentifier\}/submodels/\{submodelIdentifier\}`,
	)

	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]bool{}
	fileSet := token.NewFileSet()
	for _, file := range files {
		if strings.HasSuffix(file, "_test.go") {
			continue
		}
		source, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		parsed, err := parser.ParseFile(fileSet, file, source, parser.ParseComments)
		if err != nil {
			t.Fatal(err)
		}
		for _, declaration := range parsed.Decls {
			function, ok := declaration.(*ast.FuncDecl)
			if ok && function.Name.IsExported() && superpath.MatchString(function.Doc.Text()) {
				got[function.Name.Name] = true
			}
		}
	}

	expected := map[string]bool{}
	for _, aVariant := range variants() {
		expected[aVariant.name] = true
	}
	if !reflect.DeepEqual(expected, got) {
		t.Fatalf("expected the variants %v, but got %v", expected, got)
	}
	if len(expected) != 37 {
		t.Fatalf("expected 37 variants, but got %d", len(expected))
	}
}
