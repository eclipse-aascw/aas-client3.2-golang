// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

// Package submodelops builds the requests and parses the responses of the
// operations on a submodel.
//
// The same operations on a submodel are served under different paths by
// different APIs, such as /submodels/{submodelIdentifier} by the Submodel
// Repository API and /shells/{aasIdentifier}/submodels/{submodelIdentifier}
// by the Asset Administration Shell Repository API. Hence the build functions
// take the already encoded path of the submodel, which the API package gives,
// such as "/submodels/dXJuOnNtOjE", or "" for a Submodel Service. The
// functions are named after the operations of the Submodel Repository API.
//
// Where the variants of an operation differ in their query parameters, the
// build function takes all of them in [Params], and each API package passes
// only those of its own operation.
package submodelops

import (
	"bytes"
	"context"
	"io"
	"net/http"

	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	"github.com/eclipse-aascw/aas-client3.2-golang/internal/exchange"
	"github.com/eclipse-aascw/aas-client3.2-golang/internal/invocation"
	"github.com/eclipse-aascw/aas-client3.2-golang/internal/jsonbody"
	"github.com/eclipse-aascw/aas-client3.2-golang/internal/metadata"
	"github.com/eclipse-aascw/aas-client3.2-golang/internal/multipart"
	"github.com/eclipse-aascw/aas-client3.2-golang/internal/query"
	"github.com/eclipse-aascw/aas-client3.2-golang/internal/valueonly"
	"github.com/eclipse-aascw/aas-core3.2-golang/jsonization"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

// Params are the query parameters of the operations on a submodel. A nil
// field is not sent. They are sent in the order of the fields.
type Params struct {
	Limit  *int
	Cursor *string
	Level  *types.Level
	Extent *types.Extent
}

// encode encodes the parameters for a URL.
func (p Params) encode() (string, error) {
	modifiers, err := query.Modifiers(p.Level, p.Extent)
	if err != nil {
		return "", err
	}
	return append(query.Page(p.Limit, p.Cursor), modifiers...).Encode(), nil
}

// ElementPath gives the path of the element at idShortPath in the submodel.
//
// An idShortPath of "", "." or ".." gives an error matching
// client.ErrInvalidArgument (see exchange.PathSegment).
func ElementPath(submodelPath string, idShortPath string) (string, error) {
	segment, err := exchange.PathSegment("ID-short path", idShortPath)
	if err != nil {
		return "", err
	}
	return submodelPath + "/submodel-elements/" + segment, nil
}

// newRequest builds a JSON request to the path relative to the submodel, with
// the parameters, and with the instance as the body unless nil.
func newRequest(
	ctx context.Context,
	method string,
	baseURL string,
	path string,
	params Params,
	instance types.IClass,
) (*http.Request, error) {
	encoded, err := params.encode()
	if err != nil {
		return nil, err
	}

	url := exchange.URL(baseURL, path, encoded)
	if instance == nil {
		return jsonbody.NewRequest(ctx, method, url, nil)
	}
	return jsonbody.NewInstanceRequest(ctx, method, url, instance)
}

// BuildGetSubmodelByID builds the request of GetSubmodelById and its
// variants.
func BuildGetSubmodelByID(
	ctx context.Context, baseURL string, submodelPath string, params Params,
) (*http.Request, error) {
	return newRequest(ctx, http.MethodGet, baseURL, submodelPath, params, nil)
}

// ParseGetSubmodelByID parses the response of GetSubmodelById and its
// variants.
func ParseGetSubmodelByID(response *http.Response) (types.ISubmodel, error) {
	if err := exchange.Expect(response, http.StatusOK); err != nil {
		return nil, err
	}
	return jsonbody.Parse(response, jsonization.SubmodelFromJsonable)
}

// BuildPutSubmodelByID builds the request of PutSubmodelById and its
// variants.
func BuildPutSubmodelByID(
	ctx context.Context, baseURL string, submodelPath string, submodel types.ISubmodel,
) (*http.Request, error) {
	if submodel == nil {
		return nil, exchange.InvalidArgument("expected a submodel, but got nil")
	}
	return newRequest(ctx, http.MethodPut, baseURL, submodelPath, Params{}, submodel)
}

// ParsePutSubmodelByID parses the response of PutSubmodelById and its
// variants.
//
// The server responds with 201 and the submodel if it created the submodel,
// or with 204 if it updated an existing one. The submodel is not parsed,
// since it is the one which the users sent.
func ParsePutSubmodelByID(response *http.Response) error {
	return exchange.Expect(response, http.StatusCreated, http.StatusNoContent)
}

// BuildPatchSubmodelByID builds the request of PatchSubmodelById and its
// variants.
func BuildPatchSubmodelByID(
	ctx context.Context, baseURL string, submodelPath string, submodel types.ISubmodel,
	params Params,
) (*http.Request, error) {
	if submodel == nil {
		return nil, exchange.InvalidArgument("expected a submodel, but got nil")
	}
	return newRequest(ctx, http.MethodPatch, baseURL, submodelPath, params, submodel)
}

// ParsePatchSubmodelByID parses the response of PatchSubmodelById and its
// variants.
func ParsePatchSubmodelByID(response *http.Response) error {
	return exchange.Expect(response, http.StatusNoContent)
}

// BuildDeleteSubmodelByID builds the request of DeleteSubmodelById and its
// variants.
func BuildDeleteSubmodelByID(
	ctx context.Context, baseURL string, submodelPath string,
) (*http.Request, error) {
	return newRequest(ctx, http.MethodDelete, baseURL, submodelPath, Params{}, nil)
}

// ParseDeleteSubmodelByID parses the response of DeleteSubmodelById and its
// variants.
func ParseDeleteSubmodelByID(response *http.Response) error {
	return exchange.Expect(response, http.StatusNoContent)
}

// BuildGetSubmodelByIDMetadata builds the request of GetSubmodelById-Metadata
// and its variants.
func BuildGetSubmodelByIDMetadata(
	ctx context.Context, baseURL string, submodelPath string,
) (*http.Request, error) {
	return newRequest(ctx, http.MethodGet, baseURL, submodelPath+"/$metadata", Params{}, nil)
}

// ParseGetSubmodelByIDMetadata parses the response of
// GetSubmodelById-Metadata and its variants.
func ParseGetSubmodelByIDMetadata(response *http.Response) (types.ISubmodelMetadata, error) {
	if err := exchange.Expect(response, http.StatusOK); err != nil {
		return nil, err
	}
	return metadata.Parse(response, jsonization.SubmodelMetadataFromJsonable)
}

// BuildPatchSubmodelByIDMetadata builds the request of
// PatchSubmodelById-Metadata and its variants.
func BuildPatchSubmodelByIDMetadata(
	ctx context.Context, baseURL string, submodelPath string,
	submodelMetadata types.ISubmodelMetadata,
) (*http.Request, error) {
	if submodelMetadata == nil {
		return nil, exchange.InvalidArgument("expected the metadata of a submodel, but got nil")
	}
	return metadata.NewRequest(
		ctx, http.MethodPatch, exchange.URL(baseURL, submodelPath+"/$metadata", ""),
		submodelMetadata,
	)
}

// ParsePatchSubmodelByIDMetadata parses the response of
// PatchSubmodelById-Metadata and its variants.
func ParsePatchSubmodelByIDMetadata(response *http.Response) error {
	return exchange.Expect(response, http.StatusNoContent)
}

// BuildGetSubmodelByIDValueOnly builds the request of
// GetSubmodelById-ValueOnly and its variants.
func BuildGetSubmodelByIDValueOnly(
	ctx context.Context, baseURL string, submodelPath string, params Params,
) (*http.Request, error) {
	return newRequest(ctx, http.MethodGet, baseURL, submodelPath+"/$value", params, nil)
}

// ParseGetSubmodelByIDValueOnly parses the response of
// GetSubmodelById-ValueOnly and its variants.
func ParseGetSubmodelByIDValueOnly(response *http.Response) (types.JsonObject, error) {
	if err := exchange.Expect(response, http.StatusOK); err != nil {
		return nil, err
	}
	return jsonbody.Parse(response, jsonization.JsonObjectFromJsonable)
}

// BuildPatchSubmodelByIDValueOnly builds the request of
// PatchSubmodelById-ValueOnly and its variants.
func BuildPatchSubmodelByIDValueOnly(
	ctx context.Context, baseURL string, submodelPath string, submodel types.ISubmodel,
	params Params,
) (*http.Request, error) {
	if submodel == nil {
		return nil, exchange.InvalidArgument("expected a submodel, but got nil")
	}
	encoded, err := params.encode()
	if err != nil {
		return nil, err
	}
	return valueonly.NewRequest(
		ctx, http.MethodPatch, exchange.URL(baseURL, submodelPath+"/$value", encoded), submodel,
	)
}

// ParsePatchSubmodelByIDValueOnly parses the response of
// PatchSubmodelById-ValueOnly and its variants.
func ParsePatchSubmodelByIDValueOnly(response *http.Response) error {
	return exchange.Expect(response, http.StatusNoContent)
}

// BuildGetSubmodelByIDReference builds the request of
// GetSubmodelById-Reference and its variants.
func BuildGetSubmodelByIDReference(
	ctx context.Context, baseURL string, submodelPath string,
) (*http.Request, error) {
	return newRequest(ctx, http.MethodGet, baseURL, submodelPath+"/$reference", Params{}, nil)
}

// ParseGetSubmodelByIDReference parses the response of
// GetSubmodelById-Reference and its variants.
func ParseGetSubmodelByIDReference(response *http.Response) (types.IReference, error) {
	if err := exchange.Expect(response, http.StatusOK); err != nil {
		return nil, err
	}
	return jsonbody.Parse(response, jsonization.ReferenceFromJsonable)
}

// BuildGetSubmodelByIDPath builds the request of GetSubmodelById-Path and its
// variants.
func BuildGetSubmodelByIDPath(
	ctx context.Context, baseURL string, submodelPath string, params Params,
) (*http.Request, error) {
	return newRequest(ctx, http.MethodGet, baseURL, submodelPath+"/$path", params, nil)
}

// ParseGetSubmodelByIDPath parses the response of GetSubmodelById-Path and
// its variants.
func ParseGetSubmodelByIDPath(response *http.Response) ([]string, error) {
	if err := exchange.Expect(response, http.StatusOK); err != nil {
		return nil, err
	}
	return jsonbody.Parse(response, jsonbody.PathsFromJsonable)
}

// BuildGetAllSubmodelElements builds the request of
// GetAllSubmodelElements_SubmodelRepository and its variants.
func BuildGetAllSubmodelElements(
	ctx context.Context, baseURL string, submodelPath string, params Params,
) (*http.Request, error) {
	return newRequest(ctx, http.MethodGet, baseURL, submodelPath+"/submodel-elements", params, nil)
}

// ParseGetAllSubmodelElements parses the response of
// GetAllSubmodelElements_SubmodelRepository and its variants.
func ParseGetAllSubmodelElements(response *http.Response) (types.IGetSubmodelElementsResult, error) {
	if err := exchange.Expect(response, http.StatusOK); err != nil {
		return nil, err
	}
	return jsonbody.ParsePage(response, jsonization.GetSubmodelElementsResultFromJsonable)
}

// BuildPostSubmodelElement builds the request of
// PostSubmodelElement_SubmodelRepo and its variants.
func BuildPostSubmodelElement(
	ctx context.Context, baseURL string, submodelPath string,
	submodelElement types.ISubmodelElement,
) (*http.Request, error) {
	if submodelElement == nil {
		return nil, exchange.InvalidArgument("expected a submodel element, but got nil")
	}
	return newRequest(
		ctx, http.MethodPost, baseURL, submodelPath+"/submodel-elements", Params{}, submodelElement,
	)
}

// ParsePostSubmodelElement parses the response of
// PostSubmodelElement_SubmodelRepo and its variants.
func ParsePostSubmodelElement(response *http.Response) (types.ISubmodelElement, error) {
	if err := exchange.Expect(response, http.StatusCreated); err != nil {
		return nil, err
	}
	return jsonbody.Parse(response, jsonization.SubmodelElementFromJsonable)
}

// BuildGetAllSubmodelElementsMetadata builds the request of
// GetAllSubmodelElements-Metadata_SubmodelRepo and its variants.
func BuildGetAllSubmodelElementsMetadata(
	ctx context.Context, baseURL string, submodelPath string, params Params,
) (*http.Request, error) {
	return newRequest(
		ctx, http.MethodGet, baseURL, submodelPath+"/submodel-elements/$metadata", params, nil,
	)
}

// ParseGetAllSubmodelElementsMetadata parses the response of
// GetAllSubmodelElements-Metadata_SubmodelRepo and its variants.
func ParseGetAllSubmodelElementsMetadata(
	response *http.Response,
) (types.IGetSubmodelElementsMetadataResult, error) {
	if err := exchange.Expect(response, http.StatusOK); err != nil {
		return nil, err
	}
	return metadata.ParsePage(response, jsonization.GetSubmodelElementsMetadataResultFromJsonable)
}

// BuildGetAllSubmodelElementsValueOnly builds the request of
// GetAllSubmodelElements-ValueOnly_SubmodelRepo and its variants.
func BuildGetAllSubmodelElementsValueOnly(
	ctx context.Context, baseURL string, submodelPath string, params Params,
) (*http.Request, error) {
	return newRequest(
		ctx, http.MethodGet, baseURL, submodelPath+"/submodel-elements/$value", params, nil,
	)
}

// ParseGetAllSubmodelElementsValueOnly parses the response of
// GetAllSubmodelElements-ValueOnly_SubmodelRepo and its variants.
//
// The result is accepted both as an array of single-key objects and as a
// single object keyed by the ID-shorts (see
// jsonbody.ElementValuePageAdapter).
func ParseGetAllSubmodelElementsValueOnly(
	response *http.Response,
) (types.IGetSubmodelElementsValueResult, error) {
	if err := exchange.Expect(response, http.StatusOK); err != nil {
		return nil, err
	}

	body, err := io.ReadAll(response.Body)
	if err != nil {
		return nil, err
	}
	response.Body = io.NopCloser(bytes.NewReader(body))

	return jsonbody.ParseAdapted(
		response, jsonbody.ElementValuePageAdapter(body),
		jsonization.GetSubmodelElementsValueResultFromJsonable,
	)
}

// BuildGetAllSubmodelElementsReference builds the request of
// GetAllSubmodelElements-Reference_SubmodelRepo and its variants.
func BuildGetAllSubmodelElementsReference(
	ctx context.Context, baseURL string, submodelPath string, params Params,
) (*http.Request, error) {
	return newRequest(
		ctx, http.MethodGet, baseURL, submodelPath+"/submodel-elements/$reference", params, nil,
	)
}

// ParseGetAllSubmodelElementsReference parses the response of
// GetAllSubmodelElements-Reference_SubmodelRepo and its variants.
func ParseGetAllSubmodelElementsReference(
	response *http.Response,
) (types.IGetReferencesResult, error) {
	if err := exchange.Expect(response, http.StatusOK); err != nil {
		return nil, err
	}
	return jsonbody.ParsePage(response, jsonization.GetReferencesResultFromJsonable)
}

// BuildGetAllSubmodelElementsPath builds the request of
// GetAllSubmodelElements-Path_SubmodelRepo and its variants.
func BuildGetAllSubmodelElementsPath(
	ctx context.Context, baseURL string, submodelPath string, params Params,
) (*http.Request, error) {
	return newRequest(
		ctx, http.MethodGet, baseURL, submodelPath+"/submodel-elements/$path", params, nil,
	)
}

// ParseGetAllSubmodelElementsPath parses the response of
// GetAllSubmodelElements-Path_SubmodelRepo and its variants.
func ParseGetAllSubmodelElementsPath(response *http.Response) (types.IGetPathItemsResult, error) {
	if err := exchange.Expect(response, http.StatusOK); err != nil {
		return nil, err
	}
	return jsonbody.ParsePage(response, jsonization.GetPathItemsResultFromJsonable)
}

// BuildGetSubmodelElementByPath builds the request of
// GetSubmodelElementByPath_SubmodelRepo and its variants.
func BuildGetSubmodelElementByPath(
	ctx context.Context, baseURL string, submodelPath string, idShortPath string, params Params,
) (*http.Request, error) {
	path, err := ElementPath(submodelPath, idShortPath)
	if err != nil {
		return nil, err
	}
	return newRequest(
		ctx, http.MethodGet, baseURL, path, params, nil,
	)
}

// ParseGetSubmodelElementByPath parses the response of
// GetSubmodelElementByPath_SubmodelRepo and its variants.
func ParseGetSubmodelElementByPath(response *http.Response) (types.ISubmodelElement, error) {
	if err := exchange.Expect(response, http.StatusOK); err != nil {
		return nil, err
	}
	return jsonbody.Parse(response, jsonization.SubmodelElementFromJsonable)
}

// BuildPostSubmodelElementByPath builds the request of
// PostSubmodelElementByPath_SubmodelRepo and its variants.
func BuildPostSubmodelElementByPath(
	ctx context.Context, baseURL string, submodelPath string, idShortPath string,
	submodelElement types.ISubmodelElement,
) (*http.Request, error) {
	path, err := ElementPath(submodelPath, idShortPath)
	if err != nil {
		return nil, err
	}
	if submodelElement == nil {
		return nil, exchange.InvalidArgument("expected a submodel element, but got nil")
	}
	return newRequest(
		ctx, http.MethodPost, baseURL, path, Params{},
		submodelElement,
	)
}

// ParsePostSubmodelElementByPath parses the response of
// PostSubmodelElementByPath_SubmodelRepo and its variants.
func ParsePostSubmodelElementByPath(response *http.Response) (types.ISubmodelElement, error) {
	if err := exchange.Expect(response, http.StatusCreated); err != nil {
		return nil, err
	}
	return jsonbody.Parse(response, jsonization.SubmodelElementFromJsonable)
}

// BuildPutSubmodelElementByPath builds the request of
// PutSubmodelElementByPath_SubmodelRepo and its variants.
func BuildPutSubmodelElementByPath(
	ctx context.Context, baseURL string, submodelPath string, idShortPath string,
	submodelElement types.ISubmodelElement,
) (*http.Request, error) {
	path, err := ElementPath(submodelPath, idShortPath)
	if err != nil {
		return nil, err
	}
	if submodelElement == nil {
		return nil, exchange.InvalidArgument("expected a submodel element, but got nil")
	}
	return newRequest(
		ctx, http.MethodPut, baseURL, path, Params{},
		submodelElement,
	)
}

// ParsePutSubmodelElementByPath parses the response of
// PutSubmodelElementByPath_SubmodelRepo and its variants.
//
// The server responds with 201 and the element if it created the element,
// or with 204 if it updated an existing one. The element is not parsed,
// since it is the one which the users sent.
func ParsePutSubmodelElementByPath(response *http.Response) error {
	return exchange.Expect(response, http.StatusCreated, http.StatusNoContent)
}

// BuildPatchSubmodelElementByPath builds the request of
// PatchSubmodelElementByPath_SubmodelRepo and its variants. Only
// PatchSubmodelElementValueByPath_AasRepository takes the level.
func BuildPatchSubmodelElementByPath(
	ctx context.Context, baseURL string, submodelPath string, idShortPath string,
	submodelElement types.ISubmodelElement, params Params,
) (*http.Request, error) {
	path, err := ElementPath(submodelPath, idShortPath)
	if err != nil {
		return nil, err
	}
	if submodelElement == nil {
		return nil, exchange.InvalidArgument("expected a submodel element, but got nil")
	}
	return newRequest(
		ctx, http.MethodPatch, baseURL, path, params,
		submodelElement,
	)
}

// ParsePatchSubmodelElementByPath parses the response of
// PatchSubmodelElementByPath_SubmodelRepo and its variants.
func ParsePatchSubmodelElementByPath(response *http.Response) error {
	return exchange.Expect(response, http.StatusNoContent)
}

// BuildDeleteSubmodelElementByPath builds the request of
// DeleteSubmodelElementByPath_SubmodelRepo and its variants.
func BuildDeleteSubmodelElementByPath(
	ctx context.Context, baseURL string, submodelPath string, idShortPath string,
) (*http.Request, error) {
	path, err := ElementPath(submodelPath, idShortPath)
	if err != nil {
		return nil, err
	}
	return newRequest(
		ctx, http.MethodDelete, baseURL, path, Params{}, nil,
	)
}

// ParseDeleteSubmodelElementByPath parses the response of
// DeleteSubmodelElementByPath_SubmodelRepo and its variants.
func ParseDeleteSubmodelElementByPath(response *http.Response) error {
	return exchange.Expect(response, http.StatusNoContent)
}

// BuildGetSubmodelElementByPathMetadata builds the request of
// GetSubmodelElementByPath-Metadata_SubmodelRepo and its variants.
func BuildGetSubmodelElementByPathMetadata(
	ctx context.Context, baseURL string, submodelPath string, idShortPath string,
) (*http.Request, error) {
	path, err := ElementPath(submodelPath, idShortPath)
	if err != nil {
		return nil, err
	}
	return newRequest(
		ctx, http.MethodGet, baseURL, path+"/$metadata",
		Params{}, nil,
	)
}

// ParseGetSubmodelElementByPathMetadata parses the response of
// GetSubmodelElementByPath-Metadata_SubmodelRepo and its variants.
func ParseGetSubmodelElementByPathMetadata(
	response *http.Response,
) (types.ISubmodelElementMetadata, error) {
	if err := exchange.Expect(response, http.StatusOK); err != nil {
		return nil, err
	}
	return metadata.Parse(response, jsonization.SubmodelElementMetadataFromJsonable)
}

// BuildPatchSubmodelElementByPathMetadata builds the request of
// PatchSubmodelElementByPath-Metadata_SubmodelRepo and its variants. Only
// PatchSubmodelElementValueByPath-Metadata_AAS takes the level.
func BuildPatchSubmodelElementByPathMetadata(
	ctx context.Context, baseURL string, submodelPath string, idShortPath string,
	submodelElementMetadata types.ISubmodelElementMetadata, params Params,
) (*http.Request, error) {
	path, err := ElementPath(submodelPath, idShortPath)
	if err != nil {
		return nil, err
	}
	if submodelElementMetadata == nil {
		return nil, exchange.InvalidArgument(
			"expected the metadata of a submodel element, but got nil",
		)
	}
	encoded, err := params.encode()
	if err != nil {
		return nil, err
	}
	return metadata.NewRequest(
		ctx, http.MethodPatch,
		exchange.URL(baseURL, path+"/$metadata", encoded),
		submodelElementMetadata,
	)
}

// ParsePatchSubmodelElementByPathMetadata parses the response of
// PatchSubmodelElementByPath-Metadata_SubmodelRepo and its variants.
func ParsePatchSubmodelElementByPathMetadata(response *http.Response) error {
	return exchange.Expect(response, http.StatusNoContent)
}

// BuildGetSubmodelElementByPathValueOnly builds the request of
// GetSubmodelElementByPath-ValueOnly_SubmodelRepo and its variants.
func BuildGetSubmodelElementByPathValueOnly(
	ctx context.Context, baseURL string, submodelPath string, idShortPath string, params Params,
) (*http.Request, error) {
	path, err := ElementPath(submodelPath, idShortPath)
	if err != nil {
		return nil, err
	}
	return newRequest(
		ctx, http.MethodGet, baseURL, path+"/$value",
		params, nil,
	)
}

// ParseGetSubmodelElementByPathValueOnly parses the response of
// GetSubmodelElementByPath-ValueOnly_SubmodelRepo and its variants.
func ParseGetSubmodelElementByPathValueOnly(response *http.Response) (types.JsonValue, error) {
	if err := exchange.Expect(response, http.StatusOK); err != nil {
		return nil, err
	}
	return jsonbody.Parse(response, jsonization.JsonValueFromJsonable)
}

// BuildPatchSubmodelElementByPathValueOnly builds the request of
// PatchSubmodelElementByPath-ValueOnly_SubmodelRepo and its variants. Only
// the variant of the AAS Repository takes the level.
func BuildPatchSubmodelElementByPathValueOnly(
	ctx context.Context, baseURL string, submodelPath string, idShortPath string,
	submodelElement types.ISubmodelElement, params Params,
) (*http.Request, error) {
	path, err := ElementPath(submodelPath, idShortPath)
	if err != nil {
		return nil, err
	}
	if submodelElement == nil {
		return nil, exchange.InvalidArgument("expected a submodel element, but got nil")
	}
	encoded, err := params.encode()
	if err != nil {
		return nil, err
	}
	return valueonly.NewRequest(
		ctx, http.MethodPatch,
		exchange.URL(baseURL, path+"/$value", encoded),
		submodelElement,
	)
}

// ParsePatchSubmodelElementByPathValueOnly parses the response of
// PatchSubmodelElementByPath-ValueOnly_SubmodelRepo and its variants.
func ParsePatchSubmodelElementByPathValueOnly(response *http.Response) error {
	return exchange.Expect(response, http.StatusNoContent)
}

// BuildGetSubmodelElementByPathReference builds the request of
// GetSubmodelElementByPath-Reference_SubmodelRepo and its variants.
func BuildGetSubmodelElementByPathReference(
	ctx context.Context, baseURL string, submodelPath string, idShortPath string,
) (*http.Request, error) {
	path, err := ElementPath(submodelPath, idShortPath)
	if err != nil {
		return nil, err
	}
	return newRequest(
		ctx, http.MethodGet, baseURL, path+"/$reference",
		Params{}, nil,
	)
}

// ParseGetSubmodelElementByPathReference parses the response of
// GetSubmodelElementByPath-Reference_SubmodelRepo and its variants.
func ParseGetSubmodelElementByPathReference(response *http.Response) (types.IReference, error) {
	if err := exchange.Expect(response, http.StatusOK); err != nil {
		return nil, err
	}
	return jsonbody.Parse(response, jsonization.ReferenceFromJsonable)
}

// BuildGetSubmodelElementByPathPath builds the request of
// GetSubmodelElementByPath-Path_SubmodelRepo and its variants.
func BuildGetSubmodelElementByPathPath(
	ctx context.Context, baseURL string, submodelPath string, idShortPath string, params Params,
) (*http.Request, error) {
	path, err := ElementPath(submodelPath, idShortPath)
	if err != nil {
		return nil, err
	}
	return newRequest(
		ctx, http.MethodGet, baseURL, path+"/$path",
		params, nil,
	)
}

// ParseGetSubmodelElementByPathPath parses the response of
// GetSubmodelElementByPath-Path_SubmodelRepo and its variants.
func ParseGetSubmodelElementByPathPath(response *http.Response) ([]string, error) {
	if err := exchange.Expect(response, http.StatusOK); err != nil {
		return nil, err
	}
	return jsonbody.Parse(response, jsonbody.PathsFromJsonable)
}

// BuildGetFileByPath builds the request of GetFileByPath_SubmodelRepo and
// its variants.
//
// It accepts anything, since the servers give the content type of the file,
// and the errors in JSON.
func BuildGetFileByPath(
	ctx context.Context, baseURL string, submodelPath string, idShortPath string,
) (*http.Request, error) {
	path, err := ElementPath(submodelPath, idShortPath)
	if err != nil {
		return nil, err
	}
	request, err := http.NewRequestWithContext(
		ctx, http.MethodGet,
		exchange.URL(baseURL, path+"/attachment", ""),
		http.NoBody,
	)
	if err != nil {
		return nil, exchange.InvalidArgument("the request can not be built: %v", err)
	}
	request.Header.Set("Accept", "*/*")
	return request, nil
}

// GetFileByPath sends the request of BuildGetFileByPath, and gives the
// download.
func GetFileByPath(server client.Server, request *http.Request) (*client.Download, error) {
	return exchange.Download(server, request, http.StatusOK)
}

// BuildPutFileByPath builds the request of PutFileByPath_SubmodelRepo and
// its variants.
func BuildPutFileByPath(
	ctx context.Context, baseURL string, submodelPath string, idShortPath string,
	content io.ReadSeeker, fileName *string, contentType *string,
) (*http.Request, error) {
	path, err := ElementPath(submodelPath, idShortPath)
	if err != nil {
		return nil, err
	}
	return multipart.NewRequest(
		ctx, http.MethodPut,
		exchange.URL(baseURL, path+"/attachment", ""),
		multipart.File{Content: content, FileName: fileName, ContentType: contentType},
	)
}

// ParsePutFileByPath parses the response of PutFileByPath_SubmodelRepo and
// its variants.
func ParsePutFileByPath(response *http.Response) error {
	return exchange.Expect(response, http.StatusNoContent)
}

// BuildDeleteFileByPath builds the request of DeleteFileByPath_SubmodelRepo
// and its variants.
func BuildDeleteFileByPath(
	ctx context.Context, baseURL string, submodelPath string, idShortPath string,
) (*http.Request, error) {
	path, err := ElementPath(submodelPath, idShortPath)
	if err != nil {
		return nil, err
	}
	return newRequest(
		ctx, http.MethodDelete, baseURL, path+"/attachment",
		Params{}, nil,
	)
}

// ParseDeleteFileByPath parses the response of DeleteFileByPath_SubmodelRepo
// and its variants.
func ParseDeleteFileByPath(response *http.Response) error {
	return exchange.Expect(response, http.StatusOK)
}

// BuildInvokeOperation builds the request of InvokeOperation_SubmodelRepo and
// its variants.
func BuildInvokeOperation(
	ctx context.Context, baseURL string, submodelPath string, idShortPath string,
	operationRequest types.IOperationRequest,
) (*http.Request, error) {
	path, err := ElementPath(submodelPath, idShortPath)
	if err != nil {
		return nil, err
	}
	if operationRequest == nil {
		return nil, exchange.InvalidArgument("expected an operation request, but got nil")
	}
	return newRequest(
		ctx, http.MethodPost, baseURL, path+"/invoke",
		Params{}, operationRequest,
	)
}

// ParseInvokeOperation parses the response of InvokeOperation_SubmodelRepo
// and its variants.
func ParseInvokeOperation(response *http.Response) (types.IOperationResult, error) {
	if err := exchange.Expect(response, http.StatusOK); err != nil {
		return nil, err
	}
	return jsonbody.Parse(response, jsonization.OperationResultFromJsonable)
}

// BuildInvokeOperationValueOnly builds the request of
// InvokeOperation-ValueOnly_SubmodelRepository and its variants.
func BuildInvokeOperationValueOnly(
	ctx context.Context, baseURL string, submodelPath string, idShortPath string,
	operationRequest types.IOperationRequestValueOnly,
) (*http.Request, error) {
	path, err := ElementPath(submodelPath, idShortPath)
	if err != nil {
		return nil, err
	}
	if operationRequest == nil {
		return nil, exchange.InvalidArgument("expected an operation request, but got nil")
	}
	return newRequest(
		ctx, http.MethodPost, baseURL, path+"/invoke/$value",
		Params{}, operationRequest,
	)
}

// ParseInvokeOperationValueOnly parses the response of
// InvokeOperation-ValueOnly_SubmodelRepository and its variants.
func ParseInvokeOperationValueOnly(response *http.Response) (types.IOperationResultValueOnly, error) {
	if err := exchange.Expect(response, http.StatusOK); err != nil {
		return nil, err
	}
	return jsonbody.Parse(response, jsonization.OperationResultValueOnlyFromJsonable)
}

// BuildInvokeOperationAsync builds the request of
// InvokeOperationAsync_SubmodelRepository and its variants.
func BuildInvokeOperationAsync(
	ctx context.Context, baseURL string, submodelPath string, idShortPath string,
	operationRequest types.IOperationRequestAsync,
) (*http.Request, error) {
	path, err := ElementPath(submodelPath, idShortPath)
	if err != nil {
		return nil, err
	}
	if operationRequest == nil {
		return nil, exchange.InvalidArgument("expected an operation request, but got nil")
	}
	return newRequest(
		ctx, http.MethodPost, baseURL, path+"/invoke-async",
		Params{}, operationRequest,
	)
}

// ParseInvokeOperationAsync parses the response of
// InvokeOperationAsync_SubmodelRepository and its variants.
func ParseInvokeOperationAsync(response *http.Response) (types.IOperationHandle, error) {
	return invocation.ParseAccepted(response, invocation.StatusSegment)
}

// BuildInvokeOperationAsyncValueOnly builds the request of
// InvokeOperationAsync-ValueOnly_SubmodelRepository and its variants.
func BuildInvokeOperationAsyncValueOnly(
	ctx context.Context, baseURL string, submodelPath string, idShortPath string,
	operationRequest types.IOperationRequestAsyncValueOnly,
) (*http.Request, error) {
	path, err := ElementPath(submodelPath, idShortPath)
	if err != nil {
		return nil, err
	}
	if operationRequest == nil {
		return nil, exchange.InvalidArgument("expected an operation request, but got nil")
	}
	return newRequest(
		ctx, http.MethodPost, baseURL,
		path+"/invoke-async/$value",
		Params{}, operationRequest,
	)
}

// ParseInvokeOperationAsyncValueOnly parses the response of
// InvokeOperationAsync-ValueOnly_SubmodelRepository and its variants.
func ParseInvokeOperationAsyncValueOnly(response *http.Response) (types.IOperationHandle, error) {
	return invocation.ParseAccepted(response, invocation.StatusSegment)
}

// operationPath gives the path of the status or the result of an
// asynchronous invocation.
func operationPath(
	submodelPath string, idShortPath string, segment string, handleID string,
) (string, error) {
	elementPath, err := ElementPath(submodelPath, idShortPath)
	if err != nil {
		return "", err
	}
	handle, err := invocation.EncodeHandleID(handleID)
	if err != nil {
		return "", err
	}
	return elementPath + segment + handle, nil
}

// BuildGetOperationAsyncStatus builds the request of
// GetOperationAsyncStatus_SubmodelRepository and its variants. Send it with
// [GetOperationAsyncStatus].
func BuildGetOperationAsyncStatus(
	ctx context.Context, baseURL string, submodelPath string, idShortPath string, handleID string,
) (*http.Request, error) {
	path, err := operationPath(submodelPath, idShortPath, "/operation-status/", handleID)
	if err != nil {
		return nil, err
	}
	return newRequest(
		ctx, http.MethodGet, baseURL,
		path,
		Params{}, nil,
	)
}

// GetOperationAsyncStatus sends the request of BuildGetOperationAsyncStatus,
// following the redirect to the result only to the origin of the server.
func GetOperationAsyncStatus(server client.Server, request *http.Request) (*http.Response, error) {
	return exchange.DoWithCheckRedirect(server, request, invocation.CheckRedirect(server.BaseURL))
}

// ParseGetOperationAsyncStatus parses the response of
// GetOperationAsyncStatus_SubmodelRepository and its variants.
func ParseGetOperationAsyncStatus(response *http.Response) (types.IBaseOperationResult, error) {
	return invocation.ParseStatus(response)
}

// BuildGetOperationAsyncResult builds the request of
// GetOperationAsyncResult_SubmodelRepository and its variants.
func BuildGetOperationAsyncResult(
	ctx context.Context, baseURL string, submodelPath string, idShortPath string, handleID string,
) (*http.Request, error) {
	path, err := operationPath(submodelPath, idShortPath, "/operation-results/", handleID)
	if err != nil {
		return nil, err
	}
	return newRequest(
		ctx, http.MethodGet, baseURL,
		path,
		Params{}, nil,
	)
}

// ParseGetOperationAsyncResult parses the response of
// GetOperationAsyncResult_SubmodelRepository and its variants.
func ParseGetOperationAsyncResult(response *http.Response) (types.IOperationResult, error) {
	if err := exchange.Expect(response, http.StatusOK); err != nil {
		return nil, err
	}
	return jsonbody.Parse(response, jsonization.OperationResultFromJsonable)
}

// BuildGetOperationAsyncResultValueOnly builds the request of
// GetOperationAsyncResult-ValueOnly_SubmodelRepository and its variants.
func BuildGetOperationAsyncResultValueOnly(
	ctx context.Context, baseURL string, submodelPath string, idShortPath string, handleID string,
) (*http.Request, error) {
	path, err := operationPath(submodelPath, idShortPath, "/operation-results/", handleID)
	if err != nil {
		return nil, err
	}
	return newRequest(
		ctx, http.MethodGet, baseURL,
		path+"/$value",
		Params{}, nil,
	)
}

// ParseGetOperationAsyncResultValueOnly parses the response of
// GetOperationAsyncResult-ValueOnly_SubmodelRepository and its variants.
func ParseGetOperationAsyncResultValueOnly(
	response *http.Response,
) (types.IOperationResultValueOnly, error) {
	if err := exchange.Expect(response, http.StatusOK); err != nil {
		return nil, err
	}
	return jsonbody.Parse(response, jsonization.OperationResultValueOnlyFromJsonable)
}
