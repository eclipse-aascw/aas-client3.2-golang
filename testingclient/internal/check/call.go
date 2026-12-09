// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

// Package check runs the calls of the testing client: it records the
// exchange, checks the preconditions before the call, and the postconditions,
// the error responses and the arguments after it.
//
// A mirrored function is a few lines:
//
//	c := check.Begin(ctx, server, "submodelrepository.GetSubmodelByID")
//	c.Identifier("submodelIdentifier", submodelIdentifier)
//	o := check.Options(options)
//	return check.Do(c, func(s client.Server) (types.ISubmodel, error) {
//		return submodelrepository.GetSubmodelByID(ctx, s, submodelIdentifier, options)
//	}, func(x *check.Exchange, got types.ISubmodel) {
//		c.GotSubmodel(x, &submodelIdentifier, o.Level, o.Extent, got)
//	})
package check

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"reflect"
	"slices"
	"strings"

	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	"github.com/eclipse-aascw/aas-client3.2-golang/description"
	"github.com/eclipse-aascw/aas-client3.2-golang/internal/exchange"
	"github.com/eclipse-aascw/aas-client3.2-golang/internal/jsonbody"
	"github.com/eclipse-aascw/aas-client3.2-golang/profiles"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

// Call checks a single call of an operation of the client.
//
// The checks before the call ([Call.Require] and its helpers) are the
// preconditions; if one fails, the request is not sent. The checks in the
// function given to [Do] ([Call.Ensure] and its helpers) are the
// postconditions.
type Call struct {
	ctx        context.Context
	operation  string
	original   client.Server
	recorder   *recorder
	violations []string
	frozen     []snapshot

	// withoutLocationOn201 tells not to require a Location on a 201.
	withoutLocationOn201 bool
}

// snapshot is an argument serialized before the call.
type snapshot struct {
	name      string
	instances []types.IClass
	before    string
}

// Begin starts checking a call of operation, named as package.Function,
// such as "submodelrepository.GetSubmodelByID".
func Begin(ctx context.Context, server client.Server, operation string) *Call {
	return &Call{
		ctx:       ctx,
		operation: operation,
		original:  server,
		recorder:  &recorder{operation: operation},
	}
}

// Download tells that the call gives a download, whose body is counted
// instead of kept, and checked against Content-Length at its end.
func (c *Call) Download() {
	c.recorder.countOnly = true
}

// WithoutLocationOn201 tells that a 201 of the operation needs no header
// Location, since the created resource has no URL of its own, as for
// PostAllAssetLinksById.
func (c *Call) WithoutLocationOn201() {
	c.withoutLocationOn201 = true
}

// Exchanges gives all the exchanges of the call so far, including the
// redirects which the client followed.
func (c *Call) Exchanges() []*Exchange {
	return slices.Clone(c.recorder.exchanges)
}

// Require records a violated precondition unless ok.
func (c *Call) Require(ok bool, format string, args ...any) {
	if !ok {
		c.violations = append(c.violations, "precondition: "+fmt.Sprintf(format, args...))
	}
}

// Ensure records a violated postcondition unless ok.
func (c *Call) Ensure(ok bool, format string, args ...any) {
	if !ok {
		c.violations = append(c.violations, fmt.Sprintf(format, args...))
	}
}

// Options gives the options, or the zero options if nil, so that the checks
// can read them.
func Options[T any](options *T) *T {
	if options == nil {
		return new(T)
	}
	return options
}

// Freeze serializes the arguments before the call, so that the call can
// check that the client did not change them.
//
// aas-core3.2-golang has no deep copy, so the arguments are compared by
// their JSON.
func Freeze[T types.IClass](c *Call, name string, instances ...T) {
	classes := make([]types.IClass, len(instances))
	for i, instance := range instances {
		if !isNil(instance) {
			classes[i] = instance
		}
	}
	c.frozen = append(c.frozen, snapshot{name: name, instances: classes, before: serialize(classes)})
}

func serialize(instances []types.IClass) string {
	var b strings.Builder
	for _, instance := range instances {
		if instance == nil {
			b.WriteString("null\n")
			continue
		}

		jsonable, err := jsonbody.ToJsonable(instance)
		if err != nil {
			fmt.Fprintf(&b, "error: %v\n", err)
			continue
		}

		data, err := json.Marshal(jsonable)
		if err != nil {
			fmt.Fprintf(&b, "error: %v\n", err)
			continue
		}
		b.Write(data)
		b.WriteByte('\n')
	}
	return b.String()
}

// unchanged checks that the client did not change the frozen arguments.
func (c *Call) unchanged() {
	for _, s := range c.frozen {
		c.Ensure(serialize(s.instances) == s.before, "the client changed the argument %s", s.name)
	}
}

// violation gives the recorded violations as an error, or nil if there are
// none.
func (c *Call) violation(cause error) error {
	if len(c.violations) == 0 {
		return nil
	}
	return &testingclient.ViolationError{
		Operation:  c.operation,
		Violations: slices.Clone(c.violations),
		Cause:      cause,
	}
}

// Do checks the preconditions, calls the client with a server which records
// the exchange, and checks the response with post (which is not called if
// the client failed), the error responses and the arguments.
//
// Every 201 must tell the location of the created resource in the header
// Location, unless [Call.WithoutLocationOn201]: the OpenAPI gives the header
// to every 201 except those of PutAssetAdministrationShell, whose shell is at
// the URL of the request, and PostAllAssetLinksById, whose links have no URL
// of their own.
//
// If a postcondition fails, a result which is an io.Closer, such as
// a download, is closed.
func Do[T any](
	c *Call, call func(server client.Server) (T, error), post func(x *Exchange, got T),
) (T, error) {
	var zero T

	if err := c.violation(nil); err != nil {
		return zero, err
	}

	got, err := call(recordingServer(c.original, c.recorder))
	if err != nil {
		return zero, c.failed(err)
	}

	c.checkSafely(func() {
		x := c.recorder.last()
		if x.StatusCode == 201 && !c.withoutLocationOn201 {
			c.Location(x)
		}
		if post != nil {
			post(x, got)
		}
	})
	c.unchanged()

	if err := c.violation(nil); err != nil {
		if closer, ok := any(got).(io.Closer); ok && !isNil(closer) {
			_ = closer.Close()
		}
		return zero, err
	}
	return got, nil
}

// DoNone is [Do] for the operations without a result.
func DoNone(c *Call, call func(server client.Server) error, post func(x *Exchange)) error {
	_, err := Do(c, func(server client.Server) (struct{}, error) {
		return struct{}{}, call(server)
	}, func(x *Exchange, _ struct{}) {
		if post != nil {
			post(x)
		}
	})
	return err
}

// checkSafely runs the checks, and turns a panic, such as on an unexpected
// nil, into a violation, so that the testing client never panics.
func (c *Call) checkSafely(checks func()) {
	defer func() {
		if r := recover(); r != nil {
			c.Ensure(false, "the response could not be checked: %v", r)
		}
	}()
	checks()
}

// failed checks the error of the client, and gives it back unless it shows
// a violation.
func (c *Call) failed(err error) error {
	c.unchanged()

	var httpError *client.HTTPError
	if errors.As(err, &httpError) {
		c.checkErrorResponse(httpError)
	}

	if violation := c.violation(err); violation != nil {
		return violation
	}
	return err
}

// checkErrorResponse applies the rules of Part 2 to an error response:
//
//   - a server error (5xx except 501) is never a conformant answer to
//     a well-formed request,
//   - a rejection (4xx) carries a valid Result in its body, and
//   - a 501 is given only for an operation which no profile in the
//     description of the server covers.
func (c *Call) checkErrorResponse(e *client.HTTPError) {
	status := e.StatusCode
	switch {
	case status >= 500 && status < 600 && status != 501:
		c.Ensure(false,
			"the server failed internally with the status code %d, which is never "+
				"a conformant answer to a well-formed request", status)

	case status >= 400 && status < 500 && !hasResult(e):
		body := e.Body
		if len(body) > 256 {
			body = body[:256]
		}
		c.Ensure(false,
			"the server rejected the request with the status code %d, but its body is "+
				"not a valid Result in JSON, which Part 2 requires for every failure: "+
				"Content-Type %q, body %q",
			status, e.Header.Get("Content-Type"), body)

	case status == 501 && c.declaresProfile():
		c.Ensure(false,
			"the server answered with 501 Not Implemented, but it declares a service "+
				"profile which includes the operation in its description; Part 2 intends "+
				"501 only for the operations beyond the supported profiles")
	}
}

// hasResult checks that the body of the rejection is a valid Result in JSON.
//
// Part 2 marks every failure, except 501, as one which has a result object.
// Its messages are optional, so only the schema and the verification are
// checked.
func hasResult(e *client.HTTPError) bool {
	return exchange.HasMediaType(e.Header, "application/json") &&
		e.Result != nil && Verify(e.Result) == ""
}

// declaresProfile checks that the server declares a profile which covers the
// operation, as its description tells. If the server does not describe
// itself, nothing can be told, and the answer is false.
func (c *Call) declaresProfile() bool {
	profiles, err := description.GetSelfDescriptionProfiles(c.ctx, c.original)
	if err != nil {
		return false
	}
	return profilesCover(profiles, c.operation)
}

// profilesCover tells whether one of the service profiles covers the
// operation, named as package.Function.
func profilesCover(declared []string, operation string) bool {
	return profiles.FunctionsOf(declared)[operation]
}

// isNil checks that value is nil, also if it is a nil pointer in an interface.
func isNil(value any) bool {
	if value == nil {
		return true
	}
	v := reflect.ValueOf(value)
	switch v.Kind() {
	case reflect.Pointer, reflect.Interface, reflect.Map, reflect.Slice, reflect.Func:
		return v.IsNil()
	default:
		return false
	}
}
