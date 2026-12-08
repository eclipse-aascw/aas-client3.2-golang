// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package submodelrepository

import (
	"context"

	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/internal/progress"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/sequential/internal/effect"
	base "github.com/eclipse-aascw/aas-client3.2-golang/testingclient/submodelrepository"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

// InvokeOperation invokes the operation at the ID-short path synchronously.
//
// A failed operation is not an error: check ExecutionState and Success of
// the result.
//
// Implements InvokeOperation_SubmodelRepo: POST /submodels/{submodelIdentifier}/submodel-elements/{idShortPath}/invoke
func InvokeOperation(
	ctx context.Context,
	server client.Server,
	submodelIdentifier string,
	idShortPath string,
	operationRequest types.IOperationRequest,
) (types.IOperationResult, error) {
	return base.InvokeOperation(ctx, server, submodelIdentifier, idShortPath, operationRequest)
}

// InvokeOperationValueOnly invokes the operation at the ID-short path
// synchronously, with the arguments in the ValueOnly serialization.
//
// A failed operation is not an error: check ExecutionState and Success of
// the result.
//
// Implements InvokeOperation-ValueOnly_SubmodelRepository: POST /submodels/{submodelIdentifier}/submodel-elements/{idShortPath}/invoke/$value
func InvokeOperationValueOnly(
	ctx context.Context,
	server client.Server,
	submodelIdentifier string,
	idShortPath string,
	operationRequest types.IOperationRequestValueOnly,
) (types.IOperationResultValueOnly, error) {
	return base.InvokeOperationValueOnly(ctx, server, submodelIdentifier, idShortPath, operationRequest)
}

// InvokeOperationAsync invokes the operation at the ID-short path
// asynchronously, and gives the handle of the invocation.
//
// The returned handle is taken from the header Location of the response;
// poll it with [GetOperationAsyncStatus] until the execution state is
// final, for example:
//
//	ticker := time.NewTicker(time.Second)
//	defer ticker.Stop()
//	for {
//		status, err := submodelrepository.GetOperationAsyncStatus(
//			ctx, server, submodelIdentifier, idShortPath, handle.HandleID(),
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
// Implements InvokeOperationAsync_SubmodelRepository: POST /submodels/{submodelIdentifier}/submodel-elements/{idShortPath}/invoke-async
func InvokeOperationAsync(
	ctx context.Context,
	server client.Server,
	submodelIdentifier string,
	idShortPath string,
	operationRequest types.IOperationRequestAsync,
) (types.IOperationHandle, error) {
	return base.InvokeOperationAsync(ctx, server, submodelIdentifier, idShortPath, operationRequest)
}

// InvokeOperationAsyncValueOnly invokes the operation at the ID-short path
// asynchronously, with the arguments in the ValueOnly serialization, and
// gives the handle of the invocation; poll it as for [InvokeOperationAsync].
//
// Implements InvokeOperationAsync-ValueOnly_SubmodelRepository: POST /submodels/{submodelIdentifier}/submodel-elements/{idShortPath}/invoke-async/$value
func InvokeOperationAsyncValueOnly(
	ctx context.Context,
	server client.Server,
	submodelIdentifier string,
	idShortPath string,
	operationRequest types.IOperationRequestAsyncValueOnly,
) (types.IOperationHandle, error) {
	return base.InvokeOperationAsyncValueOnly(ctx, server, submodelIdentifier, idShortPath, operationRequest)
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
// Implements GetOperationAsyncStatus_SubmodelRepository: GET /submodels/{submodelIdentifier}/submodel-elements/{idShortPath}/operation-status/{handleId}
//
// The sequential testing client checks that the progress of the invocation moves
// only forward, and that a finished invocation keeps its outcome.
func GetOperationAsyncStatus(
	ctx context.Context,
	server client.Server,
	submodelIdentifier string,
	idShortPath string,
	handleID string,
) (types.IBaseOperationResult, error) {
	got, err := base.GetOperationAsyncStatus(ctx, server, submodelIdentifier, idShortPath, handleID)
	return effect.Track(server, "submodelrepository.GetOperationAsyncStatus", progress.KeyOf("operation", server.BaseURL, submodelIdentifier, idShortPath, handleID), got, err, progress.OfResult, false)
}

// GetOperationAsyncResult gets the result of the asynchronous invocation
// with the handle.
//
// Implements GetOperationAsyncResult_SubmodelRepository: GET /submodels/{submodelIdentifier}/submodel-elements/{idShortPath}/operation-results/{handleId}
//
// The sequential testing client checks that the progress of the invocation moves
// only forward, and that a finished invocation keeps its outcome.
func GetOperationAsyncResult(
	ctx context.Context,
	server client.Server,
	submodelIdentifier string,
	idShortPath string,
	handleID string,
) (types.IOperationResult, error) {
	got, err := base.GetOperationAsyncResult(ctx, server, submodelIdentifier, idShortPath, handleID)
	return effect.Track(server, "submodelrepository.GetOperationAsyncResult", progress.KeyOf("operation", server.BaseURL, submodelIdentifier, idShortPath, handleID), got, err, progress.OfResult, false)
}

// GetOperationAsyncResultValueOnly gets the result of the asynchronous
// invocation with the handle, with the arguments in the ValueOnly
// serialization.
//
// Implements GetOperationAsyncResult-ValueOnly_SubmodelRepository: GET /submodels/{submodelIdentifier}/submodel-elements/{idShortPath}/operation-results/{handleId}/$value
//
// The sequential testing client checks that the progress of the invocation moves
// only forward, and that a finished invocation keeps its outcome.
func GetOperationAsyncResultValueOnly(
	ctx context.Context,
	server client.Server,
	submodelIdentifier string,
	idShortPath string,
	handleID string,
) (types.IOperationResultValueOnly, error) {
	got, err := base.GetOperationAsyncResultValueOnly(ctx, server, submodelIdentifier, idShortPath, handleID)
	return effect.Track(server, "submodelrepository.GetOperationAsyncResultValueOnly", progress.KeyOf("operation", server.BaseURL, submodelIdentifier, idShortPath, handleID), got, err, progress.OfResult, false)
}
