// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

// Package asyncbulk tests the operations of the Async Bulk Status API and the Async Bulk Result API against the
// specification.
//
// It mirrors the package asyncbulk of the client with the same function names
// and signatures; the options are the types of the client. Every function
// calls the client, and returns a
// [*github.com/eclipse-aascw/aas-client3.2-golang/testingclient.ViolationError] if the
// arguments or the response break the specification. The other errors are
// those of the client.
package asyncbulk

import (
	"github.com/eclipse-aascw/aas-client3.2-golang/asyncbulk"
)

// BulkStatus is the status of a bulk operation.
type BulkStatus = asyncbulk.BulkStatus
