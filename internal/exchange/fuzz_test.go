// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package exchange_test

import (
	"errors"
	"net/url"
	"regexp"
	"testing"

	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	"github.com/eclipse-aascw/aas-client3.2-golang/internal/exchange"
)

var segment = regexp.MustCompile(`^([A-Za-z0-9._~-]|%[0-9A-F]{2})*$`)

// FuzzPathSegment checks that a path segment is a single segment which is no
// dot segment, consists of the unreserved characters and percent-encodings,
// and decodes to the text; only "", "." and ".." are refused.
func FuzzPathSegment(f *testing.F) {
	for _, seed := range []string{"motor.list[0]/a b", "motor..speed", "", ".", "..", "...", "%2E%2E", "a/../b", "\xff", "ü"} {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, text string) {
		got, err := exchange.PathSegment("ID-short path", text)
		if err != nil {
			if !errors.Is(err, client.ErrInvalidArgument) || (text != "" && text != "." && text != "..") {
				t.Fatalf("%q: unexpected %v", text, err)
			}
			return
		}

		if got == "" || got == "." || got == ".." || !segment.MatchString(got) {
			t.Fatalf("%q: unexpected segment %q", text, got)
		}

		decoded, err := url.PathUnescape(got)
		if err != nil || decoded != text {
			t.Fatalf("%q: %q decodes to %q, %v", text, got, decoded, err)
		}

		// The segment survives the removal of the dot segments (RFC 3986).
		base, err := url.Parse("https://example.com/api/" + got + "/x")
		if err != nil {
			t.Fatalf("%q: %v", got, err)
		}
		if resolved := base.ResolveReference(&url.URL{}); resolved.EscapedPath() != base.EscapedPath() {
			t.Fatalf("%q: the path %q resolves to %q", text, base.EscapedPath(), resolved.EscapedPath())
		}
	})
}
