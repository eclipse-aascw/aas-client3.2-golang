// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package livetests

// The live tests of authentication: the client behind an OIDC identity
// provider, with the recipe of docs/design.md (section Token Revocation). The
// runner starts the setup with -target basyx-go-oidc (see
// docker/docker-compose.oidc.yml).

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	"github.com/eclipse-aascw/aas-client3.2-golang/submodelrepository"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

// The environment variables of the setup with an identity provider. The
// Submodel Repository has its own variable, so that the other live tests,
// which send no token, do not run against it.
const (
	oidcSubmodelRepositoryURLVariable = "AAS_CLIENT3_2_LIVE_OIDC_SUBMODEL_REPOSITORY_URL"
	oidcTokenURLVariable              = "AAS_CLIENT3_2_LIVE_OIDC_TOKEN_URL"
	oidcClientIDVariable              = "AAS_CLIENT3_2_LIVE_OIDC_CLIENT_ID"
	oidcClientSecretVariable          = "AAS_CLIENT3_2_LIVE_OIDC_CLIENT_SECRET"

	// oidcExternalURLVariable is the base URL of another origin, which
	// answers every request with "Authorization: " and the header
	// Authorization which it received.
	oidcExternalURLVariable = "AAS_CLIENT3_2_LIVE_OIDC_EXTERNAL_URL"
)

// NOTE: TokenProvider, BearerTransport and originOf are the recipe of
// docs/design.md (section Token Revocation), as in client/auth_test.go; keep
// them the same.

type TokenProvider interface {
	Token(ctx context.Context) (string, error)
	Invalidate()
}

type BearerTransport struct {
	Base     http.RoundTripper
	Origin   string // such as "https://aas.example.com", see originOf
	Provider TokenProvider
}

// originOf gives the scheme and the host of u, with the port only if u has
// one, in lower case, such as "https://aas.example.com". A URL which gives
// the default port explicitly is another origin here, so the token is left
// out rather than sent to the wrong host.
func originOf(u *url.URL) string {
	return strings.ToLower(u.Scheme + "://" + u.Host)
}

func (t *BearerTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	if originOf(req.URL) != t.Origin {
		// NOTE: Never send the token to another host, for example after a
		// redirect to an external file.
		return t.Base.RoundTrip(req)
	}

	resp, err := t.send(req)
	// NOTE: A request without a body, such as a GET, has no GetBody either.
	replayable := req.Body == nil || req.Body == http.NoBody || req.GetBody != nil
	if err != nil || resp.StatusCode != http.StatusUnauthorized || !replayable {
		return resp, err
	}

	// NOTE: Release the first connection before the retry.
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

// clientCredentials is a TokenProvider which obtains the tokens with the
// client credentials flow (RFC 6749, section 4.4), as the ClientCredentials of
// the recipe does with golang.org/x/oauth2, which the module does not depend
// on. It keeps a token until it is invalidated, and counts the tokens it
// obtained.
type clientCredentials struct {
	tokenURL, clientID, clientSecret string

	mu      sync.Mutex
	token   string
	expiry  time.Time
	fetches int
}

func (c *clientCredentials) Token(ctx context.Context) (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.token != "" {
		return c.token, nil
	}

	form := url.Values{
		"grant_type":    {"client_credentials"},
		"client_id":     {c.clientID},
		"client_secret": {c.clientSecret},
	}
	request, err := http.NewRequestWithContext(
		ctx, http.MethodPost, c.tokenURL, strings.NewReader(form.Encode()),
	)
	if err != nil {
		return "", err
	}
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		return "", err
	}
	defer func() {
		_ = response.Body.Close()
	}()
	if response.StatusCode != http.StatusOK {
		return "", fmt.Errorf("the token endpoint answered %s", response.Status)
	}

	var answer struct {
		AccessToken string `json:"access_token"`
		ExpiresIn   int    `json:"expires_in"`
	}
	if err := json.NewDecoder(response.Body).Decode(&answer); err != nil {
		return "", err
	}
	if answer.AccessToken == "" {
		return "", errors.New("the token endpoint gave no access token")
	}
	c.token = answer.AccessToken
	c.expiry = time.Now().Add(time.Duration(answer.ExpiresIn) * time.Second)
	c.fetches++
	return c.token, nil
}

func (c *clientCredentials) Invalidate() {
	c.mu.Lock()
	c.token = ""
	c.mu.Unlock()
}

// stats gives the number of the tokens obtained and the expiry of the last one.
func (c *clientCredentials) stats() (int, time.Time) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.fetches, c.expiry
}

// staticToken is a TokenProvider which always gives the same token.
type staticToken string

func (s staticToken) Token(context.Context) (string, error) { return string(s), nil }
func (s staticToken) Invalidate()                           {}

// oidcSetup is the setup with an identity provider, from the environment.
type oidcSetup struct {
	baseURL, tokenURL, clientID, clientSecret, externalURL string
}

// oidcSetUp reads the setup from the environment, and skips the test if a
// variable is not set.
func oidcSetUp(t *testing.T) oidcSetup {
	t.Helper()
	values := map[string]string{}
	for _, variable := range []string{
		oidcSubmodelRepositoryURLVariable, oidcTokenURLVariable, oidcClientIDVariable,
		oidcClientSecretVariable, oidcExternalURLVariable,
	} {
		values[variable] = strings.TrimSpace(os.Getenv(variable))
		if values[variable] == "" {
			t.Skipf("The environment variable %s of the setup with an identity provider is not set", variable)
		}
	}
	return oidcSetup{
		baseURL:      values[oidcSubmodelRepositoryURLVariable],
		tokenURL:     values[oidcTokenURLVariable],
		clientID:     values[oidcClientIDVariable],
		clientSecret: values[oidcClientSecretVariable],
		externalURL:  values[oidcExternalURLVariable],
	}
}

func (s oidcSetup) newProvider() *clientCredentials {
	return &clientCredentials{tokenURL: s.tokenURL, clientID: s.clientID, clientSecret: s.clientSecret}
}

// server connects to the Submodel Repository with the recipe and provider, or
// without a token if provider is nil.
func (s oidcSetup) server(t *testing.T, provider TokenProvider) client.Server {
	t.Helper()
	base := http.DefaultTransport.(*http.Transport).Clone()
	t.Cleanup(base.CloseIdleConnections)

	var transport http.RoundTripper = base
	if provider != nil {
		parsed, err := url.Parse(s.baseURL)
		if err != nil {
			t.Fatal(err)
		}
		transport = &BearerTransport{Base: base, Origin: originOf(parsed), Provider: provider}
	}
	return client.Server{HTTPClient: &http.Client{Transport: transport}, BaseURL: s.baseURL}
}

// postOIDCSubmodel creates a submodel with the elements, and deletes it in the
// cleanup.
func postOIDCSubmodel(t *testing.T, server client.Server, elements ...types.ISubmodelElement) string {
	t.Helper()
	identifier := uniqueIdentifier("sm")
	submodel := types.NewSubmodel(identifier)
	submodel.SetSubmodelElements(elements)
	mustValue(submodelrepository.PostSubmodel(t.Context(), server, submodel))(t)
	t.Cleanup(func() {
		// t.Context() is already canceled when the cleanups run.
		if err := submodelrepository.DeleteSubmodelByID(context.Background(), server, identifier); err != nil {
			t.Error(err)
		}
	})
	return identifier
}

func TestOIDC_TokenOfTheClientCredentialsFlowIsAccepted(t *testing.T) {
	setup := oidcSetUp(t)
	provider := setup.newProvider()
	server := setup.server(t, provider)

	identifier := postOIDCSubmodel(t, server)
	got := mustValue(submodelrepository.GetSubmodelByID(t.Context(), server, identifier, nil))(t)
	assertEqual(t, identifier, got.ID())

	_, err := submodelrepository.GetSubmodelByID(t.Context(), setup.server(t, nil), identifier, nil)
	// NOTE: BaSyx Go treats a request without a token as anonymous, and its
	// access rules deny it with 403; a server without anonymous access
	// answers 401.
	if !errors.Is(err, client.ErrUnauthorized) && !errors.Is(err, client.ErrForbidden) {
		t.Fatalf("expected 401 or 403 without a token, but got %v", err)
	}

	// A token with a broken signature: the first character of the signature
	// changes the first byte.
	token := mustValue(provider.Token(t.Context()))(t)
	parts := strings.Split(token, ".")
	if parts[2][0] == 'A' {
		parts[2] = "B" + parts[2][1:]
	} else {
		parts[2] = "A" + parts[2][1:]
	}
	forged := staticToken(strings.Join(parts, "."))
	_, err = submodelrepository.GetSubmodelByID(t.Context(), setup.server(t, forged), identifier, nil)
	if !errors.Is(err, client.ErrUnauthorized) {
		t.Fatalf("expected 401 with a forged token, but got %v", err)
	}
}

func TestOIDC_TokenIsNotSentToTheOriginOfAnExternalFile(t *testing.T) {
	setup := oidcSetUp(t)
	server := setup.server(t, setup.newProvider())
	externalFileURL := strings.TrimSuffix(setup.externalURL, "/") + "/manual.txt"

	// The other origin echoes the header, so that its absence below means
	// something.
	request := mustValue(http.NewRequestWithContext(t.Context(), http.MethodGet, externalFileURL, nil))(t)
	request.Header.Set("Authorization", "Bearer probe")
	response := mustValue(http.DefaultClient.Do(request))(t)
	echo := mustValue(io.ReadAll(response.Body))(t)
	_ = response.Body.Close()
	assertEqual(t, "Authorization: Bearer probe", string(echo))

	// BaSyx Go redirects the download of a File element whose value is an
	// external URL to that URL (302).
	manual := types.NewFile()
	manual.SetIDShort(new("manual"))
	manual.SetContentType(new("text/plain"))
	manual.SetValue(new(externalFileURL))
	identifier := postOIDCSubmodel(t, server, manual)

	download := mustValue(submodelrepository.GetFileByPath(t.Context(), server, identifier, "manual"))(t)
	defer func() {
		_ = download.Close()
	}()
	assertEqual(t, "Authorization: ", string(mustValue(io.ReadAll(download))(t)))
}

func TestOIDC_ExpiredTokenIsRefreshedAndTheRequestRetried(t *testing.T) {
	setup := oidcSetUp(t)
	identifier := postOIDCSubmodel(t, setup.server(t, setup.newProvider()))

	// One provider per request, each with a token obtained now, so that both
	// requests below are sent first with an expired token.
	getProvider, putProvider := setup.newProvider(), setup.newProvider()
	mustValue(getProvider.Token(t.Context()))(t)
	mustValue(putProvider.Token(t.Context()))(t)

	_, expiry := putProvider.stats()
	wait := time.Until(expiry) + time.Second
	if wait > 30*time.Second {
		t.Skipf("The tokens expire in %s; the setup of the runner gives them a lifespan of 5 seconds", wait)
	}
	t.Logf("Waiting %s until the tokens expire", wait.Round(time.Millisecond))
	select {
	case <-time.After(wait):
	case <-t.Context().Done():
		t.Fatal(t.Context().Err())
	}

	got := mustValue(submodelrepository.GetSubmodelByID(
		t.Context(), setup.server(t, getProvider), identifier, nil,
	))(t)
	assertEqual(t, identifier, got.ID())
	// NOTE: The recipe obtains a second token only after a 401.
	if fetches, _ := getProvider.stats(); fetches != 2 {
		t.Fatalf("expected a second token for the GET after the 401, but the provider gave %d", fetches)
	}

	replacement := types.NewSubmodel(identifier)
	replacement.SetIDShort(new("replaced"))
	putServer := setup.server(t, putProvider)
	must(t, submodelrepository.PutSubmodelByID(t.Context(), putServer, identifier, replacement))
	if fetches, _ := putProvider.stats(); fetches != 2 {
		t.Fatalf("expected a second token for the PUT after the 401, but the provider gave %d", fetches)
	}
	got = mustValue(submodelrepository.GetSubmodelByID(t.Context(), putServer, identifier, nil))(t)
	assertEqual(t, "replaced", *got.IDShort())
}
