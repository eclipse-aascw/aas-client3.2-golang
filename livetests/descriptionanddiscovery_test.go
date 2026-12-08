// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package livetests

// Test the Description API and the Basic Discovery API against live servers.

import (
	"context"
	"errors"
	"reflect"
	"slices"
	"testing"

	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	"github.com/eclipse-aascw/aas-client3.2-golang/description"
	"github.com/eclipse-aascw/aas-client3.2-golang/discovery"
	"github.com/eclipse-aascw/aas-core3.2-golang/stringification"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

// discoveryAllURLVariables are the environment variables of all the servers,
// each of which gives its description.
var discoveryAllURLVariables = []string{
	aasRepositoryURLVariable,
	submodelRepositoryURLVariable,
	conceptDescriptionRepositoryURLVariable,
	aasRegistryURLVariable,
	submodelRegistryURLVariable,
	discoveryURLVariable,
	aasxFileServerURLVariable,
	aasEnvironmentURLVariable,
}

func TestDescription_EveryServerDescribesItself(t *testing.T) {
	for _, variable := range discoveryAllURLVariables {
		t.Run(variable, func(t *testing.T) {
			server := serverFromEnvironment(t, variable)
			got, err := description.GetSelfDescription(t.Context(), server)
			if err != nil {
				t.Fatal(err)
			}
			if len(got.Profiles()) == 0 {
				t.Fatal("Expected at least one profile")
			}
		})
	}
}

func TestDescription_ProfilesAsStringsIncludeTheKnownOnes(t *testing.T) {
	for _, variable := range discoveryAllURLVariables {
		t.Run(variable, func(t *testing.T) {
			server := serverFromEnvironment(t, variable)
			known, err := description.GetSelfDescription(t.Context(), server)
			if err != nil {
				t.Fatal(err)
			}
			got, err := description.GetSelfDescriptionProfiles(t.Context(), server)
			if err != nil {
				t.Fatal(err)
			}
			for _, profile := range known.Profiles() {
				text := stringification.MustServiceSpecificationProfileEnumToString(profile)
				if !slices.Contains(got, text) {
					t.Errorf("Expected the profile %s among %v", text, got)
				}
			}
		})
	}
}

// discoveryLink links a new shell to the specificAssetIDs, and deletes the
// links after the test.
func discoveryLink(
	t *testing.T, server client.Server, specificAssetIDs ...types.ISpecificAssetID,
) string {
	t.Helper()
	aasIdentifier := uniqueIdentifier("aas")
	if _, err := discovery.PostAllAssetLinksByID(
		t.Context(), server, aasIdentifier, specificAssetIDs,
	); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		// t.Context() is already canceled when the cleanups run.
		err := discovery.DeleteAllAssetLinksByID(context.Background(), server, aasIdentifier)
		if err != nil && !errors.Is(err, client.ErrNotFound) {
			t.Error(err)
		}
	})
	return aasIdentifier
}

// discoveryPairs gives the names and the values of specificAssetIDs, sorted.
func discoveryPairs(specificAssetIDs []types.ISpecificAssetID) []string {
	var result []string
	for _, specificAssetID := range specificAssetIDs {
		result = append(result, specificAssetID.Name()+"="+specificAssetID.Value())
	}
	slices.Sort(result)
	return result
}

// discoveryCollect gathers the identifiers of all the pages.
func discoveryCollect(t *testing.T, fetch func(cursor *string) (*client.IDsResult, error)) []string {
	t.Helper()
	var result []string
	for identifier, err := range client.All(fetch) {
		if err != nil {
			t.Fatal(err)
		}
		result = append(result, identifier)
	}
	slices.Sort(result)
	return result
}

func discoveryAssertEqual(t *testing.T, expected, got any) {
	t.Helper()
	if !reflect.DeepEqual(expected, got) {
		t.Fatalf("Expected %v, got %v", expected, got)
	}
}

func TestDiscovery_RoundTrip(t *testing.T) {
	server := serverFromEnvironment(t, discoveryURLVariable)
	links := []types.ISpecificAssetID{
		types.NewSpecificAssetID("globalAssetId", "urn:example:asset:"+newUUID()),
		types.NewSpecificAssetID("serialNumber", newUUID()),
	}
	aasIdentifier := discoveryLink(t, server, links...)

	got, err := discovery.GetAllAssetLinksByID(t.Context(), server, aasIdentifier)
	if err != nil {
		t.Fatal(err)
	}
	discoveryAssertEqual(t, discoveryPairs(links), discoveryPairs(got))
}

func TestDiscovery_PostReplacesTheLinks(t *testing.T) {
	server := serverFromEnvironment(t, discoveryURLVariable)
	aasIdentifier := discoveryLink(t, server, types.NewSpecificAssetID("serialNumber", "first"))

	if _, err := discovery.PostAllAssetLinksByID(
		t.Context(), server, aasIdentifier,
		[]types.ISpecificAssetID{types.NewSpecificAssetID("batch", "second")},
	); err != nil {
		t.Fatal(err)
	}

	got, err := discovery.GetAllAssetLinksByID(t.Context(), server, aasIdentifier)
	if err != nil {
		t.Fatal(err)
	}
	discoveryAssertEqual(t, []string{"batch=second"}, discoveryPairs(got))
}

func TestDiscovery_Delete(t *testing.T) {
	server := serverFromEnvironment(t, discoveryURLVariable)
	aasIdentifier := discoveryLink(t, server, types.NewSpecificAssetID("serialNumber", "1"))

	if err := discovery.DeleteAllAssetLinksByID(t.Context(), server, aasIdentifier); err != nil {
		t.Fatal(err)
	}

	_, err := discovery.GetAllAssetLinksByID(t.Context(), server, aasIdentifier)
	if !errors.Is(err, client.ErrNotFound) {
		t.Fatalf("Expected ErrNotFound, got %v", err)
	}
}

func TestDiscovery_LookupMatchesAllTheAssetIDs(t *testing.T) {
	server := serverFromEnvironment(t, discoveryURLVariable)
	serialNumber := types.NewSpecificAssetID("serialNumber", newUUID())
	batch := types.NewSpecificAssetID("batch", newUUID())
	both := discoveryLink(t, server, serialNumber, batch)
	discoveryLink(t, server, serialNumber)

	page, err := discovery.GetAllAssetAdministrationShellIDsByAssetLink(
		t.Context(), server,
		&discovery.GetAllAssetAdministrationShellIDsByAssetLinkOptions{
			AssetIDs: []types.ISpecificAssetID{serialNumber, batch},
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	discoveryAssertEqual(t, []string{both}, page.Result())

	page, err = discovery.SearchAllAssetAdministrationShellIDsByAssetLink(
		t.Context(), server,
		[]types.IAssetLink{
			types.NewAssetLink(serialNumber.Name(), serialNumber.Value()),
			types.NewAssetLink(batch.Name(), batch.Value()),
		},
		nil,
	)
	if err != nil {
		t.Fatal(err)
	}
	discoveryAssertEqual(t, []string{both}, page.Result())
}

func TestDiscovery_LookupByTheGlobalAssetID(t *testing.T) {
	server := serverFromEnvironment(t, discoveryURLVariable)
	globalAssetID := "urn:example:asset:" + newUUID()
	aasIdentifier := discoveryLink(t, server, types.NewSpecificAssetID("globalAssetId", globalAssetID))

	page, err := discovery.SearchAllAssetAdministrationShellIDsByAssetLink(
		t.Context(), server,
		[]types.IAssetLink{types.NewAssetLink("globalAssetId", globalAssetID)},
		nil,
	)
	if err != nil {
		t.Fatal(err)
	}
	discoveryAssertEqual(t, []string{aasIdentifier}, page.Result())
}

func TestDiscovery_Pagination(t *testing.T) {
	server := serverFromEnvironment(t, discoveryURLVariable)
	serialNumber := types.NewSpecificAssetID("serialNumber", newUUID())
	var aasIdentifiers []string
	for range 3 {
		aasIdentifiers = append(aasIdentifiers, discoveryLink(t, server, serialNumber))
	}
	slices.Sort(aasIdentifiers)

	got := discoveryCollect(t, func(cursor *string) (*client.IDsResult, error) {
		return discovery.GetAllAssetAdministrationShellIDsByAssetLink(
			t.Context(), server,
			&discovery.GetAllAssetAdministrationShellIDsByAssetLinkOptions{
				AssetIDs: []types.ISpecificAssetID{serialNumber},
				Limit:    new(1),
				Cursor:   cursor,
			},
		)
	})
	discoveryAssertEqual(t, aasIdentifiers, got)

	got = discoveryCollect(t, func(cursor *string) (*client.IDsResult, error) {
		return discovery.SearchAllAssetAdministrationShellIDsByAssetLink(
			t.Context(), server,
			[]types.IAssetLink{types.NewAssetLink("serialNumber", serialNumber.Value())},
			&discovery.SearchAllAssetAdministrationShellIDsByAssetLinkOptions{
				Limit:  new(1),
				Cursor: cursor,
			},
		)
	})
	discoveryAssertEqual(t, aasIdentifiers, got)
}
