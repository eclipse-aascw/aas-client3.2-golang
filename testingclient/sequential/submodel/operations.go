// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package submodel

import (
	"context"

	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/internal/progress"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/sequential/internal/effect"
	base "github.com/eclipse-aascw/aas-client3.2-golang/testingclient/submodel"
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
	return base.InvokeOperation(ctx, server, idShortPath, operationRequest)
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
	return base.InvokeOperationSyncValueOnly(ctx, server, idShortPath, operationRequest)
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
	return base.InvokeOperationAsync(ctx, server, idShortPath, operationRequest)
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
	return base.InvokeOperationAsyncValueOnly(ctx, server, idShortPath, operationRequest)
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
//
// The sequential testing client checks that the progress of the invocation moves
// only forward, and that a finished invocation keeps its outcome.
func GetOperationAsyncStatus(
	ctx context.Context,
	server client.Server,
	idShortPath string,
	handleID string,
) (types.IBaseOperationResult, error) {
	got, err := base.GetOperationAsyncStatus(ctx, server, idShortPath, handleID)
	return effect.Track(server, "submodel.GetOperationAsyncStatus", progress.KeyOf("operation", server.BaseURL, idShortPath, handleID), got, err, progress.OfResult, false)
}

// GetOperationAsyncResult gets the result of the asynchronous invocation
// with the handle.
//
// Implements GetOperationAsyncResult: GET /submodel/submodel-elements/{idShortPath}/operation-results/{handleId}
//
// The sequential testing client checks that the progress of the invocation moves
// only forward, and that a finished invocation keeps its outcome.
func GetOperationAsyncResult(
	ctx context.Context,
	server client.Server,
	idShortPath string,
	handleID string,
) (types.IOperationResult, error) {
	got, err := base.GetOperationAsyncResult(ctx, server, idShortPath, handleID)
	return effect.Track(server, "submodel.GetOperationAsyncResult", progress.KeyOf("operation", server.BaseURL, idShortPath, handleID), got, err, progress.OfResult, false)
}

// GetOperationAsyncResultValueOnly gets the result of the asynchronous
// invocation with the handle, with the arguments in the ValueOnly
// serialization.
//
// Implements GetOperationAsyncResult-ValueOnly: GET /submodel/submodel-elements/{idShortPath}/operation-results/{handleId}/$value
//
// The sequential testing client checks that the progress of the invocation moves
// only forward, and that a finished invocation keeps its outcome.
func GetOperationAsyncResultValueOnly(
	ctx context.Context,
	server client.Server,
	idShortPath string,
	handleID string,
) (types.IOperationResultValueOnly, error) {
	got, err := base.GetOperationAsyncResultValueOnly(ctx, server, idShortPath, handleID)
	return effect.Track(server, "submodel.GetOperationAsyncResultValueOnly", progress.KeyOf("operation", server.BaseURL, idShortPath, handleID), got, err, progress.OfResult, false)
}
