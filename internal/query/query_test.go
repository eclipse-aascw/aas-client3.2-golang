// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package query_test

import (
	"testing"
	"time"

	"github.com/eclipse-aascw/aas-client3.2-golang/internal/query"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

func TestFormatTimeAsPythonIsoformat(t *testing.T) {
	for _, aCase := range []struct {
		value    time.Time
		expected string
	}{
		{time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC), "2026-01-02T03:04:05+00:00"},
		{time.Date(2026, 11, 2, 12, 30, 15, 250_000_000, time.UTC), "2026-11-02T12:30:15.250000+00:00"},
		{time.Date(2026, 1, 2, 3, 4, 5, 1, time.UTC), "2026-01-02T03:04:05.000000001+00:00"},
		{time.Date(2026, 1, 2, 3, 4, 5, 0, time.FixedZone("", -(5*3600+30*60))), "2026-01-02T03:04:05-05:30"},
		// NOTE: RFC 3339 has no offsets with seconds, such as the local mean
		// time of Berlin (+00:53:28), so these times are written in UTC.
		{time.Date(1890, 1, 2, 3, 4, 5, 0, time.FixedZone("LMT", 53*60+28)), "1890-01-02T02:10:37+00:00"},
	} {
		if got := query.FormatTime(aCase.value); got != aCase.expected {
			t.Fatalf("expected %q, but got %q", aCase.expected, got)
		}
	}
}

func TestEncode(t *testing.T) {
	var q query.Query
	q.Add("idShort", "a b+c/ü")
	q = append(q, query.Page(new(10), new("abc"))...)

	if got := q.Encode(); got != "idShort=a%20b%2Bc%2F%C3%BC&limit=10&cursor=abc" {
		t.Fatalf("unexpected encoding: %q", got)
	}
}

func TestEncodeInstance(t *testing.T) {
	reference := types.NewReference(
		types.ReferenceTypesExternalReference,
		[]types.IKey{types.NewKey(types.KeyTypesGlobalReference, "https://example.com/semantics/nameplate")},
	)

	got, err := query.EncodeInstance(reference)
	if err != nil {
		t.Fatal(err)
	}
	// The same as in the golden file of GetAllSubmodels.
	expected := "eyJ0eXBlIjogIkV4dGVybmFsUmVmZXJlbmNlIiwgImtleXMiOiBbeyJ0eXBlIjogIkdsb2JhbFJlZmVyZW5jZSIsIC" +
		"J2YWx1ZSI6ICJodHRwczovL2V4YW1wbGUuY29tL3NlbWFudGljcy9uYW1lcGxhdGUifV19"
	if got != expected {
		t.Fatalf("expected %q, but got %q", expected, got)
	}
}
