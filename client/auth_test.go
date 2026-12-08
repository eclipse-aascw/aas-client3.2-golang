// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package client_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	"github.com/eclipse-aascw/aas-client3.2-golang/submodelrepository"
)

// NOTE: TokenProvider, BearerTransport and originOf are the recipe of
// docs/design.md (section Token Revocation); keep them the same.

type TokenProvider interface {
	Token(ctx context.Context) (string, error)
	Invalidate()
}

type BearerTransport struct {
	Base     http.RoundTripper
	Origin   string // such as "https://aas.example.com", see originOf
	Provider TokenProvider
}

func originOf(u *url.URL) string {
	return strings.ToLower(u.Scheme + "://" + u.Host)
}

func (t *BearerTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	if originOf(req.URL) != t.Origin {
		return t.Base.RoundTrip(req)
	}

	resp, err := t.send(req)
	// NOTE: A request without a body, such as a GET, has no GetBody either.
	replayable := req.Body == nil || req.Body == http.NoBody || req.GetBody != nil
	if err != nil || resp.StatusCode != http.StatusUnauthorized || !replayable {
		return resp, err
	}

	_, _ = io.Copy(io.Discard, resp.Body)
	_ = resp.Body.Close()

	t.Provider.Invalidate()

	retry := req.Clone(req.Context())
	if req.GetBody != nil {
		if retry.Body, err = req.GetBody(); err != nil {
			return nil, err
		}
	}
	return t.send(retry)
}

func (t *BearerTransport) send(req *http.Request) (*http.Response, error) {
	token, err := t.Provider.Token(req.Context())
	if err != nil {
		return nil, err
	}
	withToken := req.Clone(req.Context())
	withToken.Header.Set("Authorization", "Bearer "+token)
	return t.Base.RoundTrip(withToken)
}

type staticToken string

func (s staticToken) Token(context.Context) (string, error) { return string(s), nil }
func (s staticToken) Invalidate()                           {}

func TestTheRecipeSendsTheTokenOnlyToTheOrigin(t *testing.T) {
	external := make(chan string, 1)
	other := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		external <- r.Header.Get("Authorization")
		_, _ = io.WriteString(w, "content")
	}))
	defer other.Close()

	own := make(chan string, 1)
	aasServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		own <- r.Header.Get("Authorization")
		http.Redirect(w, r, other.URL+"/manual.pdf", http.StatusFound)
	}))
	defer aasServer.Close()

	server := client.Server{
		HTTPClient: &http.Client{Transport: &BearerTransport{
			Base:     http.DefaultTransport,
			Origin:   aasServer.URL,
			Provider: staticToken("SECRET"),
		}},
		BaseURL: aasServer.URL,
	}

	download, err := submodelrepository.GetFileByPath(t.Context(), server, "urn:example:submodel:1", "manual")
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		_ = download.Close()
	}()

	if got := <-own; got != "Bearer SECRET" {
		t.Fatalf("expected the token at the server, but got %q", got)
	}
	if got := <-external; got != "" {
		t.Fatalf("expected no token at the other host, but got %q", got)
	}
}

type rotatingToken struct{ tokens []string }

func (r *rotatingToken) Token(context.Context) (string, error) { return r.tokens[0], nil }
func (r *rotatingToken) Invalidate()                           { r.tokens = r.tokens[1:] }

func TestTheRecipeRetriesAGetWithANewTokenAfter401(t *testing.T) {
	var got []string
	aasServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = append(got, r.Header.Get("Authorization"))
		if r.Header.Get("Authorization") != "Bearer NEW" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"paging_metadata": {}, "result": []}`)
	}))
	defer aasServer.Close()

	server := client.Server{
		HTTPClient: &http.Client{Transport: &BearerTransport{
			Base:     http.DefaultTransport,
			Origin:   aasServer.URL,
			Provider: &rotatingToken{tokens: []string{"OLD", "NEW"}},
		}},
		BaseURL: aasServer.URL,
	}

	if _, err := submodelrepository.GetAllSubmodels(t.Context(), server, nil); err != nil {
		t.Fatal(err)
	}
	if strings.Join(got, ",") != "Bearer OLD,Bearer NEW" {
		t.Fatalf("expected the old and then the new token, but got %v", got)
	}
}
