// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package aasrepository

import (
	"context"

	"github.com/eclipse-aascw/aas-client3.2-golang/aasrepository"
	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/internal/check"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

// InvokeOperation invokes the operation at the ID-short path synchronously.
//
// A failed operation is not an error: check ExecutionState and Success of
// the result.
//
// Implements InvokeOperation_AasRepository: POST /shells/{aasIdentifier}/submodels/{submodelIdentifier}/submodel-elements/{idShortPath}/invoke
func InvokeOperation(
	ctx context.Context,
	server client.Server,
	aasIdentifier string,
	submodelIdentifier string,
	idShortPath string,
	operationRequest types.IOperationRequest,
) (types.IOperationResult, error) {
	c := check.Begin(ctx, server, "aasrepository.InvokeOperation")
	c.Identifier("aasIdentifier", aasIdentifier)
	c.Identifier("submodelIdentifier", submodelIdentifier)
	c.Identifier("idShortPath", idShortPath)
	c.Valid("operationRequest", operationRequest)
	check.Freeze(c, "operationRequest", operationRequest)
	return check.Do(c, func(s client.Server) (types.IOperationResult, error) {
		return aasrepository.InvokeOperation(ctx, s, aasIdentifier, submodelIdentifier, idShortPath, operationRequest)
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
// Implements InvokeOperation-ValueOnly_AasRepository: POST /shells/{aasIdentifier}/submodels/{submodelIdentifier}/submodel-elements/{idShortPath}/invoke/$value
func InvokeOperationValueOnly(
	ctx context.Context,
	server client.Server,
	aasIdentifier string,
	submodelIdentifier string,
	idShortPath string,
	operationRequest types.IOperationRequestValueOnly,
) (types.IOperationResultValueOnly, error) {
	c := check.Begin(ctx, server, "aasrepository.InvokeOperationValueOnly")
	c.Identifier("aasIdentifier", aasIdentifier)
	c.Identifier("submodelIdentifier", submodelIdentifier)
	c.Identifier("idShortPath", idShortPath)
	c.Valid("operationRequest", operationRequest)
	check.Freeze(c, "operationRequest", operationRequest)
	return check.Do(c, func(s client.Server) (types.IOperationResultValueOnly, error) {
		return aasrepository.InvokeOperationValueOnly(ctx, s, aasIdentifier, submodelIdentifier, idShortPath, operationRequest)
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
//		status, err := aasrepository.GetOperationAsyncStatus(
//			ctx, server, aasIdentifier, submodelIdentifier, idShortPath, handle.HandleID(),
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
// Implements InvokeOperationAsync_AasRepository: POST /shells/{aasIdentifier}/submodels/{submodelIdentifier}/submodel-elements/{idShortPath}/invoke-async
func InvokeOperationAsync(
	ctx context.Context,
	server client.Server,
	aasIdentifier string,
	submodelIdentifier string,
	idShortPath string,
	operationRequest types.IOperationRequestAsync,
) (types.IOperationHandle, error) {
	c := check.Begin(ctx, server, "aasrepository.InvokeOperationAsync")
	c.Identifier("aasIdentifier", aasIdentifier)
	c.Identifier("submodelIdentifier", submodelIdentifier)
	c.Identifier("idShortPath", idShortPath)
	c.Valid("operationRequest", operationRequest)
	check.Freeze(c, "operationRequest", operationRequest)
	return check.Do(c, func(s client.Server) (types.IOperationHandle, error) {
		return aasrepository.InvokeOperationAsync(ctx, s, aasIdentifier, submodelIdentifier, idShortPath, operationRequest)
	}, func(x *check.Exchange, got types.IOperationHandle) {
		c.Location(x)
		c.Verifies("handle", got)
	})
}

// InvokeOperationAsyncValueOnly invokes the operation at the ID-short path
// asynchronously, with the arguments in the ValueOnly serialization, and
// gives the handle of the invocation; poll it as for [InvokeOperationAsync].
//
// Implements InvokeOperationAsync-ValueOnly_AasRepository: POST /shells/{aasIdentifier}/submodels/{submodelIdentifier}/submodel-elements/{idShortPath}/invoke-async/$value
func InvokeOperationAsyncValueOnly(
	ctx context.Context,
	server client.Server,
	aasIdentifier string,
	submodelIdentifier string,
	idShortPath string,
	operationRequest types.IOperationRequestAsyncValueOnly,
) (types.IOperationHandle, error) {
	c := check.Begin(ctx, server, "aasrepository.InvokeOperationAsyncValueOnly")
	c.Identifier("aasIdentifier", aasIdentifier)
	c.Identifier("submodelIdentifier", submodelIdentifier)
	c.Identifier("idShortPath", idShortPath)
	c.Valid("operationRequest", operationRequest)
	check.Freeze(c, "operationRequest", operationRequest)
	return check.Do(c, func(s client.Server) (types.IOperationHandle, error) {
		return aasrepository.InvokeOperationAsyncValueOnly(ctx, s, aasIdentifier, submodelIdentifier, idShortPath, operationRequest)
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
// Implements GetOperationAsyncStatus_AasRepository: GET /shells/{aasIdentifier}/submodels/{submodelIdentifier}/submodel-elements/{idShortPath}/operation-status/{handleId}
func GetOperationAsyncStatus(
	ctx context.Context,
	server client.Server,
	aasIdentifier string,
	submodelIdentifier string,
	idShortPath string,
	handleID string,
) (types.IBaseOperationResult, error) {
	c := check.Begin(ctx, server, "aasrepository.GetOperationAsyncStatus")
	c.Identifier("aasIdentifier", aasIdentifier)
	c.Identifier("submodelIdentifier", submodelIdentifier)
	c.Identifier("idShortPath", idShortPath)
	c.Identifier("handleID", handleID)
	return check.Do(c, func(s client.Server) (types.IBaseOperationResult, error) {
		return aasrepository.GetOperationAsyncStatus(ctx, s, aasIdentifier, submodelIdentifier, idShortPath, handleID)
	}, func(x *check.Exchange, got types.IBaseOperationResult) {
		c.GotOperationStatus(got)
	})
}

// GetOperationAsyncResult gets the result of the asynchronous invocation
// with the handle.
//
// Implements GetOperationAsyncResult_AasRepository: GET /shells/{aasIdentifier}/submodels/{submodelIdentifier}/submodel-elements/{idShortPath}/operation-results/{handleId}
func GetOperationAsyncResult(
	ctx context.Context,
	server client.Server,
	aasIdentifier string,
	submodelIdentifier string,
	idShortPath string,
	handleID string,
) (types.IOperationResult, error) {
	c := check.Begin(ctx, server, "aasrepository.GetOperationAsyncResult")
	c.Identifier("aasIdentifier", aasIdentifier)
	c.Identifier("submodelIdentifier", submodelIdentifier)
	c.Identifier("idShortPath", idShortPath)
	c.Identifier("handleID", handleID)
	return check.Do(c, func(s client.Server) (types.IOperationResult, error) {
		return aasrepository.GetOperationAsyncResult(ctx, s, aasIdentifier, submodelIdentifier, idShortPath, handleID)
	}, func(x *check.Exchange, got types.IOperationResult) {
		c.GotOperationResult(x, got, got.ExecutionState())
	})
}

// GetOperationAsyncResultValueOnly gets the result of the asynchronous
// invocation with the handle, with the arguments in the ValueOnly
// serialization.
//
// Implements GetOperationAsyncResult-ValueOnly_AasRepository: GET /shells/{aasIdentifier}/submodels/{submodelIdentifier}/submodel-elements/{idShortPath}/operation-results/{handleId}/$value
func GetOperationAsyncResultValueOnly(
	ctx context.Context,
	server client.Server,
	aasIdentifier string,
	submodelIdentifier string,
	idShortPath string,
	handleID string,
) (types.IOperationResultValueOnly, error) {
	c := check.Begin(ctx, server, "aasrepository.GetOperationAsyncResultValueOnly")
	c.Identifier("aasIdentifier", aasIdentifier)
	c.Identifier("submodelIdentifier", submodelIdentifier)
	c.Identifier("idShortPath", idShortPath)
	c.Identifier("handleID", handleID)
	return check.Do(c, func(s client.Server) (types.IOperationResultValueOnly, error) {
		return aasrepository.GetOperationAsyncResultValueOnly(ctx, s, aasIdentifier, submodelIdentifier, idShortPath, handleID)
	}, func(x *check.Exchange, got types.IOperationResultValueOnly) {
		c.GotOperationResult(x, got, got.ExecutionState())
	})
}
