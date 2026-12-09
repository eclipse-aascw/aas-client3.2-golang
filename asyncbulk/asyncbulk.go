// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

// Package asyncbulk implements the operations of the Async Bulk Status API
// and the Async Bulk Result API of Part 2.
//
// Both registries serve these endpoints for their bulk operations (see the
// packages aasregistry and submodelregistry), so the functions take the
// server of the registry which accepted the bulk request.
//
// For example:
//
//	handle, err := aasregistry.BulkPostAssetAdministrationShellDescriptor(
//		ctx, server, descriptors,
//	)
//	if err != nil {
//		return err
//	}
//
//	for {
//		status, err := asyncbulk.BulkGetAsyncStatus(ctx, server, handle.HandleID())
//		if err != nil {
//			return err
//		}
//		if status.Finished() {
//			break
//		}
//		wait := time.Second
//		if status.RetryAfter != nil {
//			wait = *status.RetryAfter
//		}
//		select {
//		case <-ctx.Done():
//			return ctx.Err()
//		case <-time.After(wait):
//		}
//	}
//
//	// Matches client.ErrBadRequest, with the messages, if the bulk
//	// operation failed.
//	err = asyncbulk.BulkGetAsyncResult(ctx, server, handle.HandleID())
package asyncbulk
