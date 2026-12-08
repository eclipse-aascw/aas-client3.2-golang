// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package submodelrepository

import (
	"context"

	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	"github.com/eclipse-aascw/aas-client3.2-golang/submodelrepository"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/internal/check"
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
	c := check.Begin(ctx, server, "submodelrepository.InvokeOperation")
	c.Identifier("submodelIdentifier", submodelIdentifier)
	c.Identifier("idShortPath", idShortPath)
	c.Valid("operationRequest", operationRequest)
	check.Freeze(c, "operationRequest", operationRequest)
	return check.Do(c, func(s client.Server) (types.IOperationResult, error) {
		return submodelrepository.InvokeOperation(ctx, s, submodelIdentifier, idShortPath, operationRequest)
	}, func(x *check.Exchange, got types.IOperationResult) {
		c.JSON(x)
		c.Verifies("result", got)
	})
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
	c := check.Begin(ctx, server, "submodelrepository.InvokeOperationValueOnly")
	c.Identifier("submodelIdentifier", submodelIdentifier)
	c.Identifier("idShortPath", idShortPath)
	c.Valid("operationRequest", operationRequest)
	check.Freeze(c, "operationRequest", operationRequest)
	return check.Do(c, func(s client.Server) (types.IOperationResultValueOnly, error) {
		return submodelrepository.InvokeOperationValueOnly(ctx, s, submodelIdentifier, idShortPath, operationRequest)
	}, func(x *check.Exchange, got types.IOperationResultValueOnly) {
		c.JSON(x)
		c.Verifies("result", got)
	})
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
	c := check.Begin(ctx, server, "submodelrepository.InvokeOperationAsync")
	c.Identifier("submodelIdentifier", submodelIdentifier)
	c.Identifier("idShortPath", idShortPath)
	c.Valid("operationRequest", operationRequest)
	check.Freeze(c, "operationRequest", operationRequest)
	return check.Do(c, func(s client.Server) (types.IOperationHandle, error) {
		return submodelrepository.InvokeOperationAsync(ctx, s, submodelIdentifier, idShortPath, operationRequest)
	}, func(x *check.Exchange, got types.IOperationHandle) {
		c.Location(x)
		c.Verifies("handle", got)
	})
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
	c := check.Begin(ctx, server, "submodelrepository.InvokeOperationAsyncValueOnly")
	c.Identifier("submodelIdentifier", submodelIdentifier)
	c.Identifier("idShortPath", idShortPath)
	c.Valid("operationRequest", operationRequest)
	check.Freeze(c, "operationRequest", operationRequest)
	return check.Do(c, func(s client.Server) (types.IOperationHandle, error) {
		return submodelrepository.InvokeOperationAsyncValueOnly(ctx, s, submodelIdentifier, idShortPath, operationRequest)
	}, func(x *check.Exchange, got types.IOperationHandle) {
		c.Location(x)
		c.Verifies("handle", got)
	})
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
func GetOperationAsyncStatus(
	ctx context.Context,
	server client.Server,
	submodelIdentifier string,
	idShortPath string,
	handleID string,
) (types.IBaseOperationResult, error) {
	c := check.Begin(ctx, server, "submodelrepository.GetOperationAsyncStatus")
	c.Identifier("submodelIdentifier", submodelIdentifier)
	c.Identifier("idShortPath", idShortPath)
	c.Identifier("handleID", handleID)
	return check.Do(c, func(s client.Server) (types.IBaseOperationResult, error) {
		return submodelrepository.GetOperationAsyncStatus(ctx, s, submodelIdentifier, idShortPath, handleID)
	}, func(x *check.Exchange, got types.IBaseOperationResult) {
		c.GotOperationStatus(got)
	})
}

// GetOperationAsyncResult gets the result of the asynchronous invocation
// with the handle.
//
// Implements GetOperationAsyncResult_SubmodelRepository: GET /submodels/{submodelIdentifier}/submodel-elements/{idShortPath}/operation-results/{handleId}
func GetOperationAsyncResult(
	ctx context.Context,
	server client.Server,
	submodelIdentifier string,
	idShortPath string,
	handleID string,
) (types.IOperationResult, error) {
	c := check.Begin(ctx, server, "submodelrepository.GetOperationAsyncResult")
	c.Identifier("submodelIdentifier", submodelIdentifier)
	c.Identifier("idShortPath", idShortPath)
	c.Identifier("handleID", handleID)
	return check.Do(c, func(s client.Server) (types.IOperationResult, error) {
		return submodelrepository.GetOperationAsyncResult(ctx, s, submodelIdentifier, idShortPath, handleID)
	}, func(x *check.Exchange, got types.IOperationResult) {
		c.GotOperationResult(x, got, got.ExecutionState())
	})
}

// GetOperationAsyncResultValueOnly gets the result of the asynchronous
// invocation with the handle, with the arguments in the ValueOnly
// serialization.
//
// Implements GetOperationAsyncResult-ValueOnly_SubmodelRepository: GET /submodels/{submodelIdentifier}/submodel-elements/{idShortPath}/operation-results/{handleId}/$value
func GetOperationAsyncResultValueOnly(
	ctx context.Context,
	server client.Server,
	submodelIdentifier string,
	idShortPath string,
	handleID string,
) (types.IOperationResultValueOnly, error) {
	c := check.Begin(ctx, server, "submodelrepository.GetOperationAsyncResultValueOnly")
	c.Identifier("submodelIdentifier", submodelIdentifier)
	c.Identifier("idShortPath", idShortPath)
	c.Identifier("handleID", handleID)
	return check.Do(c, func(s client.Server) (types.IOperationResultValueOnly, error) {
		return submodelrepository.GetOperationAsyncResultValueOnly(ctx, s, submodelIdentifier, idShortPath, handleID)
	}, func(x *check.Exchange, got types.IOperationResultValueOnly) {
		c.GotOperationResult(x, got, got.ExecutionState())
	})
}
