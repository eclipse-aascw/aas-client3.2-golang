// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package client

import (
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/eclipse-aascw/aas-core3.2-golang/stringification"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

// The sentinel errors which an [*HTTPError] matches with [errors.Is], by its
// status code, following the meanings of the status codes in Part 2.
var (
	// ErrBadRequest matches the status code 400.
	ErrBadRequest = errors.New("bad request")

	// ErrUnauthorized matches the status code 401. The header
	// WWW-Authenticate of the [HTTPError] usually tells why, for example,
	// error="invalid_token".
	ErrUnauthorized = errors.New("unauthorized")

	// ErrForbidden matches the status code 403: the server refuses the
	// action due to its restrictions, such as the roles of the user or the
	// profiles which it implements.
	ErrForbidden = errors.New("forbidden")

	// ErrNotFound matches the status code 404.
	ErrNotFound = errors.New("not found")

	// ErrMethodNotAllowed matches the status code 405: the request does not
	// fit the resource, for example, an invocation of an element which is not
	// an operation.
	ErrMethodNotAllowed = errors.New("method not allowed")

	// ErrConflict matches the status code 409, for example, if the resource
	// to be created already exists.
	ErrConflict = errors.New("conflict")

	// ErrNotImplementedByServer matches the status code 501: the server does
	// not implement the operation.
	ErrNotImplementedByServer = errors.New("not implemented by the server")
)

// ErrInvalidArgument is matched by the errors of the arguments which the
// client refuses before sending anything, such as an empty slice for a bulk
// operation, a query which selects the other kind of result, or a value which
// has no ValueOnly serialization.
var ErrInvalidArgument = errors.New("invalid argument")

// sentinelByStatusCode maps the status codes to the sentinel errors.
var sentinelByStatusCode = map[int]error{
	http.StatusBadRequest:       ErrBadRequest,
	http.StatusUnauthorized:     ErrUnauthorized,
	http.StatusForbidden:        ErrForbidden,
	http.StatusNotFound:         ErrNotFound,
	http.StatusMethodNotAllowed: ErrMethodNotAllowed,
	http.StatusConflict:         ErrConflict,
	http.StatusNotImplemented:   ErrNotImplementedByServer,
}

// HTTPError signals that the server responded with an unexpected status code.
//
// Test for the kind of the error with [errors.Is] against the sentinel
// errors, such as [ErrNotFound], and get the details with [errors.As].
type HTTPError struct {
	// StatusCode of the response.
	StatusCode int

	// Header of the response, such as WWW-Authenticate.
	Header http.Header

	// Body is the body of the response, at most 1 MiB of it.
	Body []byte

	// Result holds the messages of the server, if the body is a Result in
	// JSON, or nil.
	Result types.IResult
}

// Error describes the status code together with the messages of the server.
func (e *HTTPError) Error() string {
	parts := []string{fmt.Sprintf("unexpected status code %d", e.StatusCode)}

	if e.Result != nil {
		for _, message := range e.Result.Messages() {
			if message == nil {
				continue
			}

			messageType, ok := stringification.MessageTypeEnumToString(
				message.MessageType(),
			)
			if !ok {
				messageType = fmt.Sprintf("%d", message.MessageType())
			}

			code := ""
			if message.Code() != nil {
				code = fmt.Sprintf(" (%s)", *message.Code())
			}

			parts = append(parts, fmt.Sprintf("%s%s: %s", messageType, code, message.Text()))
		}
	}

	return strings.Join(parts, "; ")
}

// Is reports whether target is the sentinel error of the status code.
func (e *HTTPError) Is(target error) bool {
	sentinel, ok := sentinelByStatusCode[e.StatusCode]
	return ok && sentinel == target
}

// UnexpectedResponseError signals that the response of the server could not
// be de-serialized, for example, because its Content-Type is not the one
// which the specification requires, or its body is not a valid instance.
type UnexpectedResponseError struct {
	// StatusCode of the response.
	StatusCode int

	// Header of the response.
	Header http.Header

	// Body of the response.
	Body []byte

	// Err is the cause, such as a de-serialization error of aas-core3.2.
	Err error
}

// Error describes the status code and the cause.
func (e *UnexpectedResponseError) Error() string {
	return fmt.Sprintf(
		"failed to de-serialize the response with the status code %d: %v",
		e.StatusCode, e.Err,
	)
}

// Unwrap gives the cause.
func (e *UnexpectedResponseError) Unwrap() error {
	return e.Err
}
