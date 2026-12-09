// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package asyncbulk

import (
	"context"
	"errors"
	"fmt"
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	"github.com/eclipse-aascw/aas-client3.2-golang/internal/bulk"
	"github.com/eclipse-aascw/aas-client3.2-golang/internal/exchange"
	"github.com/eclipse-aascw/aas-client3.2-golang/internal/invocation"
	"github.com/eclipse-aascw/aas-client3.2-golang/internal/jsonbody"
	"github.com/eclipse-aascw/aas-core3.2-golang/jsonization"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

// BulkStatus is the status of a bulk operation.
type BulkStatus struct {
	// Running is the status as given by the server while the bulk operation
	// runs, or nil once it is finished.
	Running types.IBaseOperationResult

	// RetryAfter is how long to wait before asking again, if the server says
	// so while the bulk operation runs, or nil.
	RetryAfter *time.Duration
}

// Finished tells whether the bulk operation is finished, so that its result
// can be fetched with [BulkGetAsyncResult].
func (s *BulkStatus) Finished() bool {
	return s.Running == nil
}

// BulkGetAsyncStatus gets the status of the bulk operation with the handle.
//
// While the bulk operation runs, the server gives its status, and possibly
// how long to wait before asking again. Once it is finished, the server
// redirects to the result, and the status is [BulkStatus.Finished]; fetch
// the result with [BulkGetAsyncResult] to learn whether it succeeded.
//
// The client does not follow the redirect, since the server may delete the
// result once it has been fetched. The *http.Client of the server is not
// modified: the request is sent with a shallow copy of it.
//
// Implements BulkGetAsyncStatus: GET /bulk/status/{handleId}
func BulkGetAsyncStatus(
	ctx context.Context,
	server client.Server,
	handleID string,
) (*BulkStatus, error) {
	request, err := buildBulkGetAsyncStatus(ctx, server.BaseURL, handleID)
	if err != nil {
		return nil, err
	}

	response, err := exchange.DoWithCheckRedirect(server, request,
		func(*http.Client, *http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	)
	if err != nil {
		return nil, err
	}

	return parseBulkGetAsyncStatus(response)
}

func buildBulkGetAsyncStatus(ctx context.Context, baseURL string, handleID string) (*http.Request, error) {
	handle, err := invocation.EncodeHandleID(handleID)
	if err != nil {
		return nil, err
	}
	return jsonbody.NewRequest(
		ctx, http.MethodGet, exchange.URL(baseURL, bulk.StatusSegment+handle, ""), nil,
	)
}

func parseBulkGetAsyncStatus(response *http.Response) (*BulkStatus, error) {
	if err := exchange.Expect(response, http.StatusOK, http.StatusFound); err != nil {
		return nil, err
	}

	if response.StatusCode == http.StatusFound {
		if response.Header.Get("Location") == "" {
			return nil, exchange.Unexpected(response, nil, errors.New(
				"expected the header Location with the result in the redirect, but got none",
			))
		}
		return &BulkStatus{}, nil
	}

	retryAfter, err := parseRetryAfter(response)
	if err != nil {
		return nil, err
	}

	running, err := jsonbody.Parse(response, jsonization.BaseOperationResultFromJsonable)
	if err != nil {
		return nil, err
	}

	return &BulkStatus{Running: running, RetryAfter: retryAfter}, nil
}

// parseRetryAfter parses the header Retry-After, if any, which the OpenAPI
// defines as an integer, the number of seconds.
func parseRetryAfter(response *http.Response) (*time.Duration, error) {
	values := response.Header.Values("Retry-After")
	if len(values) == 0 {
		return nil, nil
	}

	text := strings.TrimSpace(values[0])
	seconds, err := strconv.ParseInt(text, 10, 64)
	if !isASCIIDigits(text) || err != nil || seconds > math.MaxInt64/int64(time.Second) {
		return nil, exchange.Unexpected(response, nil, fmt.Errorf(
			"expected the header Retry-After as a non-negative integer of seconds, but got %q",
			values[0],
		))
	}

	return new(time.Duration(seconds) * time.Second), nil
}

// isASCIIDigits tells whether text is a non-empty run of the ASCII digits,
// without a sign.
func isASCIIDigits(text string) bool {
	if text == "" {
		return false
	}
	for i := 0; i < len(text); i++ {
		if text[i] < '0' || text[i] > '9' {
			return false
		}
	}
	return true
}
