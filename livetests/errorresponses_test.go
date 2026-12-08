// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package livetests

// Test that the status codes of the error responses fit their causes.
//
// The client always encodes the identifiers correctly, so it never sends a
// malformed one. Here we send the requests ourselves, and check:
//
//   - a malformed identifier, which is not base64url-encoded, gives 400, as
//     Part 2 maps "a malformed request" to ClientErrorBadRequest,
//   - a well-formed identifier of a missing resource gives 404, and
//   - both carry a Result in the body.

import (
	"encoding/json"
	"io"
	"mime"
	"net/http"
	"strings"
	"testing"

	"github.com/eclipse-aascw/aas-core3.2-golang/jsonization"
	"github.com/eclipse-aascw/aas-core3.2-golang/verification"
)

// errorResponsesMalformed is text which is not base64url-encoded, since "!"
// and "*" are not in its alphabet.
const errorResponsesMalformed = "not!base64url*"

// errorResponsesRoutes are the services and the path templates of their
// resources by identifier.
var errorResponsesRoutes = []struct{ variable, prefix string }{
	{submodelRepositoryURLVariable, "/submodels/"},
	{aasRepositoryURLVariable, "/shells/"},
	{conceptDescriptionRepositoryURLVariable, "/concept-descriptions/"},
	{aasRegistryURLVariable, "/shell-descriptors/"},
	{submodelRegistryURLVariable, "/submodel-descriptors/"},
}

// errorResponsesGet sends a GET to path, and gives the status code of the
// response, after checking that its body is a valid Result.
func errorResponsesGet(t *testing.T, variable, path string) int {
	t.Helper()
	server := serverFromEnvironment(t, variable)

	request, err := http.NewRequestWithContext(
		t.Context(), http.MethodGet, strings.TrimRight(server.BaseURL, "/")+path, nil,
	)
	if err != nil {
		t.Fatal(err)
	}
	request.Header.Set("Accept", "application/json")

	response, err := server.HTTPClient.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	body, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatal(err)
	}

	mediaType, _, _ := mime.ParseMediaType(response.Header.Get("Content-Type"))
	if mediaType != "application/json" {
		t.Fatalf(
			"Expected a JSON body, but got the status %d and the headers %v",
			response.StatusCode, response.Header,
		)
	}

	var jsonable any
	if err := json.Unmarshal(body, &jsonable); err != nil {
		t.Fatalf("Expected a Result, but got the status %d and %q: %v", response.StatusCode, body, err)
	}
	result, err := jsonization.ResultFromJsonable(jsonable)
	if err != nil {
		t.Fatalf("Expected a Result, but got the status %d and %q: %v", response.StatusCode, body, err)
	}
	verification.Verify(result, func(verificationError *verification.VerificationError) bool {
		t.Errorf("The Result is invalid: %v", verificationError)
		return false
	})

	return response.StatusCode
}

func TestErrorResponses_MalformedIdentifierGives400(t *testing.T) {
	for _, route := range errorResponsesRoutes {
		t.Run(strings.Trim(route.prefix, "/"), func(t *testing.T) {
			got := errorResponsesGet(t, route.variable, route.prefix+errorResponsesMalformed)
			if got != http.StatusBadRequest {
				t.Fatalf("Expected 400, got %d", got)
			}
		})
	}
}

func TestErrorResponses_MissingResourceGives404(t *testing.T) {
	for _, route := range errorResponsesRoutes {
		t.Run(strings.Trim(route.prefix, "/"), func(t *testing.T) {
			identifier := encodeBase64URL(uniqueIdentifier("missing"))
			got := errorResponsesGet(t, route.variable, route.prefix+identifier)
			if got != http.StatusNotFound {
				t.Fatalf("Expected 404, got %d", got)
			}
		})
	}
}
