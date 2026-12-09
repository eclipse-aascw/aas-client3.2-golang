// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

// Package progress follows the asynchronous requests across the calls.
//
// It is the counterpart of _progress.py of the Python testing client. An
// asynchronous request, such as a bulk operation, an asynchronous invocation
// of an operation or an asynchronous upload of a package, is followed by
// asking for its status and its result in later calls. A single call can not
// tell whether the server reports a consistent progress, so the package
// remembers what the server told about every handle, and checks each new
// answer against it:
//
//   - the progress moves only forward: initiated, running, finished, and
//     possibly gone,
//   - a finished request keeps its outcome, such as Completed or Failed, and
//   - a result which is gone does not come back.
//
// Part 2 lets a server remove the result of a bulk request "after a certain
// amount of time", and "after a client has retrieved it at least once", so
// a result may disappear, but it may not change.
//
// The asynchronous writes change the server only after the call which
// submitted them, so their effect is checked later: the call leaves an
// [Effect] under the handle ([Submit]), and the first answer which tells the
// outcome checks it ([Settle]).
//
// The progress is remembered per *http.Client of the server, which stands
// for the session of a test, as the history of the concurrent testing
// client. The checks assume that the answers arrive in the order of the
// calls; the package is safe for concurrent use, but its checks are only
// meaningful from a single goroutine per handle.
package progress

import (
	"errors"
	"fmt"
	"net/http"
	"runtime"
	"strings"
	"sync"
	"weak"

	"github.com/eclipse-aascw/aas-client3.2-golang/asyncbulk"
	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	"github.com/eclipse-aascw/aas-core3.2-golang/stringification"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

// Stage is how far an asynchronous request got, in the order of the
// progress.
type Stage int

// The stages of an asynchronous request.
const (
	Initiated Stage = iota
	Running
	Finished
	Gone
)

// String gives the name of the stage, such as FINISHED.
func (s Stage) String() string {
	switch s {
	case Initiated:
		return "INITIATED"
	case Running:
		return "RUNNING"
	case Finished:
		return "FINISHED"
	case Gone:
		return "GONE"
	default:
		return fmt.Sprintf("Stage(%d)", int(s))
	}
}

// Observation is what the server told about an asynchronous request at one
// moment.
type Observation struct {
	// Stage is how far the request got.
	Stage Stage

	// Outcome of the finished request, if the answer tells it, such as
	// "Completed", or "succeeded" and "failed" for the bulk operations; ""
	// otherwise.
	Outcome string
}

// The outcomes of the bulk operations, whose result tells only success or
// failure.
const (
	Succeeded = "succeeded"
	Failed    = "failed"
)

// OfExecutionState observes the status or the result of an invocation or an
// upload.
func OfExecutionState(state types.ExecutionState) Observation {
	switch state {
	case types.ExecutionStateInitiated:
		return Observation{Stage: Initiated}
	case types.ExecutionStateRunning:
		return Observation{Stage: Running}
	}
	outcome, _ := stringification.ExecutionStateToString(state)
	return Observation{Stage: Finished, Outcome: outcome}
}

// OfResult observes the status or the result of an invocation or an
// upload.
func OfResult[T interface{ ExecutionState() types.ExecutionState }](result T) Observation {
	return OfExecutionState(result.ExecutionState())
}

// OfBulkStatus observes the status of a bulk operation. The status of
// a finished bulk operation is only a redirect to the result, so it does not
// tell the outcome.
func OfBulkStatus(status *asyncbulk.BulkStatus) Observation {
	if status != nil && status.Running != nil {
		return OfExecutionState(status.Running.ExecutionState())
	}
	return Observation{Stage: Finished}
}

// OfError observes the error of a status or a result request, if it tells
// the progress: a 404 tells that the request is gone, and, if
// failureIsAResult, as for the bulk operations, a 400 is the result of
// a failed request. The other errors tell nothing.
func OfError(err error, failureIsAResult bool) (Observation, bool) {
	switch {
	case errors.Is(err, client.ErrNotFound):
		return Observation{Stage: Gone}, true
	case failureIsAResult && errors.Is(err, client.ErrBadRequest):
		return Observation{Stage: Finished, Outcome: Failed}, true
	default:
		return Observation{}, false
	}
}

// Explain explains why next can not follow last, or gives "" if it can.
//
// Once the result is gone, the status of a bulk operation may still redirect
// to it: Part 2 does not say when the status goes away, and a status which
// tells only that the request finished, without its outcome, does not
// contradict that the result is gone. A result which comes back, or a status
// which tells that the request runs again, does.
func Explain(last Observation, next Observation) string {
	if last.Stage == Gone && next.Stage == Finished && next.Outcome == "" {
		return ""
	}
	if next.Stage < last.Stage {
		return fmt.Sprintf("the progress went back from %s to %s", last.Stage, next.Stage)
	}
	if last.Stage == Finished && next.Stage == Finished &&
		last.Outcome != "" && next.Outcome != "" && last.Outcome != next.Outcome {
		return fmt.Sprintf("the outcome of the finished request changed from %q to %q",
			last.Outcome, next.Outcome)
	}
	return ""
}

// Effect checks what an asynchronous write did to the server once it
// finished. Both functions read the server, and give the explanation of
// a violation, or "" if the server is as expected; an error tells that the
// server could not be read.
type Effect struct {
	// Succeeded checks the server after the request succeeded.
	Succeeded func() (string, error)

	// Failed checks the server after the request failed, or after the server
	// rejected it.
	Failed func() (string, error)
}

// Key identifies an asynchronous request: the kind of the requests, such as
// "bulk", "operation" or "aasx", so that the status and the result of the
// same request share their observations, the base URL of the server and the
// arguments which identify the request, such as its handle.
type Key struct {
	Kind    string
	BaseURL string
	Args    string
}

// KeyOf gives the key of the request.
func KeyOf(kind string, baseURL string, args ...string) Key {
	return Key{Kind: kind, BaseURL: baseURL, Args: strings.Join(args, "\x00")}
}

// String gives the arguments of the key, for the messages.
func (k Key) String() string {
	return fmt.Sprintf("%q", strings.Split(k.Args, "\x00"))
}

// session remembers the asynchronous requests sent with one *http.Client.
type session struct {
	observed map[Key]Observation
	expected map[Key]Effect
}

var (
	mu       sync.Mutex
	sessions = map[weak.Pointer[http.Client]]*session{}
)

// sessionOf gives the session of the client; mu must be held.
//
// The sessions are keyed weakly, so that a client which is no longer used
// takes its session with it.
func sessionOf(httpClient *http.Client) *session {
	if httpClient == nil {
		httpClient = http.DefaultClient
	}
	key := weak.Make(httpClient)
	if s, ok := sessions[key]; ok {
		return s
	}
	s := &session{observed: map[Key]Observation{}, expected: map[Key]Effect{}}
	sessions[key] = s
	runtime.AddCleanup(httpClient, func(key weak.Pointer[http.Client]) {
		mu.Lock()
		defer mu.Unlock()
		delete(sessions, key)
	}, key)
	return s
}

// Observe checks the observation against the last one of the request sent
// with the client, and remembers it; it gives the explanation of
// a regression, or "".
//
// A request which is gone before it finished might as well not be there
// yet, so that observation tells nothing.
func Observe(httpClient *http.Client, key Key, next Observation) string {
	mu.Lock()
	defer mu.Unlock()

	observed := sessionOf(httpClient).observed
	last, seen := observed[key]
	if next.Stage == Gone && (!seen || last.Stage < Finished) {
		return ""
	}
	if seen {
		if explanation := Explain(last, next); explanation != "" {
			return explanation
		}
		if next.Stage < last.Stage || (next.Outcome == "" && last.Outcome != "" && next.Stage == last.Stage) {
			next = last
		}
	}
	observed[key] = next
	return ""
}

// Submit leaves the effect of an asynchronous write, sent with the client,
// under the key of its handle, to be checked by [Settle].
func Submit(httpClient *http.Client, key Key, effect Effect) {
	mu.Lock()
	defer mu.Unlock()
	sessionOf(httpClient).expected[key] = effect
}

// Settle checks the effect of the asynchronous write under the key, if one
// is expected and the observation tells its outcome for the first time; it
// gives the explanation of a violation, or "".
//
// The effect is checked only once, so that the later answers about the same
// request do not read the server again. Part 2 does not say what a canceled
// or a timed out request leaves behind, so those are not checked.
func Settle(httpClient *http.Client, key Key, observation Observation) (string, error) {
	if observation.Outcome == "" {
		return "", nil
	}

	mu.Lock()
	expected := sessionOf(httpClient).expected
	effect, ok := expected[key]
	delete(expected, key)
	mu.Unlock()

	switch {
	case !ok:
		return "", nil
	case observation.Outcome == Succeeded || observation.Outcome == "Completed":
		return effect.Succeeded()
	case observation.Outcome == Failed || observation.Outcome == "Failed":
		return effect.Failed()
	default:
		return "", nil
	}
}
