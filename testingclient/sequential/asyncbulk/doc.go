// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

// Package asyncbulk tests the operations of the Async Bulk APIs one call after
// another.
//
// It mirrors the package asyncbulk of the client with the same function names and
// signatures, and calls the package asyncbulk of the testing client. On top, the
// functions which change the server check their effect, as their doc comments
// tell; see the package sequential. The other functions are the same as in the
// testing client.
package asyncbulk

import (
	base "github.com/eclipse-aascw/aas-client3.2-golang/testingclient/asyncbulk"
)

// BulkStatus is the status of a bulk operation.
type BulkStatus = base.BulkStatus
