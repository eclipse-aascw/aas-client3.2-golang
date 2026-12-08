// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package description_test

import (
	"errors"
	"net/http"
	"reflect"
	"testing"

	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	"github.com/eclipse-aascw/aas-client3.2-golang/description"
	"github.com/eclipse-aascw/aas-client3.2-golang/internal/golden"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

// dir is the directory of the golden files of this package in testdata/.
const dir = "small_apis/"

const discoveryProfile = "https://admin-shell.io/aas/API/3/2/DiscoveryServiceSpecification/SSP-001"

const proprietaryProfile = "https://example.com/proprietary/SSP-001"

// withProprietary is a description with a proprietary profile and property.
func withProprietary() map[string]any {
	return map[string]any{
		"profiles": []any{proprietaryProfile, discoveryProfile},
		"vendor":   "Example",
	}
}

// expectUnexpected checks that err is an *UnexpectedResponseError.
func expectUnexpected(t *testing.T, err error) {
	t.Helper()

	var unexpected *client.UnexpectedResponseError
	if !errors.As(err, &unexpected) {
		t.Fatalf("expected an UnexpectedResponseError, but got %v", err)
	}
}

func TestGetSelfDescription(t *testing.T) {
	got := golden.Call(t, dir+"get_self_description",
		golden.RawJSON(t, http.StatusOK, map[string]any{"profiles": []any{discoveryProfile}}),
		func(server client.Server) (types.IServiceDescription, error) {
			return description.GetSelfDescription(t.Context(), server)
		})

	expected := []types.ServiceSpecificationProfileEnum{
		types.ServiceSpecificationProfileEnumDiscoveryServiceSpecificationSSP001V32,
	}
	if !reflect.DeepEqual(expected, got.Profiles()) {
		t.Fatalf("unexpected profiles: %v", got.Profiles())
	}
}

func TestUnknownProfilesAndPropertiesAreIgnored(t *testing.T) {
	server, _ := golden.NewServer(golden.RawJSON(t, http.StatusOK, withProprietary()))
	got, err := description.GetSelfDescription(t.Context(), server)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Profiles()) != 1 {
		t.Fatalf("expected a single profile, but got %v", got.Profiles())
	}
}

func TestInvalidDescriptionIsRefused(t *testing.T) {
	server, _ := golden.NewServer(golden.RawJSON(t, http.StatusOK, map[string]any{"profiles": "not an array"}))
	_, err := description.GetSelfDescription(t.Context(), server)
	expectUnexpected(t, err)
}

func TestGetSelfDescriptionProfiles(t *testing.T) {
	got := golden.Call(t, dir+"get_self_description_profiles",
		golden.RawJSON(t, http.StatusOK, withProprietary()),
		func(server client.Server) ([]string, error) {
			return description.GetSelfDescriptionProfiles(t.Context(), server)
		})

	if expected := []string{proprietaryProfile, discoveryProfile}; !reflect.DeepEqual(expected, got) {
		t.Fatalf("expected %v, but got %v", expected, got)
	}
}

func TestInvalidProfilesAreRefused(t *testing.T) {
	bodies := []any{
		[]any{},
		map[string]any{},
		map[string]any{"profiles": "not an array"},
		map[string]any{"profiles": []any{}},
		map[string]any{"profiles": []any{"https://example.com/a", 1}},
	}
	for _, body := range bodies {
		server, _ := golden.NewServer(golden.RawJSON(t, http.StatusOK, body))
		_, err := description.GetSelfDescriptionProfiles(t.Context(), server)
		expectUnexpected(t, err)
	}
}
