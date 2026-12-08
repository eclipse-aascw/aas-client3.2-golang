// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

// Package history records what the concurrent testing client wrote and read,
// and checks the reads.
//
// Part 2 states only that "the server is always consistent after each
// operation". It does not say what a read gives while a write is in progress.
// The weakest guarantee, a safe register, allows such a read to give anything
// at all, even a submodel which nobody ever wrote. No user of an AAS server
// would accept that. The users assume at least a regular register, and often
// an atomic one:
//
//   - Safe: a read which overlaps no write gives the last written value. The
//     sequential testing client checks this.
//   - Not invented: a read gives a value which somebody wrote. A safe register
//     does not guarantee this; every regular register does.
//   - Regular: a read gives the value of the last write completed before the
//     read started, or of a write which overlaps the read.
//   - Atomic: a regular register where the reads never go back in time. If
//     a read finished before another one started, the second one does not
//     give an older value than the first one.
//
// A [History] records the intervals of the writes and the reads of the
// concurrent testing client, and checks every read against the writes when it
// finishes. The times are taken conservatively: the start before the request
// is sent, and the end after the response arrived. Hence a read is only blamed
// if the server could not have given its value under any order of the
// requests.
//
// The checks assume that only the clients of the history write the tracked
// resources. A write which changes a resource only in part, such as an added
// submodel element, makes the resource untracked, since its result depends on
// the order in which the server applied the concurrent writes.
package history

import (
	"net/http"

	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/concurrent/internal/record"
)

// Consistency is a guarantee of a register which the history can check.
type Consistency = record.Consistency

// The guarantees, weakest first.
const (
	// NotInvented means that every read gives a value which somebody wrote.
	NotInvented = record.NotInvented

	// Regular means that every read gives the last completed write, or an
	// overlapping one.
	Regular = record.Regular

	// Atomic means regular, and the reads never go back in time.
	Atomic = record.Atomic
)

// Key identifies a resource, such as a submodel by its identifier at the
// base URL of its server.
type Key = record.Key

// Violation describes a read which a register of the given consistency does
// not allow.
type Violation = record.Violation

// History records the writes and the reads of the concurrent testing client.
//
// Give the *http.Client of [History.Client] to the server, and use the
// functions of the packages of the concurrent testing client with it from as
// many goroutines as you need:
//
//	h := history.New(history.Regular)
//	server := client.Server{HTTPClient: h.Client(httpClient), BaseURL: baseURL}
//
// A read which violates the expected guarantee is returned as
// a [*github.com/eclipse-aascw/aas-client3.2-golang/testingclient.ViolationError].
// The reads which violate a stronger guarantee are only recorded, and listed
// in [History.Violations].
//
// A History is safe for concurrent use.
type History struct {
	record *record.History
}

// New gives an empty history which expects the server to give the guarantee
// expected; Regular is what the users assume at least.
func New(expected Consistency) *History {
	return &History{record: record.New(expected)}
}

// Expected gives the guarantee which the server must give.
func (h *History) Expected() Consistency {
	return h.record.Expected()
}

// Client gives a shallow copy of httpClient (http.DefaultClient if nil)
// which carries the history, so that the concurrent testing client finds it.
// The transport of the copy sends the requests with the transport of
// httpClient.
func (h *History) Client(httpClient *http.Client) *http.Client {
	return record.Client(h.record, httpClient)
}

// Violations lists all the violations so far, including the ones which were
// only recorded.
func (h *History) Violations() []Violation {
	return h.record.Violations()
}

// StrongestKept gives the strongest guarantee which no read violated so far;
// ok is false if some read gave an invented value.
func (h *History) StrongestKept() (strongest Consistency, ok bool) {
	return h.record.StrongestKept()
}
