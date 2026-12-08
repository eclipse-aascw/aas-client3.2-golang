// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

// Package submodel tests the operations of the Submodel API against the
// specification.
//
// It mirrors the package submodel of the client with the same function names
// and signatures; the options are the types of the client. Every function
// calls the client, and returns a
// [*github.com/eclipse-aascw/aas-client3.2-golang/testingclient.ViolationError] if the
// arguments or the response break the specification. The other errors are
// those of the client.
//
// The server is the endpoint of the submodel, as a registry gives it. The
// client does not know the identifier of the submodel there, so the
// returned submodel and the references are not checked against it.
package submodel
