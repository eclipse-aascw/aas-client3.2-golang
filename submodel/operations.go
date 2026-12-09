// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package submodel

import (
	"context"
	"net/http"

	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	"github.com/eclipse-aascw/aas-client3.2-golang/internal/exchange"
	"github.com/eclipse-aascw/aas-client3.2-golang/internal/submodelops"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

// InvokeOperation invokes the operation at the ID-short path synchronously.
//
// A failed operation is not an error: check ExecutionState and Success of
// the result.
//
// Implements InvokeOperation: POST /submodel/submodel-elements/{idShortPath}/invoke
func InvokeOperation(
	ctx context.Context,
	server client.Server,
	idShortPath string,
	operationRequest types.IOperationRequest,
) (types.IOperationResult, error) {
	request, err := buildInvokeOperation(ctx, server.BaseURL, idShortPath, operationRequest)
	if err != nil {
		return nil, err
	}

	response, err := exchange.Do(server, request)
	if err != nil {
		return nil, err
	}

	return parseInvokeOperation(response)
}

func buildInvokeOperation(
	ctx context.Context,
	baseURL string,
	idShortPath string,
	operationRequest types.IOperationRequest,
) (*http.Request, error) {
	return submodelops.BuildInvokeOperation(ctx, baseURL, submodelPath, idShortPath, operationRequest)
}

func parseInvokeOperation(response *http.Response) (types.IOperationResult, error) {
	return submodelops.ParseInvokeOperation(response)
}

// InvokeOperationSyncValueOnly invokes the operation at the ID-short path
// synchronously, with the arguments in the ValueOnly serialization.
//
// A failed operation is not an error: check ExecutionState and Success of
// the result.
//
// Implements InvokeOperationSync-ValueOnly: POST /submodel/submodel-elements/{idShortPath}/invoke/$value
func InvokeOperationSyncValueOnly(
	ctx context.Context,
	server client.Server,
	idShortPath string,
	operationRequest types.IOperationRequestValueOnly,
) (types.IOperationResultValueOnly, error) {
	request, err := buildInvokeOperationSyncValueOnly(ctx, server.BaseURL, idShortPath, operationRequest)
	if err != nil {
		return nil, err
	}

	response, err := exchange.Do(server, request)
	if err != nil {
		return nil, err
	}

	return parseInvokeOperationSyncValueOnly(response)
}

func buildInvokeOperationSyncValueOnly(
	ctx context.Context,
	baseURL string,
	idShortPath string,
	operationRequest types.IOperationRequestValueOnly,
) (*http.Request, error) {
	return submodelops.BuildInvokeOperationValueOnly(ctx, baseURL, submodelPath, idShortPath, operationRequest)
}

func parseInvokeOperationSyncValueOnly(response *http.Response) (types.IOperationResultValueOnly, error) {
	return submodelops.ParseInvokeOperationValueOnly(response)
}

// InvokeOperationAsync invokes the operation at the ID-short path
// asynchronously, and gives the handle of the invocation.
//
// The returned handle is taken from the header Location of the response;
// poll it with [GetOperationAsyncStatus] until the execution state is final,
// for example:
//
//	ticker := time.NewTicker(time.Second)
//	defer ticker.Stop()
//	for {
//		status, err := submodel.GetOperationAsyncStatus(
//			ctx, server, idShortPath, handle.HandleID(),
//		)
//		if err != nil {
//			return err
//		}
//		if state := status.ExecutionState(); state != types.ExecutionStateInitiated &&
//			state != types.ExecutionStateRunning {
//			break
//		}
//		select {
//		case <-ctx.Done():
//			return ctx.Err()
//		case <-ticker.C:
//		}
//	}
//
// Implements InvokeOperationAsync: POST /submodel/submodel-elements/{idShortPath}/invoke-async
func InvokeOperationAsync(
	ctx context.Context,
	server client.Server,
	idShortPath string,
	operationRequest types.IOperationRequestAsync,
) (types.IOperationHandle, error) {
	request, err := buildInvokeOperationAsync(ctx, server.BaseURL, idShortPath, operationRequest)
	if err != nil {
		return nil, err
	}

	response, err := exchange.Do(server, request)
	if err != nil {
		return nil, err
	}

	return parseInvokeOperationAsync(response)
}

func buildInvokeOperationAsync(
	ctx context.Context,
	baseURL string,
	idShortPath string,
	operationRequest types.IOperationRequestAsync,
) (*http.Request, error) {
	return submodelops.BuildInvokeOperationAsync(ctx, baseURL, submodelPath, idShortPath, operationRequest)
}

func parseInvokeOperationAsync(response *http.Response) (types.IOperationHandle, error) {
	return submodelops.ParseInvokeOperationAsync(response)
}

// InvokeOperationAsyncValueOnly invokes the operation at the ID-short path
// asynchronously, with the arguments in the ValueOnly serialization, and
// gives the handle of the invocation; poll it as for [InvokeOperationAsync].
//
// Implements InvokeOperationAsync-ValueOnly: POST /submodel/submodel-elements/{idShortPath}/invoke-async/$value
func InvokeOperationAsyncValueOnly(
	ctx context.Context,
	server client.Server,
	idShortPath string,
	operationRequest types.IOperationRequestAsyncValueOnly,
) (types.IOperationHandle, error) {
	request, err := buildInvokeOperationAsyncValueOnly(ctx, server.BaseURL, idShortPath, operationRequest)
	if err != nil {
		return nil, err
	}

	response, err := exchange.Do(server, request)
	if err != nil {
		return nil, err
	}

	return parseInvokeOperationAsyncValueOnly(response)
}

func buildInvokeOperationAsyncValueOnly(
	ctx context.Context,
	baseURL string,
	idShortPath string,
	operationRequest types.IOperationRequestAsyncValueOnly,
) (*http.Request, error) {
	return submodelops.BuildInvokeOperationAsyncValueOnly(ctx, baseURL, submodelPath, idShortPath, operationRequest)
}

func parseInvokeOperationAsyncValueOnly(response *http.Response) (types.IOperationHandle, error) {
	return submodelops.ParseInvokeOperationAsyncValueOnly(response)
}

// GetOperationAsyncStatus gets the status of the asynchronous invocation
// with the handle.
//
// Once the operation is finished, the server redirects to its result. The
// client follows the redirect only to the origin of the server, and gives
// the execution state of the result without its arguments; a redirect to
// another origin gives a [*client.UnexpectedResponseError]. Get the
// arguments with [GetOperationAsyncResult].
//
// Implements GetOperationAsyncStatus: GET /submodel/submodel-elements/{idShortPath}/operation-status/{handleId}
func GetOperationAsyncStatus(
	ctx context.Context,
	server client.Server,
	idShortPath string,
	handleID string,
) (types.IBaseOperationResult, error) {
	request, err := buildGetOperationAsyncStatus(ctx, server.BaseURL, idShortPath, handleID)
	if err != nil {
		return nil, err
	}

	response, err := submodelops.GetOperationAsyncStatus(server, request)
	if err != nil {
		return nil, err
	}

	return parseGetOperationAsyncStatus(response)
}

func buildGetOperationAsyncStatus(
	ctx context.Context,
	baseURL string,
	idShortPath string,
	handleID string,
) (*http.Request, error) {
	return submodelops.BuildGetOperationAsyncStatus(ctx, baseURL, submodelPath, idShortPath, handleID)
}

func parseGetOperationAsyncStatus(response *http.Response) (types.IBaseOperationResult, error) {
	return submodelops.ParseGetOperationAsyncStatus(response)
}

// GetOperationAsyncResult gets the result of the asynchronous invocation
// with the handle.
//
// Implements GetOperationAsyncResult: GET /submodel/submodel-elements/{idShortPath}/operation-results/{handleId}
func GetOperationAsyncResult(
	ctx context.Context,
	server client.Server,
	idShortPath string,
	handleID string,
) (types.IOperationResult, error) {
	request, err := buildGetOperationAsyncResult(ctx, server.BaseURL, idShortPath, handleID)
	if err != nil {
		return nil, err
	}

	response, err := exchange.Do(server, request)
	if err != nil {
		return nil, err
	}

	return parseGetOperationAsyncResult(response)
}

func buildGetOperationAsyncResult(
	ctx context.Context,
	baseURL string,
	idShortPath string,
	handleID string,
) (*http.Request, error) {
	return submodelops.BuildGetOperationAsyncResult(ctx, baseURL, submodelPath, idShortPath, handleID)
}

func parseGetOperationAsyncResult(response *http.Response) (types.IOperationResult, error) {
	return submodelops.ParseGetOperationAsyncResult(response)
}

// GetOperationAsyncResultValueOnly gets the result of the asynchronous
// invocation with the handle, with the arguments in the ValueOnly
// serialization.
//
// Implements GetOperationAsyncResult-ValueOnly: GET /submodel/submodel-elements/{idShortPath}/operation-results/{handleId}/$value
func GetOperationAsyncResultValueOnly(
	ctx context.Context,
	server client.Server,
	idShortPath string,
	handleID string,
) (types.IOperationResultValueOnly, error) {
	request, err := buildGetOperationAsyncResultValueOnly(ctx, server.BaseURL, idShortPath, handleID)
	if err != nil {
		return nil, err
	}

	response, err := exchange.Do(server, request)
	if err != nil {
		return nil, err
	}

	return parseGetOperationAsyncResultValueOnly(response)
}

func buildGetOperationAsyncResultValueOnly(
	ctx context.Context,
	baseURL string,
	idShortPath string,
	handleID string,
) (*http.Request, error) {
	return submodelops.BuildGetOperationAsyncResultValueOnly(ctx, baseURL, submodelPath, idShortPath, handleID)
}

func parseGetOperationAsyncResultValueOnly(response *http.Response) (types.IOperationResultValueOnly, error) {
	return submodelops.ParseGetOperationAsyncResultValueOnly(response)
}
