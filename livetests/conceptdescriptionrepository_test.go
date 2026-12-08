// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package livetests

// The Concept Description Repository API against a live server, as
// test_concept_description_repository.py of aas-client3.2-python.

import (
	"context"
	"errors"
	"net/http"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	"github.com/eclipse-aascw/aas-client3.2-golang/conceptdescriptionrepository"
	aascommon "github.com/eclipse-aascw/aas-core3.2-golang/common"
	"github.com/eclipse-aascw/aas-core3.2-golang/jsonization"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

// cdRepoUniqueIDShort generates an ID-short which no other test uses.
func cdRepoUniqueIDShort() string {
	// NOTE (mristin):
	// An ID-short must start with a letter, and contain only letters, digits
	// and underscores.
	return "cd_" + strings.ReplaceAll(newUUID(), "-", "")
}

func cdRepoReference(value string) types.IReference {
	return types.NewReference(
		types.ReferenceTypesExternalReference,
		[]types.IKey{types.NewKey(types.KeyTypesGlobalReference, value)},
	)
}

func cdRepoIEC61360(dataSpecification types.IReference) types.IEmbeddedDataSpecification {
	content := types.NewDataSpecificationIEC61360(
		[]types.ILangStringPreferredNameTypeIEC61360{
			types.NewLangStringPreferredNameTypeIEC61360("en", "Rotation speed"),
		},
	)
	content.SetDefinition([]types.ILangStringDefinitionTypeIEC61360{
		types.NewLangStringDefinitionTypeIEC61360("en", "Speed of the rotation of the shaft"),
	})
	return types.NewEmbeddedDataSpecification(dataSpecification, content)
}

// cdRepoConceptDescription makes a concept description; the optional
// arguments are left out if nil or "".
func cdRepoConceptDescription(
	cdIdentifier string,
	idShort *string,
	isCaseOf []types.IReference,
	dataSpecification types.IReference,
	updatedAt string,
) types.IConceptDescription {
	result := types.NewConceptDescription(cdIdentifier)
	result.SetIDShort(idShort)
	result.SetIsCaseOf(isCaseOf)
	if dataSpecification != nil {
		result.SetEmbeddedDataSpecifications(
			[]types.IEmbeddedDataSpecification{cdRepoIEC61360(dataSpecification)},
		)
	}
	if updatedAt != "" {
		administration := types.NewAdministrativeInformation()
		administration.SetCreatedAt(new("2026-01-01T00:00:00Z"))
		administration.SetUpdatedAt(&updatedAt)
		result.SetAdministration(administration)
	}
	return result
}

// cdRepoServer connects to the Concept Description Repository.
func cdRepoServer(t *testing.T) client.Server {
	t.Helper()
	return serverFromEnvironment(t, conceptDescriptionRepositoryURLVariable)
}

// cdRepoPost creates the concept description, and deletes it after the test.
func cdRepoPost(
	t *testing.T, server client.Server, conceptDescription types.IConceptDescription,
) types.IConceptDescription {
	t.Helper()
	created, err := conceptdescriptionrepository.PostConceptDescription(
		t.Context(), server, conceptDescription,
	)
	if err != nil {
		t.Fatal(err)
	}
	cdRepoDeleteAfter(t, server, conceptDescription.ID())
	return created
}

// cdRepoDeleteAfter deletes the concept description after the test, if it
// still exists.
func cdRepoDeleteAfter(t *testing.T, server client.Server, cdIdentifier string) {
	t.Cleanup(func() {
		// t.Context() is already canceled when the cleanups run.
		err := conceptdescriptionrepository.DeleteConceptDescriptionByID(
			context.Background(), server, cdIdentifier,
		)
		if err != nil && !errors.Is(err, client.ErrNotFound) {
			t.Error(err)
		}
	})
}

func cdRepoJsonable(t *testing.T, instance types.IClass) map[string]any {
	t.Helper()
	jsonable, err := jsonization.ToJsonable(instance)
	if err != nil {
		t.Fatal(err)
	}
	return jsonable
}

func cdRepoIDs(page types.IGetConceptDescriptionsResult) []string {
	var result []string
	for _, conceptDescription := range page.Result() {
		result = append(result, conceptDescription.ID())
	}
	return result
}

func cdRepoUTC(year int, month time.Month) *time.Time {
	return new(time.Date(year, month, 1, 0, 0, 0, 0, time.UTC))
}

func TestConceptDescriptionRepository_RoundTrip(t *testing.T) {
	server := cdRepoServer(t)
	cdIdentifier := uniqueIdentifier("cd")
	conceptDescription := cdRepoConceptDescription(
		cdIdentifier,
		new(cdRepoUniqueIDShort()),
		[]types.IReference{cdRepoReference("0173-1#02-AAO677#002")},
		cdRepoReference(
			"https://admin-shell.io/DataSpecificationTemplates/DataSpecificationIec61360/3",
		),
		"",
	)

	cdRepoPost(t, server, conceptDescription)

	got, err := conceptdescriptionrepository.GetConceptDescriptionByID(t.Context(), server, cdIdentifier)
	if err != nil {
		t.Fatal(err)
	}
	if want, got := cdRepoJsonable(t, conceptDescription), cdRepoJsonable(t, got); !reflect.DeepEqual(want, got) {
		t.Fatalf("Expected %v, got %v", want, got)
	}
}

func TestConceptDescriptionRepository_PutCreatesAndThenUpdates(t *testing.T) {
	server := cdRepoServer(t)
	cdIdentifier := uniqueIdentifier("cd")
	cdRepoDeleteAfter(t, server, cdIdentifier)

	recording, recorder := recordStatuses(server)

	err := conceptdescriptionrepository.PutConceptDescriptionByID(
		t.Context(), recording, cdIdentifier,
		cdRepoConceptDescription(cdIdentifier, nil, nil, nil, ""),
	)
	if err != nil {
		t.Fatal(err)
	}
	if got := recorder.lastStatus(); got != http.StatusCreated {
		t.Fatalf("Expected 201 on creating, got %d", got)
	}

	updated := cdRepoConceptDescription(cdIdentifier, new(cdRepoUniqueIDShort()), nil, nil, "")
	err = conceptdescriptionrepository.PutConceptDescriptionByID(t.Context(), recording, cdIdentifier, updated)
	if err != nil {
		t.Fatal(err)
	}
	if got := recorder.lastStatus(); got != http.StatusNoContent {
		t.Fatalf("Expected 204 on updating, got %d", got)
	}

	got, err := conceptdescriptionrepository.GetConceptDescriptionByID(t.Context(), server, cdIdentifier)
	if err != nil {
		t.Fatal(err)
	}
	if got.IDShort() == nil || *got.IDShort() != *updated.IDShort() {
		t.Fatalf("Expected the ID-short %q, got %v", *updated.IDShort(), got.IDShort())
	}
}

func TestConceptDescriptionRepository_PostExistingConflicts(t *testing.T) {
	server := cdRepoServer(t)
	cdIdentifier := uniqueIdentifier("cd")
	cdRepoPost(t, server, cdRepoConceptDescription(cdIdentifier, nil, nil, nil, ""))

	_, err := conceptdescriptionrepository.PostConceptDescription(
		t.Context(), server, cdRepoConceptDescription(cdIdentifier, nil, nil, nil, ""),
	)
	if !errors.Is(err, client.ErrConflict) {
		t.Fatalf("Expected a conflict, got %v", err)
	}
}

func TestConceptDescriptionRepository_Delete(t *testing.T) {
	server := cdRepoServer(t)
	cdIdentifier := uniqueIdentifier("cd")
	_, err := conceptdescriptionrepository.PostConceptDescription(
		t.Context(), server, cdRepoConceptDescription(cdIdentifier, nil, nil, nil, ""),
	)
	if err != nil {
		t.Fatal(err)
	}

	if err := conceptdescriptionrepository.DeleteConceptDescriptionByID(t.Context(), server, cdIdentifier); err != nil {
		t.Fatal(err)
	}

	_, err = conceptdescriptionrepository.GetConceptDescriptionByID(t.Context(), server, cdIdentifier)
	if !errors.Is(err, client.ErrNotFound) {
		t.Fatalf("Expected not found, got %v", err)
	}
}

func TestConceptDescriptionRepository_MissingIsNotFoundWithAResult(t *testing.T) {
	server := cdRepoServer(t)
	cdIdentifier := uniqueIdentifier("cd")

	_, err := conceptdescriptionrepository.GetConceptDescriptionByID(t.Context(), server, cdIdentifier)
	if !errors.Is(err, client.ErrNotFound) {
		t.Fatalf("Expected not found, got %v", err)
	}

	// NOTE (mristin):
	// The specification defines the body of the error responses as a Result.
	var httpError *client.HTTPError
	if !errors.As(err, &httpError) || httpError.Result == nil {
		t.Fatalf("Expected a Result in the body, but got: %v", err)
	}

	err = conceptdescriptionrepository.DeleteConceptDescriptionByID(t.Context(), server, cdIdentifier)
	if !errors.Is(err, client.ErrNotFound) {
		t.Fatalf("Expected not found, got %v", err)
	}
}

func TestConceptDescriptionRepository_PaginationWithIDShort(t *testing.T) {
	server := cdRepoServer(t)
	idShort := cdRepoUniqueIDShort()
	var cdIdentifiers []string
	for range 3 {
		cdIdentifier := uniqueIdentifier("cd")
		cdIdentifiers = append(cdIdentifiers, cdIdentifier)
		cdRepoPost(t, server, cdRepoConceptDescription(cdIdentifier, &idShort, nil, nil, ""))
	}
	slices.Sort(cdIdentifiers)

	var got []string
	pages := client.All(func(cursor *string) (types.IGetConceptDescriptionsResult, error) {
		return conceptdescriptionrepository.GetAllConceptDescriptions(
			t.Context(), server,
			&conceptdescriptionrepository.GetAllConceptDescriptionsOptions{
				IDShort: &idShort, Limit: new(1), Cursor: cursor,
			},
		)
	})
	for conceptDescription, err := range pages {
		if err != nil {
			t.Fatal(err)
		}
		got = append(got, conceptDescription.ID())
	}
	slices.Sort(got)

	if !slices.Equal(cdIdentifiers, got) {
		t.Fatalf("Expected %v, got %v", cdIdentifiers, got)
	}
}

func TestConceptDescriptionRepository_FilterByIsCaseOf(t *testing.T) {
	server := cdRepoServer(t)
	isCaseOf := cdRepoReference("urn:example:case:" + newUUID())
	cdIdentifier := uniqueIdentifier("cd")
	cdRepoPost(t, server, cdRepoConceptDescription(
		cdIdentifier, nil,
		[]types.IReference{cdRepoReference("urn:example:case:other"), isCaseOf},
		nil, "",
	))
	cdRepoPost(t, server, cdRepoConceptDescription(uniqueIdentifier("cd"), nil, nil, nil, ""))

	page, err := conceptdescriptionrepository.GetAllConceptDescriptions(
		t.Context(), server,
		&conceptdescriptionrepository.GetAllConceptDescriptionsOptions{IsCaseOf: isCaseOf},
	)
	if err != nil {
		t.Fatal(err)
	}
	if got := cdRepoIDs(page); !slices.Equal([]string{cdIdentifier}, got) {
		t.Fatalf("Expected [%s], got %v", cdIdentifier, got)
	}
}

func TestConceptDescriptionRepository_FilterByDataSpecificationRef(t *testing.T) {
	server := cdRepoServer(t)
	dataSpecification := cdRepoReference("urn:example:data-specification:" + newUUID())
	cdIdentifier := uniqueIdentifier("cd")
	cdRepoPost(t, server, cdRepoConceptDescription(cdIdentifier, nil, nil, dataSpecification, ""))
	cdRepoPost(t, server, cdRepoConceptDescription(uniqueIdentifier("cd"), nil, nil, nil, ""))

	page, err := conceptdescriptionrepository.GetAllConceptDescriptions(
		t.Context(), server,
		&conceptdescriptionrepository.GetAllConceptDescriptionsOptions{
			DataSpecificationRef: dataSpecification,
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	if got := cdRepoIDs(page); !slices.Equal([]string{cdIdentifier}, got) {
		t.Fatalf("Expected [%s], got %v", cdIdentifier, got)
	}
}

func TestConceptDescriptionRepository_FiltersAreCombinedWithAnd(t *testing.T) {
	server := cdRepoServer(t)
	idShort := cdRepoUniqueIDShort()
	isCaseOf := cdRepoReference("urn:example:case:" + newUUID())
	both := uniqueIdentifier("cd")
	cdRepoPost(t, server, cdRepoConceptDescription(both, &idShort, []types.IReference{isCaseOf}, nil, ""))
	cdRepoPost(t, server, cdRepoConceptDescription(uniqueIdentifier("cd"), &idShort, nil, nil, ""))
	cdRepoPost(t, server, cdRepoConceptDescription(
		uniqueIdentifier("cd"), nil, []types.IReference{isCaseOf}, nil, "",
	))

	page, err := conceptdescriptionrepository.GetAllConceptDescriptions(
		t.Context(), server,
		&conceptdescriptionrepository.GetAllConceptDescriptionsOptions{
			IDShort: &idShort, IsCaseOf: isCaseOf,
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	if got := cdRepoIDs(page); !slices.Equal([]string{both}, got) {
		t.Fatalf("Expected [%s], got %v", both, got)
	}
}

func TestConceptDescriptionRepository_FilterByCreatedFrom(t *testing.T) {
	server := cdRepoServer(t)
	sinceVersion(t, 3, 2, "The filter createdFrom of the concept descriptions")

	// NOTE (mristin):
	// As for the shells, we set createdAt in the past, so that the filters with
	// the dates far in the past and in the future give the same results whether
	// the server filters by the administrative information or by the time when
	// it stored the concept description.
	idShort := cdRepoUniqueIDShort()
	cdIdentifier := uniqueIdentifier("cd")
	cdRepoPost(t, server, cdRepoConceptDescription(cdIdentifier, &idShort, nil, nil, "2026-01-01T00:00:00Z"))

	past, err := conceptdescriptionrepository.GetAllConceptDescriptions(
		t.Context(), server,
		&conceptdescriptionrepository.GetAllConceptDescriptionsOptions{
			IDShort: &idShort, CreatedFrom: cdRepoUTC(2000, 1),
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	if got := cdRepoIDs(past); !slices.Equal([]string{cdIdentifier}, got) {
		t.Fatalf("Expected [%s], got %v", cdIdentifier, got)
	}

	future, err := conceptdescriptionrepository.GetAllConceptDescriptions(
		t.Context(), server,
		&conceptdescriptionrepository.GetAllConceptDescriptionsOptions{
			IDShort: &idShort, CreatedFrom: cdRepoUTC(2100, 1),
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	if got := cdRepoIDs(future); len(got) != 0 {
		t.Fatalf("Expected none, got %v", got)
	}
}

func TestConceptDescriptionSigned_Signed(t *testing.T) {
	cdRepoServer(t)
	sinceVersion(t, 3, 2, "$signed of the concept descriptions")

	// NOTE (mristin):
	// GetConceptDescriptionByIdSigned belongs to the signature profile
	// (SSP-003) of the Concept Description Repository. BaSyx Go v1.1.5
	// implements only the profiles SSP-001 and SSP-002, as its description
	// states, and serves no route for $signed. This is a choice of a profile,
	// not a bug, so we skip the test instead of expecting it to fail.
	t.Skip("BaSyx Go v1.1.5 does not implement the signature profile SSP-003")
}

// NOTE (mristin):
// As for the shells: createdAt and updatedAt are the data of the users, which
// the server does not set, so the concept descriptions without them are not
// listed (see https://github.com/eclipse-basyx/basyx-go-components/issues/821).
// We set them to the dates in the past.
//
// Unlike the other repositories, GetAllConceptDescriptionsRecentChanges has no
// filter by the ID-short, so the listings may contain the concept descriptions
// of other tests. We therefore only look at the concept descriptions which
// the test created.

// cdRepoRecentChanges sets up a test of $recent-changes, and gives the server
// and the set of the identifiers which the test created.
func cdRepoRecentChanges(t *testing.T) (client.Server, map[string]bool) {
	t.Helper()
	server := cdRepoServer(t)
	sinceVersion(t, 3, 2, "$recent-changes of the concept descriptions")
	return server, map[string]bool{}
}

func cdRepoPostWithDates(
	t *testing.T, server client.Server, ours map[string]bool, updatedAt string,
) string {
	t.Helper()
	cdIdentifier := uniqueIdentifier("cd")
	cdRepoPost(t, server, cdRepoConceptDescription(cdIdentifier, nil, nil, nil, updatedAt))
	ours[cdIdentifier] = true
	return cdIdentifier
}

// cdRepoChangedIDs lists the identifiers of the recent changes among ours,
// sorted.
func cdRepoChangedIDs(
	t *testing.T,
	server client.Server,
	ours map[string]bool,
	options conceptdescriptionrepository.GetAllConceptDescriptionsRecentChangesOptions,
) []string {
	t.Helper()
	result := []string{}
	pages := client.All(func(cursor *string) (types.IGetAllConceptDescriptionsRecentChangesResult, error) {
		options.Cursor = cursor
		return conceptdescriptionrepository.GetAllConceptDescriptionsRecentChanges(t.Context(), server, &options)
	})
	for change, err := range pages {
		if err != nil {
			t.Fatal(err)
		}
		if ours[change.ID()] {
			result = append(result, change.ID())
		}
	}
	slices.Sort(result)
	return result
}

func TestConceptDescriptionRecentChanges_FilterByDates(t *testing.T) {
	server, ours := cdRepoRecentChanges(t)
	unchanged := cdRepoPostWithDates(t, server, ours, "2026-01-01T00:00:00Z")
	updated := cdRepoPostWithDates(t, server, ours, "2026-06-01T00:00:00Z")

	type options = conceptdescriptionrepository.GetAllConceptDescriptionsRecentChangesOptions
	all := []string{unchanged, updated}
	slices.Sort(all)
	for _, tc := range []struct {
		name    string
		options options
		want    []string
	}{
		{"created from 2000", options{CreatedFrom: cdRepoUTC(2000, 1)}, all},
		{"created from 2100", options{CreatedFrom: cdRepoUTC(2100, 1)}, []string{}},
		{"updated from 2026-03", options{UpdatedFrom: cdRepoUTC(2026, 3)}, []string{updated}},
		{
			"created from 2100 or updated from 2026-03",
			options{CreatedFrom: cdRepoUTC(2100, 1), UpdatedFrom: cdRepoUTC(2026, 3)},
			[]string{updated},
		},
	} {
		if got := cdRepoChangedIDs(t, server, ours, tc.options); !slices.Equal(tc.want, got) {
			t.Errorf("%s: expected %v, got %v", tc.name, tc.want, got)
		}
	}
}

func TestConceptDescriptionRecentChanges_Pagination(t *testing.T) {
	server, ours := cdRepoRecentChanges(t)
	var cdIdentifiers []string
	for range 3 {
		cdIdentifiers = append(cdIdentifiers, cdRepoPostWithDates(t, server, ours, "2026-01-01T00:00:00Z"))
	}
	slices.Sort(cdIdentifiers)

	got := cdRepoChangedIDs(t, server, ours,
		conceptdescriptionrepository.GetAllConceptDescriptionsRecentChangesOptions{
			CreatedFrom: cdRepoUTC(2000, 1), Limit: new(1),
		},
	)
	if !slices.Equal(cdIdentifiers, got) {
		t.Fatalf("Expected %v, got %v", cdIdentifiers, got)
	}
}

// cdRepoQueryCase sets up a test of the queries: the server, the ID-short of
// the matching concept descriptions, and the condition which matches them.
func cdRepoQueryCase(t *testing.T) (client.Server, string, *types.LogicalExpression) {
	t.Helper()
	server := cdRepoServer(t)
	idShort := cdRepoUniqueIDShort()
	condition := types.NewLogicalExpressionFromEqualComparison(types.NewEqualComparison(
		aascommon.Tuple2[*types.Value, *types.Value]{
			Item1: types.NewValueFromFieldOperand(types.NewFieldOperand("$cd#idShort")),
			Item2: types.NewValueFromStringLiteral(types.NewStringLiteral(idShort)),
		},
	))
	return server, idShort, condition
}

func cdRepoPostMatching(t *testing.T, server client.Server, idShort string) types.IConceptDescription {
	t.Helper()
	conceptDescription := cdRepoConceptDescription(uniqueIdentifier("cd"), &idShort, nil, nil, "")
	cdRepoPost(t, server, conceptDescription)
	return conceptDescription
}

func cdRepoIDsQuery(condition *types.LogicalExpression) *types.Query {
	query := types.NewQuery(condition)
	query.SetSelect(new(types.QuerySelectID))
	return query
}

func TestConceptDescriptionQuery_QueryByIDShort(t *testing.T) {
	server, idShort, condition := cdRepoQueryCase(t)
	conceptDescription := cdRepoPostMatching(t, server, idShort)
	cdRepoPostMatching(t, server, cdRepoUniqueIDShort())

	page, err := conceptdescriptionrepository.QueryConceptDescriptions(
		t.Context(), server, types.NewQuery(condition), nil,
	)
	if err != nil {
		t.Fatal(err)
	}
	want := []map[string]any{cdRepoJsonable(t, conceptDescription)}
	var got []map[string]any
	for _, aConceptDescription := range page.Result() {
		got = append(got, cdRepoJsonable(t, aConceptDescription))
	}
	if !reflect.DeepEqual(want, got) {
		t.Fatalf("Expected %v, got %v", want, got)
	}
}

func TestConceptDescriptionQuery_QueryIDs(t *testing.T) {
	server, idShort, condition := cdRepoQueryCase(t)
	var cdIdentifiers []string
	for range 2 {
		cdIdentifiers = append(cdIdentifiers, cdRepoPostMatching(t, server, idShort).ID())
	}
	slices.Sort(cdIdentifiers)

	page, err := conceptdescriptionrepository.QueryConceptDescriptionIDs(
		t.Context(), server, cdRepoIDsQuery(condition), nil,
	)
	if err != nil {
		t.Fatal(err)
	}
	got := slices.Sorted(slices.Values(page.Result()))
	if !slices.Equal(cdIdentifiers, got) {
		t.Fatalf("Expected %v, got %v", cdIdentifiers, got)
	}
}

func TestConceptDescriptionQuery_Pagination(t *testing.T) {
	server, idShort, condition := cdRepoQueryCase(t)
	var cdIdentifiers []string
	for range 3 {
		cdIdentifiers = append(cdIdentifiers, cdRepoPostMatching(t, server, idShort).ID())
	}
	slices.Sort(cdIdentifiers)

	query := types.NewQuery(condition)
	var got []string
	pages := client.All(func(cursor *string) (types.IGetConceptDescriptionsResult, error) {
		return conceptdescriptionrepository.QueryConceptDescriptions(
			t.Context(), server, query,
			&conceptdescriptionrepository.QueryConceptDescriptionsOptions{Limit: new(1), Cursor: cursor},
		)
	})
	for conceptDescription, err := range pages {
		if err != nil {
			t.Fatal(err)
		}
		got = append(got, conceptDescription.ID())
	}
	slices.Sort(got)
	if !slices.Equal(cdIdentifiers, got) {
		t.Fatalf("Expected %v, got %v", cdIdentifiers, got)
	}

	idsQuery := cdRepoIDsQuery(condition)
	var gotIDs []string
	idPages := client.All(func(cursor *string) (*client.IDsResult, error) {
		return conceptdescriptionrepository.QueryConceptDescriptionIDs(
			t.Context(), server, idsQuery,
			&conceptdescriptionrepository.QueryConceptDescriptionIDsOptions{Limit: new(1), Cursor: cursor},
		)
	})
	for identifier, err := range idPages {
		if err != nil {
			t.Fatal(err)
		}
		gotIDs = append(gotIDs, identifier)
	}
	slices.Sort(gotIDs)
	if !slices.Equal(cdIdentifiers, gotIDs) {
		t.Fatalf("Expected %v, got %v", cdIdentifiers, gotIDs)
	}
}
