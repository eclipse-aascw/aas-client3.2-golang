// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package query_test

import (
	"net/url"
	"regexp"
	"testing"
	"time"

	"github.com/eclipse-aascw/aas-client3.2-golang/internal/query"
)

var isoformat = regexp.MustCompile(
	`^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}(\.[0-9]{6}|\.[0-9]{9})?[+-][0-9]{2}:[0-9]{2}$`,
)

// FuzzFormatTime checks that FormatTime writes the times of RFC 3339 (the
// years 0 to 9999, the offsets below a day) in RFC 3339, with the same
// instant and, if it has no seconds, the same offset.
func FuzzFormatTime(f *testing.F) {
	for _, seed := range []time.Time{
		time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC),
		time.Date(2026, 11, 2, 12, 30, 15, 250_000_000, time.UTC),
		time.Date(2026, 1, 2, 3, 4, 5, 1, time.UTC),
		time.Date(2026, 1, 2, 3, 4, 5, 0, time.FixedZone("", -(5*3600+30*60))),
		time.Date(1890, 1, 2, 3, 4, 5, 0, time.FixedZone("LMT", 53*60+28)),
		time.Date(0, 1, 1, 0, 30, 0, 0, time.FixedZone("", 3600)),
		time.Date(9999, 12, 31, 23, 59, 59, 999_999_999, time.FixedZone("", -3600)),
	} {
		_, offset := seed.Zone()
		f.Add(seed.Unix(), int64(seed.Nanosecond()), int32(offset))
	}

	f.Fuzz(func(t *testing.T, seconds int64, nanoseconds int64, offset int32) {
		if offset <= -24*3600 || offset >= 24*3600 {
			return
		}
		value := time.Unix(seconds, nanoseconds).In(time.FixedZone("", int(offset)))
		if value.Year() < 0 || value.Year() > 9999 || value.UTC().Year() < 0 || value.UTC().Year() > 9999 {
			return
		}

		text := query.FormatTime(value)
		if !isoformat.MatchString(text) {
			t.Fatalf("%v: unexpected form %q", value, text)
		}

		parsed, err := time.Parse(time.RFC3339, text)
		if err != nil {
			t.Fatalf("%v: %q is no RFC 3339: %v", value, text, err)
		}
		if !parsed.Equal(value) {
			t.Fatalf("%v: %q gives another instant, %v", value, text, parsed)
		}

		expectedOffset := int(offset)
		if expectedOffset%60 != 0 {
			expectedOffset = 0
		}
		if _, gotOffset := parsed.Zone(); gotOffset != expectedOffset {
			t.Fatalf("%v: expected the offset %d, but got %d in %q", value, expectedOffset, gotOffset, text)
		}
	})
}

var encodedQuery = regexp.MustCompile(`^[A-Za-z0-9._~%-]*=[A-Za-z0-9._~%-]*$`)

// FuzzEncode checks that a parameter is encoded with only the unreserved
// characters and percent-encodings, and decodes to the same name and value.
func FuzzEncode(f *testing.F) {
	f.Add("idShort", "a b+c/ü")
	f.Add("cursor", "abc")
	f.Add("", "")
	f.Add("a&b=c", "%zz;\x00\xff")

	f.Fuzz(func(t *testing.T, name string, value string) {
		encoded := query.Query{{Name: name, Value: value}}.Encode()
		if !encodedQuery.MatchString(encoded) {
			t.Fatalf("unexpected characters in %q", encoded)
		}

		parsed, err := url.ParseQuery(encoded)
		if err != nil {
			t.Fatalf("%q: %v", encoded, err)
		}
		if values := parsed[name]; len(parsed) != 1 || len(values) != 1 || values[0] != value {
			t.Fatalf("%q decodes to %v", encoded, parsed)
		}
	})
}
