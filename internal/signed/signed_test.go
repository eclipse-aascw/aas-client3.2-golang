// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package signed_test

import (
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	"github.com/eclipse-aascw/aas-client3.2-golang/internal/signed"
)

// jws is a JWS with a fake signature; the client never verifies it.
const jws = "eyJhbGciOiAiUlMyNTYiLCAidHlwIjogIkpXUyJ9" +
	".eyJpZCI6ICJ1cm46eCIsICJtb2RlbFR5cGUiOiAiU3VibW9kZWwifQ" +
	".ZmFrZS1zaWduYXR1cmU"

func response(statusCode int, body string, contentType string) *http.Response {
	return &http.Response{
		StatusCode: statusCode,
		Header:     http.Header{"Content-Type": {contentType}},
		Body:       io.NopCloser(strings.NewReader(body)),
	}
}

func TestPlainText(t *testing.T) {
	for _, body := range []string{jws, jws + "\n"} {
		got, err := signed.Parse(response(200, body, "text/plain; charset=utf-8"))
		if err != nil || got != jws {
			t.Fatalf("%q: expected the JWS, but got %q and %v", body, got, err)
		}
	}
}

func TestNotAJWS(t *testing.T) {
	for _, aCase := range []struct{ body, contentType string }{
		{`"` + jws + `"`, "application/json"},
		{"", "text/plain"},
		{"not a jws", "text/plain"},
		{"a.b", "text/plain"},
		{"a.b.c.d.e", "text/plain"},
		{`{"payload": "x"}`, "text/plain"},
		{`"not.a jws.x"`, "text/plain"},
		{"[1]", "text/plain"},
		{"\xff\xfe", "text/plain"},
	} {
		_, err := signed.Parse(response(200, aCase.body, aCase.contentType))
		var unexpected *client.UnexpectedResponseError
		if !errors.As(err, &unexpected) {
			t.Fatalf("%q: expected an UnexpectedResponseError, but got %v", aCase.body, err)
		}
	}
}

func TestErrorStatus(t *testing.T) {
	_, err := signed.Parse(response(404, `{"messages": []}`, "application/json"))
	if !errors.Is(err, client.ErrNotFound) {
		t.Fatalf("expected ErrNotFound, but got %v", err)
	}
}
