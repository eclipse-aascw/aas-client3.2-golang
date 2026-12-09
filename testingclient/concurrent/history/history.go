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
// the order in which the server applied the concurrent writes. A write
// through the shell, such as the AAS Repository API's PutSubmodelByID, also
// stops checking the reads of the submodel at the same base URL. A resource
// which is also written in another way (the concurrent packages of the
// Submodel API or the AAS API at its endpoint, a separate service on the same
// database, or the synchronization of a registry) must be written through one
// API only, or its reads may be blamed for writes which the history did not
// see.
package history

import (
	"net/http"

	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/concurrent/internal/record"
)

// Consistency is a guarantee of a register which the history can check.
type Consistency int

// The guarantees, weakest first.
const (
	// NotInvented means that every read gives a value which somebody wrote.
	NotInvented Consistency = iota + 1

	// Regular means that every read gives the last completed write, or an
	// overlapping one.
	Regular

	// Atomic means regular, and the reads never go back in time.
	Atomic
)

// String gives the name of the guarantee, such as "not invented".
func (c Consistency) String() string {
	return record.Consistency(c).String()
}

// Key identifies a resource, such as a submodel by its identifier at the
// base URL of its server.
type Key struct {
	// Kind of the resource, such as "submodel".
	Kind string

	// BaseURL of the server which serves the resource.
	BaseURL string

	// ID is the identifier of the resource.
	ID string
}

// String describes the resource for a message.
func (k Key) String() string {
	return record.Key(k).String()
}

// Violation describes a read which a register of the given consistency does
// not allow.
type Violation struct {
	// Consistency is the weakest guarantee which the read violates.
	Consistency Consistency

	// Key is the resource which was read.
	Key Key

	// Message explains the violation.
	Message string
}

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
	return &History{record: record.New(record.Consistency(expected))}
}

// Expected gives the guarantee which the server must give.
func (h *History) Expected() Consistency {
	return Consistency(h.record.Expected())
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
	recorded := h.record.Violations()
	violations := make([]Violation, len(recorded))
	for i, v := range recorded {
		violations[i] = Violation{Consistency: Consistency(v.Consistency), Key: Key(v.Key), Message: v.Message}
	}
	return violations
}

// StrongestKept gives the strongest guarantee which no read violated so far;
// ok is false if some read gave an invented value.
func (h *History) StrongestKept() (strongest Consistency, ok bool) {
	kept, ok := h.record.StrongestKept()
	return Consistency(kept), ok
}
