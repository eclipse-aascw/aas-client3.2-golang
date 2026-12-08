// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package dynamic_test

import (
	"context"
	"errors"

	"github.com/eclipse-aascw/aas-client3.2-golang/asyncbulk"
	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	"github.com/eclipse-aascw/aas-client3.2-golang/internal/exchange"
	"github.com/eclipse-aascw/aas-client3.2-golang/internal/jsonbody"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

// The following functions break the conventions on purpose, each in one way,
// so that we see that the dynamic part reports it. Their correct
// counterparts are in submodelrepository, aasrepository, aas and
// serialization. The test parses this file for their Implements lines.

func send(
	ctx context.Context, server client.Server, method string, path string, query string, body []byte, accept string,
) error {
	request, err := jsonbody.NewRequest(ctx, method, exchange.URL(server.BaseURL, path, query), body)
	if err != nil {
		return err
	}
	if accept != "" {
		request.Header.Set("Accept", accept)
	}
	_, err = exchange.Do(server, request)
	return err
}

// GetSubmodelByIDWithAWrongPath gets the submodel.
//
// Implements GetSubmodelById: GET /submodels/{submodelIdentifier}
func GetSubmodelByIDWithAWrongPath(
	ctx context.Context, server client.Server, submodelIdentifier string,
) (types.ISubmodel, error) {
	return nil, send(ctx, server, "GET", "/submodel/"+exchange.EncodeID(submodelIdentifier), "", nil, "")
}

// GetSubmodelByIDWithAWrongMethod gets the submodel.
//
// Implements GetSubmodelById: GET /submodels/{submodelIdentifier}
func GetSubmodelByIDWithAWrongMethod(
	ctx context.Context, server client.Server, submodelIdentifier string,
) (types.ISubmodel, error) {
	return nil, send(ctx, server, "POST", "/submodels/"+exchange.EncodeID(submodelIdentifier), "", nil, "")
}

// GetSubmodelByIDWithoutEncoding gets the submodel.
//
// Implements GetSubmodelById: GET /submodels/{submodelIdentifier}
func GetSubmodelByIDWithoutEncoding(
	ctx context.Context, server client.Server, submodelIdentifier string,
) (types.ISubmodel, error) {
	return nil, send(ctx, server, "GET", "/submodels/"+submodelIdentifier, "", nil, "")
}

// GetSubmodelByIDWithAnUnknownQueryParameterOptions are the options.
type GetSubmodelByIDWithAnUnknownQueryParameterOptions struct {
	// Depth is not a query parameter of the operation.
	Depth *string
}

// GetSubmodelByIDWithAnUnknownQueryParameter gets the submodel.
//
// Implements GetSubmodelById: GET /submodels/{submodelIdentifier}
func GetSubmodelByIDWithAnUnknownQueryParameter(
	ctx context.Context, server client.Server, submodelIdentifier string,
	options *GetSubmodelByIDWithAnUnknownQueryParameterOptions,
) (types.ISubmodel, error) {
	return nil, send(ctx, server, "GET", "/submodels/"+exchange.EncodeID(submodelIdentifier),
		"depth="+*options.Depth, nil, "")
}

// GetSubmodelByIDWithAnInvalidLevel gets the submodel.
//
// Implements GetSubmodelById: GET /submodels/{submodelIdentifier}
func GetSubmodelByIDWithAnInvalidLevel(
	ctx context.Context, server client.Server, submodelIdentifier string,
) (types.ISubmodel, error) {
	return nil, send(ctx, server, "GET", "/submodels/"+exchange.EncodeID(submodelIdentifier), "level=Deep", nil, "")
}

// GenerateSerializationByIDsWithoutEncodingOptions are the options.
type GenerateSerializationByIDsWithoutEncodingOptions struct {
	// AASIDs are the identifiers of the shells.
	AASIDs []string
}

// GenerateSerializationByIDsWithoutEncoding serializes.
//
// Implements GenerateSerializationByIds: GET /serialization
func GenerateSerializationByIDsWithoutEncoding(
	ctx context.Context, server client.Server, options *GenerateSerializationByIDsWithoutEncodingOptions,
) (*client.Download, error) {
	return nil, send(ctx, server, "GET", "/serialization", "aasIds="+options.AASIDs[0], nil, "application/xml")
}

// GenerateSerializationByIDsWithAnUnknownMediaType serializes.
//
// Implements GenerateSerializationByIds: GET /serialization
func GenerateSerializationByIDsWithAnUnknownMediaType(
	ctx context.Context, server client.Server,
) (*client.Download, error) {
	return nil, send(ctx, server, "GET", "/serialization", "", nil, "application/aasx+xml")
}

// PostSubmodelWithoutABody creates the submodel.
//
// Implements PostSubmodel: POST /submodels
func PostSubmodelWithoutABody(
	ctx context.Context, server client.Server, submodel types.ISubmodel,
) (types.ISubmodel, error) {
	return nil, send(ctx, server, "POST", "/submodels", "", nil, "")
}

// DeleteSubmodelByIDWithABody deletes the submodel.
//
// Implements DeleteSubmodelById: DELETE /submodels/{submodelIdentifier}
func DeleteSubmodelByIDWithABody(ctx context.Context, server client.Server, submodelIdentifier string) error {
	return send(ctx, server, "DELETE", "/submodels/"+exchange.EncodeID(submodelIdentifier), "", []byte("{}"), "")
}

// GetSubmodelByIDWithAWrongResultType gets the submodel.
//
// Implements GetSubmodelById: GET /submodels/{submodelIdentifier}
func GetSubmodelByIDWithAWrongResultType(
	ctx context.Context, server client.Server, submodelIdentifier string,
) (types.IAssetAdministrationShell, error) {
	return nil, send(ctx, server, "GET", "/submodels/"+exchange.EncodeID(submodelIdentifier), "", nil, "")
}

// GetSubmodelByIDWhichFailsBeforeSending gets the submodel.
//
// Implements GetSubmodelById: GET /submodels/{submodelIdentifier}
func GetSubmodelByIDWhichFailsBeforeSending(
	ctx context.Context, server client.Server, submodelIdentifier string,
) (types.ISubmodel, error) {
	return nil, errors.New("failed before sending")
}

// GetSubmodelByIDWhichSendsNothing gets the submodel.
//
// Implements GetSubmodelById: GET /submodels/{submodelIdentifier}
func GetSubmodelByIDWhichSendsNothing(
	ctx context.Context, server client.Server, submodelIdentifier string,
) (types.ISubmodel, error) {
	return nil, nil
}

// GetSubmodelByIDWhichPanics gets the submodel.
//
// Implements GetSubmodelById: GET /submodels/{submodelIdentifier}
func GetSubmodelByIDWhichPanics(
	ctx context.Context, server client.Server, submodelIdentifier string,
) (types.ISubmodel, error) {
	panic("unexpected")
}

// GetSubmodelByIDOfAnUnknownOperation gets the submodel.
//
// Implements GetSubmodelByIdentifier: GET /submodels/{submodelIdentifier}
func GetSubmodelByIDOfAnUnknownOperation(
	ctx context.Context, server client.Server, submodelIdentifier string,
) (types.ISubmodel, error) {
	return nil, send(ctx, server, "GET", "/submodels/"+exchange.EncodeID(submodelIdentifier), "", nil, "")
}

// GetAssetInformationWithoutTheShell gets the asset information, but forgets
// the shell in the path. The recorded path is a suffix of the declared one,
// so it must not be taken for a path relative to an endpoint.
//
// Implements GetAssetInformation_AasRepository: GET /shells/{aasIdentifier}/asset-information
func GetAssetInformationWithoutTheShell(
	ctx context.Context, server client.Server, aasIdentifier string,
) (types.IAssetInformation, error) {
	return nil, send(ctx, server, "GET", "/asset-information", "", nil, "")
}

// GetAssetInformationRelativeToTheEndpoint gets the asset information
// relative to the endpoint of the shell.
//
// Implements GetAssetInformation: GET /aas/asset-information
func GetAssetInformationRelativeToTheEndpoint(
	ctx context.Context, server client.Server,
) (types.IAssetInformation, error) {
	return nil, send(ctx, server, "GET", "/asset-information", "", nil, "")
}

// GetOperationAsyncStatusWithTheBulkStatus gets the status, but gives it as
// the status of a bulk operation, which deviates on purpose only for
// BulkGetAsyncStatus.
//
// Implements GetOperationAsyncStatus_SubmodelRepository: GET /submodels/{submodelIdentifier}/submodel-elements/{idShortPath}/operation-status/{handleId}
func GetOperationAsyncStatusWithTheBulkStatus(
	ctx context.Context, server client.Server, submodelIdentifier string, idShortPath string, handleID string,
) (asyncbulk.BulkStatus, error) {
	return asyncbulk.BulkStatus{}, send(ctx, server, "GET",
		"/submodels/"+exchange.EncodeID(submodelIdentifier)+"/submodel-elements/"+idShortPath+
			"/operation-status/"+handleID, "", nil, "")
}

// GetOperationAsyncStatusWithAnEncodedHandle gets the status, but encodes
// the handle, which the client sends as given.
//
// Implements GetOperationAsyncStatus_SubmodelRepository: GET /submodels/{submodelIdentifier}/submodel-elements/{idShortPath}/operation-status/{handleId}
func GetOperationAsyncStatusWithAnEncodedHandle(
	ctx context.Context, server client.Server, submodelIdentifier string, idShortPath string, handleID string,
) (types.IBaseOperationResult, error) {
	return nil, send(ctx, server, "GET",
		"/submodels/"+exchange.EncodeID(submodelIdentifier)+"/submodel-elements/"+idShortPath+
			"/operation-status/"+exchange.EncodeID(handleID), "", nil, "")
}

// brokenFunctions are the functions above by their names.
var brokenFunctions = map[string]any{
	"GetSubmodelByIDWithAWrongPath":                    GetSubmodelByIDWithAWrongPath,
	"GetSubmodelByIDWithAWrongMethod":                  GetSubmodelByIDWithAWrongMethod,
	"GetSubmodelByIDWithoutEncoding":                   GetSubmodelByIDWithoutEncoding,
	"GetSubmodelByIDWithAnUnknownQueryParameter":       GetSubmodelByIDWithAnUnknownQueryParameter,
	"GetSubmodelByIDWithAnInvalidLevel":                GetSubmodelByIDWithAnInvalidLevel,
	"GenerateSerializationByIDsWithoutEncoding":        GenerateSerializationByIDsWithoutEncoding,
	"GenerateSerializationByIDsWithAnUnknownMediaType": GenerateSerializationByIDsWithAnUnknownMediaType,
	"PostSubmodelWithoutABody":                         PostSubmodelWithoutABody,
	"DeleteSubmodelByIDWithABody":                      DeleteSubmodelByIDWithABody,
	"GetSubmodelByIDWithAWrongResultType":              GetSubmodelByIDWithAWrongResultType,
	"GetSubmodelByIDWhichFailsBeforeSending":           GetSubmodelByIDWhichFailsBeforeSending,
	"GetSubmodelByIDWhichSendsNothing":                 GetSubmodelByIDWhichSendsNothing,
	"GetSubmodelByIDWhichPanics":                       GetSubmodelByIDWhichPanics,
	"GetSubmodelByIDOfAnUnknownOperation":              GetSubmodelByIDOfAnUnknownOperation,
	"GetAssetInformationWithoutTheShell":               GetAssetInformationWithoutTheShell,
	"GetAssetInformationRelativeToTheEndpoint":         GetAssetInformationRelativeToTheEndpoint,
	"GetOperationAsyncStatusWithTheBulkStatus":         GetOperationAsyncStatusWithTheBulkStatus,
	"GetOperationAsyncStatusWithAnEncodedHandle":       GetOperationAsyncStatusWithAnEncodedHandle,
}
