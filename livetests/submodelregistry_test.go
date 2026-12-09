// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package livetests

// The Submodel Registry API against a live server, as
// test_submodel_registry.py of aas-client3.2-python. The helpers shared with
// the AAS Registry, such as aasRegAssertSame, are in aasregistry_test.go.

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"testing"
	"time"

	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	"github.com/eclipse-aascw/aas-client3.2-golang/submodelregistry"
	aascommon "github.com/eclipse-aascw/aas-core3.2-golang/common"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

// smRegCase is the Submodel Registry under test, with the identifiers of
// the descriptors which the test registered.
type smRegCase struct {
	t      *testing.T
	ctx    context.Context
	server client.Server
	ours   map[string]bool
}

func smRegSetUp(t *testing.T) *smRegCase {
	t.Helper()
	return &smRegCase{
		t:      t,
		ctx:    t.Context(),
		server: serverFromEnvironment(t, submodelRegistryURLVariable),
		ours:   map[string]bool{},
	}
}

// deleteAfter de-registers the descriptor after the test, if it still exists.
func (c *smRegCase) deleteAfter(submodelIdentifier string) {
	c.t.Cleanup(func() {
		// The context of the test is canceled before the cleanups run.
		err := submodelregistry.DeleteSubmodelDescriptorByID(context.Background(), c.server, submodelIdentifier)
		if err != nil && !errors.Is(err, client.ErrNotFound) {
			c.t.Errorf("De-registering %s: %v", submodelIdentifier, err)
		}
	})
}

// post registers descriptor, and de-registers it after the test.
func (c *smRegCase) post(descriptor types.ISubmodelDescriptor) types.ISubmodelDescriptor {
	c.t.Helper()
	created, err := submodelregistry.PostSubmodelDescriptor(c.ctx, c.server, descriptor)
	if err != nil {
		c.t.Fatal(err)
	}
	c.ours[descriptor.ID()] = true
	c.deleteAfter(descriptor.ID())
	return created
}

func (c *smRegCase) get(submodelIdentifier string) types.ISubmodelDescriptor {
	c.t.Helper()
	got, err := submodelregistry.GetSubmodelDescriptorByID(c.ctx, c.server, submodelIdentifier)
	if err != nil {
		c.t.Fatal(err)
	}
	return got
}

func (c *smRegCase) exists(submodelIdentifier string) bool {
	c.t.Helper()
	_, err := submodelregistry.GetSubmodelDescriptorByID(c.ctx, c.server, submodelIdentifier)
	if errors.Is(err, client.ErrNotFound) {
		return false
	}
	if err != nil {
		c.t.Fatal(err)
	}
	return true
}

// listOurs lists all the descriptors page by page, and gives the identifiers
// of those which the test registered.
func (c *smRegCase) listOurs(options submodelregistry.GetAllSubmodelDescriptorsOptions) []string {
	c.t.Helper()
	result := []string{}
	for _, id := range aasRegIDs(c.t, followCursors(func(cursor *string) (types.IGetSubmodelDescriptorsResult, error) {
		options.Cursor = cursor
		return submodelregistry.GetAllSubmodelDescriptors(c.ctx, c.server, &options)
	})) {
		if c.ours[id] {
			result = append(result, id)
		}
	}
	return result
}

func TestSubmodelRegistryDescriptors_RoundTrip(t *testing.T) {
	c := smRegSetUp(t)
	submodelIdentifier := uniqueIdentifier("sm")
	descriptor := submodelDescriptor(submodelIdentifier, new(uniqueIDShort("desc")))
	descriptor.SetSemanticID(types.NewReference(
		types.ReferenceTypesExternalReference,
		[]types.IKey{types.NewKey(
			types.KeyTypesGlobalReference,
			"https://admin-shell.io/idta/nameplate/3/0/Nameplate",
		)},
	))

	aasRegAssertSame(t, descriptor, c.post(descriptor))
	aasRegAssertSame(t, descriptor, c.get(submodelIdentifier))
}

func TestSubmodelRegistryDescriptors_PutCreatesAndThenReplaces(t *testing.T) {
	c := smRegSetUp(t)
	submodelIdentifier := uniqueIdentifier("sm")
	c.deleteAfter(submodelIdentifier)

	server, recorder := recordStatuses(c.server)
	err := submodelregistry.PutSubmodelDescriptorByID(
		c.ctx, server, submodelIdentifier, submodelDescriptor(submodelIdentifier, nil),
	)
	if err != nil {
		t.Fatal(err)
	}
	if recorder.lastStatus() != http.StatusCreated {
		t.Fatalf("Expected 201, got %d", recorder.lastStatus())
	}

	err = submodelregistry.PutSubmodelDescriptorByID(
		c.ctx, server, submodelIdentifier, submodelDescriptor(submodelIdentifier, new("replaced")),
	)
	if err != nil {
		t.Fatal(err)
	}
	if recorder.lastStatus() != http.StatusNoContent {
		t.Fatalf("Expected 204, got %d", recorder.lastStatus())
	}

	if got := c.get(submodelIdentifier).IDShort(); got == nil || *got != "replaced" {
		t.Fatalf("Expected the ID-short replaced, got %v", got)
	}
}

func TestSubmodelRegistryDescriptors_PostExistingConflicts(t *testing.T) {
	c := smRegSetUp(t)
	submodelIdentifier := uniqueIdentifier("sm")
	c.post(submodelDescriptor(submodelIdentifier, nil))

	_, err := submodelregistry.PostSubmodelDescriptor(c.ctx, c.server, submodelDescriptor(submodelIdentifier, nil))
	if !errors.Is(err, client.ErrConflict) {
		t.Fatalf("Expected a conflict, got %v", err)
	}
}

func TestSubmodelRegistryDescriptors_Delete(t *testing.T) {
	c := smRegSetUp(t)
	submodelIdentifier := uniqueIdentifier("sm")
	c.post(submodelDescriptor(submodelIdentifier, nil))

	if err := submodelregistry.DeleteSubmodelDescriptorByID(c.ctx, c.server, submodelIdentifier); err != nil {
		t.Fatal(err)
	}
	if c.exists(submodelIdentifier) {
		t.Fatal("Expected the descriptor to be gone")
	}
}

func TestSubmodelRegistryDescriptors_MissingIsNotFoundWithAResult(t *testing.T) {
	c := smRegSetUp(t)
	_, err := submodelregistry.GetSubmodelDescriptorByID(c.ctx, c.server, uniqueIdentifier("sm"))
	if !errors.Is(err, client.ErrNotFound) {
		t.Fatalf("Expected not found, got %v", err)
	}
	aasRegAssertResult(t, err)
}

func TestSubmodelRegistryDescriptors_Pagination(t *testing.T) {
	c := smRegSetUp(t)
	// NOTE (mristin):
	// The listing has no filter except the times, so it may contain
	// the descriptors of other tests; we only look at ours.
	var submodelIdentifiers []string
	for range 3 {
		submodelIdentifiers = append(submodelIdentifiers, c.post(submodelDescriptor(uniqueIdentifier("sm"), nil)).ID())
	}
	slices.Sort(submodelIdentifiers)

	got := c.listOurs(submodelregistry.GetAllSubmodelDescriptorsOptions{Limit: new(1)})
	slices.Sort(got)
	if !slices.Equal(submodelIdentifiers, got) {
		t.Fatalf("Expected %v, got %v", submodelIdentifiers, got)
	}
}

func TestSubmodelRegistryDescriptors_FilterByCreatedFrom(t *testing.T) {
	c := smRegSetUp(t)
	sinceVersion(t, 3, 2, "The filter createdFrom of the submodel descriptors")
	// NOTE (mristin):
	// As for the repositories, we set createdAt in the past, so that the filters
	// with the dates far in the past and in the future give the same results
	// whether the server filters by the administrative information or by
	// the time when it stored the descriptor.
	descriptor := submodelDescriptor(uniqueIdentifier("sm"), nil)
	administration := types.NewAdministrativeInformation()
	administration.SetCreatedAt(new("2026-01-01T00:00:00Z"))
	administration.SetUpdatedAt(new("2026-01-01T00:00:00Z"))
	descriptor.SetAdministration(administration)
	c.post(descriptor)

	ids := func(createdFrom time.Time) []string {
		return c.listOurs(submodelregistry.GetAllSubmodelDescriptorsOptions{CreatedFrom: &createdFrom})
	}

	if got := ids(time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)); !slices.Equal([]string{descriptor.ID()}, got) {
		t.Fatalf("Expected %v, got %v", []string{descriptor.ID()}, got)
	}
	if got := ids(time.Date(2100, 1, 1, 0, 0, 0, 0, time.UTC)); len(got) != 0 {
		t.Fatalf("Expected none, got %v", got)
	}
}

// smRegQuerySetUp gives the Submodel Registry, a unique ID-short, and the
// condition which selects the descriptors with it.
func smRegQuerySetUp(t *testing.T) (*smRegCase, string, *types.LogicalExpression) {
	t.Helper()
	c := smRegSetUp(t)
	idShort := uniqueIDShort("desc")
	condition := types.NewLogicalExpressionFromEqualComparison(types.NewEqualComparison(
		aascommon.Tuple2[*types.Value, *types.Value]{
			Item1: types.NewValueFromFieldOperand(types.NewFieldOperand("$smdesc#idShort")),
			Item2: types.NewValueFromStringLiteral(types.NewStringLiteral(idShort)),
		},
	))
	return c, idShort, condition
}

func (c *smRegCase) postWithIDShort(idShort string) types.ISubmodelDescriptor {
	c.t.Helper()
	return c.post(submodelDescriptor(uniqueIdentifier("sm"), &idShort))
}

func TestSubmodelRegistryQuery_QueryByIDShort(t *testing.T) {
	c, idShort, condition := smRegQuerySetUp(t)
	descriptor := c.postWithIDShort(idShort)
	c.postWithIDShort(uniqueIDShort("desc"))

	page, err := submodelregistry.QuerySubmodelDescriptors(c.ctx, c.server, types.NewQuery(condition), nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Result()) != 1 {
		t.Fatalf("Expected one descriptor, got %v", aasRegPageIDs(page.Result()))
	}
	aasRegAssertSame(t, descriptor, page.Result()[0])
}

func TestSubmodelRegistryQuery_QueryIDs(t *testing.T) {
	c, idShort, condition := smRegQuerySetUp(t)
	submodelIdentifiers := []string{c.postWithIDShort(idShort).ID(), c.postWithIDShort(idShort).ID()}
	slices.Sort(submodelIdentifiers)

	query := types.NewQuery(condition)
	query.SetSelect(new(types.QuerySelectID))
	page, err := submodelregistry.QuerySubmodelDescriptorIDs(c.ctx, c.server, query, nil)
	if err != nil {
		t.Fatal(err)
	}
	got := slices.Sorted(slices.Values(page.Result()))
	if !slices.Equal(submodelIdentifiers, got) {
		t.Fatalf("Expected %v, got %v", submodelIdentifiers, got)
	}
}

func TestSubmodelRegistryQuery_Pagination(t *testing.T) {
	c, idShort, condition := smRegQuerySetUp(t)
	var submodelIdentifiers []string
	for range 3 {
		submodelIdentifiers = append(submodelIdentifiers, c.postWithIDShort(idShort).ID())
	}
	slices.Sort(submodelIdentifiers)

	query := types.NewQuery(condition)
	got := aasRegIDs(t, followCursors(func(cursor *string) (types.IGetSubmodelDescriptorsResult, error) {
		return submodelregistry.QuerySubmodelDescriptors(
			c.ctx, c.server, query,
			&submodelregistry.QuerySubmodelDescriptorsOptions{Limit: new(1), Cursor: cursor},
		)
	}))
	slices.Sort(got)
	if !slices.Equal(submodelIdentifiers, got) {
		t.Fatalf("Expected %v, got %v", submodelIdentifiers, got)
	}
}

func (c *smRegCase) waitForBulk(handle types.IOperationHandle, err error) error {
	c.t.Helper()
	if err != nil {
		c.t.Fatal(err)
	}
	return waitForBulk(c.ctx, c.server, handle.HandleID(), 30*time.Second)
}

func TestSubmodelRegistryBulk_PostPutAndDelete(t *testing.T) {
	c := smRegSetUp(t)
	submodelIdentifiers := []string{uniqueIdentifier("sm"), uniqueIdentifier("sm")}
	var descriptors, replacements []types.ISubmodelDescriptor
	for _, submodelIdentifier := range submodelIdentifiers {
		c.deleteAfter(submodelIdentifier)
		descriptors = append(descriptors, submodelDescriptor(submodelIdentifier, nil))
		replacements = append(replacements, submodelDescriptor(submodelIdentifier, new("replaced")))
	}

	handle, err := submodelregistry.BulkPostSubmodel(c.ctx, c.server, descriptors)
	if err := c.waitForBulk(handle, err); err != nil {
		t.Fatal(err)
	}
	for _, submodelIdentifier := range submodelIdentifiers {
		if !c.exists(submodelIdentifier) {
			t.Fatalf("Expected %s to be registered", submodelIdentifier)
		}
	}

	handle, err = submodelregistry.BulkPutSubmodelDescriptorsByID(c.ctx, c.server, replacements)
	if err := c.waitForBulk(handle, err); err != nil {
		t.Fatal(err)
	}
	for _, submodelIdentifier := range submodelIdentifiers {
		if got := c.get(submodelIdentifier).IDShort(); got == nil || *got != "replaced" {
			t.Fatalf("Expected the ID-short replaced, got %v", got)
		}
	}

	handle, err = submodelregistry.BulkDeleteSubmodelDescriptorsByID(c.ctx, c.server, submodelIdentifiers)
	if err := c.waitForBulk(handle, err); err != nil {
		t.Fatal(err)
	}
	for _, submodelIdentifier := range submodelIdentifiers {
		if c.exists(submodelIdentifier) {
			t.Fatalf("Expected %s to be de-registered", submodelIdentifier)
		}
	}
}

func TestSubmodelRegistryBulk_FailedBulkIsAtomic(t *testing.T) {
	c := smRegSetUp(t)
	existing := uniqueIdentifier("sm")
	c.post(submodelDescriptor(existing, nil))
	newIdentifier := uniqueIdentifier("sm")
	c.deleteAfter(newIdentifier)

	handle, err := submodelregistry.BulkPostSubmodel(c.ctx, c.server, []types.ISubmodelDescriptor{
		submodelDescriptor(newIdentifier, nil),
		submodelDescriptor(existing, nil),
	})
	if err := c.waitForBulk(handle, err); !errors.Is(err, client.ErrBadRequest) {
		t.Fatalf("Expected a bad request, got %v", err)
	}

	if c.exists(newIdentifier) {
		t.Fatal("Expected the new descriptor not to be registered")
	}
}

func TestSubmodelRegistryBulk_FailedBulkPostLeavesTheExistingDescriptor(t *testing.T) {
	c := smRegSetUp(t)
	existing := submodelDescriptor(uniqueIdentifier("sm"), new("original"))
	c.post(existing)

	handle, err := submodelregistry.BulkPostSubmodel(c.ctx, c.server, []types.ISubmodelDescriptor{
		submodelDescriptor(uniqueIdentifier("sm"), new("other")),
		submodelDescriptor(existing.ID(), new("replaced")),
	})
	if err := c.waitForBulk(handle, err); !errors.Is(err, client.ErrBadRequest) {
		t.Fatalf("Expected a bad request, got %v", err)
	}

	// NOTE (mristin):
	// Part 2 asks the bulk operations to be atomic: "A client must not expect
	// that any part of the request has been persisted". The conflicting item
	// must not have overwritten the existing descriptor either.
	aasRegAssertSame(t, existing, c.get(existing.ID()))
}

func TestSubmodelRegistryBulk_FailedBulkDeleteIsAtomic(t *testing.T) {
	c := smRegSetUp(t)
	existing := uniqueIdentifier("sm")
	c.post(submodelDescriptor(existing, nil))
	unknown := uniqueIdentifier("sm")

	handle, err := submodelregistry.BulkDeleteSubmodelDescriptorsByID(c.ctx, c.server, []string{existing, unknown})
	if err := c.waitForBulk(handle, err); !errors.Is(err, client.ErrBadRequest) && !errors.Is(err, client.ErrNotFound) {
		t.Fatalf("Expected a bad request or not found, got %v", err)
	}

	if !c.exists(existing) {
		t.Fatal("Expected the existing descriptor to stay registered")
	}
}

func TestSubmodelRegistryBulk_FailedBulkGivesAResult(t *testing.T) {
	c := smRegSetUp(t)
	existing := uniqueIdentifier("sm")
	c.post(submodelDescriptor(existing, nil))

	handle, err := submodelregistry.BulkPostSubmodel(c.ctx, c.server, []types.ISubmodelDescriptor{
		submodelDescriptor(existing, nil),
	})
	err = c.waitForBulk(handle, err)
	if !errors.Is(err, client.ErrBadRequest) {
		t.Fatalf("Expected a bad request, got %v", err)
	}
	aasRegAssertResult(t, err)
}
