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
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"reflect"
	"slices"
	"sync"
	"time"

	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/internal/check"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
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
	switch c {
	case NotInvented:
		return "not invented"
	case Regular:
		return "regular"
	case Atomic:
		return "atomic"
	}
	return fmt.Sprintf("Consistency(%d)", int(c))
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
	return fmt.Sprintf("the %s %q at %s", k.Kind, k.ID, k.BaseURL)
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

// write is a write of a whole resource.
type write struct {
	// canonical is the canonical JSON of the written instance (see
	// check.Canonical), taken at the write, so that a later change of the
	// instance does not change the history; nil if the write deletes the
	// resource.
	canonical any

	// started is the time before the request was sent.
	started time.Time

	// finished is the time after the response arrived, if not pending.
	finished time.Time

	// pending is set until the response arrived, and forever if the outcome
	// is unknown.
	pending bool

	// rejected is set if the server rejected the write, which must then have
	// no effect.
	rejected bool
}

// finishedBefore checks that the write finished before t.
func (w *write) finishedBefore(t time.Time) bool {
	return !w.pending && w.finished.Before(t)
}

// read is a finished read, with the writes which can explain its value; nil
// stands for the state before the first write of the history, which is not
// known.
type read struct {
	started      time.Time
	finished     time.Time
	explanations []*write
}

// register is the history of a single resource.
type register struct {
	writes  []*write
	reads   []read
	tracked bool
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
	expected Consistency

	mu         sync.Mutex
	registers  map[Key]*register
	violations []Violation
}

// New gives an empty history which expects the server to give the guarantee
// expected; Regular is what the users assume at least.
func New(expected Consistency) *History {
	return &History{expected: expected, registers: map[Key]*register{}}
}

// Expected gives the guarantee which the server must give.
func (h *History) Expected() Consistency {
	return h.expected
}

// transport sends the requests with the transport of the user, and carries
// the history.
type transport struct {
	next    http.RoundTripper
	history *History
}

func (t *transport) RoundTrip(request *http.Request) (*http.Response, error) {
	return t.next.RoundTrip(request)
}

// Client gives a shallow copy of httpClient (http.DefaultClient if nil)
// which carries the history, so that the concurrent testing client finds it
// with [Of]. The transport of the copy sends the requests with the transport
// of httpClient.
func (h *History) Client(httpClient *http.Client) *http.Client {
	if httpClient == nil {
		httpClient = http.DefaultClient
	}
	copied := *httpClient
	next := copied.Transport
	if next == nil {
		next = http.DefaultTransport
	}
	copied.Transport = &transport{next: next, history: h}
	return &copied
}

// Of gives the history which the *http.Client of the server carries (see
// [History.Client]), or nil if it carries none. Only the outermost transport
// is looked at.
func Of(server client.Server) *History {
	if server.HTTPClient == nil {
		return nil
	}
	if t, ok := server.HTTPClient.Transport.(*transport); ok {
		return t.history
	}
	return nil
}

// Violations lists all the violations so far, including the ones which were
// only recorded.
func (h *History) Violations() []Violation {
	h.mu.Lock()
	defer h.mu.Unlock()
	return slices.Clone(h.violations)
}

// StrongestKept gives the strongest guarantee which no read violated so far;
// ok is false if some read gave an invented value.
func (h *History) StrongestKept() (strongest Consistency, ok bool) {
	weakest := Atomic + 1
	for _, violation := range h.Violations() {
		weakest = min(weakest, violation.Consistency)
	}
	if weakest == NotInvented {
		return 0, false
	}
	return weakest - 1, true
}

// Write is a write recorded in a history, see [History.Write].
type Write struct {
	history *History
	write   *write
}

// Write records a write of the whole resource, which starts at started,
// before the request is sent, so that a read which sees it is explained;
// instance is nil for a deletion. Call [Write.Finish] once the response
// arrived.
func (h *History) Write(key Key, instance types.IClass, started time.Time) *Write {
	w := &write{started: started, pending: true}
	if instance != nil {
		w.canonical = canonical(instance)
	}

	h.mu.Lock()
	defer h.mu.Unlock()
	r := h.register(key)
	r.writes = append(r.writes, w)
	return &Write{history: h, write: w}
}

// Finish records the outcome of the write, err of the call, at finished.
//
// If the server rejected the write (4xx), the write must have no effect, and
// no read may see it. If the call failed otherwise, such as with a server
// error, a timeout or a violation, it is not known whether the server applied
// the write, so it stays pending forever.
func (w *Write) Finish(err error, finished time.Time) {
	w.history.mu.Lock()
	defer w.history.mu.Unlock()

	var httpError *client.HTTPError
	switch {
	case err == nil:
		w.write.finished = finished
		w.write.pending = false
	case errors.As(err, &httpError) && httpError.StatusCode >= 400 && httpError.StatusCode < 500:
		w.write.rejected = true
	}
}

// Untrack stops checking the reads of the resource, since a write changes it
// in part.
func (h *History) Untrack(key Key) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.register(key).tracked = false
}

// register gives the register of the key, created if missing; h.mu is held.
func (h *History) register(key Key) *register {
	r, ok := h.registers[key]
	if !ok {
		r = &register{tracked: true}
		h.registers[key] = r
	}
	return r
}

// canonical gives the canonical JSON of the instance (see check.Canonical),
// or a text which compares with nothing else if it does not serialize.
func canonical(instance types.IClass) any {
	if v := reflect.ValueOf(instance); v.Kind() == reflect.Pointer && v.IsNil() {
		return "the instance is a nil pointer"
	}
	result, err := check.Canonical(instance)
	if err != nil {
		return fmt.Sprintf("the instance does not serialize: %v", err)
	}
	return result
}

// CheckRead records a read of the resource, and checks it against the
// writes.
//
// The read started at started, before the request was sent, and finished at
// finished, after the response arrived; observed is the instance which the
// server gave, or nil if the resource was absent. represent gives the
// canonical JSON of an instance (see [Represent]) as it compares in the
// representation of the read, such as without the values of the blobs.
//
// The violations of the read are recorded and returned.
func (h *History) CheckRead(
	key Key, started time.Time, finished time.Time, observed types.IClass, represent func(canonical any) string,
) []Violation {
	var observedCanonical any
	if observed != nil {
		observedCanonical = canonical(observed)
	}

	h.mu.Lock()
	defer h.mu.Unlock()

	r, ok := h.registers[key]
	if !ok || !r.tracked {
		return nil
	}

	valueOf := func(canonical any) (string, bool) {
		if canonical == nil {
			return "", false
		}
		return represent(canonical), true
	}
	value, exists := valueOf(observedCanonical)

	var writes []*write
	for _, w := range r.writes {
		if !w.rejected {
			writes = append(writes, w)
		}
	}

	// overwritten checks that a write started after the candidate finished,
	// and finished before the read started.
	overwritten := func(candidate *write) bool {
		return slices.ContainsFunc(writes, func(w *write) bool {
			return candidate.finishedBefore(w.started) && w.finishedBefore(started)
		})
	}

	// The state before the first write of the history is unknown, so it
	// explains any value, as long as no write finished before the read
	// started.
	initialPossible := !slices.ContainsFunc(writes, func(w *write) bool {
		return w.finishedBefore(started)
	})

	var candidates []*write
	for _, w := range writes {
		if !w.started.Before(finished) {
			continue
		}
		if v, e := valueOf(w.canonical); v == value && e == exists {
			candidates = append(candidates, w)
		}
	}

	var explanations []*write
	for _, candidate := range candidates {
		if !overwritten(candidate) {
			explanations = append(explanations, candidate)
		}
	}
	if initialPossible {
		explanations = append(explanations, nil)
	}

	var violations []Violation
	switch {
	case len(explanations) == 0 && len(candidates) == 0:
		violations = append(violations, Violation{
			Consistency: NotInvented, Key: key,
			Message: "The server gave a value which nobody wrote, or which only a rejected write sent",
		})
	case len(explanations) == 0:
		violations = append(violations, Violation{
			Consistency: Regular, Key: key,
			Message: "The server gave a value which another write had already replaced before the read started",
		})
	default:
		for _, earlier := range r.reads {
			if earlier.finished.Before(started) && goesBack(explanations, earlier.explanations) {
				violations = append(violations, Violation{
					Consistency: Atomic, Key: key,
					Message: "The read gave an older value than another read which had finished before this one started",
				})
				break
			}
		}
	}

	r.reads = append(r.reads, read{started: started, finished: finished, explanations: explanations})
	h.violations = append(h.violations, violations...)
	return violations
}

// precedes checks that the write earlier finished before later started; nil
// is the state before the first write.
func precedes(earlier *write, later *write) bool {
	if earlier == nil {
		return later != nil
	}
	if later == nil {
		return false
	}
	return earlier.finishedBefore(later.started)
}

// goesBack checks that every explanation of a read precedes every one of an
// earlier read. Only then the read certainly gave an older value, whatever
// the server did.
//
// If the earlier read has no explanations, it has already been reported as
// stale or invented, and it gives no value to go back from; otherwise every
// later read would be reported as an atomic violation as well.
func goesBack(explanations []*write, earlierExplanations []*write) bool {
	if len(explanations) == 0 || len(earlierExplanations) == 0 {
		return false
	}
	for _, explanation := range explanations {
		for _, earlier := range earlierExplanations {
			if !precedes(explanation, earlier) {
				return false
			}
		}
	}
	return true
}

// Represent gives how an instance compares when read with the extent (nil
// for the default, without the values of the blobs): its canonical JSON as
// text, without the values of the blobs unless the extent is
// WithBlobValue, since the server omits them then.
func Represent(extent *types.Extent) func(canonical any) string {
	withBlobValues := extent != nil && *extent == types.ExtentWithBlobValue
	return func(canonical any) string {
		if !withBlobValues {
			canonical = withoutBlobValues(canonical)
		}
		data, err := json.Marshal(canonical)
		if err != nil {
			return fmt.Sprintf("the instance does not serialize: %v", err)
		}
		return string(data)
	}
}

// withoutBlobValues gives a copy of the canonical JSON without the values of
// the blobs; the original is shared by the reads, so it is not changed.
func withoutBlobValues(canonical any) any {
	switch value := canonical.(type) {
	case []any:
		result := make([]any, len(value))
		for i, item := range value {
			result[i] = withoutBlobValues(item)
		}
		return result
	case map[string]any:
		result := make(map[string]any, len(value))
		for k, v := range value {
			result[k] = withoutBlobValues(v)
		}
		if result["modelType"] == "Blob" {
			delete(result, "value")
		}
		return result
	}
	return canonical
}
