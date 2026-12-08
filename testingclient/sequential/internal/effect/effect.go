// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

// Package effect runs the calls of the sequential testing client: it reads
// the affected resource before the call, calls the testing client, and
// checks the effect with the states before and after the call.
//
// A function which changes the server is a few lines:
//
//	return effect.RunNone(server, "submodelrepository.DeleteSubmodelByID",
//		storedSubmodel(ctx, server, submodelIdentifier),
//		func(s client.Server) error {
//			return base.DeleteSubmodelByID(ctx, s, submodelIdentifier)
//		},
//		func(c *effect.Call, before, after snapshot.State[types.ISubmodel]) {
//			c.Ensure(!after.Exists, "The deleted submodel is gone")
//		})
package effect

import (
	"errors"
	"fmt"
	"reflect"
	"slices"

	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/internal/check"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/internal/progress"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/internal/snapshot"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

// Call checks the effect of a single call.
type Call struct {
	operation  string
	exchanges  func() []*check.Exchange
	violations []string
	err        error
}

// Begin starts checking the effect of a call of the operation, for the
// checks which do not fit [Run], such as those which need the result of the
// call to know what to read.
func Begin(operation string) *Call {
	return &Call{operation: operation}
}

// Result gives the recorded violations as an error, the error of a failed
// read, or nil.
func (c *Call) Result() error {
	return c.result(nil)
}

// Ensure records a violated effect unless ok. Once a read failed, nothing is
// recorded, since the states are unknown.
func (c *Call) Ensure(ok bool, format string, args ...any) {
	if !ok && c.err == nil {
		c.violations = append(c.violations, fmt.Sprintf(format, args...))
	}
}

// Status gives the status code of the last response to the call.
func (c *Call) Status() int {
	var exchanges []*check.Exchange
	if c.exchanges != nil {
		exchanges = c.exchanges()
	}
	if len(exchanges) == 0 {
		return 0
	}
	return exchanges[len(exchanges)-1].StatusCode
}

// Created ensures that the server answered 201 exactly if the resource did
// not exist before, and 204 if it replaced it.
func (c *Call) Created(existed bool, what string) {
	c.Ensure((c.Status() == 201) == !existed,
		"The server responds with 201 if it created the %s, and with 204 if it replaced it, "+
			"but it responded with %d although the %s existed before: %t",
		what, c.Status(), what, existed)
}

// Read reads another resource after the call, such as the content of a file
// besides the submodel. A server error is a violation; the other errors are
// returned by the call.
func Read[T any](c *Call, fetch func() (T, error)) snapshot.State[T] {
	state, err := snapshot.Read(fetch)
	if err != nil {
		c.failedToRead(err)
	}
	return state
}

func (c *Call) failedToRead(err error) {
	if snapshot.IsServerError(err) {
		c.Ensure(false, "the server failed internally while the state was read: %v", err)
		return
	}
	if c.err == nil {
		c.err = fmt.Errorf("%s: reading the state of the server: %w", c.operation, err)
	}
}

// result gives the violations as an error, the error of a failed read, or
// nil.
func (c *Call) result(cause error) error {
	if len(c.violations) > 0 {
		return &testingclient.ViolationError{
			Operation:  c.operation,
			Violations: slices.Clone(c.violations),
			Cause:      cause,
		}
	}
	return c.err
}

// isRejection tells whether err is a rejection by the server, which the
// testing client passed through: a *client.HTTPError, not a violation.
func isRejection(err error) (int, bool) {
	var violation *testingclient.ViolationError
	var httpError *client.HTTPError
	if errors.As(err, &violation) || !errors.As(err, &httpError) {
		return 0, false
	}
	return httpError.StatusCode, true
}

// Run reads the resource with fetch, and calls the operation with a copy of
// server which records the exchanges. If the server rejects the request,
// the resource must stay as it was, since Part 2 states that the server is
// always consistent after each operation; the rejection is returned
// otherwise. If the call succeeds, the resource is read again, and post
// checks the effect. Any other error of the call, such as a violation of
// the testing client, is returned as it is.
//
// The result of the call is given only if the effect is as expected.
func Run[T any, R any](
	server client.Server,
	operation string,
	fetch func() (T, error),
	call func(server client.Server) (R, error),
	post func(c *Call, got R, before snapshot.State[T], after snapshot.State[T]),
) (R, error) {
	var zero R
	recorded, exchanges := check.Record(server, operation)
	c := &Call{operation: operation, exchanges: exchanges}

	before := Read(c, fetch)
	if err := c.result(nil); err != nil {
		return zero, err
	}

	got, err := call(recorded)
	if statusCode, rejected := isRejection(err); rejected {
		after := Read(c, fetch)
		c.Ensure(snapshot.SameState(before, after),
			"The server rejected the request with the status code %d, but changed the resource from %s to %s",
			statusCode, snapshot.Describe(before), snapshot.Describe(after))
		if violation := c.result(err); violation != nil {
			return zero, violation
		}
		return zero, err
	}
	if err != nil {
		return zero, err
	}

	post(c, got, before, Read(c, fetch))
	if err := c.result(nil); err != nil {
		return zero, err
	}
	return got, nil
}

// RunNone is [Run] for the operations without a result.
func RunNone[T any](
	server client.Server,
	operation string,
	fetch func() (T, error),
	call func(server client.Server) error,
	post func(c *Call, before snapshot.State[T], after snapshot.State[T]),
) error {
	_, err := Run(server, operation, fetch, func(s client.Server) (struct{}, error) {
		return struct{}{}, call(s)
	}, func(c *Call, _ struct{}, before snapshot.State[T], after snapshot.State[T]) {
		post(c, before, after)
	})
	return err
}

// ID gives the identifier of the identifiable, or "" if it is nil, so that
// a nil argument reaches the preconditions of the testing client.
func ID(identifiable interface{ ID() string }) string {
	if v := reflect.ValueOf(identifiable); !v.IsValid() || (v.Kind() == reflect.Pointer && v.IsNil()) {
		return ""
	}
	return identifiable.ID()
}

// Track checks the answer of a status or a result request against the
// earlier answers about the same asynchronous request, and checks the
// effect of an asynchronous write once the answer first tells its outcome
// (see package progress). The answer is passed through unless it is
// a violation.
func Track[T any](
	server client.Server,
	operation string,
	key progress.Key,
	got T,
	err error,
	observe func(T) progress.Observation,
	failureIsAResult bool,
) (T, error) {
	var zero T
	var observation progress.Observation
	switch {
	case err == nil:
		observation = observe(got)
	default:
		var ok bool
		if observation, ok = progress.OfError(err, failureIsAResult); !ok {
			return got, err
		}
	}

	c := &Call{operation: operation}
	if explanation := progress.Observe(server.HTTPClient, key, observation); explanation != "" {
		c.Ensure(false, "The server answered for the request %s inconsistently with an earlier answer: %s",
			key, explanation)
	} else {
		explanation, readErr := progress.Settle(server.HTTPClient, key, observation)
		if readErr != nil {
			c.failedToRead(readErr)
		}
		c.Ensure(explanation == "", "The server answered that the request %s finished with the outcome %q, but %s",
			key, observation.Outcome, explanation)
	}

	if result := c.result(err); result != nil {
		return zero, result
	}
	return got, err
}

// Submit calls an asynchronous write, and leaves its effect to be checked
// once its outcome is known (see package progress). The effect is computed
// before the call, so that it captures the affected resources; if the server
// rejects the request outright, it must not have changed anything either.
func Submit(
	server client.Server,
	operation string,
	kind string,
	effect func() (progress.Effect, error),
	call func() (types.IOperationHandle, error),
) (types.IOperationHandle, error) {
	c := &Call{operation: operation}
	expected, err := effect()
	if err != nil {
		c.failedToRead(err)
		return nil, c.result(nil)
	}

	handle, err := call()
	if statusCode, rejected := isRejection(err); rejected {
		explanation, readErr := expected.Failed()
		if readErr != nil {
			c.failedToRead(readErr)
		}
		c.Ensure(explanation == "", "The server rejected the request with the status code %d, but %s",
			statusCode, explanation)
		if violation := c.result(err); violation != nil {
			return nil, violation
		}
		return nil, err
	}
	if err != nil {
		return nil, err
	}

	progress.Submit(server.HTTPClient, progress.KeyOf(kind, server.BaseURL, handle.HandleID()), expected)
	return handle, nil
}
