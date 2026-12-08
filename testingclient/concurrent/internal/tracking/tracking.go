// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

// Package tracking records the operations of the concurrent testing client in
// the history of the server.
//
// If the *http.Client of the server carries no history (see the package
// testingclient/concurrent/history), the operations are sent as they are,
// and only the checks of each single call apply.
package tracking

import (
	"errors"
	"fmt"
	"reflect"
	"time"

	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/concurrent/history"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/concurrent/internal/record"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

// Writing records the write of the whole resource, if the server has
// a history, and gives the function to call with the error of the write once
// the response arrived; instance is nil for a deletion.
func Writing(server client.Server, key history.Key, instance types.IClass) func(err error) {
	h := record.Of(server)
	if h == nil {
		return func(error) {}
	}
	w := h.Write(record.Key(key), instance, time.Now())
	return func(err error) { w.Finish(err, time.Now()) }
}

// Untrack stops checking the reads of the resource, which a write changes in
// part.
func Untrack(server client.Server, key history.Key) {
	if h := record.Of(server); h != nil {
		h.Untrack(record.Key(key))
	}
}

// Representation gives how the instances compare in a read with the level
// and the extent (see [record.Represent]), or nil if the read can not be
// compared with the writes, as with the level Core.
func Representation(level *types.Level, extent *types.Extent) func(canonical any) string {
	if level != nil && *level != types.LevelDeep {
		return nil
	}
	return record.Represent(extent)
}

// Reading reads the resource with fetch, and checks the read against the
// history of the server, if it has one and represent is not nil.
//
// A read which violates the guarantee which the history expects is returned
// as a *testingclient.ViolationError of the operation, such as
// "submodelrepository.GetSubmodelByID". A rejection with 404 is a read of
// the absent resource; the other errors are returned unchecked.
func Reading[T types.IClass](
	server client.Server, operation string, key history.Key, fetch func() (T, error), represent func(canonical any) string,
) (T, error) {
	h := record.Of(server)
	if h == nil || represent == nil {
		return fetch()
	}

	started := time.Now()
	got, err := fetch()
	finished := time.Now()

	var observed types.IClass
	switch {
	case err == nil:
		observed = got
	case errors.Is(err, client.ErrNotFound):
	default:
		return got, err
	}

	var messages []string
	for _, violation := range h.CheckRead(record.Key(key), started, finished, observed, represent) {
		if violation.Consistency <= h.Expected() {
			messages = append(messages, fmt.Sprintf(
				"the read of %v violates the %v guarantee: %s", violation.Key, violation.Consistency, violation.Message,
			))
		}
	}
	if len(messages) > 0 {
		var zero T
		return zero, &testingclient.ViolationError{Operation: operation, Violations: messages, Cause: err}
	}
	return got, err
}

// ID gives the identifier of the identifiable, or "" if it is nil, so that
// the precondition of the testing client reports it instead of a panic.
func ID(identifiable interface{ ID() string }) string {
	if identifiable == nil {
		return ""
	}
	if v := reflect.ValueOf(identifiable); v.Kind() == reflect.Pointer && v.IsNil() {
		return ""
	}
	return identifiable.ID()
}
