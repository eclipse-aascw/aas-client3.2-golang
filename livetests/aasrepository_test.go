// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package livetests

// The AAS Repository API against a live server, as test_aas_repository.py of
// aas-client3.2-python.

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/eclipse-aascw/aas-client3.2-golang/aasrepository"
	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	"github.com/eclipse-aascw/aas-client3.2-golang/submodelrepository"
	aascommon "github.com/eclipse-aascw/aas-core3.2-golang/common"
	"github.com/eclipse-aascw/aas-core3.2-golang/jsonization"
	"github.com/eclipse-aascw/aas-core3.2-golang/stringification"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

func aasRepoShell(
	aasIdentifier string, idShort *string, specificAssetIDs []types.ISpecificAssetID,
) *types.AssetAdministrationShell {
	assetInformation := types.NewAssetInformation(types.AssetKindInstance)
	assetInformation.SetGlobalAssetID(new("urn:example:asset:" + newUUID()))
	assetInformation.SetSpecificAssetIDs(specificAssetIDs)

	shell := types.NewAssetAdministrationShell(aasIdentifier, assetInformation)
	shell.SetIDShort(idShort)
	return shell
}

func aasRepoSubmodelReference(submodelIdentifier string) types.IReference {
	return types.NewReference(
		types.ReferenceTypesModelReference,
		[]types.IKey{types.NewKey(types.KeyTypesSubmodel, submodelIdentifier)},
	)
}

func aasRepoUniqueIDShort() string {
	// NOTE (mristin):
	// An ID-short must start with a letter, and contain only letters, digits and
	// underscores.
	return "shell_" + strings.ReplaceAll(newUUID(), "-", "")
}

// aasRepoJsonable serializes instance to JSON-able, failing the test on an
// error.
func aasRepoJsonable(t testing.TB, instance types.IClass) map[string]any {
	t.Helper()
	jsonable, err := jsonization.ToJsonable(instance)
	if err != nil {
		t.Fatalf("Failed to serialize %T: %v", instance, err)
	}
	return jsonable
}

// aasRepoDeleteIfExists deletes the shell, ignoring that it is gone already.
func aasRepoDeleteIfExists(t testing.TB, server client.Server, aasIdentifier string) {
	// The context of the test is canceled before its cleanups run.
	err := aasrepository.DeleteAssetAdministrationShellByID(
		context.Background(), server, aasIdentifier,
	)
	if err != nil && !errors.Is(err, client.ErrNotFound) {
		t.Errorf("Failed to delete the shell %q: %v", aasIdentifier, err)
	}
}

// aasRepoPost creates shell, and deletes it after the test.
func aasRepoPost(t testing.TB, server client.Server, shell types.IAssetAdministrationShell) {
	t.Helper()
	if _, err := aasrepository.PostAssetAdministrationShell(t.Context(), server, shell); err != nil {
		t.Fatalf("Failed to post the shell: %v", err)
	}
	t.Cleanup(func() { aasRepoDeleteIfExists(t, server, shell.ID()) })
}

// aasRepoKeyValues gives the values of the first keys of references.
func aasRepoKeyValues(references []types.IReference) []string {
	result := []string{}
	for _, reference := range references {
		result = append(result, reference.Keys()[0].Value())
	}
	return result
}

// aasRepoShellIDs gives the identifiers of shells.
func aasRepoShellIDs(shells []types.IAssetAdministrationShell) []string {
	result := []string{}
	for _, shell := range shells {
		result = append(result, shell.ID())
	}
	return result
}

// aasRepoCollect gathers all the items of the pages, failing the test on an
// error.
func aasRepoCollect[T any](t testing.TB, items func(yield func(T, error) bool)) []T {
	t.Helper()
	result := []T{}
	for item, err := range items {
		if err != nil {
			t.Fatalf("Failed to get a page: %v", err)
		}
		result = append(result, item)
	}
	return result
}

// aasRepoSorted gives a sorted copy of values.
func aasRepoSorted(values []string) []string {
	result := slices.Clone(values)
	slices.Sort(result)
	return result
}

func aasRepoAssertEqual(t testing.TB, expected, got any) {
	t.Helper()
	if !reflect.DeepEqual(expected, got) {
		t.Fatalf("Expected %#v, got %#v", expected, got)
	}
}

func aasRepoAssertIs(t testing.TB, err, target error) {
	t.Helper()
	if !errors.Is(err, target) {
		t.Fatalf("Expected an error matching %v, got %v", target, err)
	}
}

func aasRepoMust(t testing.TB, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func TestAasRepository_RoundTrip(t *testing.T) {
	server := serverFromEnvironment(t, aasRepositoryURLVariable)
	aasIdentifier := uniqueIdentifier("aas")
	shell := aasRepoShell(aasIdentifier, new(aasRepoUniqueIDShort()), nil)

	aasRepoPost(t, server, shell)

	got, err := aasrepository.GetAssetAdministrationShellByID(t.Context(), server, aasIdentifier)
	aasRepoMust(t, err)
	aasRepoAssertEqual(t, aasRepoJsonable(t, shell), aasRepoJsonable(t, got))

	_, err = aasrepository.GetAssetAdministrationShellByIDReference(t.Context(), server, aasIdentifier)
	aasRepoMust(t, err)
}

func TestAasRepository_PutCreatesAndThenUpdates(t *testing.T) {
	server := serverFromEnvironment(t, aasRepositoryURLVariable)
	aasIdentifier := uniqueIdentifier("aas")
	t.Cleanup(func() { aasRepoDeleteIfExists(t, server, aasIdentifier) })

	recording, recorder := recordStatuses(server)

	aasRepoMust(t, aasrepository.PutAssetAdministrationShellByID(
		t.Context(), recording, aasIdentifier, aasRepoShell(aasIdentifier, nil, nil),
	))
	aasRepoAssertEqual(t, http.StatusCreated, recorder.lastStatus())

	updatedShell := aasRepoShell(aasIdentifier, new(aasRepoUniqueIDShort()), nil)
	aasRepoMust(t, aasrepository.PutAssetAdministrationShellByID(
		t.Context(), recording, aasIdentifier, updatedShell,
	))
	aasRepoAssertEqual(t, http.StatusNoContent, recorder.lastStatus())

	got, err := aasrepository.GetAssetAdministrationShellByID(t.Context(), server, aasIdentifier)
	aasRepoMust(t, err)
	aasRepoAssertEqual(t, *updatedShell.IDShort(), *got.IDShort())
}

func TestAasRepository_PostExistingShellConflicts(t *testing.T) {
	server := serverFromEnvironment(t, aasRepositoryURLVariable)
	aasIdentifier := uniqueIdentifier("aas")
	aasRepoPost(t, server, aasRepoShell(aasIdentifier, nil, nil))

	_, err := aasrepository.PostAssetAdministrationShell(
		t.Context(), server, aasRepoShell(aasIdentifier, nil, nil),
	)
	aasRepoAssertIs(t, err, client.ErrConflict)
}

func TestAasRepository_Delete(t *testing.T) {
	server := serverFromEnvironment(t, aasRepositoryURLVariable)
	aasIdentifier := uniqueIdentifier("aas")
	_, err := aasrepository.PostAssetAdministrationShell(
		t.Context(), server, aasRepoShell(aasIdentifier, nil, nil),
	)
	aasRepoMust(t, err)

	aasRepoMust(t, aasrepository.DeleteAssetAdministrationShellByID(t.Context(), server, aasIdentifier))

	_, err = aasrepository.GetAssetAdministrationShellByID(t.Context(), server, aasIdentifier)
	aasRepoAssertIs(t, err, client.ErrNotFound)
}

func TestAasRepository_MissingShellIsNotFoundWithAResult(t *testing.T) {
	server := serverFromEnvironment(t, aasRepositoryURLVariable)
	aasIdentifier := uniqueIdentifier("aas")

	_, err := aasrepository.GetAssetAdministrationShellByID(t.Context(), server, aasIdentifier)
	aasRepoAssertIs(t, err, client.ErrNotFound)

	// NOTE (mristin):
	// The specification defines the body of the error responses as a Result.
	var httpError *client.HTTPError
	if !errors.As(err, &httpError) || httpError.Result == nil {
		t.Fatalf("Expected a Result in the body, but got: %v", err)
	}

	aasRepoAssertIs(
		t,
		aasrepository.DeleteAssetAdministrationShellByID(t.Context(), server, aasIdentifier),
		client.ErrNotFound,
	)
}

// aasRepoPutAndGetAssetInformation replaces the asset information, and checks
// that it was stored as sent.
func aasRepoPutAndGetAssetInformation(
	t testing.TB, server client.Server, initial, replacement types.IAssetInformation,
) {
	t.Helper()
	aasIdentifier := uniqueIdentifier("aas")
	shell := aasRepoShell(aasIdentifier, nil, nil)
	shell.SetAssetInformation(initial)
	aasRepoPost(t, server, shell)

	aasRepoMust(t, aasrepository.PutAssetInformation(t.Context(), server, aasIdentifier, replacement))

	got, err := aasrepository.GetAssetInformation(t.Context(), server, aasIdentifier)
	aasRepoMust(t, err)
	aasRepoAssertEqual(t, aasRepoJsonable(t, replacement), aasRepoJsonable(t, got))
}

func aasRepoAssetInformation(kind types.AssetKind, globalAssetID string) *types.AssetInformation {
	result := types.NewAssetInformation(kind)
	result.SetGlobalAssetID(new(globalAssetID))
	return result
}

func TestAasRepository_PutAssetInformationChangesTheAssetKind(t *testing.T) {
	server := serverFromEnvironment(t, aasRepositoryURLVariable)
	kinds := []types.AssetKind{
		types.AssetKindType, types.AssetKindInstance, types.AssetKindBatch, types.AssetKindRole,
	}
	for _, initialKind := range kinds {
		for _, newKind := range kinds {
			name := fmt.Sprintf(
				"%s_to_%s",
				stringification.MustAssetKindToString(initialKind), stringification.MustAssetKindToString(newKind),
			)
			t.Run(name, func(t *testing.T) {
				aasRepoPutAndGetAssetInformation(
					t, server,
					aasRepoAssetInformation(initialKind, "urn:example:a"),
					aasRepoAssetInformation(newKind, "urn:example:a"),
				)
			})
		}
	}
}

func TestAasRepository_PutAssetInformationReplacesTheOmittedProperties(t *testing.T) {
	server := serverFromEnvironment(t, aasRepositoryURLVariable)

	// NOTE (mristin):
	// A PUT replaces the resource, so the properties which are not in
	// the replacement must not be stored anymore.
	initial := aasRepoAssetInformation(types.AssetKindInstance, "urn:example:asset:1")
	initial.SetAssetType(new("urn:example:asset-type"))
	initial.SetSpecificAssetIDs([]types.ISpecificAssetID{
		types.NewSpecificAssetID("serialNumber", "1234"),
	})

	aasRepoPutAndGetAssetInformation(
		t, server, initial,
		aasRepoAssetInformation(types.AssetKindInstance, "urn:example:asset:2"),
	)
}

func TestAasRepository_SubmodelReferences(t *testing.T) {
	server := serverFromEnvironment(t, aasRepositoryURLVariable)
	aasIdentifier := uniqueIdentifier("aas")
	aasRepoPost(t, server, aasRepoShell(aasIdentifier, nil, nil))

	submodelIdentifiers := []string{
		uniqueIdentifier("sm"), uniqueIdentifier("sm"), uniqueIdentifier("sm"),
	}
	for _, submodelIdentifier := range submodelIdentifiers {
		_, err := aasrepository.PostSubmodelReference(
			t.Context(), server, aasIdentifier, aasRepoSubmodelReference(submodelIdentifier),
		)
		aasRepoMust(t, err)
	}

	listed := func() []string {
		return aasRepoKeyValues(aasRepoCollect(t, client.All(
			func(cursor *string) (types.IGetReferencesResult, error) {
				return aasrepository.GetAllSubmodelReferences(
					t.Context(), server, aasIdentifier,
					&aasrepository.GetAllSubmodelReferencesOptions{Limit: new(1), Cursor: cursor},
				)
			},
		)))
	}

	aasRepoAssertEqual(t, submodelIdentifiers, listed())

	aasRepoMust(t, aasrepository.DeleteSubmodelReference(
		t.Context(), server, aasIdentifier, submodelIdentifiers[1],
	))
	aasRepoAssertEqual(t, []string{submodelIdentifiers[0], submodelIdentifiers[2]}, listed())

	aasRepoAssertIs(
		t,
		aasrepository.DeleteSubmodelReference(t.Context(), server, aasIdentifier, submodelIdentifiers[1]),
		client.ErrNotFound,
	)
}

func TestAasRepository_PaginationWithIDShort(t *testing.T) {
	server := serverFromEnvironment(t, aasRepositoryURLVariable)
	idShort := aasRepoUniqueIDShort()
	aasIdentifiers := aasRepoSorted([]string{
		uniqueIdentifier("aas"), uniqueIdentifier("aas"), uniqueIdentifier("aas"),
	})
	for _, aasIdentifier := range aasIdentifiers {
		aasRepoPost(t, server, aasRepoShell(aasIdentifier, &idShort, nil))
	}

	got := aasRepoShellIDs(aasRepoCollect(t, client.All(
		func(cursor *string) (types.IGetAssetAdministrationShellsResult, error) {
			return aasrepository.GetAllAssetAdministrationShells(
				t.Context(), server,
				&aasrepository.GetAllAssetAdministrationShellsOptions{
					IDShort: &idShort, Limit: new(1), Cursor: cursor,
				},
			)
		},
	)))
	aasRepoAssertEqual(t, aasIdentifiers, aasRepoSorted(got))

	references := aasRepoKeyValues(aasRepoCollect(t, client.All(
		func(cursor *string) (types.IGetReferencesResult, error) {
			return aasrepository.GetAllAssetAdministrationShellsReference(
				t.Context(), server,
				&aasrepository.GetAllAssetAdministrationShellsReferenceOptions{
					IDShort: &idShort, Limit: new(2), Cursor: cursor,
				},
			)
		},
	)))
	aasRepoAssertEqual(t, aasIdentifiers, aasRepoSorted(references))
}

func TestAasRepository_FilterByAssetIDs(t *testing.T) {
	server := serverFromEnvironment(t, aasRepositoryURLVariable)
	assetID := types.NewSpecificAssetID("serialNumber", newUUID())
	aasIdentifier := uniqueIdentifier("aas")
	aasRepoPost(t, server, aasRepoShell(aasIdentifier, nil, []types.ISpecificAssetID{assetID}))
	aasRepoPost(t, server, aasRepoShell(uniqueIdentifier("aas"), nil, nil))

	page, err := aasrepository.GetAllAssetAdministrationShells(
		t.Context(), server,
		&aasrepository.GetAllAssetAdministrationShellsOptions{
			AssetIDs: []types.ISpecificAssetID{assetID},
		},
	)
	aasRepoMust(t, err)
	aasRepoAssertEqual(t, []string{aasIdentifier}, aasRepoShellIDs(page.Result()))
}

// aasRepoPostWithCreatedAt creates a shell whose administrative information
// tells when it was created.
//
// Part 1 defines createdAt as data of the model, and does not say whether a
// server should filter by it or by the time when it stored the shell. We set
// it to a date in the past, so that the filters with the dates far in the past
// and in the future give the same results in both readings. Hence the clocks
// of the server and the tests need not be synchronized either.
func aasRepoPostWithCreatedAt(t testing.TB, server client.Server, idShort string) string {
	aasIdentifier := uniqueIdentifier("aas")
	shell := aasRepoShell(aasIdentifier, &idShort, nil)
	administration := types.NewAdministrativeInformation()
	administration.SetCreatedAt(new("2026-01-01T00:00:00Z"))
	administration.SetUpdatedAt(new("2026-01-01T00:00:00Z"))
	shell.SetAdministration(administration)
	aasRepoPost(t, server, shell)
	return aasIdentifier
}

func aasRepoUTC(year int, month time.Month) *time.Time {
	return new(time.Date(year, month, 1, 0, 0, 0, 0, time.UTC))
}

func TestAasRepository_FilterByCreatedFrom(t *testing.T) {
	sinceVersion(t, 3, 2, "The filter createdFrom of the shells")
	server := serverFromEnvironment(t, aasRepositoryURLVariable)
	idShort := aasRepoUniqueIDShort()
	aasIdentifier := aasRepoPostWithCreatedAt(t, server, idShort)

	past, err := aasrepository.GetAllAssetAdministrationShells(
		t.Context(), server,
		&aasrepository.GetAllAssetAdministrationShellsOptions{
			IDShort: &idShort, CreatedFrom: aasRepoUTC(2000, 1),
		},
	)
	aasRepoMust(t, err)
	aasRepoAssertEqual(t, []string{aasIdentifier}, aasRepoShellIDs(past.Result()))

	future, err := aasrepository.GetAllAssetAdministrationShells(
		t.Context(), server,
		&aasrepository.GetAllAssetAdministrationShellsOptions{
			IDShort: &idShort, CreatedFrom: aasRepoUTC(2100, 1),
		},
	)
	aasRepoMust(t, err)
	aasRepoAssertEqual(t, []string{}, aasRepoShellIDs(future.Result()))
}

func TestAasRepository_FilterReferencesByCreatedFrom(t *testing.T) {
	sinceVersion(t, 3, 2, "The filter createdFrom of the references to the shells")
	server := serverFromEnvironment(t, aasRepositoryURLVariable)
	idShort := aasRepoUniqueIDShort()
	aasIdentifier := aasRepoPostWithCreatedAt(t, server, idShort)

	past, err := aasrepository.GetAllAssetAdministrationShellsReference(
		t.Context(), server,
		&aasrepository.GetAllAssetAdministrationShellsReferenceOptions{
			IDShort: &idShort, CreatedFrom: aasRepoUTC(2000, 1),
		},
	)
	aasRepoMust(t, err)
	aasRepoAssertEqual(t, []string{aasIdentifier}, aasRepoKeyValues(past.Result()))

	future, err := aasrepository.GetAllAssetAdministrationShellsReference(
		t.Context(), server,
		&aasrepository.GetAllAssetAdministrationShellsReferenceOptions{
			IDShort: &idShort, CreatedFrom: aasRepoUTC(2100, 1),
		},
	)
	aasRepoMust(t, err)
	aasRepoAssertEqual(t, []string{}, aasRepoKeyValues(future.Result()))
}

// aasRepoThumbnailSetUp creates a shell for a test of the thumbnail.
func aasRepoThumbnailSetUp(t *testing.T) (client.Server, string) {
	server := serverFromEnvironment(t, aasRepositoryURLVariable)
	aasIdentifier := uniqueIdentifier("aas")
	aasRepoPost(t, server, aasRepoShell(aasIdentifier, nil, nil))
	return server, aasIdentifier
}

// aasRepoReadAll reads and closes download.
func aasRepoReadAll(t testing.TB, download *client.Download) []byte {
	t.Helper()
	defer func() { _ = download.Close() }()
	content, err := io.ReadAll(download)
	aasRepoMust(t, err)
	return content
}

func aasRepoDownloadThumbnail(t testing.TB, server client.Server, aasIdentifier string) []byte {
	t.Helper()
	download, err := aasrepository.GetThumbnail(t.Context(), server, aasIdentifier)
	aasRepoMust(t, err)
	return aasRepoReadAll(t, download)
}

func aasRepoPutThumbnail(
	t testing.TB, server client.Server, aasIdentifier string, content io.ReadSeeker,
	fileName *string,
) {
	t.Helper()
	aasRepoMust(t, aasrepository.PutThumbnail(
		t.Context(), server, aasIdentifier, content,
		&aasrepository.PutThumbnailOptions{FileName: fileName, ContentType: new("image/png")},
	))
}

func TestAasThumbnail_RoundTrip(t *testing.T) {
	server, aasIdentifier := aasRepoThumbnailSetUp(t)
	content := []byte("\x89PNG\r\n\x1a\nthumbnail")
	aasRepoPutThumbnail(t, server, aasIdentifier, bytes.NewReader(content), new("thumbnail.png"))

	download, err := aasrepository.GetThumbnail(t.Context(), server, aasIdentifier)
	aasRepoMust(t, err)
	aasRepoAssertEqual(t, "image/png", download.ContentType)
	aasRepoAssertEqual(t, "thumbnail.png", download.FileName)
	aasRepoAssertEqual(t, content, aasRepoReadAll(t, download))

	assetInformation, err := aasrepository.GetAssetInformation(t.Context(), server, aasIdentifier)
	aasRepoMust(t, err)
	if assetInformation.DefaultThumbnail() == nil {
		t.Fatal("Expected a default thumbnail in the asset information")
	}
}

func TestAasThumbnail_LargerThanAChunkFromAFile(t *testing.T) {
	server, aasIdentifier := aasRepoThumbnailSetUp(t)
	content := bytes.Repeat(func() []byte {
		b := make([]byte, 256)
		for i := range b {
			b[i] = byte(i)
		}
		return b
	}(), 1024)

	path := filepath.Join(t.TempDir(), "large.png")
	aasRepoMust(t, os.WriteFile(path, content, 0o600))
	file, err := os.Open(path)
	aasRepoMust(t, err)
	defer func() { _ = file.Close() }()

	aasRepoPutThumbnail(t, server, aasIdentifier, file, new("large.png"))

	aasRepoAssertEqual(t, content, aasRepoDownloadThumbnail(t, server, aasIdentifier))
}

func TestAasThumbnail_Replace(t *testing.T) {
	server, aasIdentifier := aasRepoThumbnailSetUp(t)
	for _, content := range [][]byte{[]byte("first"), []byte("second")} {
		aasRepoPutThumbnail(t, server, aasIdentifier, bytes.NewReader(content), new("thumbnail.png"))
		aasRepoAssertEqual(t, content, aasRepoDownloadThumbnail(t, server, aasIdentifier))
	}
}

func TestAasThumbnail_NonASCIIFileName(t *testing.T) {
	server, aasIdentifier := aasRepoThumbnailSetUp(t)
	aasRepoPutThumbnail(t, server, aasIdentifier, bytes.NewReader([]byte("x")), new("vorschau-größe.png"))

	download, err := aasrepository.GetThumbnail(t.Context(), server, aasIdentifier)
	aasRepoMust(t, err)
	defer func() { _ = download.Close() }()
	aasRepoAssertEqual(t, "vorschau-größe.png", download.FileName)
}

func TestAasThumbnail_Delete(t *testing.T) {
	server, aasIdentifier := aasRepoThumbnailSetUp(t)
	aasRepoPutThumbnail(t, server, aasIdentifier, bytes.NewReader([]byte("x")), new("thumbnail.png"))
	aasRepoMust(t, aasrepository.DeleteThumbnail(t.Context(), server, aasIdentifier))

	_, err := aasrepository.GetThumbnail(t.Context(), server, aasIdentifier)
	aasRepoAssertIs(t, err, client.ErrNotFound)
}

func TestAasThumbnail_GetWithoutAThumbnail(t *testing.T) {
	server, aasIdentifier := aasRepoThumbnailSetUp(t)
	_, err := aasrepository.GetThumbnail(t.Context(), server, aasIdentifier)
	aasRepoAssertIs(t, err, client.ErrNotFound)
}

func TestAasThumbnail_GetOfAnUnknownShell(t *testing.T) {
	server, _ := aasRepoThumbnailSetUp(t)
	_, err := aasrepository.GetThumbnail(t.Context(), server, uniqueIdentifier("aas"))
	aasRepoAssertIs(t, err, client.ErrNotFound)
}

func TestAasThumbnail_UploadWithoutAFileName(t *testing.T) {
	server, aasIdentifier := aasRepoThumbnailSetUp(t)
	aasRepoPutThumbnail(t, server, aasIdentifier, bytes.NewReader([]byte("x")), nil)
	aasRepoAssertEqual(t, []byte("x"), aasRepoDownloadThumbnail(t, server, aasIdentifier))
}

// aasRepoPayloadOf decodes the payload of jws without verifying the signature.
func aasRepoPayloadOf(t testing.TB, jws string) any {
	t.Helper()
	segments := strings.Split(jws, ".")
	if len(segments) != 3 {
		t.Fatalf("Expected a JWS in the compact serialization, got %q", jws)
	}
	data, err := base64.RawURLEncoding.DecodeString(strings.TrimRight(segments[1], "="))
	aasRepoMust(t, err)
	var payload any
	aasRepoMust(t, json.Unmarshal(data, &payload))
	return payload
}

// aasRepoNowBetweenChanges gives the current time, with a margin to the
// changes before and after it.
//
// NOTE (mristin):
// We compare the time of the test machine with the times which the server
// records, so the clocks must agree within the margin. That holds for the
// servers in Docker on the same machine.
func aasRepoNowBetweenChanges() time.Time {
	time.Sleep(500 * time.Millisecond)
	now := time.Now().UTC()
	time.Sleep(500 * time.Millisecond)
	return now
}

// aasRepoHistorySetUp prepares a shell with the ID-short "first", not posted
// yet, for the tests of $history and $signed.
func aasRepoHistorySetUp(t *testing.T) (client.Server, *types.AssetAdministrationShell) {
	sinceVersion(t, 3, 2, "$history and $signed of the shells")
	server := serverFromEnvironment(t, aasRepositoryURLVariable)
	return server, aasRepoShell(uniqueIdentifier("aas"), new("first"), nil)
}

// aasRepoIDShortAt gives the ID-short of the version of the shell at date.
func aasRepoIDShortAt(
	t testing.TB, server client.Server, aasIdentifier string, date *time.Time,
) (*string, error) {
	shell, err := aasrepository.GetAssetAdministrationShellVersionByIDAndDate(
		t.Context(), server, aasIdentifier,
		&aasrepository.GetAssetAdministrationShellVersionByIDAndDateOptions{Date: date},
	)
	if err != nil {
		return nil, err
	}
	return shell.IDShort(), nil
}

func aasRepoAssertIDShortAt(
	t testing.TB, server client.Server, aasIdentifier string, date *time.Time, expected string,
) {
	t.Helper()
	idShort, err := aasRepoIDShortAt(t, server, aasIdentifier, date)
	aasRepoMust(t, err)
	if idShort == nil || *idShort != expected {
		t.Fatalf("Expected the ID-short %q, got %v", expected, idShort)
	}
}

func TestAasHistoryAndSigned_VersionsByDate(t *testing.T) {
	server, shell := aasRepoHistorySetUp(t)
	aasRepoPost(t, server, shell)
	first := aasRepoNowBetweenChanges()

	shell.SetIDShort(new("second"))
	aasRepoMust(t, aasrepository.PutAssetAdministrationShellByID(t.Context(), server, shell.ID(), shell))
	second := aasRepoNowBetweenChanges()

	aasRepoAssertIDShortAt(t, server, shell.ID(), &first, "first")
	aasRepoAssertIDShortAt(t, server, shell.ID(), &second, "second")
}

func TestAasHistoryAndSigned_VersionAfterTheDeletion(t *testing.T) {
	server, shell := aasRepoHistorySetUp(t)
	aasRepoPost(t, server, shell)
	first := aasRepoNowBetweenChanges()

	aasRepoMust(t, aasrepository.DeleteAssetAdministrationShellByID(t.Context(), server, shell.ID()))
	after := aasRepoNowBetweenChanges()

	aasRepoAssertIDShortAt(t, server, shell.ID(), &first, "first")
	_, err := aasRepoIDShortAt(t, server, shell.ID(), &after)
	aasRepoAssertIs(t, err, client.ErrNotFound)
}

func TestAasHistoryAndSigned_LatestVersionWithoutADate(t *testing.T) {
	server, shell := aasRepoHistorySetUp(t)
	aasRepoPost(t, server, shell)
	aasRepoAssertIDShortAt(t, server, shell.ID(), nil, "first")
}

func TestAasHistoryAndSigned_Signed(t *testing.T) {
	server, shell := aasRepoHistorySetUp(t)
	aasRepoPost(t, server, shell)
	jws, err := aasrepository.GetAssetAdministrationShellByIDSigned(t.Context(), server, shell.ID())
	aasRepoMust(t, err)

	expected, err := json.Marshal(aasRepoJsonable(t, shell))
	aasRepoMust(t, err)
	var expectedPayload any
	aasRepoMust(t, json.Unmarshal(expected, &expectedPayload))
	aasRepoAssertEqual(t, expectedPayload, aasRepoPayloadOf(t, jws))
}

func TestAasHistoryAndSigned_SignedOfAnUnknownShell(t *testing.T) {
	server, _ := aasRepoHistorySetUp(t)
	_, err := aasrepository.GetAssetAdministrationShellByIDSigned(
		t.Context(), server, uniqueIdentifier("aas"),
	)
	aasRepoAssertIs(t, err, client.ErrNotFound)
}

// NOTE (mristin):
// Part 1 defines createdAt and updatedAt of the administrative information as
// data of the model, and Part 2 does not say whether a server records them
// itself. According to the maintainers of BaSyx Go, the API task force decided
// that they are the data of the users, which a generic server does not set
// (see https://github.com/eclipse-basyx/basyx-go-components/issues/821).
// The filters createdFrom and updatedFrom, and $recent-changes, therefore leave
// out the identifiables without them. We set them to the dates in the past, so
// that the clocks of the server and the tests need not agree.
func aasRepoPostChanged(t testing.TB, server client.Server, idShort, updatedAt string) string {
	aasIdentifier := uniqueIdentifier("aas")
	shell := aasRepoShell(aasIdentifier, &idShort, nil)
	administration := types.NewAdministrativeInformation()
	administration.SetCreatedAt(new("2026-01-01T00:00:00Z"))
	administration.SetUpdatedAt(&updatedAt)
	shell.SetAdministration(administration)
	aasRepoPost(t, server, shell)
	return aasIdentifier
}

func aasRepoRecentChangesSetUp(t *testing.T) (client.Server, string) {
	sinceVersion(t, 3, 2, "$recent-changes of the shells")
	return serverFromEnvironment(t, aasRepositoryURLVariable), aasRepoUniqueIDShort()
}

func aasRepoChangedIdentifiers(
	t testing.TB, server client.Server, idShort string, createdFrom, updatedFrom *time.Time,
) []string {
	t.Helper()
	page, err := aasrepository.GetAllAssetAdministrationShellsRecentChanges(
		t.Context(), server,
		&aasrepository.GetAllAssetAdministrationShellsRecentChangesOptions{
			IDShort: &idShort, CreatedFrom: createdFrom, UpdatedFrom: updatedFrom,
		},
	)
	aasRepoMust(t, err)
	result := []string{}
	for _, change := range page.Result() {
		result = append(result, change.ID())
	}
	return aasRepoSorted(result)
}

func TestAasRecentChanges_ChangeGivesTheAsset(t *testing.T) {
	server, idShort := aasRepoRecentChangesSetUp(t)
	aasIdentifier := aasRepoPostChanged(t, server, idShort, "2026-01-01T00:00:00Z")

	page, err := aasrepository.GetAllAssetAdministrationShellsRecentChanges(
		t.Context(), server,
		&aasrepository.GetAllAssetAdministrationShellsRecentChangesOptions{IDShort: &idShort},
	)
	aasRepoMust(t, err)
	if len(page.Result()) != 1 {
		t.Fatalf("Expected exactly one change, got %d", len(page.Result()))
	}
	change := page.Result()[0]
	aasRepoAssertEqual(t, aasIdentifier, change.ID())
	if change.GlobalAssetID() == nil {
		t.Fatal("Expected the global asset ID in the change")
	}
}

func TestAasRecentChanges_FilterByDates(t *testing.T) {
	server, idShort := aasRepoRecentChangesSetUp(t)
	unchanged := aasRepoPostChanged(t, server, idShort, "2026-01-01T00:00:00Z")
	updated := aasRepoPostChanged(t, server, idShort, "2026-06-01T00:00:00Z")

	aasRepoAssertEqual(
		t, aasRepoSorted([]string{unchanged, updated}),
		aasRepoChangedIdentifiers(t, server, idShort, aasRepoUTC(2000, 1), nil),
	)
	aasRepoAssertEqual(
		t, []string{}, aasRepoChangedIdentifiers(t, server, idShort, aasRepoUTC(2100, 1), nil),
	)
	aasRepoAssertEqual(
		t, []string{updated}, aasRepoChangedIdentifiers(t, server, idShort, nil, aasRepoUTC(2026, 3)),
	)
	aasRepoAssertEqual(
		t, []string{updated},
		aasRepoChangedIdentifiers(t, server, idShort, aasRepoUTC(2100, 1), aasRepoUTC(2026, 3)),
	)
}

func TestAasRecentChanges_Pagination(t *testing.T) {
	server, idShort := aasRepoRecentChangesSetUp(t)
	aasIdentifiers := aasRepoSorted([]string{
		aasRepoPostChanged(t, server, idShort, "2026-01-01T00:00:00Z"),
		aasRepoPostChanged(t, server, idShort, "2026-01-01T00:00:00Z"),
		aasRepoPostChanged(t, server, idShort, "2026-01-01T00:00:00Z"),
	})

	changes := aasRepoCollect(t, client.All(
		func(cursor *string) (types.IGetAllAssetAdministrationShellsRecentChangesResult, error) {
			return aasrepository.GetAllAssetAdministrationShellsRecentChanges(
				t.Context(), server,
				&aasrepository.GetAllAssetAdministrationShellsRecentChangesOptions{
					IDShort: &idShort, Limit: new(1), Cursor: cursor,
				},
			)
		},
	))
	got := []string{}
	for _, change := range changes {
		got = append(got, change.ID())
	}
	aasRepoAssertEqual(t, aasIdentifiers, aasRepoSorted(got))
}

// aasRepoEq builds the comparison of field with the string value.
func aasRepoEq(field, value string) *types.EqualComparison {
	return types.NewEqualComparison(aascommon.Tuple2[*types.Value, *types.Value]{
		Item1: types.NewValueFromFieldOperand(types.NewFieldOperand(field)),
		Item2: types.NewValueFromStringLiteral(types.NewStringLiteral(value)),
	})
}

// aasRepoQuerySetUp gives the server, a unique ID-short and the condition
// which selects the shells with it.
func aasRepoQuerySetUp(t *testing.T) (client.Server, string, *types.LogicalExpression) {
	server := serverFromEnvironment(t, aasRepositoryURLVariable)
	idShort := aasRepoUniqueIDShort()
	return server, idShort, types.NewLogicalExpressionFromEqualComparison(
		aasRepoEq("$aas#idShort", idShort),
	)
}

func aasRepoPostWithIDShort(
	t testing.TB, server client.Server, idShort string,
) *types.AssetAdministrationShell {
	shell := aasRepoShell(uniqueIdentifier("aas"), &idShort, nil)
	aasRepoPost(t, server, shell)
	return shell
}

func aasRepoIDsQuery(condition *types.LogicalExpression) *types.Query {
	query := types.NewQuery(condition)
	query.SetSelect(new(types.QuerySelectID))
	return query
}

func TestAasQuery_QueryByIDShort(t *testing.T) {
	server, idShort, condition := aasRepoQuerySetUp(t)
	shell := aasRepoPostWithIDShort(t, server, idShort)
	aasRepoPostWithIDShort(t, server, aasRepoUniqueIDShort())

	page, err := aasrepository.QueryAssetAdministrationShells(
		t.Context(), server, types.NewQuery(condition), nil,
	)
	aasRepoMust(t, err)
	got := []any{}
	for _, aShell := range page.Result() {
		got = append(got, aasRepoJsonable(t, aShell))
	}
	aasRepoAssertEqual(t, []any{aasRepoJsonable(t, shell)}, got)
}

func TestAasQuery_QueryIDs(t *testing.T) {
	server, idShort, condition := aasRepoQuerySetUp(t)
	aasIdentifiers := aasRepoSorted([]string{
		aasRepoPostWithIDShort(t, server, idShort).ID(),
		aasRepoPostWithIDShort(t, server, idShort).ID(),
	})

	page, err := aasrepository.QueryAssetAdministrationShellIDs(
		t.Context(), server, aasRepoIDsQuery(condition), nil,
	)
	aasRepoMust(t, err)
	aasRepoAssertEqual(t, aasIdentifiers, aasRepoSorted(page.Result()))
}

func TestAasQuery_Pagination(t *testing.T) {
	server, idShort, condition := aasRepoQuerySetUp(t)
	aasIdentifiers := aasRepoSorted([]string{
		aasRepoPostWithIDShort(t, server, idShort).ID(),
		aasRepoPostWithIDShort(t, server, idShort).ID(),
		aasRepoPostWithIDShort(t, server, idShort).ID(),
	})

	query := types.NewQuery(condition)
	got := aasRepoShellIDs(aasRepoCollect(t, client.All(
		func(cursor *string) (types.IGetAssetAdministrationShellsResult, error) {
			return aasrepository.QueryAssetAdministrationShells(
				t.Context(), server, query,
				&aasrepository.QueryAssetAdministrationShellsOptions{Limit: new(1), Cursor: cursor},
			)
		},
	)))
	aasRepoAssertEqual(t, aasIdentifiers, aasRepoSorted(got))

	idsQuery := aasRepoIDsQuery(condition)
	gotIDs := aasRepoCollect(t, client.All(
		func(cursor *string) (*client.IDsResult, error) {
			return aasrepository.QueryAssetAdministrationShellIDs(
				t.Context(), server, idsQuery,
				&aasrepository.QueryAssetAdministrationShellIDsOptions{Limit: new(1), Cursor: cursor},
			)
		},
	))
	aasRepoAssertEqual(t, aasIdentifiers, aasRepoSorted(gotIDs))
}

func TestAasQuery_FieldsOfTheAssetInformation(t *testing.T) {
	server, idShort, idShortCondition := aasRepoQuerySetUp(t)
	shell := aasRepoShell(
		uniqueIdentifier("aas"), &idShort,
		[]types.ISpecificAssetID{types.NewSpecificAssetID("serialNumber", "1234")},
	)
	aasRepoPost(t, server, shell)

	eq := func(field, value string) *types.LogicalExpression {
		return types.NewLogicalExpressionFromEqualComparison(aasRepoEq(field, value))
	}
	match := func(name, value string) *types.LogicalExpression {
		return types.NewLogicalExpressionFromMatchClause(types.NewMatchClause([]*types.MatchExpression{
			types.NewMatchExpressionFromEqualComparison(
				aasRepoEq("$aas#assetInformation.specificAssetIds[].name", name),
			),
			types.NewMatchExpressionFromEqualComparison(
				aasRepoEq("$aas#assetInformation.specificAssetIds[].value", value),
			),
		}))
	}

	cases := []struct {
		name      string
		condition *types.LogicalExpression
		expected  bool
	}{
		{"id", eq("$aas#id", shell.ID()), true},
		{
			"global asset ID",
			eq("$aas#assetInformation.globalAssetId", *shell.AssetInformation().GlobalAssetID()),
			true,
		},
		{"asset kind", eq("$aas#assetInformation.assetKind", "Instance"), true},
		{"asset kind other", eq("$aas#assetInformation.assetKind", "Type"), false},
		{"specific asset ID", match("serialNumber", "1234"), true},
		{"specific asset ID with another value", match("serialNumber", "9"), false},
	}
	for _, aCase := range cases {
		t.Run(aCase.name, func(t *testing.T) {
			page, err := aasrepository.QueryAssetAdministrationShellIDs(
				t.Context(), server,
				aasRepoIDsQuery(types.NewLogicalExpressionFromAndExpression(
					types.NewAndExpression([]*types.LogicalExpression{idShortCondition, aCase.condition}),
				)),
				nil,
			)
			aasRepoMust(t, err)
			expected := []string{}
			if aCase.expected {
				expected = []string{shell.ID()}
			}
			got := page.Result()
			if got == nil {
				got = []string{}
			}
			aasRepoAssertEqual(t, expected, got)
		})
	}
}

// aasRepoOperationDelegateURL is the address of the operation delegate in the
// network namespace of the repository; see the services operation_delegate
// and aas_operation_delegate in docker/docker-compose.yml.
const aasRepoOperationDelegateURL = "http://127.0.0.1:8081"

func aasRepoIntProperty(idShort string, value *string) *types.Property {
	property := types.NewProperty(types.DataTypeDefXSDInt)
	property.SetIDShort(&idShort)
	property.SetValue(value)
	return property
}

// aasRepoEchoOperation builds an operation which the repository delegates to
// the echo behavior.
func aasRepoEchoOperation() *types.Operation {
	qualifier := types.NewQualifier("invocationDelegation", types.DataTypeDefXSDString)
	qualifier.SetValue(new(aasRepoOperationDelegateURL + "/echo"))

	operation := types.NewOperation()
	operation.SetIDShort(new("echo"))
	operation.SetQualifiers([]types.IQualifier{qualifier})
	operation.SetInputVariables([]types.IOperationVariable{
		types.NewOperationVariable(aasRepoIntProperty("count", nil)),
	})
	// NOTE (mristin):
	// The delegate gives the argument "count" back as "countOut".
	operation.SetOutputVariables([]types.IOperationVariable{
		types.NewOperationVariable(aasRepoIntProperty("countOut", nil)),
	})
	return operation
}

// aasRepoSuperpaths holds the setting of the tests of the operations on
// a submodel through the shell which refers to it.
//
// Part 2 defines the superpaths only as the combination of the interfaces, so
// we check that every operation through the shell behaves as the operation of
// the Submodel Repository on the same submodel.
type aasRepoSuperpaths struct {
	server             client.Server
	submodelServer     client.Server
	submodel           *types.Submodel
	submodelIdentifier string
	aasIdentifier      string
}

// aasRepoDeadline is how long we wait at most for an asynchronous invocation
// to finish.
const aasRepoDeadline = 15 * time.Second

func aasRepoDeleteSubmodelIfExists(t testing.TB, server client.Server, submodelIdentifier string) {
	err := submodelrepository.DeleteSubmodelByID(context.Background(), server, submodelIdentifier)
	if err != nil && !errors.Is(err, client.ErrNotFound) {
		t.Errorf("Failed to delete the submodel %q: %v", submodelIdentifier, err)
	}
}

func aasRepoSuperpathsSetUp(t *testing.T) *aasRepoSuperpaths {
	s := &aasRepoSuperpaths{
		server:         serverFromEnvironment(t, aasRepositoryURLVariable),
		submodelServer: serverFromEnvironment(t, submodelRepositoryURLVariable),
	}

	s.submodelIdentifier = uniqueIdentifier("sm")
	manual := types.NewFile()
	manual.SetIDShort(new("manual"))
	manual.SetContentType(new("text/plain"))
	manual.SetValue(new("manual.txt"))

	s.submodel = types.NewSubmodel(s.submodelIdentifier)
	s.submodel.SetIDShort(new(aasRepoUniqueIDShort()))
	s.submodel.SetSubmodelElements([]types.ISubmodelElement{
		aasRepoIntProperty("speed", new("1")),
		aasRepoIntProperty("temperature", new("20")),
		manual,
		aasRepoEchoOperation(),
	})
	_, err := submodelrepository.PostSubmodel(t.Context(), s.submodelServer, s.submodel)
	aasRepoMust(t, err)
	t.Cleanup(func() { aasRepoDeleteSubmodelIfExists(t, s.submodelServer, s.submodelIdentifier) })

	s.aasIdentifier = uniqueIdentifier("aas")
	shell := aasRepoShell(s.aasIdentifier, nil, nil)
	shell.SetSubmodels([]types.IReference{aasRepoSubmodelReference(s.submodelIdentifier)})
	aasRepoPost(t, s.server, shell)
	return s
}

// valueOf reads the value directly from the Submodel Repository.
func (s *aasRepoSuperpaths) valueOf(t testing.TB, idShortPath string) (types.JsonValue, error) {
	return submodelrepository.GetSubmodelElementByPathValueOnly(
		t.Context(), s.submodelServer, s.submodelIdentifier, idShortPath, nil,
	)
}

func (s *aasRepoSuperpaths) assertValue(t testing.TB, idShortPath string, expected float64) {
	t.Helper()
	got, err := s.valueOf(t, idShortPath)
	aasRepoMust(t, err)
	aasRepoAssertEqual(t, expected, got)
}

func TestAasSuperpaths_ReadsGiveTheSameAsTheSubmodelRepository(t *testing.T) {
	s := aasRepoSuperpathsSetUp(t)
	ctx, a, sm, server, smServer := t.Context(), s.aasIdentifier, s.submodelIdentifier, s.server, s.submodelServer

	// The readings through the shell and directly from the Submodel
	// Repository.
	type reading struct {
		value any
		err   error
	}
	r := func(value any, err error) reading { return reading{value, err} }

	cases := []struct {
		name          string
		got, expected reading
	}{
		{"submodel",
			r(aasrepository.GetSubmodelByID(ctx, server, a, sm, nil)),
			r(submodelrepository.GetSubmodelByID(ctx, smServer, sm, nil))},
		{"metadata",
			r(aasrepository.GetSubmodelByIDMetadata(ctx, server, a, sm)),
			r(submodelrepository.GetSubmodelByIDMetadata(ctx, smServer, sm))},
		{"value",
			r(aasrepository.GetSubmodelByIDValueOnly(ctx, server, a, sm, nil)),
			r(submodelrepository.GetSubmodelByIDValueOnly(ctx, smServer, sm, nil))},
		{"reference",
			r(aasrepository.GetSubmodelByIDReference(ctx, server, a, sm)),
			r(submodelrepository.GetSubmodelByIDReference(ctx, smServer, sm))},
		{"paths",
			r(aasrepository.GetSubmodelByIDPath(ctx, server, a, sm, nil)),
			r(submodelrepository.GetSubmodelByIDPath(ctx, smServer, sm, nil))},
		{"elements",
			r(aasrepository.GetAllSubmodelElements(ctx, server, a, sm, nil)),
			r(submodelrepository.GetAllSubmodelElements(ctx, smServer, sm, nil))},
		{"values of the elements",
			r(aasrepository.GetAllSubmodelElementsValueOnly(ctx, server, a, sm, nil)),
			r(submodelrepository.GetAllSubmodelElementsValueOnly(ctx, smServer, sm, nil))},
		{"references of the elements",
			r(aasrepository.GetAllSubmodelElementsReference(ctx, server, a, sm, nil)),
			r(submodelrepository.GetAllSubmodelElementsReference(ctx, smServer, sm, nil))},
		{"paths of the elements",
			r(aasrepository.GetAllSubmodelElementsPath(ctx, server, a, sm, nil)),
			r(submodelrepository.GetAllSubmodelElementsPath(ctx, smServer, sm, nil))},
		{"element",
			r(aasrepository.GetSubmodelElementByPath(ctx, server, a, sm, "speed", nil)),
			r(submodelrepository.GetSubmodelElementByPath(ctx, smServer, sm, "speed", nil))},
		{"metadata of the element",
			r(aasrepository.GetSubmodelElementByPathMetadata(ctx, server, a, sm, "speed")),
			r(submodelrepository.GetSubmodelElementByPathMetadata(ctx, smServer, sm, "speed"))},
		{"value of the element",
			r(aasrepository.GetSubmodelElementByPathValueOnly(ctx, server, a, sm, "speed", nil)),
			r(submodelrepository.GetSubmodelElementByPathValueOnly(ctx, smServer, sm, "speed", nil))},
		{"reference of the element",
			r(aasrepository.GetSubmodelElementByPathReference(ctx, server, a, sm, "speed")),
			r(submodelrepository.GetSubmodelElementByPathReference(ctx, smServer, sm, "speed"))},
		{"path of the element",
			r(aasrepository.GetSubmodelElementByPathPath(ctx, server, a, sm, "speed", nil)),
			r(submodelrepository.GetSubmodelElementByPathPath(ctx, smServer, sm, "speed", nil))},
	}

	comparable := func(t testing.TB, value any) any {
		if instance, ok := value.(types.IClass); ok {
			return aasRepoJsonable(t, instance)
		}
		return value
	}

	for _, aCase := range cases {
		t.Run(aCase.name, func(t *testing.T) {
			aasRepoMust(t, aCase.got.err)
			aasRepoMust(t, aCase.expected.err)
			aasRepoAssertEqual(t, comparable(t, aCase.expected.value), comparable(t, aCase.got.value))
		})
	}
}

func TestAasSuperpaths_SubmodelNotReferredByTheShell(t *testing.T) {
	s := aasRepoSuperpathsSetUp(t)

	// NOTE (mristin):
	// The submodel exists in the repository, but the shell does not refer to
	// it, so it is not a submodel of the shell.
	other := types.NewSubmodel(uniqueIdentifier("sm"))
	_, err := submodelrepository.PostSubmodel(t.Context(), s.submodelServer, other)
	aasRepoMust(t, err)
	t.Cleanup(func() { aasRepoDeleteSubmodelIfExists(t, s.submodelServer, other.ID()) })

	_, err = aasrepository.GetSubmodelByID(t.Context(), s.server, s.aasIdentifier, other.ID(), nil)
	aasRepoAssertIs(t, err, client.ErrNotFound)
}

func TestAasSuperpaths_WritesOfTheElements(t *testing.T) {
	s := aasRepoSuperpathsSetUp(t)
	ctx, a, sm := t.Context(), s.aasIdentifier, s.submodelIdentifier

	aasRepoMust(t, aasrepository.PutSubmodelElementByPath(
		ctx, s.server, a, sm, "speed", aasRepoIntProperty("speed", new("2")),
	))
	s.assertValue(t, "speed", 2)

	aasRepoMust(t, aasrepository.PatchSubmodelElementValueByPath(
		ctx, s.server, a, sm, "speed", aasRepoIntProperty("speed", new("3")), nil,
	))
	s.assertValue(t, "speed", 3)

	aasRepoMust(t, aasrepository.PatchSubmodelElementValueByPathValueOnly(
		ctx, s.server, a, sm, "speed", aasRepoIntProperty("speed", new("4")), nil,
	))
	s.assertValue(t, "speed", 4)

	_, err := aasrepository.PostSubmodelElement(ctx, s.server, a, sm, aasRepoIntProperty("pressure", new("7")))
	aasRepoMust(t, err)
	s.assertValue(t, "pressure", 7)

	aasRepoMust(t, aasrepository.DeleteSubmodelElementByPath(ctx, s.server, a, sm, "pressure"))
	_, err = s.valueOf(t, "pressure")
	aasRepoAssertIs(t, err, client.ErrNotFound)
}

func TestAasSuperpaths_PostIntoACollection(t *testing.T) {
	s := aasRepoSuperpathsSetUp(t)
	ctx, a, sm := t.Context(), s.aasIdentifier, s.submodelIdentifier

	motor := types.NewSubmodelElementCollection()
	motor.SetIDShort(new("motor"))
	_, err := aasrepository.PostSubmodelElement(ctx, s.server, a, sm, motor)
	aasRepoMust(t, err)
	_, err = aasrepository.PostSubmodelElementByPath(
		ctx, s.server, a, sm, "motor", aasRepoIntProperty("rpm", new("900")),
	)
	aasRepoMust(t, err)
	s.assertValue(t, "motor.rpm", 900)
}

func TestAasSuperpaths_WritesOfTheSubmodel(t *testing.T) {
	s := aasRepoSuperpathsSetUp(t)
	ctx, a, sm := t.Context(), s.aasIdentifier, s.submodelIdentifier

	withSpeed := func(value string, idShort *string) *types.Submodel {
		submodel := types.NewSubmodel(sm)
		submodel.SetIDShort(idShort)
		submodel.SetSubmodelElements([]types.ISubmodelElement{aasRepoIntProperty("speed", &value)})
		return submodel
	}

	aasRepoMust(t, aasrepository.PutSubmodelByID(ctx, s.server, a, sm, withSpeed("8", s.submodel.IDShort())))
	s.assertValue(t, "speed", 8)

	aasRepoMust(t, aasrepository.PatchSubmodel(ctx, s.server, a, sm, withSpeed("9", s.submodel.IDShort())))
	s.assertValue(t, "speed", 9)

	aasRepoMust(t, aasrepository.PatchSubmodelByIDValueOnly(ctx, s.server, a, sm, withSpeed("10", nil)))
	s.assertValue(t, "speed", 10)

	metadata := types.NewSubmodelMetadata(sm)
	metadata.SetIDShort(s.submodel.IDShort())
	metadata.SetCategory(new("PARAMETER"))
	aasRepoMust(t, aasrepository.PatchSubmodelByIDMetadata(ctx, s.server, a, sm, metadata))

	got, err := submodelrepository.GetSubmodelByIDMetadata(ctx, s.submodelServer, sm)
	aasRepoMust(t, err)
	if got.Category() == nil || *got.Category() != "PARAMETER" {
		t.Fatalf("Expected the category PARAMETER, got %v", got.Category())
	}
}

func TestAasSuperpaths_DeleteTheSubmodel(t *testing.T) {
	s := aasRepoSuperpathsSetUp(t)
	aasRepoMust(t, aasrepository.DeleteSubmodelByID(t.Context(), s.server, s.aasIdentifier, s.submodelIdentifier))

	// NOTE (mristin):
	// Part 2 does not say whether deleting through the shell also removes
	// the reference of the shell, so we only check that the submodel is gone
	// from the shell.
	_, err := aasrepository.GetSubmodelByID(t.Context(), s.server, s.aasIdentifier, s.submodelIdentifier, nil)
	aasRepoAssertIs(t, err, client.ErrNotFound)
}

func (s *aasRepoSuperpaths) putManual(t testing.TB) {
	t.Helper()
	aasRepoMust(t, aasrepository.PutFileByPath(
		t.Context(), s.server, s.aasIdentifier, s.submodelIdentifier, "manual",
		bytes.NewReader([]byte("Read me.")),
		&aasrepository.PutFileByPathOptions{FileName: new("manual.txt"), ContentType: new("text/plain")},
	))
}

func TestAasSuperpaths_UploadAndDeleteTheAttachment(t *testing.T) {
	s := aasRepoSuperpathsSetUp(t)
	s.putManual(t)

	download, err := submodelrepository.GetFileByPath(t.Context(), s.submodelServer, s.submodelIdentifier, "manual")
	aasRepoMust(t, err)
	aasRepoAssertEqual(t, []byte("Read me."), aasRepoReadAll(t, download))

	aasRepoMust(t, aasrepository.DeleteFileByPath(
		t.Context(), s.server, s.aasIdentifier, s.submodelIdentifier, "manual",
	))
	_, err = submodelrepository.GetFileByPath(t.Context(), s.submodelServer, s.submodelIdentifier, "manual")
	aasRepoAssertIs(t, err, client.ErrNotFound)
}

func TestAasSuperpaths_DownloadTheAttachment(t *testing.T) {
	s := aasRepoSuperpathsSetUp(t)
	s.putManual(t)

	download, err := aasrepository.GetFileByPath(
		t.Context(), s.server, s.aasIdentifier, s.submodelIdentifier, "manual",
	)
	aasRepoMust(t, err)
	aasRepoAssertEqual(t, []byte("Read me."), aasRepoReadAll(t, download))
}

func TestAasSuperpaths_MetadataOfTheElements(t *testing.T) {
	s := aasRepoSuperpathsSetUp(t)
	_, err := aasrepository.GetAllSubmodelElementsMetadata(
		t.Context(), s.server, s.aasIdentifier, s.submodelIdentifier, nil,
	)
	aasRepoMust(t, err)
}

func TestAasSuperpaths_PatchTheMetadataOfAnElement(t *testing.T) {
	s := aasRepoSuperpathsSetUp(t)
	metadata := types.NewPropertyMetadata(types.DataTypeDefXSDInt)
	metadata.SetIDShort(new("speed"))
	metadata.SetCategory(new("PARAMETER"))
	aasRepoMust(t, aasrepository.PatchSubmodelElementValueByPathMetadata(
		t.Context(), s.server, s.aasIdentifier, s.submodelIdentifier, "speed", metadata,
	))

	speed, err := submodelrepository.GetSubmodelElementByPath(
		t.Context(), s.submodelServer, s.submodelIdentifier, "speed", nil,
	)
	aasRepoMust(t, err)
	if speed.Category() == nil || *speed.Category() != "PARAMETER" {
		t.Fatalf("Expected the category PARAMETER, got %v", speed.Category())
	}
}

func TestAasSuperpaths_Invoke(t *testing.T) {
	s := aasRepoSuperpathsSetUp(t)
	ctx, a, sm := t.Context(), s.aasIdentifier, s.submodelIdentifier

	request := types.NewOperationRequest()
	request.SetInputArguments([]types.IOperationVariable{
		types.NewOperationVariable(aasRepoIntProperty("count", new("5"))),
	})
	request.SetClientTimeoutDuration(new("PT10S"))
	result, err := aasrepository.InvokeOperation(ctx, s.server, a, sm, "echo", request)
	aasRepoMust(t, err)
	aasRepoAssertEqual(t, types.ExecutionStateCompleted, result.ExecutionState())
	values := []string{}
	for _, variable := range result.OutputArguments() {
		if property, ok := variable.Value().(types.IProperty); ok && property.Value() != nil {
			values = append(values, *property.Value())
		}
	}
	aasRepoAssertEqual(t, []string{"5"}, values)

	requestValueOnly := types.NewOperationRequestValueOnly()
	requestValueOnly.SetInputArguments(types.JsonObject{"count": float64(6)})
	requestValueOnly.SetClientTimeoutDuration(new("PT10S"))
	resultValueOnly, err := aasrepository.InvokeOperationValueOnly(ctx, s.server, a, sm, "echo", requestValueOnly)
	aasRepoMust(t, err)
	aasRepoAssertEqual(t, types.JsonObject{"countOut": float64(6)}, resultValueOnly.OutputArguments())
}

// aasRepoIsFinished tells whether the execution state is final.
func aasRepoIsFinished(state types.ExecutionState) bool {
	return state != types.ExecutionStateInitiated && state != types.ExecutionStateRunning
}

func (s *aasRepoSuperpaths) wait(t testing.TB, handleID string) types.IBaseOperationResult {
	t.Helper()
	deadline := time.Now().Add(aasRepoDeadline)
	for {
		status, err := aasrepository.GetOperationAsyncStatus(
			t.Context(), s.server, s.aasIdentifier, s.submodelIdentifier, "echo", handleID,
		)
		aasRepoMust(t, err)
		if aasRepoIsFinished(status.ExecutionState()) {
			return status
		}
		if time.Now().After(deadline) {
			t.Fatal("The invocation did not finish in time")
		}
		time.Sleep(200 * time.Millisecond)
	}
}

func TestAasSuperpaths_InvokeAsync(t *testing.T) {
	s := aasRepoSuperpathsSetUp(t)
	ctx, a, sm := t.Context(), s.aasIdentifier, s.submodelIdentifier

	request := types.NewOperationRequestAsync("PT10S")
	request.SetInputArguments([]types.IOperationVariable{
		types.NewOperationVariable(aasRepoIntProperty("count", new("5"))),
	})
	handle, err := aasrepository.InvokeOperationAsync(ctx, s.server, a, sm, "echo", request)
	aasRepoMust(t, err)
	status := s.wait(t, handle.HandleID())
	aasRepoAssertEqual(t, types.ExecutionStateCompleted, status.ExecutionState())

	result, err := aasrepository.GetOperationAsyncResult(ctx, s.server, a, sm, "echo", handle.HandleID())
	aasRepoMust(t, err)
	aasRepoAssertEqual(t, types.ExecutionStateCompleted, result.ExecutionState())

	resultValueOnly, err := aasrepository.GetOperationAsyncResultValueOnly(
		ctx, s.server, a, sm, "echo", handle.HandleID(),
	)
	aasRepoMust(t, err)
	aasRepoAssertEqual(t, types.JsonObject{"countOut": float64(5)}, resultValueOnly.OutputArguments())

	requestValueOnly := types.NewOperationRequestAsyncValueOnly("PT10S")
	requestValueOnly.SetInputArguments(types.JsonObject{"count": float64(7)})
	handleValueOnly, err := aasrepository.InvokeOperationAsyncValueOnly(
		ctx, s.server, a, sm, "echo", requestValueOnly,
	)
	aasRepoMust(t, err)
	s.wait(t, handleValueOnly.HandleID())
	resultValueOnly, err = aasrepository.GetOperationAsyncResultValueOnly(
		ctx, s.server, a, sm, "echo", handleValueOnly.HandleID(),
	)
	aasRepoMust(t, err)
	aasRepoAssertEqual(t, types.JsonObject{"countOut": float64(7)}, resultValueOnly.OutputArguments())
}
