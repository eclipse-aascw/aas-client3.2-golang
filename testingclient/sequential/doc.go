// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

// Package sequential is the root of the sequential testing client, which
// tests a server that only the tests use, one call after another.
//
// The packages below mirror the API packages of the client with the same
// package names, function names and signatures, and call the testing client,
// so they check the same. On top, the functions which change the server read
// the affected resource before and after the call, and check the effect:
//
//   - the server stores what it accepted, such as that a submodel put by its
//     identifier reads back the same,
//   - nothing else changes, such as that a deleted element is gone, while the
//     other elements of the submodel stay as they were,
//   - a PUT answers 201 exactly when the resource did not exist before,
//   - a patch changes only what its content says (Part 2 notes that "values
//     remain unchanged with content=metadata"), and a patch in the ValueOnly
//     format comes back in the normal view,
//   - a rejected request has no effect, since Part 2 states that "the server
//     is always consistent after each operation",
//   - the progress of an asynchronous request moves only forward, and
//     a finished request keeps its outcome, and
//   - once an asynchronous write, such as a bulk operation or an asynchronous
//     upload of a package, tells its outcome, the server keeps what
//     a successful write changed, while a failed write left the server as it
//     was before the write was submitted.
//
// A failed check is returned as a
// [*github.com/eclipse-aascw/aas-client3.2-golang/testingclient.ViolationError].
// The progress of the asynchronous requests is remembered per *http.Client
// of the server, which stands for the session of a test.
//
// The package interrupted drops the connection in the middle of a request
// with a large body, and checks that the server keeps either the old or the
// complete new resource.
//
// The checks send additional requests, and they hold only if nobody else
// changes the server during a call. Do not call the functions from several
// goroutines, nor test a server which others use.
package sequential
