// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

// Package concurrent is the root of the concurrent testing client, which
// tests a server from several goroutines at once.
//
// The packages below mirror the API packages of the client with the same
// package names, function names and signatures, and call the testing client,
// so they check the same of each single call, which holds also when the calls
// overlap. The effect checks of the sequential testing client do not hold
// here, since another goroutine may change the resource between the reads
// before and after a call.
//
// Instead, give the server an *http.Client which carries a history (see the
// package history):
//
//	h := history.New(history.Regular)
//	server := client.Server{HTTPClient: h.Client(httpClient), BaseURL: baseURL}
//
// The history records the writes of whole shells, submodels, concept
// descriptions and descriptors, and checks every read of such a resource by
// its identifier against them: the server must never give a value which
// nobody wrote, and, with history.Regular, must behave like a regular
// register. The reads which violate atomicity are only recorded, unless the
// history expects history.Atomic.
//
// The packages are generated from the client by
// testingclient/concurrent/internal/generator, which lists the tracked
// operations; run go generate ./testingclient/concurrent after changing the
// functions of the client.
package concurrent

//go:generate go run ./internal/generator/generate
