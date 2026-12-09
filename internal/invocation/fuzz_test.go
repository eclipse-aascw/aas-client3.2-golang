// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package invocation_test

import (
	"strings"
	"testing"

	"github.com/eclipse-aascw/aas-client3.2-golang/internal/exchange"
	"github.com/eclipse-aascw/aas-client3.2-golang/internal/invocation"
)

// FuzzHandleFromLocation checks that a handle taken from a location can be
// sent back (it is no "", "." or ".."), and that a handle which the client
// sends as a path segment is taken back unchanged from the location.
//
// NOTE: The handle may contain "/" (from "%2F"); it is escaped again when it
// is sent back.
func FuzzHandleFromLocation(f *testing.F) {
	for _, seed := range []string{
		"http://example.com/submodels/c20x/submodel-elements/op/operation-status/SMREPO-ASYNC-0WWh_q3M",
		"/submodel-elements/op/operation-status/h-1?x=1",
		"/submodel-elements/op/operation-status/h%2F1%20x",
		"/submodel-elements/op/operation-status/h-1/$value",
		"/submodel-elements/op/operation-status/",
		"/submodel-elements/op/operation-status/h/more",
		"/submodel-elements/op/operation-status/$value",
		"https://example.com/api/v3.2/bulk/status/abc",
		"/bulk/status/some%2Fhandle",
	} {
		f.Add(seed, true)
		f.Add(seed, false)
	}

	f.Fuzz(func(t *testing.T, text string, isLocation bool) {
		for _, statusSegment := range []string{invocation.StatusSegment, "/bulk/status/"} {
			if isLocation {
				handleID, err := invocation.HandleFromLocation(text, statusSegment)
				if err != nil {
					continue
				}
				if _, err := invocation.EncodeHandleID(handleID); err != nil {
					t.Fatalf("%q gives the handle %q, which can not be sent back: %v", text, handleID, err)
				}
				continue
			}

			encoded, err := invocation.EncodeHandleID(text)
			if err != nil {
				continue
			}
			if strings.Contains(encoded, "/") {
				t.Fatalf("%q: the encoded handle %q has a slash", text, encoded)
			}
			locations := []string{
				"https://example.com/api/v3.2/x" + statusSegment + encoded,
				exchange.URL("https://example.com/", statusSegment+encoded, "a=%2F"),
			}
			// NOTE: Only the status of an invocation may have /$value appended.
			if statusSegment == invocation.StatusSegment {
				locations = append(locations, "/x"+statusSegment+encoded+"/$value")
			}
			for _, location := range locations {
				handleID, err := invocation.HandleFromLocation(location, statusSegment)
				if err != nil || handleID != text {
					t.Fatalf("%q: expected the handle %q, but got %q and %v", location, text, handleID, err)
				}
			}
		}
	})
}
