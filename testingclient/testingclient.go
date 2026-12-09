// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

// Package testingclient is the root of the testing client, which tests the
// servers against the specification.
//
// The packages below mirror the API packages of the client with the same
// package names, function names and signatures, so a test switches between
// them by the import path:
//
//	import "github.com/eclipse-aascw/aas-client3.2-golang/testingclient/submodelrepository"
//
// Every function calls the client, and checks the input before the call
// (preconditions) and the response after it (postconditions). A failed check
// is returned as an error which matches [*ViolationError] with errors.As;
// the functions never panic. The other errors are those of the client, so a
// test which expects, say, client.ErrNotFound still works, as long as the
// rejection itself is conformant.
//
// The error responses are checked as well: a server error (5xx) is a
// violation except 501, every rejection (4xx) carries a valid Result, and a
// 501 is a violation if the server declares a service profile which includes
// the operation.
package testingclient

import (
	"fmt"
	"strings"
)

// ViolationError tells that a call broke the specification: either the test
// passed an argument which is not valid (a precondition), or the server
// answered against the specification (a postcondition).
//
// On purpose, the error does not unwrap to Cause: a test which expects, for
// example, client.ErrNotFound must not accept a rejection which is not
// conformant.
type ViolationError struct {
	// Operation is the violated function, such as
	// "submodelrepository.GetSubmodelByID".
	Operation string

	// Violations explain the failed checks, one per check.
	Violations []string

	// Cause is the error of the client, if the violation concerns it, such
	// as the *client.HTTPError of a server error; nil otherwise.
	Cause error
}

// Error lists the violations.
func (e *ViolationError) Error() string {
	text := fmt.Sprintf("%s: %s", e.Operation, strings.Join(e.Violations, "; "))
	if e.Cause != nil {
		text += fmt.Sprintf(" (the client returned: %v)", e.Cause)
	}
	return text
}
